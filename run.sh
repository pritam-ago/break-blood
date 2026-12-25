#!/bin/sh
# Test one Blood compiler. Usage: ./run.sh [quick|full] [path to blood]
set -eu
size=${1:-quick}
blood=${2:-blood}
case $size in
quick) d=50 ;;
full) d=1 ;;
*) echo "usage: ./run.sh [quick|full] [path to blood]" >&2; exit 2 ;;
esac
for tool in go rustc clang "$blood"; do
	command -v "$tool" >/dev/null || { echo "missing: $tool" >&2; exit 2; }
done
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/break-blood" .
# Keep the build cache here, not in the user's own: a full run writes tens of gigabytes.
export BLOOD_CACHE_DIR="$work/cache"
echo "$("$blood" --version) / $(rustc --version)"
status=0
part() {
	name=$1; shift
	echo "== $name"
	"$work/break-blood" -blood "$blood" -work "$work/p" "$@" || status=1
	rm -rf "$work/cache" "$work/p"
}
part "text, lists and records" -n $((60000 / d)) -seed 100000000 -batch 200 -temps 20
part "closures, maps, enums and tasks, suspects run" -n $((60000 / d)) -seed 200000000 -batch 200 -temps 15 -deep -tasks -run -suspects
part "replaced options and enums, suspects run" -n $((24000 / d)) -seed 300000000 -batch 200 -deep -payload -run -suspects
part "run under AddressSanitizer: basic" -n $((3000 / d)) -seed 400000000 -batch 150 -temps 20 -run
part "run under AddressSanitizer: everything" -n $((3000 / d)) -seed 500000000 -temps 15 -deep -tasks -run
if [ $status = 0 ]; then echo "RESULT: no hole found"; else echo "RESULT: something failed, see above"; fi
exit $status
