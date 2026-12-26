package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// script is one of the game's compiled .dat scripts:
//
//	"#scp", u32 position and number of functions, u32 position and number of globals, u32 0
//	function: u32 code, u8 arguments, u16 flags (1 for a declared game command), u8 defaults,
//	          u32 defaults, u32 argument types, u32 number of calls, u32 calls, u32 hash, u32 name
//	global:   u32 name, u32 type
//	call:     u32 function (or -1), u16 kind, u16 arguments, u32 arguments
//	          Lists what a function calls. The game reads it to load animations in advance.
//
// All positions count from the start of the file, so a file can grow at the end without
// anything in it changing. Values keep their type in the top two bits: 1 is a whole number,
// 2 a fraction, 3 the position of a text.
type script struct {
	b       []byte
	funcs   []function
	globals []global
}

type function struct {
	name                    string
	code                    uint32
	args, defaults          uint8
	flags                   uint16
	defaultsAt, typesAt     uint32
	calls, callsAt, nameVal uint32
}

type global struct {
	name string
	kind uint32
	val  uint32
}

const (
	scpHead   = 24
	funcSize  = 32
	callSize  = 12
	isCommand = 1 // function flag

	callLocal, callExtern, callTail, callSystem = 0, 1, 2, 3
)

func isText(v uint32) bool    { return v>>30 == 3 }
func textAt(v uint32) uint32  { return v & 0x3FFFFFFF }
func textVal(o uint32) uint32 { return 3<<30 | o }

func (s *script) text(v uint32) string { return cstr(s.b, uint64(textAt(v))) }

func (s *script) has(at, n int) bool { return at >= 0 && n >= 0 && at+n <= len(s.b) }

func openScript(b []byte) (*script, error) {
	if len(b) < scpHead || string(b[:4]) != "#scp" {
		return nil, errFormat
	}
	s := &script{b: b}
	at, n, gat, gn := int(le.Uint32(b[4:])), int(le.Uint32(b[8:])), int(le.Uint32(b[12:])), int(le.Uint32(b[16:]))
	if !s.has(at, funcSize*n) || !s.has(gat, 8*gn) || n > 0xFFFF {
		return nil, errFormat
	}
	for i := 0; i < n; i++ {
		e := b[at+funcSize*i:]
		f := function{code: le.Uint32(e), args: e[4], flags: le.Uint16(e[5:]), defaults: e[7], defaultsAt: le.Uint32(e[8:]),
			typesAt: le.Uint32(e[12:]), calls: le.Uint32(e[16:]), callsAt: le.Uint32(e[20:]), nameVal: le.Uint32(e[28:])}
		f.name = s.text(f.nameVal)
		if !isText(f.nameVal) || le.Uint32(e[24:]) != nameHash(f.name) || !s.has(int(f.code), 1) || !s.has(int(f.defaultsAt), 4*int(f.defaults)) ||
			!s.has(int(f.typesAt), 4*int(f.args)) || !s.has(int(f.callsAt), callSize*int(f.calls)) {
			return nil, errFormat
		}
		s.funcs = append(s.funcs, f)
	}
	for i := 0; i < gn; i++ {
		e := b[gat+8*i:]
		g := global{val: le.Uint32(e), kind: le.Uint32(e[4:])}
		g.name = s.text(g.val)
		s.globals = append(s.globals, g)
	}
	return s, nil
}

// find returns the first function with a name, as the game does, or -1.
func (s *script) find(name string) int {
	for i, f := range s.funcs {
		if f.name == name {
			return i
		}
	}
	return -1
}

// An instruction is one byte, followed by one of these.
const (
	opPlain  = iota // nothing
	opByte          // u8
	opPop           // u8. 255 means that another pop follows and adds to it
	opPush          // u8 4, value
	opReturn        // like opPush, but the number of this function and then where to go on
	opSlot          // u32
	opGlobal        // u32
	opJump          // u32 position
	opCall          // u16 function
	opNamed         // u32 module, u32 name, u8 number of arguments
	opSystem        // u8 group, u8 command, u8 number of arguments
	opLine          // u16
)

type op struct {
	at, size int
	code     byte
	kind     int
}

func kindOf(c byte) int {
	switch {
	case c == 0:
		return opPush
	case c == 1:
		return opPop
	case c >= 2 && c <= 6:
		return opSlot
	case c == 7 || c == 8:
		return opGlobal
	case c == 9 || c == 10 || c == 39:
		return opByte
	case c == 11 || c == 14 || c == 15 || c == 37:
		return opJump
	case c == 12:
		return opCall
	case c == 13 || c >= 16 && c <= 33:
		return opPlain
	case c == 34 || c == 35:
		return opNamed
	case c == 36:
		return opSystem
	case c == 38:
		return opLine
	}
	return -1
}

