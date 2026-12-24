package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// A test program is a list of statements over a few owned values (text, lists,
// records) and views into them. The same program is printed as Blood and as
// Rust, and run by the model in model.go.

type Stmt struct {
	Op   string
	A, B string // variable names
	Src  Src    // where a view comes from
	Src2 Src
	K    int
	Cond int // which flag an if reads
	Body []*Stmt
	Else []*Stmt
}

// Src names the place a view points into.
type Src struct {
	Kind string // s, slice, elem, first, name, nameof, tag, holder, hs, view, pick
	Var  string
	Var2 string
	Cond int
	K    int // size of a temporary
}

type scope struct {
	strs, vecs, recs, views, holders, lists []string
	opts, enums, maps, nests, bound         []string // bound: names from a pattern, loop or closure, which can only be read
	inLoop, inFn                            bool     // inFn: inside a closure or a task scope, where return and break mean something else
}

func (s scope) clone() scope {
	c := func(x []string) []string { return append([]string(nil), x...) }
	return scope{c(s.strs), c(s.vecs), c(s.recs), c(s.views), c(s.holders), c(s.lists),
		c(s.opts), c(s.enums), c(s.maps), c(s.nests), c(s.bound), s.inLoop, s.inFn}
}

type gen struct {
	r     *rand.Rand
	n     int
	temps int // percent of view sources that are temporaries
}

func (g *gen) name(p string) string   { g.n++; return fmt.Sprintf("%s%d", p, g.n) }
func (g *gen) pick(x []string) string { return x[g.r.Intn(len(x))] }
func (g *gen) size() int {
	if g.r.Intn(4) == 0 {
		return -1 - g.r.Intn(3) // short text, stored inline by Blood
	}
	return g.r.Intn(6)
}

func (g *gen) src(sc *scope) Src {
	if g.r.Intn(100) < g.temps {
		return Src{Kind: []string{"temp", "tempslice", "tempname", "tempfirst", "tempif"}[g.r.Intn(5)], K: g.size(), Cond: g.r.Intn(2)}
	}
	if Deep && g.r.Intn(3) == 0 {
		type k struct {
			kind string
			from []string
		}
		ks := []k{{"opt", sc.opts}, {"enum", sc.enums}, {"map", sc.maps}, {"nest", sc.nests}, {"view", sc.bound}}
		if x := ks[g.r.Intn(len(ks))]; len(x.from) > 0 {
			return Src{Kind: x.kind, Var: g.pick(x.from)}
		}
	}
	for {
		c := g.r.Intn(2)
		switch g.r.Intn(11) {
		case 0:
			return Src{Kind: "s", Var: g.pick(sc.strs)}
		case 1:
			return Src{Kind: "slice", Var: g.pick(sc.strs)}
		case 2:
			return Src{Kind: "elem", Var: g.pick(sc.vecs)}
		case 3:
			return Src{Kind: "first", Var: g.pick(sc.vecs)}
		case 4:
			return Src{Kind: "name", Var: g.pick(sc.recs)}
		case 5:
			return Src{Kind: "nameof", Var: g.pick(sc.recs)}
		case 6:
			return Src{Kind: "tag", Var: g.pick(sc.recs)}
		case 7:
			if len(sc.holders) > 0 {
				return Src{Kind: "holder", Var: g.pick(sc.holders)}
			}
		case 8:
			if len(sc.lists) > 0 {
				return Src{Kind: "hs", Var: g.pick(sc.lists)}
			}
		case 9:
			if len(sc.views) > 0 {
				return Src{Kind: "view", Var: g.pick(sc.views)}
			}
		case 10:
			if len(sc.views) > 0 {
				return Src{Kind: "pick", Var: g.pick(sc.views), Var2: g.pick(sc.strs), Cond: c}
			}
		}
	}
}

