package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/klauspost/compress/zstd"
)

// When the game starts, it looks for 43 archives by name and searches them in a fixed order.
// Some of those names don't exist in any copy of the game, and this is one of them. It comes
// before the tables and scripts, so the files in it are used in place of the game's own. No
// file of the game has to change, and deleting this one undoes everything.
const (
	modFile  = "asset_common_font_en.pac"
	modMark  = "play_as_loewe.json"
	modModel = 13 // counts up when a new version of the app has to update what it added
)

var languages = []string{"", "_en", "_de", "_es", "_fr"}

//go:embed scripts/*.dat
var ownScripts embed.FS

//go:embed pictures/*.zst
var ownPictures embed.FS

// mark is the note in the archive that says who made it.
type mark struct {
	App    string   `json:"app"`
	Model  int      `json:"model"`
	People []string `json:"people"`           // who joins. The others are there too, but step out of the party
	Sequel bool     `json:"sequel,omitempty"` // Loewe is the one from the 2nd Chapter

	Leaving bool `json:"leaving,omitempty"` // up to model 5, when there was only Loewe
}

var errUnknownGame = errors.New("this version of the game is different from the one this app was made for")

func own(name string) *script {
	b, err := ownScripts.ReadFile("scripts/" + name + ".dat")
	if err != nil {
		panic(err)
	}
	s, err := openScript(b)
	if err != nil {
		panic(name + ": " + err.Error())
	}
	return s
}

