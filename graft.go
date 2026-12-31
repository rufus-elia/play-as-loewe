package main

import (
	"bytes"
	"fmt"
	"hash"
	"slices"
	"strings"
)

// The new moves come out of the 2nd Chapter's script, with everything they call that the 1st Chapter
// doesn't have. The two games number their effects differently, so those numbers change on the way.

// graft returns base with some functions of from in it, which replace the ones with the same names.
// Whatever these call comes along too, unless base has something with that name. sum gets a
// description of everything that was taken.
func (p *sequelPart) graft(base, from *script, names []string, sum hash.Hash) ([]byte, error) {
	for _, d := range p.detours {
		from = from.detour(d)
	}
	if p.newer {
		var err error
		if from, err = from.oldCommands(); err != nil {
			return nil, err
		}
	}
	var take []int
	for _, n := range names {
		i := from.find(n)
		if i < 0 {
			return nil, fmt.Errorf("%s is missing", n)
		}
		take = append(take, i)
	}
	there := map[int]bool{} // what base has
	for k := 0; k < len(take); k++ {
		uses, called, err := from.uses(take[k])
		if err != nil {
			return nil, err
		}
		for n, u := range uses {
			if there[u] || slices.Contains(take, u) {
				continue
			}
			f := from.funcs[u]
			j := base.find(f.name)
			if j < 0 {
				take = append(take, u)
				continue
			}
			if n < called && f.args != base.funcs[j].args {
				if f.flags&isCommand == 0 {
					return nil, fmt.Errorf("%s takes something else", f.name)
				}
				// Some game commands take one more value there. The 1st Chapter ignores that, but the
				// function that hands them over has to be the one that expects it.
				from = from.renamed(u, f.name+"2")
				take = append(take, u)
				continue
			}
			there[u] = true
		}
	}
	for _, i := range take {
		d, err := from.describe(i)
		if err != nil {
			return nil, err
		}
		sum.Write([]byte(d))
	}
	keep := slices.Clone(take)
	for u := range there {
		keep = append(keep, u)
	}
	slices.Sort(keep[len(take):])
	part, err := from.subset(keep, len(take))
	if err != nil {
		return nil, err
	}
	if err := p.oldNumbers(part, len(take)); err != nil {
		return nil, err
	}
	return linkPart(base, part, len(take))
}

// detour sends some calls in one of his actions to another function, which this app brings: those that
// give a number to a command that can't deal with it in the 1st Chapter.
type detour struct {
	in, call string // in is empty if it is about all of them
	arg      int    // which of the values it gets, from 0
	is       int
	to       string
}

const everyone = 65532 // everyone else on the map

func (s *script) detour(d detour) *script {
	called := s.find(d.call)
	if called < 0 {
		return s
	}
	is := uint32(1<<30 | d.is)
	out := s.renamed(called, d.to)
	f := out.funcs[called]
	f.flags &^= isCommand
	out.funcs[called] = s.funcs[called]
	out.funcs = append(out.funcs, f)
	for i, scene := range s.funcs {
		if d.in == "" && scene.flags&isCommand != 0 || d.in != "" && scene.name != d.in {
			continue
		}
		ops, err := s.ops(i)
		if err != nil {
			return s // graft finds out too
		}
		for k, o := range ops {
			at := k - 1 - d.arg // the first value is pushed last
			if o.kind == opCall && int(le.Uint16(s.b[o.at+1:])) == called && at >= 0 && ops[at].kind == opPush && le.Uint32(s.b[ops[at].at+2:]) == is {
				le.PutUint16(out.b[o.at+1:], uint16(len(s.funcs)))
			}
		}
		for k := range int(scene.calls) { // the list of what it calls
			at := int(scene.callsAt) + callSize*k
			if arg := int(le.Uint32(s.b[at+8:])) + 8*d.arg; int(int32(le.Uint32(s.b[at:]))) == called && int(le.Uint16(s.b[at+6:])) > d.arg && s.has(arg, 8) && le.Uint32(s.b[arg:]) == is {
				le.PutUint32(out.b[at:], uint32(len(s.funcs)))
			}
		}
	}
	return out
}