var opSize = [...]int{opPlain: 1, opByte: 2, opPop: 2, opPush: 6, opReturn: 12, opSlot: 5, opGlobal: 5, opJump: 5, opCall: 3, opNamed: 10, opSystem: 4, opLine: 3}

// ops splits a function's code into instructions. It ends at a return that nothing jumps past.
func (s *script) ops(index int) ([]op, error) {
	var out []op
	at := int(s.funcs[index].code)
	last := at
	for {
		if !s.has(at, 1) {
			return nil, errFormat
		}
		o := op{at: at, code: s.b[at], kind: kindOf(s.b[at])}
		if o.kind < 0 {
			return nil, errFormat
		}
		o.size = opSize[o.kind]
		if !s.has(at, o.size) {
			return nil, errFormat
		}
		switch o.kind {
		case opPush:
			if s.b[at+1] != 4 {
				return nil, errFormat
			}
			// A call to a function in the same file starts by pushing this function's number
			// and the position to go on from, both without a type.
			if v := le.Uint32(s.b[at+2:]); v>>30 == 0 {
				if v == uint32(index) && s.has(at, 12) && s.b[at+6] == 0 && s.b[at+7] == 4 {
					if w := le.Uint32(s.b[at+8:]); w != 0 && w>>30 == 0 {
						o.kind, o.size = opReturn, 12
						last = max(last, int(w))
					}
				}
				if o.kind == opPush && v != 0 {
					return nil, errFormat
				}
			}
		case opJump:
			last = max(last, int(le.Uint32(s.b[at+1:])))
		}
		out = append(out, o)
		at += o.size
		if o.code == 13 && at > last {
			return out, nil
		}
	}
}

type call struct {
	fn   int // or -1
	kind uint16
	args [][2]uint32 // value and type: 0 for a value, others for things only known at run time
}

func (s *script) callsOf(f function) ([]call, error) {
	var out []call
	for i := 0; i < int(f.calls); i++ {
		e := s.b[int(f.callsAt)+callSize*i:]
		c := call{fn: int(int32(le.Uint32(e))), kind: le.Uint16(e[4:])}
		n, at := int(le.Uint16(e[6:])), int(le.Uint32(e[8:]))
		if c.fn >= len(s.funcs) || !s.has(at, 8*n) {
			return nil, errFormat
		}
		for k := 0; k < n; k++ {
			c.args = append(c.args, [2]uint32{le.Uint32(s.b[at+8*k:]), le.Uint32(s.b[at+8*k+4:])})
		}
		out = append(out, c)
	}
	return out, nil
}

func (s *script) value(v uint32) string {
	switch v >> 30 {
	case 1:
		return fmt.Sprint(int32(v<<2) >> 2)
	case 2:
		return fmt.Sprintf("%gf", math.Float32frombits(v<<2))
	case 3:
		return fmt.Sprintf("%q", s.text(v))
	}
	return fmt.Sprintf("raw %d", v)
}

