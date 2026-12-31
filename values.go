package main

import (
	"errors"
	"fmt"
	"slices"
)

// The player can change the numbers of their normal attacks and crafts, but not which effects they
// have, and give them a bonus on every stat.

// edits holds the changed numbers, by person.craftKey or statsKey and then by field.key.
type edits map[string]map[string]int

// field is one number of a craft.
type field struct {
	Key   string `json:"key"`  // power, cost, recovery, stun, or slot and position of an effect's value, such as "1.2". After "own." it is what he does to himself, after "second." the second hit
	Name  string `json:"name"` // of the effect
	Kind  string `json:"kind"`
	Orig  int    `json:"orig"`
	Value int    `json:"value"`

	min, max int
	set      func(c *craft, v int)
}

// effects lists what can be changed in an effect. The first value of an effect is a chance, except for the CP
// one takes. Turns of 0 are the game's default, 4 for the good ones and 2 for the bad ones.
var effects = map[uint32]struct {
	name  string
	kinds []string
}{
	32:  {"Freeze", []string{"chance", "turns"}},
	33:  {"Petrify", []string{"chance", "turns"}},
	34:  {"Sleep", []string{"chance", "turns"}},
	35:  {"Burn", []string{"chance", "turns"}},
	36:  {"Seal", []string{"chance", "turns"}},
	37:  {"Mute", []string{"chance", "turns"}},
	38:  {"Blind", []string{"chance", "turns"}},
	39:  {"Confuse", []string{"chance", "turns"}},
	41:  {"Deathblow", []string{"chance"}},
	45:  {"Delay enemy", []string{"chance", "delay"}},
	47:  {"Impede", []string{"chance"}},
	80:  {"STR up", []string{"chance", "turns", "tier"}},
	81:  {"DEF up", []string{"chance", "turns", "tier"}},
	82:  {"ATS up", []string{"chance", "turns", "tier"}},
	83:  {"ADF up", []string{"chance", "turns", "tier"}},
	84:  {"SPD up", []string{"chance", "turns", "tier"}},
	85:  {"MOV up", []string{"chance", "turns", "tier"}},
	86:  {"STR down", []string{"chance", "turns", "tier"}},
	87:  {"DEF down", []string{"chance", "turns", "tier"}},
	88:  {"ATS down", []string{"chance", "turns", "tier"}},
	89:  {"ADF down", []string{"chance", "turns", "tier"}},
	90:  {"SPD down", []string{"chance", "turns", "tier"}},
	91:  {"MOV down", []string{"chance", "turns", "tier"}},
	93:  {"All stats down", []string{"chance", "turns", "tier"}},
	94:  {"Remove buffs", []string{"chance"}},
	212: {"Absorb CP", []string{"cp"}},
	221: {"Steal bonus", []string{"chance"}},
}

// The effects whose value is the power of a craft. Those that count as arts go by ATS and ADF.
const damage, artsDamage = 12, 15

func (c craft) hits() bool {
	return len(c.effects) > 0 && (c.effects[0][0] == damage || c.effects[0][0] == artsDamage)
}

// The game multiplies a chance by how much of it the target lets through, so more than 100 helps against those
// that resist: 200 always works on an enemy at 50 %. Nothing works on one at 0.
var limits = map[string][2]int{"chance": {0, 999}, "turns": {0, 99}, "tier": {1, 3}, "delay": {0, 999}, "cp": {0, 200}}

// craftKey is what the settings and the window call one of his crafts. Everyone's normal attack has
// the same ID. Loewe was there first, so his has nothing in front.
func (p *person) craftKey(c craft) string {
	if c.id == normalAttack && p.key != loewe.key {
		return fmt.Sprintf("%s.%d", p.key, c.id)
	}
	return fmt.Sprint(c.id)
}

// bonusStats are the stats that can get a bonus. It goes into the start value in his row of stats,
// so it counts at every level and in every save.
var bonusStats = []struct {
	key  string
	kind string
	at   int
}{
	{"HP", "hp", 0xE4}, {"STR", "stat", 0xF8}, {"DEF", "stat", 0x100}, {"ATS", "stat", 0x108}, {"ADF", "stat", 0x110},
	{"SPD", "speed", 0x118}, {"ACC", "acc", 0x140}, {"CRT", "crt", 0x148}, {"EVA", "eva", 0x144}, {"AEV", "aev", 0x13C},
}

// highest is the game's own limit for permanent bonuses.
func highest(kind string) int {
	switch kind {
	case "hp":
		return 99999
	case "stat":
		return 9999
	}
	return 999
}

func (p *person) statsKey() string { return p.key + ".stats" }

// bonus returns what he gets on top of his stats, in the order of bonusStats.
func (all edits) bonus(p *person) ([]int, error) {
	e := all[p.statsKey()]
	out, n := make([]int, len(bonusStats)), len(e)
	for i, s := range bonusStats {
		v, ok := e[s.key]
		if !ok {
			continue
		}
		n--
		if v < 0 || v > highest(s.kind) {
			return nil, fmt.Errorf("the %s bonus has to be between 0 and %d", s.key, highest(s.kind))
		}
		out[i] = v
	}
	if n > 0 {
		return nil, errors.New("there is no such stat")
	}
	return out, nil
}

// What the keys of effects start with if they are in the second row of a craft.
const ownPart, secondPart = "own.", "second."