// renamed is the same script with another name for one of its functions.
func (s *script) renamed(i int, name string) *script {
	out := &script{b: append(append(bytes.Clone(s.b), name...), 0), funcs: slices.Clone(s.funcs), globals: s.globals}
	out.funcs[i].name, out.funcs[i].nameVal = name, textVal(uint32(len(s.b)))
	return out
}

// uses lists the functions of the same script that one calls. After the first called it only names
// them, in its list of calls.
func (s *script) uses(i int) (out []int, called int, err error) {
	ops, err := s.ops(i)
	if err != nil {
		return nil, 0, err
	}
	for _, o := range ops {
		if o.kind == opCall {
			c := int(le.Uint16(s.b[o.at+1:]))
			if c >= len(s.funcs) {
				return nil, 0, errFormat
			}
			out = append(out, c)
		}
	}
	called = len(out)
	calls, err := s.callsOf(s.funcs[i])
	for _, c := range calls {
		if c.fn >= 0 {
			out = append(out, c.fn)
		}
	}
	return out, called, err
}

// subset makes a smaller script out of some functions. Of those after the first n it only keeps the
// name and what they take, because they are in the script this goes into.
func (s *script) subset(keep []int, n int) (*script, error) {
	b := make([]byte, scpHead)
	copy(b, "#scp")
	texts := map[string]uint32{}
	text := func(v uint32) uint32 {
		if !isText(v) {
			return v
		}
		t := s.text(v)
		if texts[t] == 0 {
			texts[t] = textVal(uint32(len(b)))
			b = append(append(b, t...), 0)
		}
		return texts[t]
	}
	list := func(at uint32, n int) (out []uint32) {
		for i := range n {
			out = append(out, text(le.Uint32(s.b[int(at)+4*i:])))
		}
		return out
	}
	put := func(v []uint32) uint32 {
		for len(b)%4 != 0 {
			b = append(b, 0)
		}
		at := uint32(len(b))
		for _, x := range v {
			b = le.AppendUint32(b, x)
		}
		return at
	}
	out := &script{}
	to := map[int]int{}
	for i, k := range keep {
		to[k] = i
	}
	globals := map[uint32]uint32{}
	for i, k := range keep {
		f := s.funcs[k]
		g := f
		g.nameVal = text(f.nameVal)
		g.defaultsAt = put(list(f.defaultsAt, int(f.defaults)))
		g.typesAt = put(list(f.typesAt, int(f.args)))
		if i >= n {
			g.calls, g.callsAt = 0, put(nil)
			g.code = uint32(len(b))
			b = append(b, 13)
			out.funcs = append(out.funcs, g)
			continue
		}
		ops, err := s.ops(k)
		if err != nil {
			return nil, err
		}
		// Texts go first, so that the code stays in one piece.
		for _, o := range ops {
			switch o.kind {
			case opPush:
				text(le.Uint32(s.b[o.at+2:]))
			case opNamed:
				text(le.Uint32(s.b[o.at+1:]))
				text(le.Uint32(s.b[o.at+5:]))
			}
		}
		end := ops[len(ops)-1]
		start := uint32(len(b))
		b = append(b, s.b[f.code:end.at+end.size]...)
		move := start - f.code
		for _, o := range ops {
			a := int(uint32(o.at) + move + 1)
			switch o.kind {
			case opPush:
				le.PutUint32(b[a+1:], text(le.Uint32(b[a+1:])))
			case opReturn:
				le.PutUint32(b[a+1:], uint32(i))
				le.PutUint32(b[a+7:], le.Uint32(b[a+7:])+move)
			case opJump:
				le.PutUint32(b[a:], le.Uint32(b[a:])+move)
			case opGlobal:
				v := le.Uint32(b[a:])
				if int(v) >= len(s.globals) {
					return nil, errFormat
				}
				if _, ok := globals[v]; !ok {
					globals[v] = uint32(len(out.globals))
					out.globals = append(out.globals, s.globals[v])
				}
				le.PutUint32(b[a:], globals[v])
			case opCall:
				le.PutUint16(b[a:], uint16(to[int(le.Uint16(b[a:]))]))
			case opNamed:
				le.PutUint32(b[a:], text(le.Uint32(b[a:])))
				le.PutUint32(b[a+4:], text(le.Uint32(b[a+4:])))
			}
		}
		g.code = start
		calls, err := s.callsOf(f)
		if err != nil {
			return nil, err
		}
		var rows []uint32
		for _, c := range calls {
			var args []uint32
			for _, v := range c.args {
				if v[1] == 0 {
					v[0] = text(v[0])
				}
				args = append(args, v[0], v[1])
			}
			fn := uint32(0xFFFFFFFF)
			if c.fn >= 0 {
				fn = uint32(to[c.fn])
			}
			rows = append(rows, fn, uint32(c.kind)|uint32(len(c.args))<<16, put(args))
		}
		g.callsAt = put(rows)
		out.funcs = append(out.funcs, g)
	}
	for i := range out.globals {
		out.globals[i].val = text(out.globals[i].val)
	}
	out.b = writeLists(b, out.funcs, out.globals)
	return openScript(out.b)
}

