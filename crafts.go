package main

import (
	"bytes"
	"math"
	"slices"
)

// What each of them brings to the party: his crafts, his sword and an orbment.

const (
	swordStats   = 570 // Joshua's best weapon, the Dual Plovers. Their swords get the same stats
	normalAttack = 62  // every fighter's normal attack has this ID
	neverLearned = 200 // the highest level is 120
	secondHit    = 9   // the kind of row that holds the second part of a craft
	himself      = 257 // the target of that, if it is about him
)

// craft is one of his rows in the table of crafts.
type craft struct {
	id   uint16
	boss string // its number in the fight against him, whose script has the name in every language
	move string // the action it plays

	flags  string // B in battle, E on enemies, S on himself, C can be used from the menu, I always hits
	kind   byte   // 2 craft, 3 S-Craft
	view   string // the same as for the crafts of the others
	target uint32 // the shape: 257 one, 278 a line, 294 a circle
	reach  float32
	size   float32

	effects     [][4]uint32 // number, then three values
	stun        float32
	delay, cost uint16
	rank        uint16 // the symbol in the menu. A craft that does damage gets a letter for its power instead

	later string      // its English name, if it is one from the 2nd Chapter
	again [][4]uint32 // the effects of its second hit, if they are different. The power is the same
	self  [][4]uint32 // what it does to himself, besides
	named string      // the action with this name in the fight against him, if it is a simpler one
}

// name is where the names of crafts have this one, see crafts in mod.go.
func (c craft) name() string {
	if c.named != "" {
		return c.boss + " " + c.named
	}
	return c.boss + " " + c.move
}

// The moves are the ones from the fight against him, with the strength of a party member's. An
// effect starts with its kind: 12 damage, 15 damage that counts as arts, 32 freeze, 33 petrify, 34 sleep, 35 burn,
// 37 mute, 38 blind, 39 confuse, 45 delay, 47 impede, 86 to 91 less STR, DEF, ATS, ADF, SPD and MOV, 93 less of everything, 80, 81, 83 and
// 84 more STR, DEF, ADF and SPD, 94 removes buffs, 36 seal, 41 deathblow, 212 takes CP, 135 calls a helper and 221 takes the
// turn bonus. The first craft of everyone is his normal attack. The rest of its row comes from
// Agate's.

// words are the texts the game has no version of, in one language.
type words struct {
	name             string // if it isn't the one the story uses
	sword, swordHelp string
	crafts           []string // in the order of his crafts, without the normal attack
	overdrive        string
}

