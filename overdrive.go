package main

import "bytes"

// Overdrive is the state that party members can enter with a full gauge: two turns without debuffs, with
// better stats, and with a Brave Attack after every hit. Two things make it theirs: the letter D in their
// stats, and a row with their bonuses. How it looks is the same for everyone, so there is nothing in the
// scripts about it.
//
// Everyone gets the bonuses of the party member who is most like them, with its text, under their own name.

// addOverdrive gives him his bonuses during an Overdrive.
func (p *person) addOverdrive(t *table, name string) error {
	const (
		size             = 104
		bonuses, perStat = 4, 8
		texts, shown     = 48, 96
	)
	rows, err := t.rows("OverDriveEffect", size)
	if err != nil {
		return err
	}
	var like []byte
	for _, r := range rows {
		switch uint64(le.Uint32(r)) {
		case p.like:
			like = bytes.Clone(r)
		case p.id:
			return errUnknownGame
		}
	}
	// 1004 to 1009 are STR, DEF, ATS, ADF, SPD and MOV.
	if like == nil || t.at(like, texts) == "" || t.at(like, shown) == "" {
		return errUnknownGame
	}
	for o := bonuses; o < bonuses+5*perStat; o += perStat {
		stat, by := le.Uint32(like[o:]), le.Uint32(like[o+4:])
		if o == bonuses && stat == 0 || stat != 0 && (stat < 1004 || stat > 1009 || by == 0 || by > 100) {
			return errUnknownGame
		}
	}
	le.PutUint32(like, uint32(p.id))
	le.PutUint64(like[shown:], t.text(name))
	return t.add("OverDriveEffect", size, like)
}