// fields lists the numbers of a craft that can be changed.
func (c craft) fields() []field {
	var out []field
	add := func(key, name, kind string, v, min, max int, set func(*craft, int)) {
		out = append(out, field{Key: key, Name: name, Kind: kind, Orig: v, Value: v, min: min, max: max, set: set})
	}
	hits := c.hits()
	if hits {
		add("power", "", "power", int(c.effects[0][1]), 0, 99999, func(c *craft, v int) { c.effects[0][1] = uint32(v) })
	}
	if c.id != normalAttack {
		add("cost", "", "cost", int(c.cost), 0, 200, func(c *craft, v int) { c.cost = uint16(v) }) // nobody can have more CP
	}
	add("recovery", "", "recovery", int(c.delay), 0, 9999, func(c *craft, v int) { c.delay = uint16(v) })
	if hits {
		add("stun", "", "stun", int(c.stun), 0, 99999, func(c *craft, v int) { c.stun = float32(v) })
	}
	for _, part := range []struct {
		prefix string
		of     func(c *craft) [][4]uint32
	}{{"", func(c *craft) [][4]uint32 { return c.effects }}, {ownPart, func(c *craft) [][4]uint32 { return c.self }}, {secondPart, func(c *craft) [][4]uint32 { return c.again }}} {
		for slot, e := range part.of(&c) {
			for i, k := range effects[e[0]].kinds {
				add(fmt.Sprintf("%s%d.%d", part.prefix, slot, i+1), effects[e[0]].name, k, int(e[i+1]), limits[k][0], limits[k][1],
					func(c *craft, v int) { part.of(c)[slot][i+1] = uint32(v) })
			}
		}
	}
	return out
}

// with returns his crafts with the edits in them.
func (all edits) with(p *person) ([]craft, error) {
	out := slices.Clone(p.crafts)
	for i := range out {
		c := &out[i]
		c.effects, c.self, c.again = slices.Clone(c.effects), slices.Clone(c.self), slices.Clone(c.again)
		e := all[p.craftKey(*c)]
		n := len(e)
		for _, f := range p.crafts[i].fields() {
			v, ok := e[f.Key]
			if !ok {
				continue
			}
			n--
			if v < f.min || v > f.max {
				return nil, fmt.Errorf("a value has to be between %d and %d", f.min, f.max)
			}
			f.set(c, v)
		}
		if n > 0 {
			return nil, errors.New("one of the crafts has no such value")
		}
	}
	return out, nil
}

// check makes sure that all edits are for crafts that exist, and in range.
func (all edits) check() error {
	left := len(all)
	for _, p := range people {
		if _, err := all.with(p); err != nil {
			return err
		}
		if _, err := all.bonus(p); err != nil {
			return err
		}
		if _, ok := all[p.statsKey()]; ok {
			left--
		}
		for _, c := range p.crafts {
			if _, ok := all[p.craftKey(c)]; ok {
				left--
			}
		}
	}
	if left > 0 {
		return errors.New("there is no such craft")
	}
	return nil
}

// known returns the edits this version of the app can use, without numbers that are the same as
// the original.
func (all edits) known() edits {
	out := edits{}
	keep := func(k, field string, v int) {
		if out[k] == nil {
			out[k] = map[string]int{}
		}
		out[k][field] = v
	}
	for _, p := range people {
		for _, s := range bonusStats {
			if v := all[p.statsKey()][s.key]; v > 0 && v <= highest(s.kind) {
				keep(p.statsKey(), s.key, v)
			}
		}
		for _, c := range p.crafts {
			k := p.craftKey(c)
			for _, f := range c.fields() {
				if v, ok := all[k][f.Key]; ok && v != f.Orig && v >= f.min && v <= f.max {
					keep(k, f.Key, v)
				}
			}
		}
	}
	return out
}

type craftInfo struct {
	ID     string  `json:"id"`
	Later  bool    `json:"later"` // only the Loewe of the 2nd Chapter has it
	Fields []field `json:"fields"`
}

// info describes his crafts for the window.
func (all edits) info(p *person) []craftInfo {
	var out []craftInfo
	for _, c := range p.crafts {
		i := craftInfo{p.craftKey(c), c.later != "" && !p.guest, c.fields()}
		for k := range i.Fields {
			if v, ok := all[i.ID][i.Fields[k].Key]; ok {
				i.Fields[k].Value = v
			}
		}
		out = append(out, i)
	}
	return out
}

// stats describes his bonuses for the window, in the same way.
func (all edits) stats(p *person) craftInfo {
	i := craftInfo{ID: p.statsKey()}
	for _, s := range bonusStats {
		i.Fields = append(i.Fields, field{Key: s.key, Kind: s.kind, Value: all[i.ID][s.key]})
	}
	return i
}

// letter returns the icon of the letter that the menu shows for a power. The game stores it with
// each craft and doesn't work it out itself.
func letter(t *table, power uint32) (uint16, error) {
	rows, err := t.rows("SkillPowerIcon", 16)
	if err != nil || len(rows) == 0 {
		return 0, errUnknownGame
	}
	best, lowest := []byte(nil), slices.MinFunc(rows, func(a, b []byte) int { return int(le.Uint32(a)) - int(le.Uint32(b)) })
	for _, r := range rows {
		if p := le.Uint32(r); p <= power && (best == nil || p > le.Uint32(best)) {
			best = r
		}
	}
	if best == nil {
		best = lowest
	}
	return uint16(le.Uint32(best[4:])), nil
}