// describe writes out what a function does, with names in place of numbers and positions. Two
// functions with the same description work the same, wherever they are in their files.
func (s *script) describe(index int) (string, error) {
	f := s.funcs[index]
	var w strings.Builder
	fmt.Fprintf(&w, "%s flags %d\n", f.name, f.flags)
	for i := 0; i < int(f.args); i++ {
		fmt.Fprintf(&w, "arg %d\n", le.Uint32(s.b[int(f.typesAt)+4*i:]))
	}
	for i := 0; i < int(f.defaults); i++ {
		fmt.Fprintf(&w, "default %s\n", s.value(le.Uint32(s.b[int(f.defaultsAt)+4*i:])))
	}
	ops, err := s.ops(index)
	if err != nil {
		return "", err
	}
	// Jumps are described by how many instructions come before their target.
	place := map[int]int{}
	n := 0
	for _, o := range ops {
		place[o.at] = n
		if o.kind != opLine {
			n++
		}
	}
	where := func(at int) (string, error) {
		k, ok := place[int(le.Uint32(s.b[at:]))]
		if !ok {
			return "", errFormat
		}
		return fmt.Sprint("to ", k), nil
	}
	for _, o := range ops {
		if o.kind == opLine {
			continue
		}
		fmt.Fprintf(&w, "%d", o.code)
		a := s.b[o.at+1 : o.at+o.size]
		switch o.kind {
		case opPush:
			w.WriteString(" " + s.value(le.Uint32(a[1:])))
		case opReturn, opJump:
			t, err := where(o.at + o.size - 4)
			if err != nil {
				return "", err
			}
			w.WriteString(" " + t)
		case opGlobal:
			g := le.Uint32(a)
			if int(g) >= len(s.globals) {
				return "", errFormat
			}
			fmt.Fprintf(&w, " %s %d", s.globals[g].name, s.globals[g].kind)
		case opCall:
			c := int(le.Uint16(a))
			if c >= len(s.funcs) {
				return "", errFormat
			}
			w.WriteString(" " + s.funcs[c].name)
		case opNamed:
			fmt.Fprintf(&w, " %s.%s %d", s.text(le.Uint32(a)), s.text(le.Uint32(a[4:])), a[8])
		default:
			fmt.Fprintf(&w, " %v", a)
		}
		w.WriteByte('\n')
	}
	calls, err := s.callsOf(f)
	if err != nil {
		return "", err
	}
	for _, c := range calls {
		name := ""
		if c.fn >= 0 {
			name = s.funcs[c.fn].name
		}
		fmt.Fprintf(&w, "calls %d %s", c.kind, name)
		for _, v := range c.args {
			if v[1] == 0 {
				w.WriteString(" " + s.value(v[0]))
			} else {
				fmt.Fprintf(&w, " kind %d", v[1])
			}
		}
		w.WriteByte('\n')
	}
	return w.String(), nil
}

// link returns base with the functions of add in it. A function of add replaces the one in base
// with the same name. Game commands that both declare must match, since add was compiled against
// them. Nothing in base moves.
func link(base, add *script) ([]byte, error) { return linkPart(base, add, len(add.funcs)) }

// linkPart does this with the first n functions of add. The others only stand for ones in base.
func linkPart(base, add *script, n int) ([]byte, error) {
	out := bytes.Clone(base.b)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	shift := uint32(len(out))
	out = append(out, add.b...)
	mine := out[shift:]

	funcs := append([]function(nil), base.funcs...)
	fnTo, used := make([]int, len(add.funcs)), make([]bool, len(add.funcs))
	for i, f := range add.funcs {
		j := base.find(f.name)
		if i >= n {
			if j < 0 {
				return nil, errFormat
			}
			fnTo[i] = j
			continue
		}
		if j >= 0 && f.flags&isCommand != 0 {
			a, err := base.describe(j)
			if err != nil {
				return nil, err
			}
			b, err := add.describe(i)
			if err != nil {
				return nil, err
			}
			if a != b {
				return nil, fmt.Errorf("the game command %s changed", f.name)
			}
			fnTo[i] = j
			continue
		}
		used[i] = true
		if j < 0 {
			j = len(funcs)
			funcs = append(funcs, function{})
		}
		fnTo[i] = j
	}
	globals := append([]global(nil), base.globals...)
	glTo := make([]uint32, len(add.globals))
next:
	for i, g := range add.globals {
		for j, h := range globals {
			if h.name == g.name {
				if h.kind != g.kind {
					return nil, fmt.Errorf("the variable %s changed", g.name)
				}
				glTo[i] = uint32(j)
				continue next
			}
		}
		glTo[i] = uint32(len(globals))
		g.val += shift
		globals = append(globals, g)
	}

	// Every position is moved once, even if two functions share it.
	done := map[int]bool{}
	move := func(at int) {
		if !done[at] {
			done[at] = true
			le.PutUint32(mine[at:], le.Uint32(mine[at:])+shift)
		}
	}
	for i, f := range add.funcs {
		if !used[i] {
			continue
		}
		for k := 0; k < int(f.defaults); k++ {
			if at := int(f.defaultsAt) + 4*k; isText(le.Uint32(add.b[at:])) {
				move(at)
			}
		}
		ops, err := add.ops(i)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			a := o.at + 1
			switch o.kind {
			case opPush:
				if isText(le.Uint32(add.b[a+1:])) {
					move(a + 1)
				}
			case opReturn:
				le.PutUint32(mine[a+1:], uint32(fnTo[i]))
				move(a + 7)
			case opJump:
				move(a)
			case opGlobal:
				g := le.Uint32(add.b[a:])
				if int(g) >= len(glTo) {
					return nil, errFormat
				}
				le.PutUint32(mine[a:], glTo[g])
			case opCall:
				c := int(le.Uint16(add.b[a:]))
				if c >= len(fnTo) {
					return nil, errFormat
				}
				le.PutUint16(mine[a:], uint16(fnTo[c]))
			case opNamed:
				move(a)
				move(a + 4)
			}
		}
		for k := 0; k < int(f.calls); k++ {
			at := int(f.callsAt) + callSize*k
			if c := int(int32(le.Uint32(add.b[at:]))); c >= 0 {
				if c >= len(fnTo) {
					return nil, errFormat
				}
				le.PutUint32(mine[at:], uint32(fnTo[c]))
			} else if le.Uint16(add.b[at+4:]) == callTail && le.Uint16(add.b[at+6:]) > 0 {
				// It hands over to a function that only exists in base.
				if j := base.find(add.text(le.Uint32(add.b[int(le.Uint32(add.b[at+8:])):]))); j >= 0 {
					le.PutUint32(mine[at:], uint32(j))
				}
			}
			n, args := int(le.Uint16(add.b[at+6:])), int(le.Uint32(add.b[at+8:]))
			if !add.has(args, 8*n) {
				return nil, errFormat
			}
			for v := 0; v < n; v++ {
				if p := args + 8*v; le.Uint32(add.b[p+4:]) == 0 && isText(le.Uint32(add.b[p:])) {
					move(p)
				}
			}
			move(at + 8)
		}
		f.code, f.defaultsAt, f.typesAt, f.callsAt, f.nameVal = f.code+shift, f.defaultsAt+shift, f.typesAt+shift, f.callsAt+shift, f.nameVal+shift
		funcs[fnTo[i]] = f
	}
	if len(funcs) > 0xFFFF || len(out) > maxFile {
		return nil, errFormat
	}

	// The lists of functions and globals go to the end, because they grew.
	out = writeLists(out, funcs, globals)
	return out, checkLink(base, add, n, out)
}