// oldNumbers gives the effects in the first n functions the numbers they have in the 1st Chapter,
// and corrects what else is different there.
func (p *sequelPart) oldNumbers(s *script, n int) error {
	whole := func(v uint32) (int, bool) { return int(int32(v<<2) >> 2), v>>30 == 1 }
	number := func(v int) uint32 { return 1<<30 | uint32(v)&0x3FFFFFFF }
	for i := range n {
		picks := false // does it pick a voice line first, and say it later
		// Changes the values of a call, of which there are n: get and put read and write one of them.
		change := func(group, command, fn, n int, get func(k int) (int, bool), put func(k, v int)) error {
			which := "" // for each value: an effect, a place, a voice line, or clips
			if p.newer {
				if fn >= 0 && (s.funcs[fn].name == "AniBtlHitEffect" || s.funcs[fn].name == "effect_play_fattack") {
					return nil // this app has its own, which does it
				}
				if group == 0 && command == startAction || fn >= 0 && s.funcs[fn].name == "terminate" {
					if v, ok := get(1); ok && v == 5 { // where sounds run. Fighters only have 0 to 4 here
						put(1, 4)
					}
				}
			}
			switch {
			case fn >= 0:
				switch name := s.funcs[fn].name; {
				case name == "AniBtlHitEffect":
					which = "es"
				case name == "effect_load", name == "effect_release":
					which = " e"
				case name == "effect_play":
					which = " es"
				case name == "effect_play_fattack": // the last value is often left out
					which = " e ee"
					if _, there := get(attackPlace); there {
						which = " e ee     s"
					}
				case strings.HasPrefix(name, "effect_"):
					which = " s"
				case name == "sound_play_voice":
					which = " v"
				case name == "chr_release_animeclip_group" && s.funcs[i].name == "AniBtlSCraft10":
					which = " c"
				}
			case group == 14 && (command == 0 || command == 1): // load and release
				which = " e"
			case group == 14 && command == 2: // play
				which = " es"
			case group == 14 && command == 14:
				which = " e ee"
				if n > attackPlace {
					which = " e ee     s"
				}
			case group == 14:
				which = " s"
			case group == 6 && command == playVoices:
				which = " " + strings.Repeat("v", n-1)
			case group == 6 && command == playVoicesAt:
				which = "     " + strings.Repeat("v", n-5)
			case group == 1 && command == releaseClips && s.funcs[i].name == "AniBtlSCraft10":
				which = " c"
			}
			if s.funcs[i].flags&isCommand != 0 {
				return nil // it only hands over what it gets
			}
			if which == " c" {
				// It lets go of the animations of the other S-Craft, and keeps its own.
				if v, ok := get(1); !ok || v != 20 {
					return errFormat
				}
				put(1, 21)
				return nil
			}
			for k, w := range which {
				v, ok := get(k)
				switch {
				case w == ' ', w == 'v' && p.up == 0:
					continue
				case w == 'v' && !ok:
					picks = true
					continue
				case !ok:
				case w == 'e' && p.newer:
					v, ok = horizonEffect(v)
				case w == 's' && p.newer: // the places are the same
				case w == 'e':
					v, ok = oldEffect(v)
				case w == 's':
					v, ok = oldPlace(v)
				case w == 'v':
					if v == 0 && p.newer { // a slip in Yun's: a list of lines that begins like the command for one at a place
						v, _ = get(n - 1)
					}
					v, ok = v+int(p.up), slices.Contains(p.voices, uint64(v))
				}
				if !ok {
					return fmt.Errorf("an unknown effect or voice line in %s", s.funcs[i].name)
				}
				put(k, v)
			}
			return nil
		}
		ops, err := s.ops(i)
		if err != nil {
			return err
		}
		for k, o := range ops {
			group, command, fn, n := -1, -1, -1, 0
			switch o.kind {
			case opCall:
				fn = int(le.Uint16(s.b[o.at+1:]))
			case opSystem:
				group, command, n = int(s.b[o.at+1]), int(s.b[o.at+2]), int(s.b[o.at+3])
			default:
				continue
			}
			at := func(a int) int { // the first argument is pushed last
				for j := k - 1; j >= max(0, k-1-a); j-- {
					if ops[j].kind == opReturn { // there it starts, so it has no more
						return -1
					}
				}
				return k - 1 - a
			}
			if err := change(group, command, fn, n, func(a int) (int, bool) {
				if at(a) < 0 || ops[at(a)].kind != opPush {
					return 0, false
				}
				return whole(le.Uint32(s.b[ops[at(a)].at+2:]))
			}, func(a, v int) { le.PutUint32(s.b[ops[at(a)].at+2:], number(v)) }); err != nil {
				return err
			}
		}
		if picks {
			for _, o := range ops {
				if o.kind != opPush {
					continue
				}
				if v, ok := whole(le.Uint32(s.b[o.at+2:])); ok && slices.Contains(p.voices, uint64(v)) {
					le.PutUint32(s.b[o.at+2:], number(v+int(p.up)))
				}
			}
		}
		f := s.funcs[i]
		for c := range int(f.calls) {
			e := s.b[int(f.callsAt)+callSize*c:]
			group, command, fn, first := -1, -1, int(int32(le.Uint32(e))), 0
			args := int(le.Uint32(e[8:]))
			if fn < 0 {
				if le.Uint16(e[4:]) != callSystem {
					continue
				}
				group, _ = whole(le.Uint32(s.b[args:]))
				command, _ = whole(le.Uint32(s.b[args+8:]))
				first = 2
			}
			if err := change(group, command, fn, int(le.Uint16(e[6:]))-first, func(a int) (int, bool) {
				at := args + 8*(first+a)
				if first+a >= int(le.Uint16(e[6:])) || le.Uint32(s.b[at+4:]) != 0 {
					return 0, false
				}
				return whole(le.Uint32(s.b[at:]))
			}, func(a, v int) { le.PutUint32(s.b[args+8*(first+a):], number(v)) }); err != nil {
				return err
			}
		}
	}
	// Some actions of other scripts are his own here.
	for i := range n {
		ops, err := s.ops(i)
		if err != nil {
			return err
		}
		for _, o := range ops {
			if o.kind != opNamed {
				continue
			}
			from := s.text(le.Uint32(s.b[o.at+1:])) + "." + s.text(le.Uint32(s.b[o.at+5:]))
			if to, mine := strings.CutPrefix(p.texts[from], "this."); mine {
				le.PutUint32(s.b[o.at+1:], textVal(uint32(len(s.b))))
				le.PutUint32(s.b[o.at+5:], textVal(uint32(len(s.b)+5)))
				s.b = append(append(append(s.b, "this\x00"...), to...), 0)
			}
		}
	}
	// His sounds are in his own script here, and some names are others.
	b, err := s.retext(func(t string) string {
		if n, there := strings.CutPrefix(t, "sound_ani."); there && slices.Contains(p.sounds, n) {
			return n
		}
		if n, there := p.texts[t]; there {
			return n
		}
		if from, n, _ := strings.Cut(t, "."); p.texts[from] != "" {
			return p.texts[from] + "." + n
		}
		return p.renamed(t)
	})
	if err != nil {
		return err
	}
	changed, err := openScript(b)
	if err == nil {
		*s = *changed
	}
	return err
}