// addCrafts adds his crafts, which he knows from level 1, and his normal attack. names has the
// names of the crafts in this language, from the script of the fight against him.
//
// Crafts from the 2nd Chapter are always there, because a save can have them. Only someone who comes
// from there learns them. For the others they come at a level that nobody reaches.
func (p *person) addCrafts(t *table, crafts []craft, names map[string]string, w words) error {
	const (
		size = 176

		who, flags, kind, view, target, reach, area, effects, stun = 2, 8, 16, 24, 32, 36, 40, 48, 128
		delay, cost, level, order, rank, move, name, help          = 134, 136, 138, 140, 142, 144, 152, 168
	)
	rows, err := t.rows("SkillParam", size)
	if err != nil {
		return err
	}
	var attack, like []byte
	for _, r := range rows {
		id, c := le.Uint16(r), le.Uint16(r[who:])
		switch {
		case uint64(c) == p.id || id >= p.crafts[1].id && id <= p.crafts[len(p.crafts)-1].id:
			return errUnknownGame
		case c == 5 && id == normalAttack: // Agate, who fights most like him
			attack = r
		case c == 5 && r[kind] == 2 && like == nil:
			like = r
		}
	}
	if attack == nil || like == nil || t.at(attack, move) != "AniBtlAttack" || le.Uint32(attack[effects:]) != damage || t.at(like, move) != "AniBtlCraft01" || t.at(like, flags) != "BSC" {
		return errUnknownGame
	}
	attack, like = bytes.Clone(attack), bytes.Clone(like)
	le.PutUint16(attack[who:], uint16(p.id))
	var more [][]byte
	for i, c := range crafts {
		if c.hits() {
			if c.rank, err = letter(t, c.effects[0][1]); err != nil {
				return err
			}
		}
		if c.id == normalAttack {
			le.PutUint32(attack[effects+4:], c.effects[0][1])
			le.PutUint32(attack[stun:], math.Float32bits(c.stun))
			le.PutUint16(attack[delay:], c.delay)
			if c.reach > 0 {
				le.PutUint32(attack[reach:], math.Float32bits(c.reach))
			}
			more = append(more, attack)
			continue
		}
		n, learned := names[c.name()], uint16(1)
		if c.later != "" && p.more == "" {
			n, learned = c.later, neverLearned
		}
		if n == "" {
			return errUnknownGame
		}
		place := i - 1 // in the menu
		if normal, swaps := p.instead[c.id]; swaps {
			learned = neverLearned // his script gives it to him
			place = slices.IndexFunc(crafts, func(c craft) bool { return c.id == normal }) - 1
		}
		r := bytes.Clone(like) // for the fields that are empty in every craft
		clear(r[effects:stun])
		le.PutUint16(r, c.id)
		le.PutUint16(r[who:], uint16(p.id))
		le.PutUint64(r[flags:], t.text(c.flags))
		r[kind] = c.kind
		le.PutUint64(r[view:], t.text(c.view))
		le.PutUint32(r[target:], c.target)
		le.PutUint32(r[reach:], math.Float32bits(c.reach))
		le.PutUint32(r[area:], math.Float32bits(c.size))
		for k, e := range c.effects {
			for j, v := range e {
				le.PutUint32(r[effects+16*k+4*j:], v)
			}
		}
		le.PutUint32(r[stun:], math.Float32bits(c.stun))
		le.PutUint16(r[delay:], c.delay)
		le.PutUint16(r[cost:], c.cost)
		le.PutUint16(r[level:], learned)
		le.PutUint16(r[order:], uint16(place))
		le.PutUint16(r[rank:], c.rank)
		le.PutUint64(r[move:], t.text(c.move))
		le.PutUint64(r[name:], t.text(n))
		le.PutUint64(r[help:], t.text("<C9>"+w.crafts[i-1]))
		more = append(more, r)
		// The second part is a row with the same ID, as for Zin's Taunt. The menu shows it below the first.
		second := c.again
		if c.self != nil {
			second = c.self
		}
		if second == nil {
			continue
		}
		r = bytes.Clone(r)
		clear(r[effects:move])
		r[kind] = secondHit
		for k, e := range second {
			for j, v := range e {
				le.PutUint32(r[effects+16*k+4*j:], v)
			}
		}
		if c.self != nil {
			le.PutUint64(r[flags:], t.text("BSCI"))
			le.PutUint32(r[target:], himself)
			clear(r[reach:effects])
		} else {
			le.PutUint32(r[effects+4:], c.effects[0][1])
			le.PutUint32(r[stun:], math.Float32bits(c.stun))
			le.PutUint16(r[rank:], c.rank)
		}
		le.PutUint64(r[name:], t.text("└ "+n))
		le.PutUint64(r[help:], t.text("---\n---"))
		more = append(more, r)
	}
	return t.add("SkillParam", size, more...)
}

// addSword adds a weapon for him. It has no price and can't be sold or thrown away, because the
// script that lets him join would replace it.
func (p *person) addSword(t *table, w words) error {
	const (
		who, flags, kind, most, price, name, help = 4, 0x10, 0x18, 0xB8, 0xBC, 0xC8, 0xD0
		weapon                                    = 11
	)
	rows, err := t.rows("ItemTableData", 232)
	if err != nil {
		return err
	}
	var from []byte
	for _, r := range rows {
		switch le.Uint32(r) {
		case swordStats:
			from = r
		case p.sword:
			return errUnknownGame
		}
	}
	if from == nil || le.Uint16(from[who:]) != 1 || from[kind] != weapon {
		return errUnknownGame
	}
	r := bytes.Clone(from)
	le.PutUint32(r, p.sword)
	le.PutUint16(r[who:], uint16(p.id))
	le.PutUint64(r[flags:], t.text(""))
	le.PutUint32(r[most:], 1)
	le.PutUint32(r[price:], 0)
	le.PutUint64(r[name:], t.text(w.sword))
	le.PutUint64(r[help:], t.text(w.swordHelp))
	return t.add("ItemTableData", 232, r)
}

// addQuartzSlots gives him Kloe's orbment, with all slots on one line, but without the two that
// only take one element.
func (p *person) addQuartzSlots(t *table) error {
	const (
		line, element = 4, 6
		kloe, center  = 4, 0xFF
	)
	rows, err := t.rows("OrbmentSlotParam", 28)
	if err != nil {
		return err
	}
	var more [][]byte
	for _, r := range rows {
		switch le.Uint32(r) {
		case kloe:
			if r[line] != 0 && r[line] != center {
				return errUnknownGame
			}
			n := bytes.Clone(r)
			le.PutUint32(n, uint32(p.id))
			n[element] = 0
			more = append(more, n)
		case uint32(p.id):
			return errUnknownGame
		}
	}
	if len(more) != 6 {
		return errUnknownGame
	}
	return t.add("OrbmentSlotParam", 28, more...)
}