// writeLists puts the lists of functions and globals at the end of a script.
func writeLists(out []byte, funcs []function, globals []global) []byte {
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	le.PutUint32(out[4:], uint32(len(out)))
	le.PutUint32(out[8:], uint32(len(funcs)))
	for _, f := range funcs {
		e := make([]byte, funcSize)
		le.PutUint32(e, f.code)
		e[4], e[7] = f.args, f.defaults
		le.PutUint16(e[5:], f.flags)
		for i, v := range []uint32{f.defaultsAt, f.typesAt, f.calls, f.callsAt, nameHash(f.name), f.nameVal} {
			le.PutUint32(e[8+4*i:], v)
		}
		out = append(out, e...)
	}
	le.PutUint32(out[12:], uint32(len(out)))
	le.PutUint32(out[16:], uint32(len(globals)))
	for _, g := range globals {
		out = le.AppendUint32(le.AppendUint32(out, g.val), g.kind)
	}
	return out
}

// checkLink reads a linked script back, and compares every function with where it came from.
func checkLink(base, add *script, n int, linked []byte) error {
	broken := errors.New("internal check failed: the scripts did not link correctly")
	s, err := openScript(linked)
	if err != nil {
		return broken
	}
	for i, f := range s.funcs {
		from, k := base, i
		if j := add.find(f.name); j >= 0 && j < n && (add.funcs[j].flags&isCommand == 0 || base.find(f.name) < 0) && s.find(f.name) == i {
			from, k = add, j
		}
		a, err := s.describe(i)
		if err != nil {
			return broken
		}
		b, err := from.describe(k)
		if err != nil {
			return broken
		}
		if a != b && !(from == add && sameButTails(a, b)) {
			return broken
		}
	}
	for _, f := range add.funcs {
		if s.find(f.name) < 0 {
			return broken
		}
	}
	return nil
}

// sameButTails ignores that link fills in who a tail call goes to.
func sameButTails(a, b string) bool {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] && !(strings.HasPrefix(y[i], "calls 2  ") && strings.HasPrefix(x[i], "calls 2 ") &&
			x[i][strings.IndexByte(x[i][8:], ' ')+9:] == y[i][9:]) {
			return false
		}
	}
	return true
}

// argCounts returns how many arguments a function needs at least, and takes at most.
func (s *script) argCounts(name string) (least, most int, ok bool) {
	i := s.find(name)
	if i < 0 {
		return 0, 0, false
	}
	f := s.funcs[i]
	least = int(f.args)
	for k := int(f.args) - 1; k >= 0 && le.Uint32(s.b[int(f.typesAt)+4*k:])&8 != 0; k-- {
		least = k
	}
	return least, int(f.args), true
}