// checkMoves makes sure that everything the new moves call or start in other scripts exists there.
func (p *sequelPart) checkMoves(modules map[string]*script) error {
	me := modules["this"]
	all := append(slices.Clone(p.moves), p.sounds...)
	starts := map[string]int{} // by name, how many values they get
	for _, n := range all {
		i := me.find(n)
		if i < 0 {
			return errFormat
		}
		ops, err := me.ops(i)
		if err != nil {
			return err
		}
		for k, o := range ops {
			// system[0,3](fighter, thread, name, values...) starts an action beside this one.
			if o.kind == opSystem && me.b[o.at+1] == 0 && me.b[o.at+2] == 3 {
				if k < 3 || ops[k-3].kind != opPush || !isText(le.Uint32(me.b[ops[k-3].at+2:])) {
					return errFormat
				}
				starts[me.text(le.Uint32(me.b[ops[k-3].at+2:]))] = int(me.b[o.at+3]) - 3
			}
		}
	}
	for name, n := range starts {
		m, f := "this", name
		if a, b, there := strings.Cut(name, "."); there {
			m, f = a, b
		}
		if modules[m] == nil {
			return fmt.Errorf("%s is missing", name)
		}
		if least, most, ok := modules[m].argCounts(f); !ok || n < least || n > most {
			return fmt.Errorf("%s takes something else", name)
		}
	}
	return checkCalls(me, modules, all...)
}