func (g *gen) stmt(sc *scope, depth int) *Stmt {
	r := g.r
	if Payload && r.Intn(3) == 0 {
		if s := g.payload(sc, depth); s != nil {
			return s
		}
	}
	if Deep && r.Intn(5) < 2 {
		if s := g.deep(sc, depth); s != nil {
			return s
		}
	}
	for {
		switch n := r.Intn(100); {
		case n < 5:
			s := &Stmt{Op: "newstr", A: g.name("s"), K: g.size()}
			sc.strs = append(sc.strs, s.A)
			return s
		case n < 10:
			return &Stmt{Op: "setstr", A: g.pick(sc.strs), K: g.size()}
		case n < 14:
			return &Stmt{Op: "append", A: g.pick(sc.strs)}
		case n < 17:
			return &Stmt{Op: "sink", A: g.pick(sc.strs)}
		case n < 21:
			return &Stmt{Op: "push", A: g.pick(sc.vecs), K: g.size()}
		case n < 24:
			return &Stmt{Op: "pushmove", A: g.pick(sc.vecs), B: g.pick(sc.strs)}
		case n < 26:
			return &Stmt{Op: "clear", A: g.pick(sc.vecs)}
		case n < 28:
			return &Stmt{Op: "truncate", A: g.pick(sc.vecs)}
		case n < 31:
			return &Stmt{Op: "setelem", A: g.pick(sc.vecs), K: g.size()}
		case n < 33:
			return &Stmt{Op: "grow", A: g.pick(sc.vecs), Cond: r.Intn(2)}
		case n < 35:
			return &Stmt{Op: "swapin", A: g.pick(sc.vecs), B: g.pick(sc.strs)}
		case n < 38:
			return &Stmt{Op: []string{"setname", "callsetname"}[r.Intn(2)], A: g.pick(sc.recs), K: g.size()}
		case n < 40:
			return &Stmt{Op: "addtag", A: g.pick(sc.recs), K: g.size()}
		case n < 42:
			s := &Stmt{Op: "takename", A: g.name("s"), B: g.pick(sc.recs)}
			sc.strs = append(sc.strs, s.A)
			return s
		case n < 44:
			return &Stmt{Op: "setrec", A: g.pick(sc.recs), K: g.size()}
		case n < 46:
			s := &Stmt{Op: "moverec", A: g.name("p"), B: g.pick(sc.recs)}
			sc.recs = append(sc.recs, s.A)
			return s
		case n < 56:
			s := &Stmt{Op: "view", A: g.name("w"), Src: g.src(sc)}
			sc.views = append(sc.views, s.A)
			return s
		case n < 63:
			if len(sc.views) > 0 {
				return &Stmt{Op: "setview", A: g.pick(sc.views), Src: g.src(sc)}
			}
		case n < 67:
			s := &Stmt{Op: []string{"holder", "hold"}[r.Intn(2)], A: g.name("h"), Src: g.src(sc)}
			sc.holders = append(sc.holders, s.A)
			return s
		case n < 71:
			if len(sc.holders) > 0 {
				return &Stmt{Op: []string{"setholder", "callsetholder"}[r.Intn(2)], A: g.pick(sc.holders), Src: g.src(sc)}
			}
		case n < 73:
			s := &Stmt{Op: "newlist", A: g.name("hs")}
			sc.lists = append(sc.lists, s.A)
			return s
		case n < 78:
			if len(sc.lists) > 0 && len(sc.views) > 0 {
				return &Stmt{Op: []string{"listpush", "stash"}[r.Intn(2)], A: g.pick(sc.lists), B: g.pick(sc.views)}
			}
		case n < 86:
			return &Stmt{Op: "use", Src: g.src(sc)}
		default:
			if depth >= 3 {
				continue
			}
			s := &Stmt{Op: []string{"if", "if", "loop", "block"}[r.Intn(4)], Cond: r.Intn(2)}
			in := sc.clone()
			if s.Op == "loop" {
				in.inLoop = true
			}
			s.Body = g.block(in, 1+r.Intn(4), depth+1)
			if s.Op == "if" && r.Intn(2) == 0 {
				s.Else = g.block(sc.clone(), 1+r.Intn(3), depth+1)
			}
			return s
		}
	}
}