// checkCalls makes sure that everything the functions of add call in other scripts exists there
// and takes that many arguments. "this" is the linked script itself. With names, it only looks at the
// functions with those.
func checkCalls(add *script, modules map[string]*script, names ...string) error {
	bad := map[string]bool{}
	for i, f := range add.funcs {
		if len(names) > 0 && !slices.Contains(names, f.name) {
			continue
		}
		ops, err := add.ops(i)
		if err != nil {
			return err
		}
		for _, o := range ops {
			if o.kind != opNamed {
				continue
			}
			mod, name, n := add.text(le.Uint32(add.b[o.at+1:])), add.text(le.Uint32(add.b[o.at+5:])), int(add.b[o.at+9])
			if mod == "" {
				mod = "this"
			}
			m := modules[mod]
			if m == nil {
				bad[mod+"."+name] = true
			} else if least, most, ok := m.argCounts(name); !ok || n < least || n > most {
				bad[mod+"."+name] = true
			}
		}
	}
	if len(bad) == 0 {
		return nil
	}
	var missing []string
	for n := range bad {
		missing = append(missing, n)
	}
	slices.Sort(missing)
	return errors.New("these actions are missing from the game's scripts, or changed: " + strings.Join(missing, ", "))
}

// retext replaces texts that a script pushes or lists, and the names of the scripts it calls, by what swap returns for them.
func (s *script) retext(swap func(string) string) ([]byte, error) {
	out, seen := bytes.Clone(s.b), map[string]uint32{}
	fix := func(at int) {
		v := le.Uint32(s.b[at:])
		if !isText(v) {
			return
		}
		old := s.text(v)
		want := swap(old)
		if want == old {
			return
		}
		if seen[want] == 0 {
			seen[want] = textVal(uint32(len(out)))
			out = append(append(out, want...), 0)
		}
		le.PutUint32(out[at:], seen[want])
	}
	for i, f := range s.funcs {
		ops, err := s.ops(i)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			switch o.kind {
			case opPush:
				fix(o.at + 2)
			case opNamed: // the script that has it
				fix(o.at + 1)
			}
		}
		for k := 0; k < int(f.calls); k++ {
			e := s.b[int(f.callsAt)+callSize*k:]
			n, at := int(le.Uint16(e[6:])), int(le.Uint32(e[8:]))
			if !s.has(at, 8*n) {
				return nil, errFormat
			}
			for v := 0; v < n; v++ {
				if le.Uint32(s.b[at+8*v+4:]) == 0 {
					fix(at + 8*v)
				}
			}
		}
	}
	return out, nil
}

// renumber replaces whole numbers that a script pushes, by what swap returns for them. swap also gets
// the instruction that comes next. What each call gets first is also in the list of what a function
// calls, so it changes there too. It returns how many it replaced in the code.
func (s *script) renumber(swap func(next op, v int) int) ([]byte, int, error) {
	out, n := bytes.Clone(s.b), 0
	whole := func(v int) uint32 { return 1<<30 | uint32(v)&0x3FFFFFFF }
	for i, f := range s.funcs {
		ops, err := s.ops(i)
		if err != nil {
			return nil, 0, err
		}
		for k, o := range ops {
			if o.kind != opPush || k+1 == len(ops) {
				continue
			}
			v := le.Uint32(s.b[o.at+2:])
			if v>>30 != 1 {
				continue
			}
			was := int(int32(v<<2) >> 2)
			if now := swap(ops[k+1], was); now != was {
				le.PutUint32(out[o.at+2:], whole(now))
				n++
			}
		}
		for k := 0; k < int(f.calls); k++ {
			e := s.b[int(f.callsAt)+callSize*k:]
			first := 0
			if int32(le.Uint32(e)) < 0 { // the group and number of the command, or the script and the name, come first
				first = 2
			}
			if int(le.Uint16(e[6:])) <= first {
				continue
			}
			at := int(le.Uint32(e[8:])) + 8*first
			if !s.has(at, 8) {
				return nil, 0, errFormat
			}
			if v := le.Uint32(s.b[at:]); v>>30 == 1 && le.Uint32(s.b[at+4:]) == 0 {
				was := int(int32(v<<2) >> 2)
				if now := swap(op{kind: opCall}, was); now != was {
					le.PutUint32(out[at:], whole(now))
				}
			}
		}
	}
	return out, n, nil
}