const (
	startAction  = 3  // of group 0: starts an action beside this one
	releaseClips = 36 // chr_release_animeclip_group
	playVoices   = 34 // one of these voice lines
	playVoicesAt = 35 // the same, after four more values
	attackPlace  = 10 // where effect_play_fattack takes its place
)

// oldEffect returns the number of an effect. Those below 5000 are shared by all fighters, and the 2nd
// Chapter moved them by 100. The others are numbers a fighter gives his own: some for good, and the
// rest for one move, from three ranges: for crafts, for S-Crafts, and for the whole screen.
func oldEffect(n int) (int, bool) {
	switch {
	case n >= 200 && n <= 341, n == 542: // the last one is for the moment a blow freezes everything
		return n - 100, true
	case n >= 5000 && n < 5020: // for good
		return n, true
	case n >= 5040 && n < 5056, n >= 5080 && n < 5096:
		return n - 20, true
	case n >= 5096 && n < 5102: // the 1st Chapter has less room for S-Crafts, so these go with those of crafts
		return n - 76, true
	case n >= 5110 && n < 5116:
		return n - 90, true
	}
	return 0, false
}

// morePlaces are those the 1st Chapter has no room for where the others go. Here, arts use them.
var morePlaces = []int{86, 88, 90, 95, 87, 89, 91, 46, 47, 48, 93, 49}

