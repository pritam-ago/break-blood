package main

import "strings"

// The model runs a program with every owned value tracked, and stops at the
// first step the ownership rules forbid. Only steps that really run count, so
// a "bad" verdict always comes with an input that reaches the mistake.

type obj struct {
	text  string
	items []*obj
	ver   int
	dead  bool
}

func (o *obj) touch() { o.ver++ }
func (o *obj) kill() {
	if o == nil {
		return
	}
	o.dead = true
	for _, x := range o.items {
		x.kill()
	}
}

type dep struct {
	o   *obj
	ver int
}
type view struct {
	text string
	deps []dep
}

type variable struct {
	o          *obj // text or list
	name, tags *obj // record
	isRec      bool
	v          view
	vs         []view
}

type stop struct{ kind string }

type early struct{}

type machine struct {
	kind  string // first rule broken; the run goes on, using what the view first saw
	vars  map[string]*variable
	flags [2]bool
	total uint64
	steps int
}

func bad(k string) { panic(stop{k}) }

func text(k int) string {
	if k < 0 {
		return "tiny" + strings.Repeat("q", -k)
	}
	return "heap text that is well over the inline size " + strings.Repeat("ab", k)
}
func mkObj(k int) *obj  { return &obj{text: text(k)} }
func oneObj(k int) *obj { return &obj{items: []*obj{mkObj(k)}} }

func hash(s string) uint64 {
	t := uint64(7)
	for i := 0; i < len(s); i++ {
		t = (t*31 + uint64(s[i])) % 1000003
	}
	return t
}

func (m *machine) own(n string) *obj {
	o := m.vars[n].o
	if o == nil {
		bad("use after move")
	}
	return o
}
func (m *machine) rec(n string) *variable {
	v := m.vars[n]
	if v.name == nil || v.tags == nil {
		bad("use after move")
	}
	return v
}
func (m *machine) item(o *obj) *obj {
	if len(o.items) == 0 {
		bad("trap")
	}
	return o.items[0]
}
func look(os ...*obj) view {
	v := view{text: os[len(os)-1].text}
	for _, o := range os {
		v.deps = append(v.deps, dep{o, o.ver})
	}
	return v
}
func (m *machine) read(v view) {
	m.check(v)
	m.total += hash(v.text)
}

func (m *machine) broke(k string) {
	if m.kind == "" {
		m.kind = k
	}
}
func (m *machine) check(v view) {
	for _, d := range v.deps {
		if d.o.dead {
			m.broke("read after the owner is gone")
		} else if d.ver != d.o.ver {
			m.broke("read after the owner changed")
		}
	}
}

// under runs body with x bound to a view.
func (m *machine) under(x string, v view, body []*Stmt) int {
	if x != "" {
		m.vars[x] = &variable{v: v}
		defer delete(m.vars, x)
	}
	return m.run(body)
}

// walk calls body on each element. Changing the list on the way is a mistake
// with no defined result, so it ends the run.
func (m *machine) walk(s *Stmt) int {
	o := m.own(s.A)
	for _, it := range o.items {
		ver := o.ver
		if r := m.under(s.B, look(o, it), s.Body); r == ret {
			return r
		} else if r == brk {
			break
		}
		if o.dead || o.ver != ver || it.dead {
			bad("list changed while looping over it")
		}
	}
	return next
}