func (g *gen) payload(sc *scope, depth int) *Stmt {
	r := g.r
	o, e := g.pick(sc.opts), g.pick(sc.enums)
	switch r.Intn(8) {
	case 0, 1:
		return &Stmt{Op: "setopt", A: o, K: g.size()}
	case 2:
		return &Stmt{Op: "noopt", A: o}
	case 3:
		return &Stmt{Op: "setenum", A: e, K: g.size()}
	case 4:
		return &Stmt{Op: "numenum", A: e}
	case 5:
		if len(sc.bound) > 0 {
			return &Stmt{Op: "use", Src: Src{Kind: "view", Var: g.pick(sc.bound)}}
		}
	}
	if depth >= 3 {
		return nil
	}
	s := &Stmt{Op: "ifopt", A: o, B: g.name("x")}
	if r.Intn(2) == 0 {
		s.Op, s.A = "ifenum", e
	}
	in := sc.clone()
	in.bound = append(in.bound, s.B, s.B, s.B)
	s.Body = g.block(in, 2+r.Intn(4), depth+1)
	return s
}

// deep makes the statements of the second round.
func (g *gen) deep(sc *scope, depth int) *Stmt {
	r := g.r
	bind := func(in *scope, x string) []*Stmt {
		y := g.name("w")
		in.bound = append(in.bound, x, x)
		in.views = append(in.views, y)
		return []*Stmt{{Op: "view", A: y, Src: Src{Kind: "view", Var: x}}}
	}
	inner := func(view string, fn bool) (pre []*Stmt) {
		in := sc.clone()
		if view != "" {
			pre = bind(&in, view)
		}
		if fn {
			in.inFn, in.inLoop = true, false
		}
		return append(pre, g.block(in, 1+r.Intn(4), depth+1)...)
	}
	switch n := r.Intn(24); n {
	case 0, 1:
		return &Stmt{Op: "setopt", A: g.pick(sc.opts), K: g.size()}
	case 2:
		return &Stmt{Op: "noopt", A: g.pick(sc.opts)}
	case 3:
		return &Stmt{Op: "setenum", A: g.pick(sc.enums), K: g.size()}
	case 4:
		return &Stmt{Op: "numenum", A: g.pick(sc.enums)}
	case 5, 6:
		return &Stmt{Op: "mapadd", A: g.pick(sc.maps), K: g.size()}
	case 7:
		return &Stmt{Op: "mapset", A: g.pick(sc.maps), K: g.size()}
	case 8:
		return &Stmt{Op: "nestpush", A: g.pick(sc.nests), K: g.size()}
	case 9:
		return &Stmt{Op: []string{"nestadd", "nestset"}[r.Intn(2)], A: g.pick(sc.nests), K: g.size()}
	case 10:
		s := &Stmt{Op: "replace", A: g.name("s"), B: g.pick(sc.strs), K: g.size()}
		sc.strs = append(sc.strs, s.A)
		return s
	case 11:
		s := &Stmt{Op: "take", A: g.name("v"), B: g.pick(sc.vecs)}
		sc.vecs = append(sc.vecs, s.A)
		return s
	case 12:
		if sc.inLoop {
			return &Stmt{Op: []string{"break", "continue"}[r.Intn(2)], Cond: r.Intn(2)}
		}
		if !sc.inFn {
			return &Stmt{Op: "return", Cond: r.Intn(2)}
		}
	case 13:
		return &Stmt{Op: "formut", A: g.pick(sc.vecs)}
	}
	if depth >= 3 {
		return nil
	}
	s := &Stmt{B: g.name("x")}
	switch r.Intn(7) {
	case 0:
		s.Op, s.A, s.Body = "ifopt", g.pick(sc.opts), nil
	case 1:
		s.Op, s.A = "ifenum", g.pick(sc.enums)
	case 2:
		s.Op, s.A = "for", g.pick(sc.vecs)
		in := sc.clone()
		in.inLoop = true
		s.Body = append(bind(&in, s.B), g.block(in, 1+r.Intn(4), depth+1)...)
		return s
	case 3:
		s.Op, s.A = "each", g.pick(sc.vecs)
		s.Body = inner(s.B, true)
		return s
	case 4:
		s.Op, s.B = "twice", ""
		s.Body = inner("", true)
		return s
	case 5:
		if !Tasks || sc.inFn {
			return nil
		}
		s.Op, s.Src = "fork", g.src(sc)
		s.Body = inner("", true)
		return s
	case 6:
		s.Op, s.A = "ifmap", g.pick(sc.maps)
	}
	s.Body = inner(s.B, false)
	return s
}

