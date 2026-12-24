package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

type Case struct {
	Seed   int64
	Body   []*Stmt
	Kind   string
	Res    [4]Result
	Blood  string // "" accepted, else the refusal code
	Rust   string
	Run    string // what happened when an accepted program ran
	Failed bool   // the tools gave no usable answer, so it isn't counted
}

var fnRe = regexp.MustCompile(`\(p[:.](?:p\.)?(f\d+)\)`)
var codeRe = regexp.MustCompile(`(?:rejected|ownership rule|unsupported) ([a-z_A-Z]+)`)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// checkBlood checks the cases, then checks the accepted ones again on their
// own until nothing changes: a refusal in one function can stop a later stage
// from looking at the others, which would look like an acceptance.
func checkBlood(dir, blood string, cs []*Case) error {
	for round := 0; len(cs) > 0; round++ {
		if err := checkOnce(dir, blood, cs); err != nil {
			return err
		}
		var left []*Case
		for _, c := range cs {
			if c.Blood == "" {
				left = append(left, c)
			}
		}
		if len(left) == len(cs) {
			return nil
		}
		cs = left
	}
	return nil
}

// checkOnce puts the cases in one package and maps each refusal to its case.
func checkOnce(dir, blood string, cs []*Case) error {
	os.RemoveAll(dir)
	must(os.MkdirAll(filepath.Dir(dir), 0o755))
	if out, err := exec.Command(blood, "new", dir).CombinedOutput(); err != nil {
		return fmt.Errorf("blood new: %s", out)
	}
	var b strings.Builder
	b.WriteString(bloodPrelude)
	for i, c := range cs {
		b.WriteString(Print(true, fmt.Sprintf("f%d", i), c.Body))
	}
	must(os.WriteFile(filepath.Join(dir, "main.blood"), []byte(b.String()), 0o644))
	cmd := exec.Command(blood, "--json", "--all-errors", "check")
	cmd.Dir = dir
	out, _ := cmd.Output()
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	var d struct {
		OK          bool     `json:"ok"`
		Diagnostics []string `json:"diagnostics"`
	}
	if err := json.Unmarshal(lines[len(lines)-1], &d); err != nil {
		return fmt.Errorf("blood check: %v: %.300s", err, out)
	}
	hits := 0
	for _, x := range d.Diagnostics {
		m, code := fnRe.FindStringSubmatch(x), codeRe.FindStringSubmatch(x)
		if m == nil || code == nil {
			return fmt.Errorf("unreadable diagnostic: %.300s", x)
		}
		var i int
		fmt.Sscanf(m[1], "f%d", &i)
		stage := x[:strings.Index(x, "]")+1]
		cs[i].Blood = stage + code[1]
		hits++
	}
	if d.OK != (hits == 0) {
		return fmt.Errorf("blood said ok=%v with %d diagnostics: %.300s", d.OK, hits, out)
	}
	return nil
}

// runBlood runs the accepted cases, dropping each one that crashes and trying
// the rest again.
func runBlood(dir, blood string, cs []*Case) error {
	for i := 0; i < 8; i++ {
		var left []*Case
		for _, c := range cs {
			if c.Run == "" && (!SuspectsOnly || c.Kind != "") {
				left = append(left, c)
			}
		}
		if err := runOnceBlood(dir, blood, left); err != nil || len(left) == 0 {
			return err
		}
	}
	return nil
}