func (m *machine) src(s Src) view {
	switch s.Kind {
	case "opt", "enum":
		o := m.vars[s.Var].o
		if o == nil {
			return view{text: map[string]string{"opt": "none", "enum": "number"}[s.Kind]}
		}
		return look(o)
	case "map":
		o := m.vars[s.Var].o
		return look(o, o.items[0])
	case "nest":
		o := m.vars[s.Var].o
		return look(o, o.items[0], o.items[0].items[0])
	case "temp", "tempname", "tempfirst": // Blood keeps a temporary while a view needs it
		return look(mkObj(s.K))
	case "tempslice":
		return view{text: text(s.K)[:3]}
	case "tempif":
		if m.flags[s.Cond] {
			return look(mkObj(s.K))
		}
		return look(mkObj(s.K + 1))
	case "s":
		return look(m.own(s.Var))
	case "slice":
		v := look(m.own(s.Var))
		v.text = v.text[:3]
		return v
	case "elem", "first":
		o := m.own(s.Var)
		return look(o, m.item(o))
	case "name":
		n := m.vars[s.Var].name
		if n == nil {
			bad("use after move")
		}
		return look(n)
	case "nameof":
		return look(m.rec(s.Var).name)
	case "tag":
		t := m.vars[s.Var].tags
		if t == nil {
			bad("use after move")
		}
		return look(t, m.item(t))
	case "holder", "view":
		return m.vars[s.Var].v
	case "hs":
		vs := m.vars[s.Var].vs
		if len(vs) == 0 {
			bad("trap")
		}
		return vs[0]
	case "pick":
		o := look(m.own(s.Var2))
		if m.flags[s.Cond] {
			return m.vars[s.Var].v
		}
		return o
	}
	panic(s.Kind)
}

func (m *machine) moveOut(n string) *obj {
	o := m.own(n)
	m.vars[n].o = nil
	c := &obj{text: o.text}
	o.kill()
	return c
}

// How a block ended.
const (
	next = iota
	brk
	cont
	ret
)