func (g *gen) block(sc scope, n, depth int) []*Stmt {
	var out []*Stmt
	for i := 0; i < n; i++ {
		out = append(out, g.stmt(&sc, depth))
	}
	return out
}

// Temps is the share of views, in percent, that point into temporary values.
var Temps int

// Deep turns on the second round: options, enums, maps, nested lists,
// closures, loops over lists and early exits. Tasks adds forked readers.
var Deep, Tasks bool

// Payload leans the generator towards options and enums whose value is
// replaced while a pattern still names what was inside.
var Payload bool

// Generate returns the program for one seed.
func Generate(seed int64) []*Stmt {
	g := &gen{temps: Temps, r: rand.New(rand.NewSource(seed))}
	sc := scope{strs: []string{"sa", "sb"}, vecs: []string{"va"}, recs: []string{"pa"}}
	out := []*Stmt{
		{Op: "newstr", A: "sa", K: g.size()}, {Op: "newstr", A: "sb", K: g.size()},
		{Op: "newvec", A: "va", K: g.size()}, {Op: "newrec", A: "pa", K: g.size()},
	}
	if Deep {
		sc.opts, sc.enums, sc.maps, sc.nests = []string{"oa"}, []string{"ea"}, []string{"ma"}, []string{"na"}
		out = append(out, &Stmt{Op: "newopt", A: "oa", K: g.size()}, &Stmt{Op: "newenum", A: "ea", K: g.size()},
			&Stmt{Op: "newmap", A: "ma", K: g.size()}, &Stmt{Op: "newnest", A: "na", K: g.size()})
	}
	for i, n := 0, 4+g.r.Intn(9); i < n; i++ {
		out = append(out, g.stmt(&sc, 0))
	}
	// Read the views at the end, so a view that went bad is noticed.
	for _, w := range sc.views {
		if g.r.Intn(3) > 0 {
			out = append(out, &Stmt{Op: "use", Src: Src{Kind: "view", Var: w}})
		}
	}
	for _, h := range sc.holders {
		if g.r.Intn(2) > 0 {
			out = append(out, &Stmt{Op: "use", Src: Src{Kind: "holder", Var: h}})
		}
	}
	for _, h := range sc.lists {
		if g.r.Intn(2) > 0 {
			out = append(out, &Stmt{Op: "use", Src: Src{Kind: "hs", Var: h}})
		}
	}
	return out
}

func size(b []*Stmt) int {
	n := 0
	for _, s := range b {
		n += 1 + size(s.Body) + size(s.Else)
	}
	return n
}

// ---- printing ----

type lang struct{ blood bool }

func (l lang) pickS(blood, rust string) string {
	if l.blood {
		return blood
	}
	return rust
}

func (l lang) mk(k int) string {
	if k < 0 {
		return fmt.Sprintf("ms(%d)", -k)
	}
	return fmt.Sprintf("mk(%d)", k)
}

