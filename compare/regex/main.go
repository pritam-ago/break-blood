package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var r *rand.Rand
var uni bool

func pick(s ...string) string { return s[r.Intn(len(s))] }
func atom(d int) string {
	if d > 0 && r.Intn(3) == 0 {
		switch r.Intn(4) {
		case 0:
			return "(?:" + alt(d-1) + ")"
		case 1:
			return "(?i:" + alt(d-1) + ")"
		default:
			return "(" + alt(d-1) + ")"
		}
	}
	switch r.Intn(12) {
	case 0:
		return "."
	case 1:
		return pick("[ab]", "[^a]", "[a-c]", "[^a-c]", "[bc]", "[^\\n]")
	case 2:
		return pick("\\d", "[0-9]", "\\D")
	case 3:
		if uni {
			return pick("é", "[é-ü]", "[^é]", "K", "日")
		}
		return pick("\\w", "\\W", "\\s", "\\S")
	case 4:
		if uni {
			return pick("^", "$", "\\A", "\\z")
		}
		return pick("^", "$", "\\b", "\\B", "\\A", "\\z")
	case 5:
		return pick("abc", "foo", "abab", "aab", "foobar", "bca")
	}
	return pick("a", "b", "c", "a", "b", "1", "k")
}
func rep(d int) string {
	a := atom(d)
	if strings.HasPrefix(a, "^") || strings.HasPrefix(a, "$") || a == "\\b" || a == "\\B" || a == "\\A" || a == "\\z" {
		return a
	}
	if len([]rune(a)) > 1 && a[0] != '(' && a[0] != '[' && a[0] != '\\' {
		if r.Intn(4) == 0 {
			a = "(?:" + a + ")"
		} else {
			return a
		}
	}
	switch r.Intn(9) {
	case 0:
		a += "*"
	case 1:
		a += "+"
	case 2:
		a += "?"
	case 3:
		a += pick("{2}", "{1,3}", "{2,}", "{0,2}", "{3,7}", "{16}", "{17,40}")
	default:
		return a
	}
	if r.Intn(4) == 0 {
		a += "?"
	}
	return a
}
func seq(d int) string {
	n := 1 + r.Intn(4)
	s := ""
	for i := 0; i < n; i++ {
		s += rep(d)
	}
	return s
}
func alt(d int) string {
	s := seq(d)
	for r.Intn(3) == 0 {
		s += "|" + seq(d)
	}
	return s
}
func pat() string {
	uni = r.Intn(4) == 0
	p := alt(2 + r.Intn(2))
	if r.Intn(6) == 0 {
		w := []string{}
		for i := 0; i < 2+r.Intn(12); i++ {
			w = append(w, word())
		}
		p = strings.Join(w, "|")
	}
	switch r.Intn(8) {
	case 0:
		p = "(?i)" + p
	case 1:
		p = "(?m)" + p
	case 2:
		p = "(?s)" + p
	}
	return p
}
func word() string {
	s := ""
	for i := 0; i < 1+r.Intn(5); i++ {
		s += pick("a", "b", "c", "k", "foo", "1")
	}
	return s
}
func text() string {
	n := []int{0, 1, 3, 8, 20, 40, 70, 150}[r.Intn(8)]
	s := ""
	run := r.Intn(3) == 0
	for i := 0; i < n; i++ {
		c := pick("a", "b", "c", "a", "b", "A", "B", "1", "k", "K", " ", "\n", "foo", "foobar", "_", "abc")
		if uni && r.Intn(5) == 0 {
			c = pick("é", "ü", "É", "\u212a", "日", "ſ")
		}
		if run && r.Intn(3) == 0 {
			c = strings.Repeat(c, r.Intn(30))
		}
		s += c
	}
	return s
}
func sp(a [][]int) string {
	s := ""
	for _, x := range a {
		s += fmt.Sprintf("%d-%d,", x[0], x[1])
	}
	return s
}
func main() {
	seed, _ := strconv.Atoi(os.Args[1])
	n, _ := strconv.Atoi(os.Args[2])
	r = rand.New(rand.NewSource(int64(seed)))
	var in strings.Builder
	var pats []string
	var texts [][]string
	for len(pats) < n {
		p := pat()
		if _, e := regexp.Compile(p); e != nil {
			continue
		}
		ts := []string{}
		for i := 0; i < 5; i++ {
			ts = append(ts, text())
		}
		pats = append(pats, p)
		texts = append(texts, ts)
		in.WriteString(p + "\x1f" + strings.Join(ts, "\x1f") + "\x1e")
	}
	c := exec.Command(os.Args[3])
	c.Stdin = strings.NewReader(in.String())
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		fmt.Println("RUN FAILED", err)
	}
	lines := strings.Split(string(out), "\n")
	refused, cases, bad := 0, 0, 0
	kinds := map[string]int{}
	for i, p := range pats {
		if i >= len(lines)-1 {
			fmt.Printf("STOPPED AT %d %q %q\n", i, p, texts[i])
			break
		}
		f := strings.Split(lines[i], ";")
		if f[0] == "R" {
			refused++
			continue
		}
		g := regexp.MustCompile(p)
		l := regexp.MustCompile(p)
		l.Longest()
		whole := regexp.MustCompile(`\A(?:` + p + `)\z`)
		for j, t := range texts[i] {
			cases++
			q := strings.Split(f[j], "/")
			capw := ""
			if m := g.FindStringSubmatchIndex(t); m != nil {
				for k := 0; k < len(m); k += 2 {
					if m[k] < 0 {
						capw += "x,"
					} else {
						capw += fmt.Sprintf("%d-%d,", m[k], m[k+1])
					}
				}
			}
			want := []string{fmt.Sprint(g.MatchString(t)), fmt.Sprint(whole.MatchString(t)), sp(l.FindAllStringIndex(t, -1)), capw}
			for k, nm := range []string{"is_match", "matches", "longest_all", "captures"} {
				if want[k] != q[k] {
					bad++
					kinds[nm]++
					if kinds[nm] <= 12 {
						fmt.Printf("%s %q on %q\n   go    %s\n   blood %s\n", nm, p, t, want[k], q[k])
					}
				}
			}
		}
	}
	fmt.Println("patterns", len(pats), "refused", refused, "cases", cases, "differences", bad, kinds)
}