func (m *machine) run(body []*Stmt) (how int) {
	var made []string
	defer func() { // scope end, also on an early exit
		for _, n := range made {
			if v := m.vars[n]; v != nil {
				v.o.kill()
				v.name.kill()
				v.tags.kill()
				delete(m.vars, n)
			}
		}
	}()
	for _, s := range body {
		v := m.vars[s.A]
		if v == nil && s.A != "" {
			v = &variable{}
			m.vars[s.A] = v
			made = append(made, s.A)
		}
		switch s.Op {
		case "newstr":
			v.o = mkObj(s.K)
		case "setstr":
			v.o.kill()
			v.o = mkObj(s.K)
		case "append":
			o := m.own(s.A)
			o.touch()
			o.text += "xyz"
		case "sink":
			m.total += hash(m.moveOut(s.A).text)
		case "newvec":
			v.o = oneObj(s.K)
		case "push":
			o := m.own(s.A)
			o.touch()
			o.items = append(o.items, mkObj(s.K))
		case "pushmove":
			o := m.own(s.A)
			x := m.moveOut(s.B)
			o.touch()
			o.items = append(o.items, x)
		case "clear":
			o := m.own(s.A)
			for _, x := range o.items {
				x.kill()
			}
			o.touch()
			o.items = nil
		case "truncate":
			o := m.own(s.A)
			o.touch()
			if len(o.items) > 1 {
				for _, x := range o.items[1:] {
					x.kill()
				}
				o.items = o.items[:1]
			}
		case "setelem":
			o := m.own(s.A)
			m.item(o).kill()
			o.items[0] = mkObj(s.K)
		case "grow":
			o := m.own(s.A)
			if m.flags[s.Cond] {
				o.touch()
				o.items = append(o.items, mkObj(3))
			}
		case "swapin":
			o := m.own(s.A)
			x := m.moveOut(s.B)
			for _, y := range o.items {
				y.kill()
			}
			o.touch()
			o.items = []*obj{x}
		case "newrec", "setrec":
			v.name.kill()
			v.tags.kill()
			v.isRec, v.name, v.tags = true, mkObj(s.K), oneObj(s.K)
		case "setname":
			if v.tags == nil {
				bad("use after move")
			}
			v.name.kill()
			v.name = mkObj(s.K)
		case "callsetname":
			m.rec(s.A)
			v.name.kill()
			v.name = mkObj(s.K)
		case "addtag":
			m.rec(s.A)
			v.tags.touch()
			v.tags.items = append(v.tags.items, mkObj(s.K))
		case "takename":
			p := m.vars[s.B]
			if p.name == nil {
				bad("use after move")
			}
			v.o = &obj{text: p.name.text}
			p.name.kill()
			p.name = nil
		case "moverec":
			p := m.rec(s.B)
			v.isRec, v.name, v.tags = true, &obj{text: p.name.text}, &obj{}
			for _, x := range p.tags.items {
				v.tags.items = append(v.tags.items, &obj{text: x.text})
			}
			p.name.kill()
			p.tags.kill()
			p.name, p.tags = nil, nil
		case "view", "setview", "holder", "hold", "setholder", "callsetholder":
			v.v = m.src(s.Src)
		case "newlist":
			v.vs = nil
		case "listpush", "stash":
			v.vs = append(v.vs, m.vars[s.B].v)
		case "use":
			m.read(m.src(s.Src))
		case "if":
			b := s.Else
			if m.flags[s.Cond] {
				b = s.Body
			}
			if r := m.run(b); r != next {
				return r
			}
		case "loop":
			for i := 0; i < 2; i++ {
				if r := m.run(s.Body); r == ret {
					return r
				} else if r == brk {
					break
				}
			}
		case "block":
			if r := m.run(s.Body); r != next {
				return r
			}
		case "break", "continue", "return":
			if m.flags[s.Cond] {
				return map[string]int{"break": brk, "continue": cont, "return": ret}[s.Op]
			}
		case "newopt", "setopt", "newenum", "setenum":
			v.o.kill()
			v.o = mkObj(s.K)
		case "noopt", "numenum":
			v.o.kill()
			v.o = nil
		case "newmap":
			v.o = oneObj(s.K)
		case "mapadd":
			v.o.touch()
			v.o.items = append(v.o.items, mkObj(s.K))
		case "mapset":
			v.o.touch()
			v.o.items[0].kill()
			v.o.items[0] = mkObj(s.K)
		case "newnest":
			v.o = &obj{items: []*obj{oneObj(s.K)}}
		case "nestpush":
			in := v.o.items[0]
			in.touch()
			in.items = append(in.items, mkObj(s.K))
		case "nestadd":
			v.o.touch()
			v.o.items = append(v.o.items, oneObj(s.K))
		case "nestset":
			v.o.items[0].kill()
			v.o.items[0] = oneObj(s.K)
		case "replace":
			v.o = &obj{text: m.own(s.B).text}
			m.vars[s.B].o.kill()
			m.vars[s.B].o = mkObj(s.K)
		case "take":
			o := m.own(s.B)
			v.o = &obj{}
			for _, x := range o.items {
				v.o.items = append(v.o.items, &obj{text: x.text})
			}
			o.kill()
			m.vars[s.B].o = &obj{}
		case "formut":
			o := m.own(s.A)
			for _, x := range o.items {
				x.touch()
				x.text += "xyz"
			}
		case "ifopt", "ifenum":
			if v.o != nil {
				if r := m.under(s.B, look(v.o), s.Body); r != next {
					return r
				}
			}
		case "ifmap":
			if r := m.under(s.B, look(v.o, v.o.items[0]), s.Body); r != next {
				return r
			}
		case "for", "each":
			if r := m.walk(s); r == ret {
				return r
			}
		case "twice":
			m.run(s.Body)
			m.run(s.Body)
		case "fork":
			w := m.src(s.Src)
			m.check(w)
			m.run(s.Body)
			m.read(w) // still being read until the join
		default:
			panic(s.Op)
		}
	}
	return next
}

type Result struct {
	Kind  string // "" is fine, "trap" is an out-of-range read, else the mistake
	Total uint64
	Done  bool // the run reached its end, so Total is what a view-stable run gives
}

func runOnce(body []*Stmt, f [2]bool) (r Result) {
	m := &machine{vars: map[string]*variable{}, flags: f}
	defer func() {
		if e := recover(); e != nil {
			s, ok := e.(stop)
			if !ok {
				panic(e)
			}
			r = Result{Kind: s.kind}
		}
	}()
	m.run(body)
	return Result{Kind: m.kind, Total: m.total, Done: true}
}

var inputs = [4][2]bool{{true, true}, {true, false}, {false, true}, {false, false}}

// Judge runs all four inputs. A program that can trap is not used.
func Judge(body []*Stmt) (kind string, res [4]Result) {
	for i, f := range inputs {
		res[i] = runOnce(body, f)
		if res[i].Kind == "trap" {
			return "trap", res
		}
	}
	for _, r := range res {
		if r.Kind != "" {
			return r.Kind, res
		}
	}
	return "", res
}