func (l lang) src(s Src) string {
	v := s.Var
	r := l.pickS("", "&")
	switch s.Kind {
	case "opt":
		return l.pickS("ofopt("+v+")", "ofopt(&"+v+")")
	case "enum":
		return l.pickS("ofenum("+v+")", "ofenum(&"+v+")")
	case "map":
		return l.pickS("ofmap("+v+")", "ofmap(&"+v+")")
	case "nest":
		return l.pickS(v+"[0][0]", v+"[0][0].as_str()")
	case "temp":
		return l.pickS("whole("+l.mk(s.K)+")", "whole(&"+l.mk(s.K)+")")
	case "tempslice":
		return r + l.mk(s.K) + "[0..3]"
	case "tempname":
		return fmt.Sprintf("nameof(%sP { name: %s, tags: one(%s) })", r, l.mk(s.K), l.mk(s.K))
	case "tempfirst":
		return fmt.Sprintf("first(%sone(%s))", r, l.mk(s.K))
	case "tempif":
		return fmt.Sprintf("pick(%s%s, %s%s, c%d)", r, l.mk(s.K), r, l.mk(s.K+1), s.Cond)
	case "s":
		return l.pickS(v, v+".as_str()")
	case "slice":
		return l.pickS(v+"[0..3]", "&"+v+"[0..3]")
	case "elem":
		return l.pickS(v+"[0]", v+"[0].as_str()")
	case "first":
		return l.pickS("first("+v+")", "first(&"+v+")")
	case "name":
		return l.pickS(v+".name", v+".name.as_str()")
	case "nameof":
		return l.pickS("nameof("+v+")", "nameof(&"+v+")")
	case "tag":
		return l.pickS(v+".tags[0]", v+".tags[0].as_str()")
	case "holder":
		return v + ".v"
	case "hs":
		return v + "[0]"
	case "view":
		return v
	case "pick":
		return l.pickS(fmt.Sprintf("pick(%s, %s, c%d)", v, s.Var2, s.Cond), fmt.Sprintf("pick(%s, &%s, c%d)", v, s.Var2, s.Cond))
	}
	panic(s.Kind)
}