// runOnceBlood builds the accepted cases with the address checker on, runs them and
// compares every answer with the model's.
func runOnceBlood(dir, blood string, cs []*Case) error {
	var ok []*Case
	for _, c := range cs {
		if c.Blood == "" && c.Kind == "" {
			ok = append(ok, c)
		}
	}
	for _, c := range cs {
		if c.Blood == "" && c.Kind != "" {
			ok = append(ok, c) // last, so a crash hides nothing else
		}
	}
	if len(ok) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString(bloodPrelude)
	var m strings.Builder
	for i, c := range ok {
		b.WriteString(Print(true, fmt.Sprintf("f%d", i), c.Body))
		fmt.Fprintf(&m, "    std.sys.Stdio.write_out(\"%d ${f%d(true, true)} ${f%d(true, false)} ${f%d(false, true)} ${f%d(false, false)}\\n\")?\n", i, i, i, i, i)
	}
	fmt.Fprintf(&b, "pub fn main() needs { std.sys.Stdio } fails { std.sys.IoError } {\nprovide { std.tasks.PoolTasks } {\n%s}\n}\n", m.String())
	must(os.WriteFile(filepath.Join(dir, "main.blood"), []byte(b.String()), 0o644))
	cmd := exec.Command(blood, "build", "p.main", Mode, "-o", "prog")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		// The build can refuse what the check accepted. Drop that program and try again.
		if f, code := fnRe.FindStringSubmatch(string(out)), codeRe.FindStringSubmatch(string(out)); f != nil && code != nil {
			var i int
			fmt.Sscanf(f[1], "f%d", &i)
			ok[i].Blood = "[build]" + code[1]
			return runOnceBlood(dir, blood, cs)
		}
		return fmt.Errorf("build: %.1500s", out)
	}
	run := exec.Command("./prog")
	run.Dir = dir
	// Leaks are not holes: the task pool in Blood 0.0.19 and 0.0.20 leaks once at exit.
	run.Env = append(os.Environ(), "BLOOD_RT_NOCACHE=1", "BLOOD_RT_SCRUB=1", "ASAN_OPTIONS=detect_leaks=0")
	var so, se bytes.Buffer
	run.Stdout, run.Stderr = &so, &se
	rerr := run.Run()
	got := map[int][4]uint64{}
	for _, l := range strings.Split(so.String(), "\n") {
		var i int
		var r [4]uint64
		if n, _ := fmt.Sscan(l, &i, &r[0], &r[1], &r[2], &r[3]); n == 5 {
			got[i] = r
		}
	}
	for i, c := range ok {
		r, seen := got[i]
		if !seen {
			c.Run = fmt.Sprintf("crash: %v %.600s", rerr, se.String())
			break
		}
		c.Run = "right"
		for k := range r {
			if c.Res[k].Done && r[k] != c.Res[k].Total {
				c.Run = fmt.Sprintf("wrong answer: got %v, want %v", r, c.Res)
			}
		}
	}
	if rerr != nil && len(got) == len(ok) {
		return fmt.Errorf("after the last program: %v %.600s", rerr, se.String())
	}
	return nil
}

func checkRust(dir string, cs []*Case) error {
	must(os.MkdirAll(dir, 0o755))
	var b strings.Builder
	b.WriteString(rustPrelude)
	line := strings.Count(rustPrelude, "\n") + 1
	starts := make([]int, len(cs))
	for i, c := range cs {
		starts[i] = line
		s := Print(false, fmt.Sprintf("f%d", i), c.Body)
		line += strings.Count(s, "\n")
		b.WriteString(s)
	}
	must(os.WriteFile(filepath.Join(dir, "lib.rs"), []byte(b.String()), 0o644))
	cmd := exec.Command("rustc", "--edition=2021", "--crate-type=lib", "--emit=metadata", "--error-format=json", "lib.rs")
	cmd.Dir = dir
	var e bytes.Buffer
	cmd.Stderr = &e
	cmd.Run()
	known := map[string]bool{"E0373": true, "E0381": true, "E0382": true, "E0499": true, "E0716": true}
	for _, l := range strings.Split(e.String(), "\n") {
		var d struct {
			Level string
			Code  *struct{ Code string }
			Spans []struct {
				Line    int  `json:"line_start"`
				Primary bool `json:"is_primary"`
			}
			Message string
		}
		if json.Unmarshal([]byte(l), &d) != nil || d.Level != "error" || len(d.Spans) == 0 {
			continue
		}
		if d.Code == nil && (strings.Contains(d.Message, "lifetime may not live") || strings.Contains(d.Message, "captured variable cannot escape")) {
			d.Code = &struct{ Code string }{"E0521"}
		}
		if d.Code == nil || !strings.HasPrefix(d.Code.Code, "E05") && !known[d.Code.Code] {
			return fmt.Errorf("rust: %.400s", l)
		}
		for _, s := range d.Spans {
			if s.Primary {
				i := sort.SearchInts(starts, s.Line+1) - 1
				cs[i].Rust = d.Code.Code
			}
		}
	}
	return nil
}

// Mode is how accepted programs are built: --asan, --tsan, --release or --dev.
var Mode string

// SuspectsOnly runs just the programs Blood accepted and the model calls unsafe.
var SuspectsOnly bool

