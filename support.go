package main

import "bytes"

// Support abilities are what party members do on their own in a fight: stepping in front of someone,
// finishing off an enemy, healing. Each has their own list in the game's tables, and gets further in it
// with the points they earn in fights. The people of this app get Joshua's list: Protect, Finishing
// Blow, Lightning Speed, First Aid, Safeguard, Cruel Blow and Lightning Speed EX. How it looks is in
// scripts, in the part of each about support abilities.

const joshua = 1

// addSupport gives him the same list as Joshua, with the same points needed for each.
func (p *person) addSupport(t *table) error {
	const (
		size               = 12
		level, need, which = 2, 4, 8
	)
	rows, err := t.rows("SupportLevelData", size)
	if err != nil {
		return err
	}
	abilities, err := t.rows("SupportAbilityParam", 64)
	if err != nil {
		return err
	}
	known := map[byte]bool{}
	for _, r := range abilities {
		known[r[0]] = true
	}
	var more [][]byte
	last := uint32(0)
	for _, r := range rows {
		switch uint64(le.Uint16(r)) {
		case joshua:
			n := len(more)
			if int(r[level]) != n+1 || !known[r[which]] || n > 0 && le.Uint32(r[need:]) <= last || n == 0 && le.Uint32(r[need:]) != 0 {
				return errUnknownGame
			}
			last = le.Uint32(r[need:])
			c := bytes.Clone(r)
			le.PutUint16(c, uint16(p.id))
			more = append(more, c)
		case p.id:
			return errUnknownGame
		}
	}
	// party.ing knows these levels: it brings a newcomer to where Joshua is at that time.
	if len(more) != 7 {
		return errUnknownGame
	}
	return t.add("SupportLevelData", size, more...)
}

// The kinds of a shout for them. Attacking for someone else is one kind for both blows, and stepping in
// front of someone for both ways too.
const (
	onBlow    = 25
	onProtect = 26
	onAid     = 28
	onSpeed   = 33
)