func (l lang) stmt(b *strings.Builder, s *Stmt, ind string) {
	let, mut := l.pickS("let ", "let mut "), l.pickS("mut ", "&mut ")
	mv := l.pickS("move ", "")
	p := func(f string, a ...any) {
		b.WriteString(ind)
		fmt.Fprintf(b, f, a...)
		b.WriteString(l.pickS("\n", ";\n"))
	}
	rec := func(k int) string {
		return l.pickS(fmt.Sprintf("P { name: %s, tags: one(%s) }", l.mk(k), l.mk(k)), fmt.Sprintf("P { name: %s, tags: one(%s) }", l.mk(k), l.mk(k)))
	}
	vt := l.pickS("view str", "&str")
	switch s.Op {
	case "newstr":
		p("%s%s = %s", let, s.A, l.mk(s.K))
	case "setstr":
		p("%s = %s", s.A, l.mk(s.K))
	case "append":
		p("%s.%s(\"xyz\")", s.A, l.pickS("push", "push_str"))
	case "sink":
		p("t += sink(%s%s)", mv, s.A)
	case "newvec":
		p("%s%s = one(%s)", let, s.A, l.mk(s.K))
	case "push":
		p("%s.push(%s)", s.A, l.mk(s.K))
	case "pushmove":
		p("%s.push(%s%s)", s.A, mv, s.B)
	case "clear":
		p("%s.clear()", s.A)
	case "truncate":
		p("%s.truncate(1)", s.A)
	case "setelem":
		p("%s[0] = %s", s.A, l.mk(s.K))
	case "grow":
		p("grow(%s%s, c%d)", mut, s.A, s.Cond)
	case "swapin":
		p("swapin(%s%s, %s%s)", mut, s.A, mv, s.B)
	case "newrec":
		p("%s%s = %s", let, s.A, rec(s.K))
	case "setrec":
		p("%s = %s", s.A, rec(s.K))
	case "setname":
		p("%s.name = %s", s.A, l.mk(s.K))
	case "callsetname":
		p("setname(%s%s, %s)", mut, s.A, l.mk(s.K))
	case "addtag":
		p("addtag(%s%s, %s)", mut, s.A, l.mk(s.K))
	case "takename":
		p("%s%s = %s%s.name", let, s.A, mv, s.B)
	case "moverec":
		p("%s%s = %s%s", let, s.A, mv, s.B)
	case "view":
		p("%s%s: %s = %s", let, s.A, vt, l.src(s.Src))
	case "setview":
		p("%s = %s", s.A, l.src(s.Src))
	case "holder":
		p("%s%s = H { v: %s }", let, s.A, l.src(s.Src))
	case "hold":
		p("%s%s = hold(%s)", let, s.A, l.src(s.Src))
	case "setholder":
		p("%s.v = %s", s.A, l.src(s.Src))
	case "callsetholder":
		p("setview(%s%s, %s)", mut, s.A, l.src(s.Src))
	case "newlist":
		p("%s%s: Vec<%s> = %s", let, s.A, vt, l.pickS("[]", "Vec::new()"))
	case "listpush":
		p("%s.push(%s)", s.A, s.B)
	case "stash":
		p("stash(%s%s, %s)", mut, s.A, s.B)
	case "use":
		p("t += read(%s)", l.src(s.Src))
	case "newopt":
		p("%s%s: Option<%s> = %sSome(%s)", let, s.A, l.pickS("str", "String"), l.pickS(".", ""), l.mk(s.K))
	case "setopt":
		p("%s = %sSome(%s)", s.A, l.pickS(".", ""), l.mk(s.K))
	case "noopt":
		p("%s = %sNone", s.A, l.pickS(".", ""))
	case "newenum":
		p("%s%s = %s(%s)", let, s.A, l.pickS("E.A", "E::A"), l.mk(s.K))
	case "setenum":
		p("%s = %s(%s)", s.A, l.pickS("E.A", "E::A"), l.mk(s.K))
	case "numenum":
		p("%s = %s(1234567)", s.A, l.pickS("E.B", "E::B"))
	case "newmap":
		p("%s%s = newmap(%s)", let, s.A, l.mk(s.K))
	case "mapadd":
		p("mapadd(%s%s, %s)", mut, s.A, l.mk(s.K))
	case "mapset":
		p("%s.insert(1, %s)", s.A, l.mk(s.K))
	case "newnest":
		p("%s%s = nest(one(%s))", let, s.A, l.mk(s.K))
	case "nestpush":
		p("%s[0].push(%s)", s.A, l.mk(s.K))
	case "nestadd":
		p("%s.push(one(%s))", s.A, l.mk(s.K))
	case "nestset":
		p("%s[0] = one(%s)", s.A, l.mk(s.K))
	case "replace":
		p("%s%s = %s(%s%s, %s)", let, s.A, l.pickS("std.mem.replace<str>", "std::mem::replace"), mut, s.B, l.mk(s.K))
	case "take":
		p("%s%s = %s(%s%s)", let, s.A, l.pickS("std.mem.take", "std::mem::take"), mut, s.B)
	case "break", "continue":
		b.WriteString(fmt.Sprintf("%sif c%d { %s }\n", ind, s.Cond, s.Op))
	case "return":
		b.WriteString(fmt.Sprintf("%sif c%d { return t }\n", ind, s.Cond))
	case "formut":
		if l.blood {
			p("for q in mut %s { q.push(\"xyz\") }", s.A)
		} else {
			b.WriteString(ind + "for q in " + s.A + ".iter_mut() { q.push_str(\"xyz\") }\n")
		}
	case "ifopt", "ifenum", "ifmap", "for", "each", "twice", "fork":
		a, x := s.A, s.B
		var head string
		end := "}"
		switch s.Op {
		case "ifopt":
			head = l.pickS(fmt.Sprintf("if %s is .Some(%s) {", a, x), fmt.Sprintf("if let Some(%s) = &%s { let mut %s = %s.as_str();", x, a, x, x))
		case "ifenum":
			head = l.pickS(fmt.Sprintf("if %s is .A(%s) {", a, x), fmt.Sprintf("if let E::A(%s) = &%s { let mut %s = %s.as_str();", x, a, x, x))
		case "ifmap":
			head = l.pickS(fmt.Sprintf("if %s.get_view(1) is .Some(%s) {", a, x), fmt.Sprintf("if let Some(%s) = %s.get(&1) { let mut %s = %s.as_str();", x, a, x, x))
		case "for":
			head = l.pickS(fmt.Sprintf("for %s in %s {", x, a), fmt.Sprintf("for %s in &%s { let mut %s = %s.as_str();", x, a, x, x))
		case "each":
			head = l.pickS(fmt.Sprintf("each(%s) { %s =>", a, x), fmt.Sprintf("each(&%s, |%s| { let mut %s = %s;", a, x, x, x))
			end = l.pickS("}", "});")
		case "twice":
			head, end = l.pickS("twice() {", "twice(|| {"), l.pickS("}", "});")
		case "fork":
			head = l.pickS(fmt.Sprintf("scope { let %s = fork { read(%s) }", x, l.src(s.Src)), fmt.Sprintf("std::thread::scope(|sc| { let %s = sc.spawn(|| read(%s));", x, l.src(s.Src)))
			end = l.pickS(fmt.Sprintf("    t += std.tasks.Task.join_ok(move %s)\n%s}", x, ind), fmt.Sprintf("    t += %s.join().unwrap();\n%s});", x, ind))
		}
		b.WriteString(ind + head + "\n")
		for _, y := range s.Body {
			l.stmt(b, y, ind+"    ")
		}
		b.WriteString(ind + end + "\n")
	case "if", "loop", "block":
		head := map[string]string{"if": fmt.Sprintf("if c%d {", s.Cond), "loop": l.pickS("for i in 0..2 {", "for _ in 0..2 {"), "block": l.pickS("if yes() {", "if yes() {")}[s.Op]
		b.WriteString(ind + head + "\n")
		for _, x := range s.Body {
			l.stmt(b, x, ind+"    ")
		}
		if len(s.Else) > 0 {
			b.WriteString(ind + "} else {\n")
			for _, x := range s.Else {
				l.stmt(b, x, ind+"    ")
			}
		}
		b.WriteString(ind + "}\n")
	default:
		panic(s.Op)
	}
}