// buildMod makes the archive from the player's own game files, in every language they have. It has
// everyone in it, so that a save with someone in it always works. Those who aren't wanted step out
// of the party instead of joining it. later says if Loewe should be the one from the 2nd Chapter, and
// sequel is the folder of that game. Without it, nobody can come from there.
func buildMod(dir string, wanted []string, changed edits, sequel string, later bool) ([]byte, error) {
	files := map[string][]byte{}
	who, parts := slices.Clone(people), []*sequelPart(nil)
	for i, p := range who {
		if p == &loewe && later || p.guest && slices.Contains(wanted, p.key) {
			who[i], parts = p.fromSequel(), append(parts, p.sequel)
		}
	}
	if len(parts) > 0 && sequel == "" {
		return nil, errNoSequel
	}
	for _, l := range languages {
		tables, err := openArchive(filepath.Join(dir, "table"+l+".pac"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		defer tables.close()
		scripts, err := openArchive(filepath.Join(dir, "script"+l+".pac"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		defer scripts.close()
		var laterScripts *archive
		if len(parts) > 0 {
			laterTables, err := openArchive(filepath.Join(sequel, "table"+l+".pac"))
			if err != nil {
				return nil, inSequel(err)
			}
			defer laterTables.close()
			if laterScripts, err = openArchive(filepath.Join(sequel, "script"+l+".pac")); err != nil {
				return nil, inSequel(err)
			}
			defer laterScripts.close()
			for _, part := range parts {
				if err := part.addVoices(files, "table"+l+"/", tables, laterTables, sequel); err != nil {
					return nil, err
				}
			}
		}
		for _, p := range who {
			from := laterScripts
			if p.more == "" {
				from = nil
			}
			crafts, err := changed.with(p)
			if err != nil {
				return nil, err
			}
			bonus, err := changed.bonus(p)
			if err != nil {
				return nil, err
			}
			names, err := p.craftNames(scripts, "script"+l+"/")
			if err != nil {
				return nil, err
			}
			if from != nil {
				later, err := p.sequel.craftNames(from, "script"+l+"/")
				if err != nil {
					return nil, err
				}
				for _, c := range crafts {
					if k := c.name(); c.later != "" {
						names[k] = later[k]
					}
				}
			}
			if err := p.buildTables(files, tables, "table"+l+"/", crafts, bonus, names, p.texts[l]); err != nil {
				return nil, err
			}
			if err := p.buildScripts(files, scripts, from, "script"+l+"/", names); err != nil {
				return nil, err
			}
		}
		names, err := namesOf(files["table"+l+"/t_name.tbl"])
		if err != nil {
			return nil, err
		}
		items, err := openTable(files["table"+l+"/t_item.tbl"])
		if err != nil {
			return nil, err
		}
		if err := addPartyList(items, partyList[l]); err != nil {
			return nil, err
		}
		files["table"+l+"/t_item.tbl"] = items.b
		if err := buildStory(files, scripts, "script"+l+"/", wanted, later, partyList[l], names); err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, errors.New("the game's tables and scripts are missing")
	}
	if len(parts) > 0 {
		if err := addSequel(files, dir, sequel, parts); err != nil {
			return nil, err
		}
	}
	// The menus need a picture of every party member, and crash if one is missing. The game only has
	// an icon of them, for the turn order, so the app brings drawings of its own: a sword, a pair of
	// glasses or a fan, and the name where the others have a signature. They have the size and format of the
	// others.
	for _, p := range who {
		if p.guest && p.more == "" {
			continue // he has those of his stand-in
		}
		for n, k := range map[string]int{
			"st_" + p.icon: 0, // the menu and the status page
			"fc_" + p.icon: 1, // next to his HP, and in shops and menus: three in one
			"avf" + p.icon: 2, // when he talks
			"sn_" + p.icon: 3, // the status page
		} {
			if file := "asset/dx11/image/" + n + ".dds"; files[file] == nil { // the 2nd Chapter has some
				files[file] = picture(p.pictures[k])
			}
		}
	}
	note, _ := json.Marshal(mark{App: appName, Model: modModel, People: wanted, Sequel: later})
	files[modMark] = note
	return packArchive(files), nil
}

func picture(name string) []byte {
	b, err := ownPictures.ReadFile("pictures/" + name + ".dds.zst")
	if err != nil {
		panic(err)
	}
	d, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
	if err != nil {
		panic(err)
	}
	defer d.Close()
	if b, err = d.DecodeAll(b, nil); err != nil {
		panic(name + ": " + err.Error())
	}
	return b
}

// buildTables adds what he needs to the tables, on top of what the one before him added. names has
// the names of his crafts.
func (p *person) buildTables(files map[string][]byte, from *archive, dir string, crafts []craft, bonus []int, names map[string]string, w words) error {
	name := "" // his own, in this language
	if p.voice != 0 {
		if err := p.sequel.addCalls(files, dir, from, 59035, p.voice); err != nil {
			return err
		}
	}
	for _, e := range []struct {
		file string
		edit func(t *table) error
	}{
		{"t_name.tbl", func(t *table) (err error) { name, err = p.editNames(t, w.name); return err }},
		{"t_status.tbl", func(t *table) error { return p.addStats(t, name, bonus) }},
		{"t_chrdata.tbl", p.addCampData},
		{"t_skill.tbl", func(t *table) error { return p.addCrafts(t, crafts, names, w) }},
		{"t_item.tbl", func(t *table) error { return p.addSword(t, w) }},
		{"t_orbment.tbl", p.addQuartzSlots},
		{"t_costume.tbl", p.addOrbmentCover},
	} {
		b, ok := files[dir+e.file]
		if !ok {
			var err error
			if b, err = from.read(dir + e.file); err != nil {
				return err
			}
		}
		t, err := openTable(b)
		if err != nil {
			return err
		}
		if err := e.edit(t); err != nil {
			return err
		}
		files[dir+e.file] = t.b
	}
	return nil
}

// editNames gives him a row in the list of characters, with a place in the save, his own stats and
// scripts, and the right outfit. If he can make a double, that gets a row too: without one, the game
// has no picture for its turns and no movement for its face. It returns his name in this language.
func (p *person) editNames(t *table, name string) (string, error) {
	const (
		title, model, face, script, slot, stats = 8, 16, 24, 32, 56, 64
	)
	rows, err := t.rows("NameTableData", 104)
	if err != nil {
		return "", err
	}
	row := -1
	for i, r := range rows {
		id := le.Uint64(r)
		switch {
		case le.Uint64(r[slot:]) == p.slot, id == p.id && p.id != p.from, t.at(r, stats) == p.part,
			p.double != "" && id == p.doubleID, p.id == p.from && id == storyID:
			return "", errUnknownGame
		case id != p.from:
		case row >= 0 || t.at(r, model) != p.base || t.at(r, script) != p.base || le.Uint64(r[slot:]) != 0 || t.at(r, stats) != "npc":
			return "", errUnknownGame
		default:
			row = i
		}
	}
	if row < 0 {
		return "", errUnknownGame
	}
	r := bytes.Clone(rows[row])
	var more [][]byte
	if p.id == p.from { // the story keeps the one it knows, under another ID
		s := bytes.Clone(r)
		le.PutUint64(s, storyID)
		more = append(more, s)
	}
	if name == "" {
		name = t.at(r, title)
	} else {
		le.PutUint64(r[title:], t.text(name))
	}
	le.PutUint64(r, p.id)
	le.PutUint64(r[model:], t.text(p.look))
	if p.face != "" {
		le.PutUint64(r[face:], t.text(p.face))
	}
	le.PutUint64(r[script:], t.text(p.part))
	le.PutUint64(r[stats:], le.Uint64(r[script:]))
	if p.double != "" {
		d := bytes.Clone(r) // before he gets his place in the save, which the double must not have
		le.PutUint64(d, p.doubleID)
		le.PutUint64(d[stats:], t.text(p.double))
		more = append(more, d)
	}
	le.PutUint64(r[slot:], p.slot)
	if p.id == p.from {
		rows, _ = t.rows("NameTableData", 104) // the texts may have moved the table
		copy(rows[row], r)
	} else {
		more = append(more, r)
	}
	return name, t.add("NameTableData", 104, more...)
}

// growth is a stat at level 0, and how much each level adds.
type growth struct {
	at    int
	start int32
	level float32
}

// addStats adds his row of stats, and one for the double if he can make one. Everything that
// isn't his own comes from Agate, the party member who fights most like him.
func (p *person) addStats(t *table, name string, bonus []int) error {
	const (
		flags, side, model, face, script, ai, icon, voice, expFactor, ep, shown = 0x8, 0x10, 0x18, 0x20, 0x30, 0x38, 0x40, 0x48, 0xE0, 0xEC, 0x190
	)
	rows, err := t.rows("StatusParam", 416)
	if err != nil {
		return err
	}
	var agate, boss []byte
	for _, r := range rows {
		switch t.at(r, 0) {
		case "chr0005p":
			agate = r
		case p.boss:
			boss = r
		case p.part:
			return errUnknownGame
		}
	}
	if agate == nil || boss == nil || t.at(agate, flags) != "EMD" || agate[side] != 0 || t.at(agate, icon) != "c0005" || le.Uint32(agate[voice:]) != 59005 ||
		t.at(boss, model) != p.body || p.face == "" && t.at(boss, icon) != p.icon || t.at(boss, face) != p.base+"_face" {
		return errUnknownGame
	}
	r := bytes.Clone(agate)
	copy(r[face:][:8], boss[face:])
	copy(r[icon:][:8], boss[icon:])
	copy(r[voice:][:4], boss[voice:])
	if p.face != "" {
		le.PutUint64(r[face:], t.text(p.face))
		le.PutUint64(r[icon:], t.text(p.icon))
		le.PutUint32(r[voice:], p.voice)
	}
	look := t.text(p.look)
	part := t.text(p.part)
	le.PutUint64(r, part)
	le.PutUint64(r[ai:], part)
	le.PutUint64(r[flags:], t.text("EM")) // D would allow the special state of the heroes, which he has no moves for
	le.PutUint64(r[shown:], t.text(name))
	le.PutUint32(r[expFactor:], math.Float32bits(1))
	le.PutUint32(r[ep:], p.ep)
	for _, g := range p.stats {
		le.PutUint32(r[g.at:], uint32(g.start))
		le.PutUint32(r[g.at+4:], math.Float32bits(g.level))
	}
	for i, s := range bonusStats {
		le.PutUint32(r[s.at:], le.Uint32(r[s.at:])+uint32(bonus[i]))
	}
	if p.double == "" {
		return t.add("StatusParam", 416, r)
	}
	// The double has its own model and scripts here, because the game looks for them here first. It
	// gets his real stats when it appears. Without an E in the flags it doesn't stay after a fight.
	d := bytes.Clone(r)
	le.PutUint64(d, t.text(p.double))
	le.PutUint64(d[ai:], le.Uint64(d))
	le.PutUint64(d[script:], part)
	le.PutUint64(d[model:], look)
	le.PutUint64(d[flags:], t.text("M"))
	return t.add("StatusParam", 416, r, d)
}

// addCampData adds the row that the menus need to show him, made from Joshua's.
func (p *person) addCampData(t *table) error {
	rows, err := t.rows("ChrDataParam", 64)
	if err != nil {
		return err
	}
	var from []byte
	for _, r := range rows {
		switch uint64(le.Uint16(r)) {
		case 1:
			from = r
		case p.id:
			return errUnknownGame
		}
	}
	if from == nil {
		return errUnknownGame
	}
	r := bytes.Clone(from)
	le.PutUint16(r, uint16(p.id))
	le.PutUint16(r[0x2A:], 0)
	return t.add("ChrDataParam", 64, r)
}

// addOrbmentCover gives his orbment Joshua's cover. Everyone else has one in the menu too.
func (p *person) addOrbmentCover(t *table) error {
	const (
		kind, item = 2, 4
		cover      = 3
	)
	rows, err := t.rows("CostumeParam", 56)
	if err != nil {
		return err
	}
	var from []byte
	for _, r := range rows {
		switch {
		case uint64(le.Uint16(r)) == p.id:
			return errUnknownGame
		case le.Uint16(r) == 1 && le.Uint16(r[kind:]) == cover && le.Uint16(r[item:]) == 0:
			from = r
		}
	}
	if from == nil {
		return errUnknownGame
	}
	r := bytes.Clone(from)
	le.PutUint16(r, uint16(p.id))
	return t.add("CostumeParam", 56, r)
}

// buildScripts makes his script and the one for when he fights by himself. later has the scripts of
// the 2nd Chapter if some of his moves come from there.
func (p *person) buildScripts(files map[string][]byte, from, later *archive, dir string, names map[string]string) error {
	var b []byte
	moves := own(p.moves)
	if p.guest && later != nil {
		// He has no script in the 1st Chapter, so this app's part comes first. It goes in once more at
		// the end, now that there is something for it to call.
		moves = own(p.more)
		var err error
		if b, err = p.sequel.graftMoves(moves.b, later, dir); err != nil {
			return err
		}
		base, err := openScript(b)
		if err != nil {
			return err
		}
		if b, err = link(base, moves); err != nil {
			return err
		}
	} else {
		base, err := from.script(dir + "ani/" + p.base + ".dat")
		if err != nil {
			return err
		}
		for _, f := range moves.funcs { // the ones he already has there have to do nothing
			if f.flags&isCommand == 0 && base.find(f.name) >= 0 {
				if err := onlyReturns(base, f.name); err != nil {
					return err
				}
			}
		}
		if b, err = link(base, moves); err != nil {
			return err
		}
		if later != nil {
			if base, err = openScript(b); err != nil {
				return err
			}
			if b, err = link(base, own(p.more)); err != nil {
				return err
			}
			if b, err = p.sequel.graftMoves(b, later, dir); err != nil {
				return err
			}
		}
	}
	files[dir+"ani/"+p.part+".dat"] = b
	var err error
	modules := map[string]*script{}
	if modules["this"], err = openScript(b); err != nil {
		return err
	}
	for _, m := range []string{"common", "btlcom", "sound_ani"} {
		if modules[m], err = from.script(dir + "ani/" + m + ".dat"); err != nil {
			return err
		}
	}
	if err := checkCalls(moves, modules); err != nil {
		return err
	}
	if later != nil {
		if err := p.sequel.checkMoves(modules); err != nil {
			return err
		}
	}
	files[dir+"ai/ai_"+p.part+".dat"] = own("ai_" + p.part).b
	if p.double != "" {
		b := own("ai_" + p.double).b
		if !p.guest || later != nil { // a stand-in makes none, and the 1st Chapter has no names for it
			b, err = nameCrafts(own("ai_"+p.double), names)
		}
		files[dir+"ai/ai_"+p.double+".dat"] = b
	}
	return err
}

// namesOf returns what everyone is called in a finished list of characters.
func namesOf(b []byte) (map[*person]string, error) {
	t, err := openTable(b)
	if err != nil {
		return nil, err
	}
	rows, err := t.rows("NameTableData", 104)
	if err != nil {
		return nil, err
	}
	names := map[*person]string{}
	for _, r := range rows {
		for _, p := range people {
			if le.Uint64(r) == p.id {
				names[p] = t.at(r, 8)
			}
		}
	}
	return names, nil
}

// The only scene in the game that uses Loewe's ID, near the end of the story.
const sceneOfLoewe = "scena/mp2071_03.dat"

// buildStory makes the two scripts that decide who is around.
func buildStory(files map[string][]byte, from *archive, dir string, wanted []string, sequel bool, w listTexts, names map[*person]string) error {
	system, err := from.script(dir + "scena/system.dat")
	if err != nil {
		return err
	}
	// DebugProc runs at the end of every map load and is empty, so nothing is lost by using it.
	if err := onlyReturns(system, "DebugProc"); err != nil {
		return err
	}
	hook, err := joinScript(wanted, sequel)
	if err != nil {
		return err
	}
	if hook, err = w.say(hook, names); err != nil {
		return err
	}
	for _, f := range [][2]string{{menuClosed, menuClosedOfGame}, {leaderChanged, leaderChangedOfGame}} {
		if i := system.find(f[0]); i < 0 || system.funcs[i].args != 1 {
			return errUnknownGame
		}
		if err := system.rename(f[0], f[1]); err != nil {
			return err
		}
	}
	if files[dir+"scena/system.dat"], err = link(system, hook); err != nil {
		return err
	}

	// Its Loewe wears other clothes, and must not be the one in the party.
	scene, err := from.script(dir + sceneOfLoewe)
	if err != nil {
		return err
	}
	b, n, err := scene.renumber(func(next op, v int) int {
		if v == int(loewe.id) && (next.kind == opCall || next.kind == opNamed || next.kind == opSystem) {
			return storyID // the first thing given to a command is who it is about
		}
		return v
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return errUnknownGame
	}
	files[dir+sceneOfLoewe] = b
	return nil
}

// joinScript is the script that lets them join and leave, with who is wanted in it.
func joinScript(wanted []string, sequel bool) (*script, error) {
	b, n, err := own("party").renumber(func(_ op, v int) int {
		if v == 90002 {
			if sequel {
				return 1
			}
			return 0
		}
		for _, p := range people {
			if v == 90000+int(p.id) {
				if slices.Contains(wanted, p.key) {
					return 1
				}
				return 0
			}
		}
		return v
	})
	if err != nil {
		return nil, err
	}
	if n != len(people)+1 {
		return nil, errFormat
	}
	return openScript(b)
}

func onlyReturns(s *script, name string) error {
	i := s.find(name)
	if i < 0 {
		return errUnknownGame
	}
	ops, err := s.ops(i)
	if err != nil {
		return err
	}
	for _, o := range ops {
		if o.kind != opLine && o.kind != opPush && o.kind != opPop && o.code != 13 && o.code != 10 {
			return errUnknownGame
		}
	}
	return nil
}

// crafts lists the name of every craft in a script for fights, by the action it plays.
func crafts(s *script) (map[string]string, error) {
	i := s.find("SkillTable")
	if i < 0 {
		return nil, errUnknownGame
	}
	calls, err := s.callsOf(s.funcs[i])
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, c := range calls {
		// btl_ai_skill(id, ..., action, name, description)
		if c.fn < 0 || s.funcs[c.fn].name != "btl_ai_skill" || len(c.args) < 35 || !isText(c.args[33][0]) || !isText(c.args[34][0]) {
			continue
		}
		out[fmt.Sprint(s.value(c.args[0][0]), " ", s.text(c.args[33][0]))] = s.text(c.args[34][0])
	}
	return out, nil
}

// craftNames returns the names of his crafts in the player's language, from the script of the
// fight against him.
func (p *person) craftNames(from *archive, dir string) (map[string]string, error) {
	s, err := from.script(dir + "ai/ai_" + p.boss + ".dat")
	if err != nil {
		return nil, err
	}
	return crafts(s)
}

// nameCrafts gives the crafts in a script of this app the names they have in the player's language.
func nameCrafts(mine *script, names map[string]string) ([]byte, error) {
	own, err := crafts(mine)
	if err != nil {
		return nil, err
	}
	swap := map[string]string{}
	for k, n := range own {
		if names[k] == "" {
			return nil, errUnknownGame
		}
		swap[n] = names[k]
	}
	return mine.retext(func(s string) string {
		if n, ok := swap[s]; ok {
			return n
		}
		return s
	})
}

// readMark reads the note in an archive. ok is false if this app didn't make it.
func readMark(path string) (m mark, ok bool, err error) {
	a, err := openArchive(path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, false, err
	} else if err != nil {
		return m, false, nil
	}
	defer a.close()
	if _, there := a.files[modMark]; !there {
		return m, false, nil
	}
	b, err := a.read(modMark)
	if err != nil || json.Unmarshal(b, &m) != nil || m.App != appName && m.App != firstName {
		return m, false, nil
	}
	if m.App == firstName && !m.Leaving {
		m.People = []string{loewe.key}
	}
	return m, true, nil
}

// writeFile replaces a file in one step, so the game never sees half of it.
func writeFile(path string, b []byte) error {
	t := path + ".new"
	defer os.Remove(t)
	f, err := os.Create(t)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if back, err := os.ReadFile(t); err != nil || !bytes.Equal(back, b) {
		return errors.New("the file could not be written correctly")
	}
	return os.Rename(t, path)
}
