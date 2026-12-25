package main

import (
	"errors"
	"fmt"
	"slices"
)

// The player can change the numbers of their normal attacks and crafts, but not which effects they have.

// edits holds the changed numbers, by person.craftKey and then by field.key.
type edits map[string]map[string]int

// field is one number of a craft.
type field struct {
	Key   string `json:"key"`  // power, cost, recovery, stun, or slot and position of an effect's value, such as "1.2"
	Name  string `json:"name"` // of the effect
	Kind  string `json:"kind"`
	Orig  int    `json:"orig"`
	Value int    `json:"value"`

	min, max int
	set      func(c *craft, v int)
}

// effects lists what can be changed in an effect. The first value of an effect is always a chance.
var effects = map[uint32]struct {
	name  string
	kinds []string
}{
	35:  {"Burn", []string{"chance"}},
	37:  {"Mute", []string{"chance"}},
	45:  {"Delay enemy", []string{"chance", "delay"}},
	47:  {"Impede", []string{"chance"}},
	86:  {"STR down", []string{"chance", "turns", "tier"}},
	87:  {"DEF down", []string{"chance", "turns", "tier"}},
	88:  {"ATS down", []string{"chance", "turns", "tier"}},
	89:  {"ADF down", []string{"chance", "turns", "tier"}},
	93:  {"All stats down", []string{"chance", "turns", "tier"}},
	94:  {"Remove buffs", []string{"chance"}},
	221: {"Steal bonus", []string{"chance"}},
}

const damage = 12 // the effect whose value is the power of a craft

var limits = map[string][2]int{"chance": {0, 100}, "turns": {0, 99}, "tier": {1, 3}, "delay": {0, 999}}

// craftKey is what the settings and the window call one of his crafts. Everyone's normal attack has
// the same ID. Loewe was there first, so his has nothing in front.
func (p *person) craftKey(c craft) string {
	if c.id == normalAttack && p != &loewe {
		return fmt.Sprintf("%s.%d", p.key, c.id)
	}
	return fmt.Sprint(c.id)
}

// fields lists the numbers of a craft that can be changed.
func (c craft) fields() []field {
	var out []field
	add := func(key, name, kind string, v, min, max int, set func(*craft, int)) {
		out = append(out, field{Key: key, Name: name, Kind: kind, Orig: v, Value: v, min: min, max: max, set: set})
	}
	hits := len(c.effects) > 0 && c.effects[0][0] == damage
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
	for slot, e := range c.effects {
		for i, k := range effects[e[0]].kinds {
			add(fmt.Sprintf("%d.%d", slot, i+1), effects[e[0]].name, k, int(e[i+1]), limits[k][0], limits[k][1],
				func(c *craft, v int) { c.effects[slot][i+1] = uint32(v) })
		}
	}
	return out
}

// with returns his crafts with the edits in them.
func (all edits) with(p *person) ([]craft, error) {
	out := slices.Clone(p.crafts)
	for i := range out {
		c := &out[i]
		c.effects = slices.Clone(c.effects)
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
	for _, p := range people {
		for _, c := range p.crafts {
			k := p.craftKey(c)
			for _, f := range c.fields() {
				if v, ok := all[k][f.Key]; ok && v != f.Orig && v >= f.min && v <= f.max {
					if out[k] == nil {
						out[k] = map[string]int{}
					}
					out[k][f.Key] = v
				}
			}
		}
	}
	return out
}

type craftInfo struct {
	ID     string  `json:"id"`
	Fields []field `json:"fields"`
}

// info describes his crafts for the window.
func (all edits) info(p *person) []craftInfo {
	var out []craftInfo
	for _, c := range p.crafts {
		i := craftInfo{p.craftKey(c), c.fields()}
		for k := range i.Fields {
			if v, ok := all[i.ID][i.Fields[k].Key]; ok {
				i.Fields[k].Value = v
			}
		}
		out = append(out, i)
	}
	return out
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