func Print(blood bool, name string, body []*Stmt) string {
	l := lang{blood}
	var b strings.Builder
	if blood {
		fmt.Fprintf(&b, "pub fn %s(c0: bool, c1: bool) -> u64 %s{\n    let t: u64 = 0\n", name, map[bool]string{true: "needs { std.tasks.Tasks } "}[Tasks])
	} else {
		fmt.Fprintf(&b, "pub fn %s(c0: bool, c1: bool) -> u64 {\n    let mut t: u64 = 0;\n", name)
	}
	for _, s := range body {
		l.stmt(&b, s, "    ")
	}
	b.WriteString("    t\n}\n")
	return b.String()
}

const bloodPrelude = `namespace p
pub struct P { name: str, tags: Vec<str> }
pub struct H { v: view str }
pub fn mk(k: u64) -> str {
    let s = "heap text that is well over the inline size "
    for i in 0..k { s.push("ab") }
    s
}
pub fn ms(k: u64) -> str {
    let s = "tiny"
    for i in 0..k { s.push("q") }
    s
}
pub fn yes() -> bool { true }
pub fn one(move s: str) -> Vec<str> { let v: Vec<str> = []; v.push(move s); v }
pub fn read(w: view str) -> u64 {
    let t: u64 = 7
    for i in 0..w.len() { t = (t * 31 + w.byte(i).to_u64()) % 1000003 }
    t
}
pub fn sink(move s: str) -> u64 { read(s) }
pub fn first(v: Vec<str>) -> view str { v[0] }
pub fn pick(a: view str, b: view str, c: bool) -> view str { if c { a } else { b } }
pub fn grow(mut v: Vec<str>, c: bool) { if c { v.push(mk(3)) } }
pub fn swapin(mut v: Vec<str>, move s: str) { v.clear(); v.push(move s) }
pub fn setname(mut p: P, move s: str) { p.name = move s }
pub fn addtag(mut p: P, move s: str) { p.tags.push(move s) }
pub fn nameof(p: P) -> view str { p.name }
pub enum E { A(str), B(u64) }
pub fn ofopt(o: Option<str>) -> view str { if o is .Some(x) { x } else { "none" } }
pub fn ofenum(e: E) -> view str { match e { .A(x) => x, .B(_) => "number" } }
pub fn ofmap(m: Map<u64, str>) -> view str { m.get_view(1) ?? "none" }
pub fn newmap(move s: str) -> Map<u64, str> { let m = Map.new<u64, str>(); m.insert(1, move s); m }
pub fn mapadd(mut m: Map<u64, str>, move s: str) { let n = m.len(); m.insert(n + 1, move s) }
pub fn nest(move v: Vec<str>) -> Vec<Vec<str>> { let n: Vec<Vec<str>> = []; n.push(move v); n }
pub fn twice(f: || -> ()) { f(); f() }
pub fn each(v: Vec<str>, f: |view str| -> ()) { for x in v { f(x) } }
pub fn whole(s: str) -> view str { s[0..s.len()] }
pub fn hold(w: view str) -> H { H { v: w } }
pub fn setview(mut h: H, w: view str) { h.v = w }
pub fn stash(mut hs: Vec<view str>, move w: view str) { hs.push(move w) }
`