// oldPlace does the same for the place an effect plays in. There can only be one in each.
func oldPlace(n int) (int, bool) {
	switch {
	case n >= 0 && n < 16, n == 5005, n == -2: // what he always has, and any place that is free
		return n, true
	case n >= 30 && n < 46: // crafts
		return n - 14, true
	case n >= 70 && n < 86: // S-Crafts
		return n - 22, true
	case slices.Contains(morePlaces, n):
		return 32 + slices.Index(morePlaces, n), true
	case n >= 100 && n < 104: // on the whole screen
		return n - 84, true
	case n == 152: // hits
		return 70, true
	case n >= 213 && n < 257: // on a fighter, such as the one for sleep
		return n - 100, true
	}
	return 0, false
}

// movedCommands are the commands that have another number in Trails beyond the Horizon, by group and number,
// as far as Shizuna needs them. Found by comparing what the scripts of both games call them.
var movedCommands = map[[2]byte][2]byte{
	{1, 188}: {1, 186}, {1, 191}: {1, 189}, {1, 204}: {1, 201},
	{13, 14}: {13, 13}, {13, 15}: {13, 14}, {13, 23}: {13, 22}, {13, 25}: {13, 24}, {13, 26}: {13, 25}, {13, 28}: {13, 27}, {13, 35}: {13, 31},
	{13, 36}: {13, 32}, {13, 42}: {13, 38}, {13, 43}: {13, 39}, {13, 51}: {13, 47}, {13, 52}: {13, 48}, {13, 60}: {13, 56}, {13, 78}: {13, 70},
	{13, 90}: {13, 80}, {13, 91}: {13, 81}, {13, 106}: {13, 96}, {13, 128}: {13, 105},
	{19, 12}: {19, 11}, {19, 13}: {19, 12}, {19, 14}: {19, 13}, {19, 16}: {19, 15}, {19, 17}: {19, 16}, {19, 23}: {19, 20}, {19, 24}: {19, 21}, {19, 31}: {19, 25},
	{23, 13}: {22, 11}, {23, 14}: {22, 12}, {23, 15}: {22, 13}, {23, 17}: {22, 15}, {23, 18}: {22, 16}, {23, 25}: {22, 22}, {23, 28}: {22, 25},
}

// oldCommands gives the commands of a script of that game the numbers they have in the 1st Chapter.
func (s *script) oldCommands() (*script, error) {
	out := &script{b: bytes.Clone(s.b), funcs: s.funcs, globals: s.globals}
	for i, f := range s.funcs {
		ops, err := s.ops(i)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			if o.kind != opSystem {
				continue
			}
			if to, there := movedCommands[[2]byte(s.b[o.at+1:o.at+3])]; there {
				copy(out.b[o.at+1:], to[:])
			}
		}
		for c := range int(f.calls) {
			e := s.b[int(f.callsAt)+callSize*c:]
			if int32(le.Uint32(e)) >= 0 || le.Uint16(e[4:]) != callSystem || le.Uint16(e[6:]) < 2 {
				continue
			}
			at := int(le.Uint32(e[8:]))
			if to, there := movedCommands[[2]byte{s.b[at], s.b[at+8]}]; there {
				le.PutUint32(out.b[at:], 1<<30|uint32(to[0]))
				le.PutUint32(out.b[at+8:], 1<<30|uint32(to[1]))
			}
		}
	}
	return out, nil
}

// horizonEffect returns the number of an effect of that game. Those everyone shares are 100 lower there. The
// ones for one craft or the S-Craft are 10 higher, and the few a fighter keeps are the same.
func horizonEffect(n int) (int, bool) {
	switch {
	case n == 33, n == 43, n == 63, n == 64:
		return n + 100, true
	case n == 42, n == 5020: // two that are shared there and not here. Shizuna keeps them herself
		return map[int]int{42: 5017, 5020: 5015}[n], true
	case n == 75, n == 76: // the light behind her before the S-Craft. Only that uses these numbers
		return n + 4959, true
	case n >= 5000 && n < 5015, n == 5019:
		return n, true
	case n >= 5030 && n < 5046, n >= 5070 && n < 5086:
		return n - 10, true
	}
	return 0, false
}
