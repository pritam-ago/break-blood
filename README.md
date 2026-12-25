# Can you break Blood?

[Blood](https://github.com/anomalyco/blood) says its compiler catches memory mistakes. This project
writes random programs that try to get one past it, with Rust as the referee.

So far, on Blood 0.0.23: **150,000 programs, no hole found.**

## Scoreboard

| Release | Programs | Unsafe | Accepted programs run | Holes |
|---|---|---|---|---|
| 0.0.23 | 150,000 | 54,028 | 3,832 | **0** |
| 0.0.22 | 150,000 | 54,028 | 3,832 | **0** |
| 0.0.21 | 150,000 | 54,028 | 3,832 | **0** |
| 0.0.20 | 150,000 | 54,028 | 3,832 | **0** |
| 0.0.19 | 150,000 | 54,028 | 3,832 | **0** |

A hole is a memory error, a crash or a wrong answer from a program that Blood accepted.
Each row is `./run.sh full`. The releases are tested on the same programs.
Memory leaks aren't counted: the task pool in 0.0.19 and 0.0.20 leaks once when a program exits.

## Try it

You need Go 1.24, `rustc`, Clang with its AddressSanitizer runtime (`libclang-rt-18-dev` on Ubuntu
24.04) and Blood.

    ./run.sh quick                  # 3,000 programs, under a minute on 4 cores
    ./run.sh full                   # 150,000 programs, about 10 minutes, up to 20 GB of temporary files
    ./run.sh quick path/to/blood    # test another compiler

To look somewhere new, build the generator with `go build -o break-blood .` and give it another `-seed`.
`./break-blood -h` lists the options.

**Found a hole?** Report it to the Blood team privately, as their
[security policy](https://github.com/anomalyco/blood/blob/HEAD/.github/SECURITY.md) asks. Please don't open a
public issue here or there.

## How it works

1. The generator writes small programs that own, move, change and borrow text, lists, records,
   options, enums and maps, with closures, tasks and early exits.
2. A model runs each program on all its inputs. It says whether the program ever reads something that
   was moved, changed or freed.
3. Blood and Rust 1.97.0 each accept or refuse the same program.
4. Some of the programs Blood accepts are built with AddressSanitizer and run, and their answers are
   compared with the model's.

Blood accepted 393 programs that the model and Rust call unsafe. Every one was run and gave the right answers.
The ones examined replace an option or enum while its contents are still named. Blood appears to keep the old
contents alive, so they aren't counted as holes.

## Can it catch a real hole?

Yes, at least some. [`control/planted-hole.patch`](control/planted-hole.patch) makes the 0.0.21
compiler forget views returned by functions. In a run of 400 programs, that compiler accepted 35 of 118
unsafe ones, and 21 of the programs that ran crashed or gave a wrong answer.

It has also missed one. The Blood team [added and then reverted](https://github.com/anomalyco/blood/commit/8e2e5e75)
an ownership change they called unsound, before any release had it. 4,000 generated programs didn't notice.

## The standard library

| Test | Result on 0.0.21 |
|---|---|
| About 90 hand-written attacks: sorting with a random order, overflowing sizes, forged pointers, C unions | No hole. Some were refused for syntax, so they tested nothing |
| Maps, sets, heap, slot map, bit set and sorts against a simple reference, under AddressSanitizer | No difference |
| Regex against Go: 20,400 random patterns, 102,000 searches | 16 differences. Python agrees with Blood on the 15 checked |
| JSON, TOML, deflate, xz, brotli and zstd against Python: 66,000 valid and damaged inputs | No crash. The remaining differences look like choices, such as TOML 1.1 escapes and stricter handling of damaged zstd |
| 40,000 valid zstd files | All decoded correctly |

The code is in `library/`, `probes/` and `compare/`. Run the first two with:

    (cd library && python3 -I run.py hostile.txt)
    (cd probes && python3 -I probe.py cases1.txt)

In `compare/regex` and `compare/decoders`, run `blood pkg lock`, then
`blood build rxb.main --release -o x` or `blood build dec.main --release -o x`. Then:

    go run main.go 1 400 ./x           # in compare/regex
    python3 compare.py 1 6000 ./x      # in compare/decoders; needs the brotli and zstandard packages

## What this doesn't show

It doesn't prove Blood is safe. Blood's own security policy says the ownership checker "still accepts some
unsafe programs". Not tested: real calls into C, networking, TLS, the UI library, Windows and macOS.
Locks and arenas have only hand-written tests. Only some of the accepted programs were run.

This is an independent project. It isn't affiliated with Anomaly.

MIT licence.