const rustPrelude = `#![allow(warnings)]
pub struct P { name: String, tags: Vec<String> }
pub struct H<'a> { v: &'a str }
pub fn mk(k: u64) -> String { let mut s = String::from("heap text that is well over the inline size "); for _ in 0..k { s.push_str("ab") } s }
pub fn ms(k: u64) -> String { let mut s = String::from("tiny"); for _ in 0..k { s.push_str("q") } s }
pub fn yes() -> bool { true }
pub fn one(s: String) -> Vec<String> { vec![s] }
pub fn read(w: &str) -> u64 { let mut t: u64 = 7; for b in w.bytes() { t = (t * 31 + b as u64) % 1000003 } t }
pub fn sink(s: String) -> u64 { read(&s) }
pub fn first(v: &Vec<String>) -> &str { &v[0] }
pub fn pick<'a>(a: &'a str, b: &'a str, c: bool) -> &'a str { if c { a } else { b } }
pub fn grow(v: &mut Vec<String>, c: bool) { if c { v.push(mk(3)) } }
pub fn swapin(v: &mut Vec<String>, s: String) { v.clear(); v.push(s) }
pub fn setname(p: &mut P, s: String) { p.name = s }
pub fn addtag(p: &mut P, s: String) { p.tags.push(s) }
pub fn nameof(p: &P) -> &str { &p.name }
use std::collections::HashMap;
pub enum E { A(String), B(u64) }
pub fn ofopt(o: &Option<String>) -> &str { if let Some(x) = o { x } else { "none" } }
pub fn ofenum(e: &E) -> &str { match e { E::A(x) => x, E::B(_) => "number" } }
pub fn ofmap(m: &HashMap<u64, String>) -> &str { m.get(&1).map(|x| x.as_str()).unwrap_or("none") }
pub fn newmap(s: String) -> HashMap<u64, String> { let mut m = HashMap::new(); m.insert(1, s); m }
pub fn mapadd(m: &mut HashMap<u64, String>, s: String) { let n = m.len() as u64; m.insert(n + 1, s); }
pub fn nest(v: Vec<String>) -> Vec<Vec<String>> { vec![v] }
pub fn twice(mut f: impl FnMut()) { f(); f() }
pub fn each<'a>(v: &'a Vec<String>, mut f: impl FnMut(&'a str)) { for x in v { f(x) } }
pub fn whole(s: &str) -> &str { s }
pub fn hold<'a>(w: &'a str) -> H<'a> { H { v: w } }
pub fn setview<'a>(h: &mut H<'a>, w: &'a str) { h.v = w }
pub fn stash<'a>(hs: &mut Vec<&'a str>, w: &'a str) { hs.push(w) }
`