func main() {
	n := flag.Int("n", 2000, "programs to test")
	start := flag.Int64("seed", 1, "first seed")
	batch := flag.Int("batch", 100, "programs per package")
	jobs := flag.Int("j", 4, "parallel jobs")
	work := flag.String("work", "/tmp/bb-work", "scratch folder")
	blood := flag.String("blood", "blood", "blood binary")
	show := flag.Int("show", 3, "examples to print")
	out := flag.String("out", "", "write results as JSON")
	doRun := flag.Bool("run", false, "also build and run the accepted programs")
	flag.IntVar(&Temps, "temps", 0, "percent of views that point into temporaries")
	flag.BoolVar(&SuspectsOnly, "suspects", false, "with -run, run only accepted programs the model calls unsafe")
	flag.StringVar(&Mode, "mode", "--asan", "build mode for -run")
	flag.BoolVar(&Deep, "deep", false, "use closures, maps, options, enums, nested lists and early exits")
	flag.BoolVar(&Payload, "payload", false, "with -deep, lean on replaced options and enums")
	flag.BoolVar(&Tasks, "tasks", false, "with -deep, also fork tasks")
	flag.Parse()

	var cases []*Case
	for s := *start; len(cases) < *n; s++ {
		b := Generate(s)
		k, r := Judge(b)
		// Reads after a move are easy to catch and drown out the rest: keep 1 in 10.
		if k != "trap" && (k != "use after move" || s%10 == 0) {
			cases = append(cases, &Case{Seed: s, Body: b, Kind: k, Res: r})
		}
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, *jobs)
	var mu sync.Mutex
	failed := 0
	for i := 0; i < len(cases); i += *batch {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			cs := cases[i:min(i+*batch, len(cases))]
			dir := filepath.Join(*work, fmt.Sprint("b", i))
			errs := []error{checkBlood(filepath.Join(dir, "p"), *blood, cs), checkRust(filepath.Join(dir, "r"), cs)}
			if *doRun && errs[0] == nil {
				errs = append(errs, runBlood(filepath.Join(dir, "p"), *blood, cs))
			}
			for _, err := range errs {
				if err != nil {
					for _, c := range cs {
						c.Failed = true
					}
					mu.Lock()
					failed++
					fmt.Println("batch", i, "failed:", err)
					mu.Unlock()
				}
			}
		}(i)
	}
	wg.Wait()
	holes := report(cases, failed, *show)
	if *out != "" {
		b, _ := json.Marshal(cases)
		must(os.WriteFile(*out, b, 0o644))
	}
	if holes > 0 || failed > 0 {
		os.Exit(1)
	}
}

// report prints the totals and returns how many programs crashed or gave a wrong answer.
func report(cases []*Case, failed, show int) int {
	tested, unsafe, accepted, ran, holes := 0, 0, 0, 0, 0
	count := map[string]int{}
	codes := map[string]int{}
	shown := map[string]int{}
	for _, c := range cases {
		if c.Failed {
			continue
		}
		tested++
		k := "safe"
		if c.Kind != "" {
			k = "unsafe"
			unsafe++
			if c.Blood == "" {
				accepted++
			}
		}
		bl, ru := "accepts", "accepts"
		if c.Blood != "" {
			bl = "refuses"
			codes[c.Blood]++
		}
		if c.Rust != "" {
			ru = "refuses"
		}
		if c.Run != "" {
			ran++
			if c.Run != "right" {
				holes++
			}
			codes["ran: "+strings.SplitN(c.Run, ":", 2)[0]]++
			if c.Run != "right" && shown[c.Run[:5]] < show {
				shown[c.Run[:5]]++
				fmt.Printf("---- %s (seed %d)\n%s", c.Run, c.Seed, Print(true, "f", c.Body))
			}
		}
		key := fmt.Sprintf("%s: blood %s, rust %s", k, bl, ru)
		count[key]++
		if k == "unsafe" && (bl == "accepts" || ru == "accepts") && shown[key] < show {
			shown[key]++
			fmt.Printf("---- %s (seed %d, %s, rust %s)\n%s", key, c.Seed, c.Kind, c.Rust, Print(true, "f", c.Body))
		}
	}
	fmt.Println("programs", len(cases), "failed batches", failed)
	for _, m := range []map[string]int{count, codes} {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			fmt.Printf("%7d  %s\n", m[k], k)
		}
	}
	fmt.Printf("TOTAL tested=%d unsafe=%d unsafe-accepted=%d ran=%d holes=%d\n", tested, unsafe, accepted, ran, holes)
	return holes
}
