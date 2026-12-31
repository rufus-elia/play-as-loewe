package main

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// The tests build a tiny game of their own: tables and scripts with just the parts the app
// looks at. Set PLAYASLOEWE_GAME to a copy of the real folder to check that too.

// testScript makes a script whose functions do nothing. Their numbers of arguments are given.
func testScript(funcs map[string]int) []byte {
	names := make([]string, 0, len(funcs))
	for n := range funcs {
		names = append(names, n)
	}
	sort.Strings(names)
	type fn struct{ code, name uint32 }
	b := make([]byte, scpHead)
	var list []fn
	for _, n := range names {
		f := fn{code: uint32(len(b))}
		b = append(b, 38, 1, 0) // line 1
		if funcs[n] > 0 {
			b = append(b, 1, byte(4*funcs[n]))
		}
		b = append(b, 0, 4, 0, 0, 0, 0, 10, 0, 13) // return nothing
		f.name = textVal(uint32(len(b)))
		b = append(append(b, n...), 0)
		list = append(list, f)
	}
	types := uint32(len(b))
	for i := 0; i < 16; i++ {
		b = le.AppendUint32(b, 1|8) // a value that can be left out
	}
	at := len(b)
	for i, n := range names {
		b = le.AppendUint32(b, list[i].code)
		b = append(b, byte(funcs[n]), 0, 0, 0)
		for _, v := range []uint32{0, types, 0, 0, nameHash(n), list[i].name} {
			b = le.AppendUint32(b, v)
		}
	}
	copy(b, "#scp")
	le.PutUint32(b[4:], uint32(at))
	le.PutUint32(b[8:], uint32(len(names)))
	le.PutUint32(b[12:], uint32(len(b)))
	return b
}

type block struct {
	name string
	size int
	rows [][]byte
}

func makeTable(blocks ...block) []byte {
	b := make([]byte, 8+80*len(blocks))
	copy(b, "#TBL")
	le.PutUint32(b[4:], uint32(len(blocks)))
	for i, k := range blocks {
		h := b[8+80*i:]
		copy(h, k.name)
		le.PutUint32(h[64:], crc32.ChecksumIEEE([]byte(k.name)))
		le.PutUint32(h[68:], uint32(len(b)))
		le.PutUint32(h[72:], uint32(k.size))
		le.PutUint32(h[76:], uint32(len(k.rows)))
		for _, r := range k.rows {
			b = append(b, r...)
		}
	}
	return b
}

// row makes a table row out of numbers. putTexts adds texts to it.
func row(size int, vals map[int]uint32) []byte {
	r := make([]byte, size)
	for o, v := range vals {
		le.PutUint32(r[o:], v)
	}
	return r
}

type textRow struct {
	at, field int
	s         string
}

func putTexts(b []byte, list []textRow) []byte {
	for _, t := range list {
		le.PutUint64(b[t.at+t.field:], uint64(len(b)))
		b = append(append(b, t.s...), 0)
	}
	return b
}

func blockAt(b []byte, i int) int { return int(le.Uint32(b[8+80*i+68:])) }

func testTables(dir string) map[string][]byte {
	called := [][]byte{row(104, map[int]uint32{0: 1, 56: 2}), row(104, map[int]uint32{0: 117}), row(104, map[int]uint32{0: 118}), row(104, map[int]uint32{0: 108})}
	for id := range uint32(6) { // the others of the game's own party
		called = append(called, row(104, map[int]uint32{0: 2 + id}))
	}
	names := makeTable(block{"NameTableData", 104, called})
	r := blockAt(names, 0) + 104
	names = putTexts(names, []textRow{{r, 8, "Loewe" + dir}, {r, 16, "chr0118"}, {r, 32, "chr0118"}, {r, 64, "npc"},
		{r + 208, 8, "Colonel Richard"}, {r + 208, 16, "chr0108"}, {r + 208, 32, "chr0108"}, {r + 208, 64, "npc"}})
	names = putTexts(names, []textRow{{r - 104, 8, "Joshua"}, {r + 312, 8, "Scherazard"}, {r + 416, 8, "Olivier"}, {r + 520, 8, "Kloe"}, {r + 624, 8, "Agate"}, {r + 728, 8, "Tita"}, {r + 832, 8, "Zin"}})

	stats := makeTable(block{"StatusParam", 416, [][]byte{row(416, map[int]uint32{0x48: 59005, 0xE4: 220}), row(416, map[int]uint32{0x10: 1, 0x48: 59033}), row(416, map[int]uint32{0x10: 1, 0x48: 7742})}})
	r = blockAt(stats, 0)
	stats = putTexts(stats, []textRow{{r, 0, "chr0005p"}, {r, 8, "EMD"}, {r, 0x40, "c0005"},
		{r + 416, 0, loewe.boss}, {r + 416, 0x18, loewe.body}, {r + 416, 0x20, "chr0118_face"}, {r + 416, 0x40, "c0118_c11"},
		{r + 832, 0, richard.boss}, {r + 832, 0x18, "chr0108"}, {r + 832, 0x20, "chr0108_face"}, {r + 832, 0x40, "c0108"}})

	camp := makeTable(block{"ChrDataParam", 64, [][]byte{row(64, map[int]uint32{0: 0}), row(64, map[int]uint32{0: 1})}}, block{"Other", 8, [][]byte{row(8, nil)}})
	var slots [][]byte
	for _, id := range []uint32{1, 4} { // Kloe has one line, and two slots that take only water
		for i := 0; i < 6; i++ {
			s := row(28, map[int]uint32{0: id, 8: uint32(50 + 10*i)})
			switch {
			case i == 0:
				s[4] = 0xFF
			case id == 1 && i > 3:
				s[4] = 1
			case id == 4 && i%3 == 1:
				s[6] = 2
			}
			slots = append(slots, s)
		}
	}
	quartz := makeTable(block{"OrbmentSlotParam", 28, slots})
	covers := makeTable(block{"CostumeParam", 56, [][]byte{row(56, map[int]uint32{0: 1, 4: 2530}), row(56, map[int]uint32{0: 3 << 16}), row(56, map[int]uint32{0: 1 | 3<<16}), row(56, map[int]uint32{0: 0xFFFF | 3<<16, 4: 4450})}})
	covers = putTexts(covers, []textRow{{blockAt(covers, 0) + 2*56, 16, "orbment_cover_BR002"}})

	skills := makeTable(block{"SkillParam", 176, [][]byte{row(176, map[int]uint32{0: 62 | 1<<16, 16: 1}), row(176, map[int]uint32{0: 62 | 5<<16, 16: 1, 48: 12, 52: 100}),
		row(176, map[int]uint32{0: 2500 | 5<<16, 16: 2, 48: 13, 64: 14, 112: 3}), row(176, map[int]uint32{0: 2501 | 5<<16, 16: 2})}},
		block{"SkillPowerIcon", 16, [][]byte{row(16, map[int]uint32{0: 200, 4: 279}), row(16, map[int]uint32{0: 80, 4: 285}), row(16, map[int]uint32{0: 350, 4: 273}), row(16, map[int]uint32{0: 225, 4: 278})}})
	r = blockAt(skills, 0)
	skills = putTexts(skills, []textRow{{r + 176, 8, "BE"}, {r + 176, 144, "AniBtlAttack"}, {r + 176, 152, "Attack"}, {r + 2*176, 8, "BSC"}, {r + 2*176, 144, "AniBtlCraft01"}, {r + 2*176, 160, ""}})

	items := makeTable(block{"ItemTableData", 232, [][]byte{row(232, map[int]uint32{0: 570, 4: 1, 0x18: 11 | 8<<8, 0x88: 395, 0x90: 245, 0xA4: 15, 0xAC: 10, 0xB8: 99, 0xBC: 50000}), row(232, map[int]uint32{0: 1116}), row(232, map[int]uint32{0: 223, 4: 0xFFFF, 0x18: 0x50C02, 0xB8: 1, 0xDC: 42})}}, block{"Other", 8, [][]byte{row(8, nil)}})
	r = blockAt(items, 0)
	items = putTexts(items, []textRow{{r, 8, ""}, {r, 0x10, "DL"}, {r, 0xC8, "Dual Plovers"}, {r, 0xD0, "Two swords."},
		{r + 2*232, 8, "M"}, {r + 2*232, 0x10, ""}, {r + 2*232, 0xC0, "system.UsePortraitItem"}, {r + 2*232, 0xC8, "Dorothy's Photo"}, {r + 2*232, 0xD0, "A photo."}})

	calls := makeTable(block{"BTLVoiceTable", 88, [][]byte{row(88, map[int]uint32{0: 59035, 4: 65535, 12: 22, 48: 1, 56: 1, 80: 1}), row(88, map[int]uint32{0: 59035, 4: 65535, 12: 40, 48: 1, 56: 1, 80: 1}), row(88, map[int]uint32{0: 59035, 4: 65535, 12: 15, 48: 1, 56: 1, 80: 1}),
		row(88, map[int]uint32{0: 59035, 4: 65535, 12: 16, 48: 1, 56: 1, 80: 1}), row(88, map[int]uint32{0: 59033, 4: 65535, 12: 22, 48: 1, 56: 1, 80: 1})}})
	var levels [][]byte
	for _, id := range []uint32{0, joshua} {
		for i := range uint32(7) {
			levels = append(levels, row(12, map[int]uint32{0: id | (i+1)<<16, 4: 500 * i * i, 8: i + 1}))
		}
	}
	var abilities [][]byte
	for i := range uint32(8) {
		abilities = append(abilities, row(64, map[int]uint32{0: i}))
	}
	support := makeTable(block{"SupportAbilityParam", 64, abilities}, block{"SupportLevelData", 12, levels})
	var states [][]byte
	for i := range uint32(8) {
		states = append(states, row(104, map[int]uint32{0: i, 4: 1004, 8: 10 + i, 12: 1008, 16: 5}))
	}
	overdrive := makeTable(block{"OverDriveEffect", 104, states})
	r = blockAt(overdrive, 0)
	for i := range states {
		overdrive = putTexts(overdrive, []textRow{{r + 104*i, 48, "Debuff Immunity"}, {r + 104*i, 72, "STR " + string(rune('0'+i))}, {r + 104*i, 96, "Brave Heart"}})
	}
	return map[string][]byte{dir + "t_condition_info.tbl": overdrive, dir + "t_support_ability.tbl": support, dir + "t_btl_voice.tbl": calls, dir + "t_name.tbl": names, dir + "t_status.tbl": stats, dir + "t_chrdata.tbl": camp, dir + "t_orbment.tbl": quartz, dir + "t_costume.tbl": covers, dir + "t_skill.tbl": skills, dir + "t_item.tbl": items}
}

// called lists the functions a script needs in others, with the most arguments it passes.
func called(t *testing.T, s *script) map[string]map[string]int {
	out := map[string]map[string]int{}
	for i := range s.funcs {
		ops, err := s.ops(i)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range ops {
			if o.kind == opNamed {
				m, n, c := s.text(le.Uint32(s.b[o.at+1:])), s.text(le.Uint32(s.b[o.at+5:])), int(s.b[o.at+9])
				if m == "" {
					m = "this"
				}
				if out[m] == nil {
					out[m] = map[string]int{}
				}
				out[m][n] = max(out[m][n], c)
			}
		}
	}
	return out
}

func testScripts(t *testing.T, dir string) map[string][]byte {
	files := map[string][]byte{
		dir + "scena/system.dat":              testScript(map[string]int{"DebugProc": 0, "OnMapReinit": 0, "OnCampMenuClose": 1, "OnLeaderChanged": 1, "OnEventBegin": 2, "OnEventEnd1": 1}),
		dir + "ani/something_the_mod_ignores": []byte("x"),
		dir + "battle/btlsys.dat":             testScript(map[string]int{"BattleTurnEnd": 0, "BattleDead": 1, "BattlePreEnd": 0, "BattleInit": 0}),
	}
	shared := map[string]map[string]int{"common": {}, "btlcom": {}, "btlsupport": {}, "sound_ani": {}}
	for _, p := range people {
		moves := own(p.part)
		need := called(t, moves)
		for _, f := range moves.funcs { // his new actions are not in the game
			delete(need["this"], f.name)
		}
		for m := range shared {
			for n, c := range need[m] {
				shared[m][n] = max(shared[m][n], c)
			}
		}
		if p.guest { // nothing of him is
			continue
		}
		need["this"]["AniFieldAttack"] = 1 // this one is, but empty
		files[dir+"ani/"+p.base+".dat"] = testScript(need["this"])
		b, err := os.ReadFile("testdata/" + map[*person]string{&loewe: "boss", &richard: "boss_richard"}[p] + ".dat")
		if err != nil {
			t.Fatal(err)
		}
		fight, err := openScript(b)
		if err != nil {
			t.Fatal(err)
		}
		if files[dir+"ai/ai_"+p.boss+".dat"], err = fight.retext(func(s string) string {
			if strings.HasPrefix(s, "Ani") || len(s) < 6 {
				return s
			}
			return s + dir
		}); err != nil {
			t.Fatal(err)
		}
	}
	for m, n := range shared {
		files[dir+"ani/"+m+".dat"] = testScript(n)
	}
	b, err := os.ReadFile("testdata/scene.dat")
	if err != nil {
		t.Fatal(err)
	}
	files[dir+sceneOfLoewe] = b
	return files
}

// testGame writes a tiny game in two languages, and returns the folder with its archives.
func testGame(t *testing.T) string {
	pac := filepath.Join(t.TempDir(), "pac", "steam")
	if err := os.MkdirAll(pac, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, l := range []string{"_en", "_de"} {
		put(t, filepath.Join(pac, "table"+l+".pac"), packArchive(testTables("table"+l+"/")))
		put(t, filepath.Join(pac, "script"+l+".pac"), packArchive(testScripts(t, "script"+l+"/")))
	}
	return pac
}

func put(t *testing.T, path string, b []byte) {
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func change(t *testing.T, pac, name string, fn func(map[string][]byte)) {
	path := filepath.Join(pac, name)
	a, err := openArchive(path)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for n := range a.files {
		if files[n], err = a.read(n); err != nil {
			t.Fatal(err)
		}
	}
	a.close()
	fn(files)
	put(t, path, packArchive(files))
}

func TestArchive(t *testing.T) {
	files := map[string][]byte{"b/two": []byte("22"), "a/one": []byte("1"), "c": {}}
	path := filepath.Join(t.TempDir(), "x.pac")
	put(t, path, packArchive(files))
	a, err := openArchive(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.close()
	if len(a.files) != 3 {
		t.Fatal(a.files)
	}
	for n, want := range files {
		if b, err := a.read(n); err != nil || !bytes.Equal(b, want) {
			t.Errorf("%s: %q %v", n, b, err)
		}
	}
	if _, err := a.read("nope"); err == nil {
		t.Error("read a file that isn't there")
	}
	// The game looks files up by halving, so they have to be in the order of their hashes.
	b := packArchive(files)
	for i := 1; i < 3; i++ {
		if le.Uint64(b[16+32*i:]) <= le.Uint64(b[16+32*(i-1):]) {
			t.Error("not sorted")
		}
	}
	for _, bad := range [][]byte{nil, []byte("FPAC"), b[:40], append([]byte("XPAC"), b[4:]...)} {
		put(t, path, bad)
		if _, err := openArchive(path); err == nil {
			t.Error("opened a broken archive")
		}
	}
}

func TestBuild(t *testing.T) {
	pac := testGame(t)
	for _, wanted := range [][]string{{"loewe", "richard"}, {"loewe"}, {"richard"}, {}} {
		b, err := buildMod(pac, wanted, nil, games{}, false)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "mod.pac")
		put(t, path, b)
		a, err := openArchive(path)
		if err != nil {
			t.Fatal(err)
		}
		defer a.close()
		if len(a.files) != 2*(14+2+3+4+3+2+3+2)+8+1 {
			t.Errorf("%d files", len(a.files))
		}
		// The size of each picture has to be the one the menus expect.
		for _, p := range people {
			for n, size := range map[string][2]uint32{"st_": {2048, 2048}, "fc_": {256, 256}, "avf": {256, 256}, "sn_": {1024, 256}} {
				p, err := a.read("asset/dx11/image/" + n + p.icon + ".dds")
				if err != nil || len(p) != int(148+size[0]*size[1]) || string(p[:4]) != "DDS " || string(p[84:88]) != "DX10" ||
					le.Uint32(p[16:]) != size[0] || le.Uint32(p[12:]) != size[1] || le.Uint32(p[128:]) != 98 { // BC7
					t.Error(n, len(p), err)
				}
			}
		}
		if m, ok, err := readMark(path); !ok || err != nil || !slices.Equal(m.People, wanted) {
			t.Error(m, ok, err)
		}
		if again, _ := buildMod(pac, wanted, nil, games{}, false); !bytes.Equal(again, b) {
			t.Error("building twice gives different files")
		}
		for _, l := range []string{"_en", "_de"} {
			checkBuilt(t, a, "table"+l+"/", "script"+l+"/", wanted, false)
		}
	}
}

// Pictures of the player's own count if they have the right format. Everything else is left out.
func TestOwnPortraits(t *testing.T) {
	pac := testGame(t)
	dir := t.TempDir()
	portraits = dir
	defer func() { portraits = "" }()
	usual, err := buildMod(pac, []string{"loewe"}, nil, games{}, false)
	if err != nil {
		t.Fatal(err)
	}
	like := picture("faces")
	mine := append(bytes.Clone(like[:148]), bytes.Repeat([]byte{7}, len(like)-148)...)
	other := bytes.Clone(mine)
	other[128] = 71 // another format
	for name, c := range map[string]struct {
		b    []byte
		used bool
	}{"right": {mine, true}, "short": {mine[:len(mine)-1], false}, "large": {picture("sword"), false}, "format": {other, false}, "empty": {nil, false}} {
		put(t, filepath.Join(dir, "fc_c0118_c11.dds"), c.b)
		put(t, filepath.Join(dir, "something else.txt"), []byte("hello"))
		b, err := buildMod(pac, []string{"loewe"}, nil, games{}, false)
		if err != nil {
			t.Fatal(name, err)
		}
		path := filepath.Join(t.TempDir(), "mod.pac")
		put(t, path, b)
		a, err := openArchive(path)
		if err != nil {
			t.Fatal(name, err)
		}
		got, _ := a.read("asset/dx11/image/fc_c0118_c11.dds")
		richard, _ := a.read("asset/dx11/image/fc_c0108.dds")
		a.close()
		if bytes.Equal(got, mine) != c.used || !bytes.Equal(richard, picture("tachi_faces")) || bytes.Equal(b, usual) == c.used {
			t.Error(name)
		}
	}
}

func find(rows [][]byte, id uint64, field int) []byte {
	for _, r := range rows {
		if uint64(le.Uint16(r[field:])) == id {
			return r
		}
	}
	return nil
}

func checkBuilt(t *testing.T, a *archive, tables, scripts string, wanted []string, later bool) {
	open := func(file, block string, size, want int) (*table, [][]byte) {
		b, err := a.read(tables + file)
		if err != nil {
			t.Fatal(err)
		}
		tb, err := openTable(b)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := tb.rows(block, size)
		if err != nil || len(rows) != want {
			t.Fatal(file, len(rows), err)
		}
		return tb, rows
	}
	texts := func(tb *table, r []byte, fields ...int) string {
		var out []string
		for _, f := range fields {
			out = append(out, tb.at(r, f))
		}
		return strings.Join(out, ",")
	}
	look := "chr0118_c11"
	if later {
		look = "chr0118"
	}
	// Richard stands in for those who are only in the 2nd Chapter.
	type guest struct {
		model, face, icon string
		voice             uint32
		real              bool
	}
	standIn := guest{"chr0108", "chr0108_face", "c0108", 7742, false}
	walters, lucy, major, girl, thief, master, hermit := standIn, standIn, standIn, standIn, standIn, standIn, standIn
	if slices.Contains(wanted, "walter") {
		walters = guest{"chr0120", "chr0120_face", "c0120", 59055, true}
	}
	if slices.Contains(wanted, "luciola") {
		lucy = guest{"chr5122", "chr5122_face", "c5122", 59057, true}
	}
	if slices.Contains(wanted, "mueller") {
		major = guest{"chr0161", "chr0112_face", "c0112", 59060, true}
	}
	if slices.Contains(wanted, "renne") {
		girl = guest{"chr5121", "chr5121_face", "c5121", 59056, true}
	}
	if slices.Contains(wanted, "bleublanc") {
		thief = guest{"chr0123", "chr0123_face", "c0123", 59054, true}
	}
	if slices.Contains(wanted, "shizuna") {
		master = guest{"chr5117_c10", "chr5117_face", "c5117_c10", 59061, true}
	}
	if slices.Contains(wanted, "yun") {
		hermit = guest{"chr0129", "chr0129_face", "c0129", 59062, true}
	}
	names, rows := open("t_name.tbl", "NameTableData", 104, 10+12)
	is := map[uint64]string{
		117:              "Loewe" + tables + "," + look + ",chr0118p,chr0118p",
		loewe.doubleID:   "Loewe" + tables + "," + look + ",chr0118p,chr0118p_e01", // his double has the same row, but its own stats and no place in the save
		storyID:          "Loewe" + tables + ",chr0118,chr0118,npc",                // and the story keeps the one it knows
		108:              "Colonel Richard,chr0108,chr0108,npc",
		158:              "Richard,chr0108,chr0108p,chr0108p",
		159:              "Walter," + walters.model + ",chr0120p,chr0120p",
		160:              "Luciola," + lucy.model + ",chr5122p,chr5122p",
		161:              "Mueller," + major.model + ",chr0112p,chr0112p",
		162:              "Renne," + girl.model + ",chr5121p,chr5121p",
		luciola.doubleID: "Luciola," + lucy.model + ",chr5122p,chr5122p_e01",

		163:                "Bleublanc," + thief.model + ",chr0123p,chr0123p",
		bleublanc.doubleID: "Bleublanc," + thief.model + ",chr0123p,chr0123p_e01",

		164: "Shizuna," + master.model + ",chr5117p,chr5117p",
		165: "Yun," + hermit.model + ",chr0129p,chr0129p",
	}
	for id, want := range is {
		r := find(rows, id, 0)
		slot := map[uint64]uint64{117: 25, 158: 26, 159: 27, 160: 28, 161: 29, 162: 30, 163: 31, 164: 32, 165: 33}[id]
		if r == nil || texts(names, r, 8, 16, 32, 64) != want || le.Uint64(r[56:]) != slot {
			t.Error(id, r, want)
		}
	}
	for id, g := range map[uint64]guest{159: walters, 160: lucy, 161: major, 162: girl, 163: thief, 164: master, 165: hermit} {
		if r := find(rows, id, 0); g.real && names.at(r, 24) != g.face {
			t.Error("face", id, names.at(r, 24))
		}
	}
	stats, rows := open("t_status.tbl", "StatusParam", 416, 3+12)
	for i, want := range []string{"chr0118p,EMD,chr0118_face,chr0118p,c0118_c11,Loewe" + tables, "", "chr0108p,EMD,chr0108_face,chr0108p,c0108,Richard", "chr0120p,EMD," + walters.face + ",chr0120p," + walters.icon + ",Walter",
		"chr5122p,EMD," + lucy.face + ",chr5122p," + lucy.icon + ",Luciola", "",
		"chr0112p,EMD," + major.face + ",chr0112p," + major.icon + ",Mueller", "chr5121p,EMD," + girl.face + ",chr5121p," + girl.icon + ",Renne",
		"chr0123p,EMD," + thief.face + ",chr0123p," + thief.icon + ",Bleublanc", "",
		"chr5117p,EMD," + master.face + ",chr5117p," + master.icon + ",Shizuna", "chr0129p,EMD," + hermit.face + ",chr0129p," + hermit.icon + ",Yun"} {
		r := rows[3+i]
		if want == "" { // a double
			want = "chr0118p_e01,M," + look + ",chr0118p,chr0118p_e01,Loewe" + tables
			if i > 1 {
				want = "chr5122p_e01,M," + lucy.model + ",chr5122p,chr5122p_e01,Luciola"
			}
			if i > 5 {
				want = "chr0123p_e01,M," + thief.model + ",chr0123p,chr0123p_e01,Bleublanc"
			}
			if got := texts(stats, r, 0, 8, 0x18, 0x30, 0x38, 0x190); got != want || r[0x10] != 0 {
				t.Error("double", got, want)
			}
			continue
		}
		if texts(stats, r, 0, 8, 0x20, 0x38, 0x40, 0x190) != want || le.Uint32(r[0x48:]) != []uint32{59033, 0, 7742, walters.voice, lucy.voice, 0, major.voice, girl.voice, thief.voice, 0, master.voice, hermit.voice}[i] || le.Uint32(r[0xE4:]) != []uint32{230, 0, 225, 245, 205, 0, 250, 200, 215, 0, 215, 215}[i] || r[0x10] != 0 {
			t.Error("stats", i, r)
		}
	}
	_, camp := open("t_chrdata.tbl", "ChrDataParam", 64, 2+9)
	_, quartz := open("t_orbment.tbl", "OrbmentSlotParam", 28, 12+54)
	covers, cover := open("t_costume.tbl", "CostumeParam", 56, 4+9)
	items, swords := open("t_item.tbl", "ItemTableData", 232, 3+9+1)
	for k, p := range people {
		if le.Uint64(camp[2+k])&0xFFFF != p.id {
			t.Error("menu row")
		}
		for i, r := range quartz[12+6*k:][:6] {
			if uint64(le.Uint32(r)) != p.id || (r[4] == 0xFF) != (i == 0) || i > 0 && r[4] != 0 || r[6] != 0 || le.Uint16(r[8:]) != uint16(50+10*i) {
				t.Error("slot", i, r)
			}
		}
		if r := cover[4+k]; le.Uint32(r) != uint32(p.id)|3<<16 || le.Uint32(r[4:]) != 0 || covers.at(r, 16) != "orbment_cover_BR002" {
			t.Error("cover", r)
		}
		r := swords[3+k]
		if le.Uint32(r) != p.sword || uint64(le.Uint16(r[4:])) != p.id || r[0x18] != 11 || le.Uint32(r[0x88:]) != 395 || le.Uint32(r[0x90:]) != 245 || le.Uint32(r[0xA4:]) != 15 || le.Uint32(r[0xAC:]) != 10 ||
			le.Uint32(r[0xB8:]) != 1 || le.Uint32(r[0xBC:]) != 0 || items.at(r, 0x10) != "" || items.at(r, 0xC8) == "Dual Plovers" || !strings.Contains(items.at(r, 0xD0), p.name) {
			t.Error("sword", r, items.at(r, 0x10), items.at(r, 0xC8), items.at(r, 0xD0))
		}
	}
	skills, rows := open("t_skill.tbl", "SkillParam", 176, 4+9+5+6+6+8+4+8+12+5)
	checkCrafts(t, &loewe, later, skills, rows[4:13], scripts, []uint16{278, 279, 321, 0, 273, 285, 273})
	checkCrafts(t, &richard, false, skills, rows[13:18], scripts, []uint16{285, 278, 278, 273})
	checkCrafts(t, &walter, walters.real, skills, rows[18:24], scripts, []uint16{278, 285, 279, 278, 273})
	checkCrafts(t, &luciola, lucy.real, skills, rows[24:30], scripts, []uint16{0, 279, 278, 321, 273})
	checkCrafts(t, &mueller, major.real, skills, rows[30:38], scripts, []uint16{285, 279, 285, 278, 273})
	checkCrafts(t, &renne, girl.real, skills, rows[38:42], scripts, []uint16{279, 278, 273})
	checkCrafts(t, &bleublanc, thief.real, skills, rows[42:50], scripts, []uint16{279, 0, 285, 321, 321, 285, 273})
	checkCrafts(t, &shizuna, master.real, skills, rows[50:62], scripts, []uint16{285, 285, 279, 278, 0, 273, 285, 279, 278, 273, 273})
	checkCrafts(t, &yun, hermit.real, skills, rows[62:], scripts, []uint16{285, 285, 279, 273})

	script := func(n string) *script {
		s, err := a.script(scripts + n)
		if err != nil {
			t.Fatal(n, err)
		}
		return s
	}
	system := script("scena/system.dat")
	if system.find("ComeAlong") < 0 || system.find("OnMapReinit") < 0 {
		t.Error("wrong hook")
	}
	for f, k := range map[string]string{"LoeweWanted": "loewe", "RichardWanted": "richard", "WalterWanted": "walter", "LuciolaWanted": "luciola", "MuellerWanted": "mueller", "RenneWanted": "renne", "BleublancWanted": "bleublanc", "ShizunaWanted": "shizuna", "YunWanted": "yun"} {
		d, err := system.describe(system.find(f))
		want := " 0\n"
		if slices.Contains(wanted, k) {
			want = " 1\n"
		}
		if err != nil || !strings.Contains(d, want) || strings.Contains(d, "90") {
			t.Error(f, d, err)
		}
	}
	if d, err := system.describe(system.find("LoeweIsLater")); err != nil || strings.Contains(d, " 1\n") != later || strings.Contains(d, "90") {
		t.Error(d, err)
	}
	if err := onlyReturns(system, "DebugProc"); err == nil {
		t.Error("the hook does nothing")
	}
	// The Party List: the item, the game's own function under its new name, and the texts.
	lang := strings.TrimSuffix(strings.TrimPrefix(scripts, "script"), "/")
	list := swords[3+len(people)]
	if le.Uint32(list) != listItem || list[0x18] != 2 || le.Uint32(list[0xB8:]) != 1 || le.Uint32(list[0xBC:]) != 0 || items.at(list, 8) != "M" || items.at(list, 0xC0) != listCall ||
		items.at(list, 0xC8) != partyList[lang].name || items.at(list, 0xD0) != partyList[lang].help {
		t.Error("the list", list)
	}
	if i, j := system.find(menuClosed), system.find(menuClosedOfGame); i < 0 || j < 0 || j > i || system.funcs[j].args != 1 || system.funcs[i].args != 1 {
		t.Error("closing the menu", i, j)
	} else if d, _ := system.describe(i); !strings.Contains(d, menuClosedOfGame) || !strings.Contains(d, "system.ChooseParty") {
		t.Error("closing the menu", d)
	}
	// Story scenes: the party is as the story knows it, and the game's own functions still run.
	for _, f := range [][3]string{{sceneBegins, sceneBeginsOfGame, "ForTheStory"}, {sceneEnds, sceneEndsOfGame, "Gather"}} {
		i, j := system.find(f[0]), system.find(f[1])
		if i < 0 || j < 0 || j > i || system.funcs[i].args != system.funcs[j].args {
			t.Error("scenes", f, i, j)
		} else if d, _ := system.describe(i); !strings.Contains(d, "system."+f[1]) || !strings.Contains(d, f[2]) || !strings.Contains(d, "default") {
			t.Error("scenes", f, d)
		}
	}
	// Someone else takes the lead: the game's own function still runs, and nobody talks on.
	if i, j := system.find(leaderChanged), system.find(leaderChangedOfGame); i < 0 || j < 0 || j > i || system.funcs[j].args != 1 || system.funcs[i].args != 1 {
		t.Error("another leader", i, j)
	} else if d, _ := system.describe(i); !strings.Contains(d, leaderChangedOfGame) || strings.Count(d, " BeQuiet\n") != len(people) {
		t.Error("another leader", d)
	} else {
		for _, p := range people {
			if !strings.Contains(d, fmt.Sprint(" ", p.id, "\n")) {
				t.Error(p.key, "talks on:", d)
			}
		}
	}
	pick, err := system.describe(system.find("PickPeople"))
	if err != nil {
		t.Error(err)
	}
	said := []string{partyList[lang].says["TEXT_CHOOSE"], partyList[lang].says["TEXT_DONE"], "Loewe" + strings.Replace(scripts, "script", "table", 1), "Richard" + partyList[lang].in}
	for _, w := range said {
		if !strings.Contains(pick, w) {
			t.Errorf("no %q in the list: %s", w, pick)
		}
	}
	for _, p := range people {
		if c, err := crafts(script("ai/ai_" + p.part + ".dat")); err != nil || len(c) != 0 { // the menu would show them twice
			t.Error("crafts", c, err)
		}
		if s := script("ani/" + p.part + ".dat"); s.find("AniBtlItem") < 0 || s.find("AniFieldAttack") < 0 || p != &mueller && p != &shizuna && s.find("AniFieldAttack") >= len(s.funcs)-70 { // these two have their own from the game they are from
			t.Error("his actions")
		}
	}
	if c, err := crafts(script("ai/ai_chr0118p_e01.dat")); err != nil || c["1002 AniBtlCraft01"] != "Smashing Sword"+scripts || c["1004 AniBtlCraft03"] != "Zero Storm"+scripts || len(c) != 2 {
		t.Error("crafts of his double", c, err)
	}
	// Only the Loewe of the scene changes, and not the frame with the same number.
	scene := script(sceneOfLoewe)
	d, err := scene.describe(scene.find("Scene"))
	if err != nil || strings.Count(d, " 157") != 2*4 || strings.Count(d, " 117") != 2 {
		t.Error("scene", d, err)
	}
}

func checkCrafts(t *testing.T, p *person, later bool, skills *table, rows [][]byte, scripts string, letters []uint16) {
	if r := rows[0]; le.Uint32(r) != 62|uint32(p.id)<<16 || skills.at(r, 144) != "AniBtlAttack" || le.Uint32(r[52:]) != 100 || le.Uint32(r[128:]) != math.Float32bits(100) || le.Uint16(r[134:]) != 100 || le.Uint16(r[136:]) != 0 {
		t.Error("normal attack", r)
	}
	ids := map[uint16]bool{}
	first := rows[1:]
	if p == &loewe { // the second hit comes right after the first, and has everything else from it
		second := rows[7]
		first = slices.Concat(rows[1:7], rows[8:])
		if a := rows[6]; !bytes.Equal(second[:16], a[:16]) || second[16] != 9 || !bytes.Equal(second[24:48], a[24:48]) || le.Uint32(second[48:]) != 12 || le.Uint32(second[52:]) != 150 || le.Uint32(second[64:]) != 86 ||
			le.Uint16(second[136:]) != 0 || skills.at(second, 144) != "AniBtlChain1" || !strings.HasPrefix(skills.at(second, 152), "└ Regulus Raid") {
			t.Error("second hit", second)
		}
	}
	if p == &mueller { // two of his crafts do something to himself too
		first = [][]byte{rows[1], rows[3], rows[5], rows[6], rows[7]}
		for k, up := range [][2]uint32{{80, 81}, {83, 84}} {
			a, second := rows[1+2*k], rows[2+2*k]
			if !bytes.Equal(second[:8], a[:8]) || skills.at(second, 8) != "BSCI" || second[16] != 9 || le.Uint32(second[32:]) != 257 || !bytes.Equal(second[36:48], make([]byte, 12)) || le.Uint32(second[48:]) != up[0] || le.Uint32(second[64:]) != up[1] ||
				le.Uint32(second[60:]) != 2 || !bytes.Equal(second[80:144], make([]byte, 64)) || !strings.HasPrefix(skills.at(second, 152), "└ ") {
				t.Error("what it does to himself", k, second)
			}
		}
	}
	for i, r := range first {
		c := p.crafts[1+i]
		id, level, name := le.Uint16(r), uint16(1), scripts
		if c.later != "" && !later {
			level, name = 200, c.later
		}
		order := i
		if normal, swaps := p.instead[id]; swaps { // it takes the place of another one for a while
			level = 200
			order = slices.IndexFunc(p.crafts, func(c craft) bool { return c.id == normal }) - 1
		}
		if ids[id] || id != c.id || uint64(le.Uint16(r[2:])) != p.id || r[16] != c.kind || le.Uint16(r[138:]) != level || int(le.Uint16(r[140:])) != order || le.Uint16(r[136:]) != c.cost ||
			skills.at(r, 8) != c.flags || skills.at(r, 144) != c.move || !strings.HasSuffix(skills.at(r, 152), name) || !strings.HasPrefix(skills.at(r, 168), "<C9>") {
			t.Error("craft", i, r, skills.at(r, 8), skills.at(r, 144), skills.at(r, 152), skills.at(r, 168))
		}
		for k := 0; k < 5; k++ { // nothing may be left of the craft it was made from
			var want [4]uint32
			if k < len(c.effects) {
				want = c.effects[k]
			}
			for j, v := range want {
				if le.Uint32(r[48+16*k+4*j:]) != v {
					t.Error("effect", i, k, r[48:128])
				}
			}
		}
		if le.Uint16(r[142:]) != letters[i] {
			t.Error("letter", i, le.Uint16(r[142:]), letters[i])
		}
		ids[id] = true
	}
}

// The game shows these in five languages, so each needs its own words.
func TestTexts(t *testing.T) {
	for _, p := range people {
		for _, l := range languages {
			w, ok := p.texts[l]
			if !ok || w.sword == "" || w.swordHelp == "" || w.overdrive == "" || len(w.crafts) != len(p.crafts)-1 {
				t.Error(p.key, l, w)
			}
			for _, s := range w.crafts {
				if s == "" || strings.ContainsAny(s, "<>") {
					t.Error(p.key, l, s)
				}
			}
		}
		if len(p.texts) != len(languages) {
			t.Error(len(p.texts))
		}
	}
}

// Anything unexpected in the game's files has to stop the app, not end up in the game.
func TestRefuses(t *testing.T) {
	word := func(name string, at int, v uint32) func(map[string][]byte) {
		return func(f map[string][]byte) { le.PutUint32(f[name][at:], v) }
	}
	nameRow := blockAt(testTables("")["t_name.tbl"], 0)
	photo := blockAt(testTables("")["t_item.tbl"], 0) + 2*232
	for what, c := range map[string]struct {
		pac string
		fn  func(map[string][]byte)
	}{
		"save slot 26 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 26)},
		"Richard is gone":        {"table_en.pac", word("table_en/t_name.tbl", nameRow+3*104, 9)},
		"save slot 27 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 27)},
		"Walter's ID is used":    {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 159)},
		"Walter's crafts exist":  {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12003|5<<16)},
		"save slot 28 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 28)},
		"Luciola's ID is used":   {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 160)},
		"Luciola's crafts exist": {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12204|5<<16)},
		"save slot 29 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 29)},
		"save slot 30 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 30)},
		"Mueller's ID is used":   {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 161)},
		"Renne's ID is used":     {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 162)},
		"Mueller's crafts exist": {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12304|5<<16)},
		"Renne's crafts exist":   {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12402|5<<16)},
		"save slot 31 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 31)},
		"Bleublanc's ID is used": {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 163)},
		"Bleublanc's crafts":     {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12506|5<<16)},
		"save slot 32 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 32)},
		"Shizuna's ID is used":   {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 164)},
		"Shizuna's crafts":       {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12611|5<<16)},
		"save slot 33 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 33)},
		"Yun's ID is used":       {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 165)},
		"Yun's crafts":           {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 12704|5<<16)},
		"his tachi exists":       {"table_en.pac", word("table_en/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+232, 959)},
		"her sword exists":       {"table_en.pac", word("table_en/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+232, 958)},
		"his cane exists":        {"table_en.pac", word("table_en/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+232, 957)},
		"her fans exist":         {"table_en.pac", word("table_en/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+232, 953)},
		"his gloves exist":       {"table_en.pac", word("table_en/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+232, 952)},
		"his new ID is used":     {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, 158)},
		"the story ID is used":   {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, storyID)},
		"no scene":               {"script_de.pac", func(f map[string][]byte) { delete(f, "script_de/"+sceneOfLoewe) }},
		"Loewe isn't in it":      {"script_de.pac", func(f map[string][]byte) { f["script_de/"+sceneOfLoewe] = testScript(map[string]int{"Scene": 0}) }},
		"save slot 25 used":      {"table_en.pac", word("table_en/t_name.tbl", nameRow+56, 25)},
		"he already has a slot":  {"table_en.pac", word("table_en/t_name.tbl", nameRow+104+56, 3)},
		"he is gone":             {"table_en.pac", word("table_en/t_name.tbl", nameRow+104, 9)},
		"the double's ID used":   {"table_en.pac", word("table_en/t_name.tbl", nameRow+208, uint32(loewe.doubleID))},
		"no table":               {"table_en.pac", func(f map[string][]byte) { delete(f, "table_en/t_orbment.tbl") }},
		"other row size":         {"table_de.pac", word("table_de/t_status.tbl", 8+72, 420)},
		"other camp row":         {"table_de.pac", word("table_de/t_chrdata.tbl", blockAt(testTables("")["t_chrdata.tbl"], 0), 117)},
		"he has a costume":       {"table_de.pac", word("table_de/t_costume.tbl", blockAt(testTables("")["t_costume.tbl"], 0), 117)},
		"no orbment cover":       {"table_en.pac", word("table_en/t_costume.tbl", blockAt(testTables("")["t_costume.tbl"], 0)+2*56, 2)},
		"his crafts exist":       {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+3*176, 11703|5<<16)},
		"he has an attack":       {"table_en.pac", word("table_en/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0), 62|158<<16)},
		"no attack of Agate":     {"table_de.pac", word("table_de/t_skill.tbl", blockAt(testTables("")["t_skill.tbl"], 0)+176, 62|6<<16)},
		"his sword exists":       {"table_en.pac", word("table_en/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+232, 951)},
		"no Dual Plovers":        {"table_de.pac", word("table_de/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0), 571)},
		"the list's item exists": {"table_en.pac", word("table_en/t_item.tbl", photo-232, listItem)},
		"no photo":               {"table_en.pac", word("table_en/t_item.tbl", photo, 224)},
		"another kind of photo":  {"table_en.pac", word("table_en/t_item.tbl", photo+0x18, 1)},
		"a photo without script": {"table_en.pac", word("table_en/t_item.tbl", photo+0xC0, 0)},
		"no menu to close": {"script_en.pac", func(f map[string][]byte) {
			f["script_en/scena/system.dat"] = testScript(map[string]int{"DebugProc": 0, "OnMapReinit": 0})
		}},
		"the menu closes another way": {"script_en.pac", func(f map[string][]byte) {
			f["script_en/scena/system.dat"] = testScript(map[string]int{"DebugProc": 0, "OnMapReinit": 0, "OnCampMenuClose": 2})
		}},
		"nothing for a new leader": {"script_en.pac", func(f map[string][]byte) {
			f["script_en/scena/system.dat"] = testScript(map[string]int{"DebugProc": 0, "OnMapReinit": 0, "OnCampMenuClose": 1})
		}},
		"no longer a sword":    {"table_de.pac", word("table_de/t_item.tbl", blockAt(testTables("")["t_item.tbl"], 0)+0x18, 12)},
		"his Overdrive exists": {"table_de.pac", word("table_de/t_condition_info.tbl", blockAt(testTables("")["t_condition_info.tbl"], 0)+104, 117)},
		"no orbment of Kloe":   {"table_en.pac", word("table_en/t_orbment.tbl", blockAt(testTables("")["t_orbment.tbl"], 0)+7*28, 3)},
		"two lines for Kloe":   {"table_en.pac", word("table_en/t_orbment.tbl", blockAt(testTables("")["t_orbment.tbl"], 0)+8*28+4, 1)},
		"not a table":          {"table_de.pac", func(f map[string][]byte) { f["table_de/t_name.tbl"] = []byte("hello") }},
		"not a script":         {"script_en.pac", func(f map[string][]byte) { f["script_en/scena/system.dat"] = []byte("hello") }},
		"no fight against him": {"script_en.pac", func(f map[string][]byte) { delete(f, "script_en/ai/ai_chr0118_c11_e00.dat") }},
		"other crafts": {"script_en.pac", func(f map[string][]byte) {
			f["script_en/ai/ai_chr0118_c11_e00.dat"] = testScript(map[string]int{"SkillTable": 0})
		}},
		"an action of his does something": {"script_en.pac", func(f map[string][]byte) {
			s, _ := openScript(f["script_en/ani/chr0118.dat"])
			f["script_en/ani/chr0118.dat"], _ = link(s, own(loewe.part))
		}},
		"the hook is in use": {"script_de.pac", func(f map[string][]byte) {
			s, _ := openScript(f["script_de/scena/system.dat"])
			f["script_de/scena/system.dat"], _ = link(s, own("party"))
		}},
		"a shared action is gone": {"script_de.pac", func(f map[string][]byte) {
			f["script_de/ani/common.dat"] = testScript(map[string]int{"AniEvDead": 0})
		}},
		"a shared action takes less": {"script_de.pac", func(f map[string][]byte) {
			m := map[string]int{}
			s, _ := openScript(f["script_de/ani/btlcom.dat"])
			for _, x := range s.funcs {
				m[x.name] = 0
			}
			f["script_de/ani/btlcom.dat"] = testScript(m)
		}},
	} {
		pac := testGame(t)
		change(t, pac, c.pac, c.fn)
		if _, err := buildMod(pac, []string{"loewe"}, nil, games{}, false); err == nil {
			t.Error("did not notice:", what)
		}
	}
}

func TestLink(t *testing.T) {
	base, _ := openScript(testScript(map[string]int{"DebugProc": 0, "Other": 2}))
	b, err := link(base, own("party"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := openScript(b)
	if err != nil {
		t.Fatal(err)
	}
	if s.find("DebugProc") != base.find("DebugProc") || s.find("Other") != base.find("Other") {
		t.Error("a function moved")
	}
	if !bytes.Equal(b[scpHead:len(base.b)], base.b[scpHead:]) {
		t.Error("the original part changed")
	}
	// Linking the same functions again replaces them, and shares the game commands.
	b2, err := link(s, own("party"))
	if err != nil {
		t.Fatal(err)
	}
	if s2, _ := openScript(b2); len(s2.funcs) != len(s.funcs) {
		t.Error(len(s.funcs), "->", len(s2.funcs))
	}
	// A game command that works differently stops it.
	i := s.find("party_join")
	at := int(s.funcs[i].code)
	for s.b[at] != 36 {
		at += opSize[kindOf(s.b[at])]
	}
	s.b[at+2]++
	if _, err := link(s, own("party")); err == nil {
		t.Error("linked against a changed command")
	}
}

func testApp(t *testing.T) (*app, string, string) {
	pac, saves := testGame(t), filepath.Join(t.TempDir(), "savedata")
	a := &app{dir: t.TempDir(), host: "example.com", token: "t"}
	a.cfg.GamePath, a.cfg.SavesPath = filepath.Dir(filepath.Dir(pac)), saves
	os.MkdirAll(saves, 0o755)
	t.Setenv("PLAYASLOEWE_GAME", "")
	t.Setenv("PLAYASLOEWE_SAVES", "")
	return a, pac, saves
}

func testSave(t *testing.T, saves, slot string, fn func(p []byte)) {
	p := make([]byte, payloadSize)
	le.PutUint32(p[4:], 2)
	for n := 0; n < 4; n++ {
		for i := 0; i < 64; i++ {
			le.PutUint16(p[partiesAt+n*partySize+8+2*i:], 0xFFFF)
		}
	}
	if fn != nil {
		fn(p)
	}
	le.PutUint32(p[8:], ^crc32.Update(^uint32(len(p)-12), crc32.IEEETable, p[12:]))
	os.MkdirAll(filepath.Join(saves, slot), 0o755)
	put(t, filepath.Join(saves, slot, "user.dat"), p)
	put(t, filepath.Join(saves, slot, "detail.json"), []byte(`{"time":{"year":2026,"month":12,"day":24,"hour":9,"minute":5},"title":"Chapter 2","subtitle":"Ruan"}`))
}

func listing(t *testing.T, dir string) map[string]string {
	out := map[string]string{}
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		out[e.Name()] = string(b)
	}
	return out
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || v != w {
			return false
		}
	}
	return true
}

func TestAddAndRemove(t *testing.T) {
	a, pac, _ := testApp(t)
	before := listing(t, pac)
	if s := a.state(); s.Mod != "out" || s.Problem != "" || s.Stale {
		t.Fatalf("%+v", s)
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	if s := a.state(); s.Mod != "in" || s.Stale {
		t.Fatalf("%+v", s)
	}
	after := listing(t, pac)
	delete(after, modFile)
	if !same(before, after) {
		t.Error("another file changed")
	}

	// The game was updated.
	change(t, pac, "table_en.pac", func(f map[string][]byte) { f["new"] = []byte("x") })
	os.Chtimes(filepath.Join(pac, "table_en.pac"), time.Now(), time.Now().Add(time.Hour))
	if s := a.state(); s.Mod != "in" || s.Stale { // nothing he is made from changed
		t.Errorf("%+v", s)
	}
	change(t, pac, "table_en.pac", func(f map[string][]byte) {
		n := f["table_en/t_name.tbl"]
		le.PutUint32(n[blockAt(n, 0)+100:], 7)
	})
	os.Chtimes(filepath.Join(pac, "table_en.pac"), time.Now(), time.Now().Add(2*time.Hour))
	if s := a.state(); s.Mod != "in" || !s.Stale {
		t.Errorf("%+v", s)
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	if s := a.state(); s.Stale {
		t.Errorf("%+v", s)
	}
	before = listing(t, pac)
	delete(before, modFile)

	// One after the other goes home. The archive stays until it is removed.
	for _, who := range [][]string{{"richard"}, {}, {"loewe"}} {
		if err := a.setWho(who); err != nil {
			t.Fatal(err)
		}
		s := a.state()
		if s.Mod != "in" || s.Stale || s.People[0].Joins != slices.Contains(who, "loewe") || s.People[1].Joins != slices.Contains(who, "richard") {
			t.Errorf("%+v", s)
		}
		b, _ := os.ReadFile(filepath.Join(a.dir, "settings.json"))
		if strings.Contains(string(b), `"richard"`) == slices.Contains(who, "richard") {
			t.Error(string(b))
		}
	}
	if a.setWho([]string{"joshua"}) == nil {
		t.Error("someone it doesn't know")
	}
	if err := a.remove(); err != nil {
		t.Fatal(err)
	}
	if s := a.state(); s.Mod != "out" || !same(before, listing(t, pac)) {
		t.Errorf("%+v", s)
	}
	if err := a.remove(); err != nil { // already gone
		t.Error(err)
	}
}

// The archive of the versions before Richard. Nothing may change until the player updates it.
func TestOldArchive(t *testing.T) {
	for leaving, who := range map[string]string{"false": "true,false", "true": "false,false"} {
		a, pac, _ := testApp(t)
		put(t, filepath.Join(pac, modFile), packArchive(map[string][]byte{modMark: []byte(`{"app":"Play as Loewe","model":5,"leaving":` + leaving + `}`)}))
		joins := func(s state) string { return fmt.Sprint(s.People[0].Joins, ",", s.People[1].Joins) }
		if s := a.state(); s.Mod != "in" || !s.Stale || joins(s) != who {
			t.Errorf("%+v", s)
		}
		if err := a.install(); err != nil {
			t.Fatal(err)
		}
		if s := a.state(); s.Mod != "in" || s.Stale || joins(s) != who {
			t.Errorf("%+v", s)
		}
	}
}

func TestLeavesOtherFilesAlone(t *testing.T) {
	a, pac, _ := testApp(t)
	file := filepath.Join(pac, modFile)
	for _, other := range [][]byte{[]byte("another mod"), packArchive(map[string][]byte{"asset/common/font/x.fnt": {1}}), packArchive(map[string][]byte{modMark: []byte(`{"app":"Something else"}`)})} {
		put(t, file, other)
		if s := a.state(); s.Mod != "taken" {
			t.Errorf("%+v", s)
		}
		if a.install() == nil || a.remove() == nil || a.setWho(nil) != nil {
			t.Error("touched a file of another mod")
		}
		if b, _ := os.ReadFile(file); !bytes.Equal(b, other) {
			t.Error("changed a file of another mod")
		}
	}
	os.Remove(file)

	t.Setenv("PLAYASLOEWE_RUNNING", "1")
	if gameRunning() { // only on systems where the test can pretend
		if !errors.Is(a.install(), errRunning) || !errors.Is(a.remove(), errRunning) {
			t.Error("changed the game while it runs")
		}
		if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
			t.Error("the file is there")
		}
		if a.setWho([]string{"loewe", "richard"}) != nil { // only the settings
			t.Error("could not choose")
		}
	}
	t.Setenv("PLAYASLOEWE_RUNNING", "")

	// A game this app doesn't know: nothing is written, but he can still be removed.
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	change(t, pac, "script_en.pac", func(f map[string][]byte) { delete(f, "script_en/ani/chr0118.dat") })
	os.Chtimes(filepath.Join(pac, "script_en.pac"), time.Now(), time.Now().Add(time.Hour))
	was, _ := os.ReadFile(file)
	if s := a.state(); s.Mod != "in" || s.Problem == "" {
		t.Errorf("%+v", s)
	}
	if a.install() == nil {
		t.Error("built from files it doesn't know")
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, was) {
		t.Error("half a change was written")
	}
	if err := a.remove(); err != nil {
		t.Error(err)
	}
}

func TestSaves(t *testing.T) {
	a, _, saves := testApp(t)
	record := func(p *person, gear int, item uint32) func([]byte) {
		return func(b []byte) {
			r := b[recordsAt+int(p.slot)*recordSize:]
			le.PutUint32(r, uint32(p.id))
			le.PutUint32(r[gearAt+4*gear:], item)
		}
	}
	testSave(t, saves, "save000", nil)
	testSave(t, saves, "save001", func(p []byte) { le.PutUint16(p[partiesAt+8:], 0); le.PutUint16(p[partiesAt+10:], 117) })
	testSave(t, saves, "save002", func(p []byte) {
		le.PutUint16(p[partiesAt+3*partySize+8:], 158)
		record(&loewe, 2, 1009)(p)
	})
	testSave(t, saves, "save003", record(&richard, 1, 1009))
	testSave(t, saves, "save004", record(&loewe, 0, 950)) // he left, or only has his sword
	testSave(t, saves, "save005", record(&richard, 0, 951))
	testSave(t, saves, "save006", func(p []byte) { le.PutUint16(p[partiesAt+8:], 108) })     // the Richard of the story
	testSave(t, saves, "save007", func(p []byte) { p[flagsAt+31205/8] |= 1 << (31205 % 8) }) // Agate sits out
	testSave(t, saves, "save008", func(p []byte) { p[flagsAt+31208/8] |= 1<<(31208%8) | 1<<(31200%8) })
	put(t, filepath.Join(saves, "save000", "user.dat"), []byte("broken"))
	before := listing(t, filepath.Join(saves, "save002"))

	s := a.state()
	var got []string
	for _, i := range s.Saves {
		got = append(got, fmt.Sprint(i.Slot, i.Party, i.Gear, i.Aside))
		if i.Title != "Chapter 2" || i.Place != "Ruan" || i.Time != "2026-12-24T09:05:00" {
			t.Errorf("%+v", i)
		}
	}
	sort.Strings(got)
	if strings.Join(got, ",") != "save001[loewe] [] false,save002[richard] [loewe] false,save003[] [richard] false,save007[] [] true" || s.Unread != 1 {
		t.Error(got, s.Unread)
	}
	// A save the game writes over is read again.
	testSave(t, saves, "save001", nil)
	os.Chtimes(filepath.Join(saves, "save001", "user.dat"), time.Now(), time.Now().Add(time.Hour))
	if s := a.state(); len(s.Saves) != 3 {
		t.Errorf("%+v", s.Saves)
	}
	a.install()
	a.setWho(nil)
	a.remove()
	if !same(before, listing(t, filepath.Join(saves, "save002"))) {
		t.Error("a save changed")
	}
}

func TestServer(t *testing.T) {
	a, pac, _ := testApp(t)
	h := a.routes()
	do := func(method, path, token, host, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("X-Token", token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, c := range [][3]string{{"POST", "", a.host}, {"POST", "wrong", a.host}, {"POST", "t", "evil.example"}} {
		if w := do(c[0], "/api/add", c[1], c[2], "{}"); w.Code != http.StatusForbidden {
			t.Error(c, w.Code)
		}
	}
	if _, err := os.Stat(filepath.Join(pac, modFile)); err == nil {
		t.Fatal("a stranger changed the game")
	}
	for _, c := range []struct{ path, body, mod string }{{"/api/add", "{}", "in"}, {"/api/who", `{"who":["richard"]}`, "in"}, {"/api/who", `{"who":[]}`, "in"}, {"/api/remove", "{}", "out"}} {
		if w := do("POST", c.path, "t", a.host, c.body); w.Code != 200 || !strings.Contains(w.Body.String(), `"mod":"`+c.mod+`"`) {
			t.Error(c, w.Code, w.Body)
		}
	}
	if w := do("POST", "/api/crafts", "t", a.host, `{"crafts":{"11704":{"cost":30}}}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"orig":80,"value":30`) {
		t.Error(w.Code, w.Body)
	}
	if w := do("POST", "/api/crafts", "t", a.host, `{"crafts":{"11704":{"cost":1.5}}}`); w.Code != 400 {
		t.Error(w.Code, w.Body)
	}
	if w := do("POST", "/api/who", "t", a.host, `{}`); w.Code != 400 {
		t.Error("nobody said who", w.Code, w.Body)
	}
	if w := do("GET", "/api/add", "t", a.host, ""); w.Code == 200 {
		t.Error("a link can change the game")
	}
	if w := do("POST", "/api/path", "t", a.host, `{"game":"/nowhere"}`); w.Code != 400 {
		t.Error(w.Code)
	}
	if w := do("GET", "/", "", a.host, ""); !strings.Contains(w.Body.String(), "<title>Play as Loewe and others</title>") {
		t.Error("no window")
	}
	if w := do("GET", "/shot?t=t&slot=../x", "", a.host, ""); w.Code != http.StatusForbidden {
		t.Error(w.Code)
	}
}

func TestBonus(t *testing.T) {
	a, pac, _ := testApp(t)
	row := func(name string) []byte {
		m, err := openArchive(filepath.Join(pac, modFile))
		if err != nil {
			t.Fatal(err)
		}
		defer m.close()
		b, _ := m.read("table_en/t_status.tbl")
		tb, _ := openTable(b)
		rows, _ := tb.rows("StatusParam", 416)
		for _, r := range rows {
			if tb.at(r, 0) == name {
				return r
			}
		}
		t.Fatal(name)
		return nil
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	plain := map[string][]byte{}
	for _, n := range []string{"chr0118p", "chr0118p_e01", "chr0108p"} {
		plain[n] = bytes.Clone(row(n))
	}
	give := map[string]int{"HP": 1000, "STR": 501, "DEF": 302, "ATS": 203, "ADF": 104, "SPD": 55, "ACC": 36, "CRT": 27, "EVA": 18, "AEV": 9}
	if err := a.setCrafts(edits{"richard.stats": give, "loewe.stats": {"STR": 7, "HP": 0}}); err != nil {
		t.Fatal(err)
	}
	for n, bonus := range map[string]map[string]int{"chr0108p": give, "chr0118p": {"STR": 7}, "chr0118p_e01": {"STR": 7}} {
		want := plain[n]
		for i, at := range map[string]int{"HP": 0xE4, "STR": 0xF8, "DEF": 0x100, "ATS": 0x108, "ADF": 0x110, "SPD": 0x118, "ACC": 0x140, "CRT": 0x148, "EVA": 0x144, "AEV": 0x13C} {
			le.PutUint32(want[at:], le.Uint32(want[at:])+uint32(bonus[i]))
		}
		if !bytes.Equal(row(n)[0x50:0x190], want[0x50:0x190]) { // the texts around it may move
			t.Error(n)
		}
	}
	s := a.state()
	if f := s.People[1].Stats.Fields; s.Stale || len(f) != 10 || f[1].Value != 501 || f[1].Orig != 0 || s.People[0].Stats.Fields[1].Value != 7 {
		t.Errorf("%+v", s.People)
	}
	b, _ := os.ReadFile(filepath.Join(a.dir, "settings.json"))
	if strings.Contains(string(b), `"HP": 0`) || !strings.Contains(string(b), `"AEV": 9`) {
		t.Error(string(b))
	}
	for _, bad := range []edits{{"loewe.stats": {"STR": -1}}, {"loewe.stats": {"STR": 10000}}, {"loewe.stats": {"HP": 100000}}, {"loewe.stats": {"SPD": 1000}}, {"loewe.stats": {"EP": 1}}, {"joshua.stats": {"HP": 1}}} {
		if a.setCrafts(bad) == nil {
			t.Error("accepted", bad)
		}
	}
	if err := a.setCrafts(edits{}); err != nil || !bytes.Equal(row("chr0108p")[0xE4:0x150], func() []byte { a.install(); return row("chr0108p")[0xE4:0x150] }()) || le.Uint32(row("chr0108p")[0xE4:]) != 225 {
		t.Error("not back to normal", err)
	}
}

func TestEdits(t *testing.T) {
	a, pac, _ := testApp(t)
	file := filepath.Join(pac, modFile)
	saved := func() string { b, _ := os.ReadFile(filepath.Join(a.dir, "settings.json")); return string(b) }

	// Before he is in the game, the numbers are only kept.
	e := edits{"11701": {"power": 100, "cost": 5, "stun": 30, "1.3": 1, "2.2": 9}, "11702": {"recovery": 125}, "11705": {"power": 349}, "62": {"power": 500, "recovery": 40, "stun": 7}, "richard.62": {"power": 90}, "10802": {"1.3": 3}}
	if err := a.setCrafts(e); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("he was added")
	}
	if !strings.Contains(saved(), `"1.3": 1`) || strings.Contains(saved(), "11702") { // the original value
		t.Error(saved())
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	craftRow := func(i int) []byte {
		p, err := openArchive(file)
		if err != nil {
			t.Fatal(err)
		}
		defer p.close()
		b, err := p.read("table_de/t_skill.tbl")
		if err != nil {
			t.Fatal(err)
		}
		s, _ := openTable(b)
		rows, err := s.rows("SkillParam", 176)
		if err != nil {
			t.Fatal(err)
		}
		return rows[5+i]
	}
	r := craftRow(0)
	if le.Uint32(r[52:]) != 100 || le.Uint16(r[136:]) != 5 || le.Uint16(r[134:]) != 125 || le.Uint32(r[128:]) != math.Float32bits(30) ||
		le.Uint32(r[68:]) != 100 || le.Uint32(r[72:]) != 3 || le.Uint32(r[76:]) != 1 || le.Uint32(r[88:]) != 9 || le.Uint32(r[92:]) != 2 || le.Uint16(r[142:]) != 285 {
		t.Error(r)
	}
	if r = craftRow(-1); le.Uint32(r) != 62|117<<16 || le.Uint32(r[52:]) != 500 || le.Uint16(r[134:]) != 40 || le.Uint32(r[128:]) != math.Float32bits(7) {
		t.Error("normal attack", r)
	}
	if r = craftRow(4); le.Uint32(r[52:]) != 349 || le.Uint16(r[142:]) != 278 {
		t.Error("the letter doesn't fit the power", r)
	}
	if r = craftRow(8); le.Uint32(r) != 62|158<<16 || le.Uint32(r[52:]) != 90 || math.Float32frombits(le.Uint32(r[36:])) != 5 {
		t.Error("Richard's normal attack", r)
	}
	if r = craftRow(10); le.Uint32(r[64:]) != 93 || le.Uint32(r[76:]) != 3 {
		t.Error("Richard's craft", r)
	}
	if loewe.crafts[1].effects[0][1] != 225 || loewe.crafts[1].cost != 40 || loewe.crafts[0].effects[0][1] != 100 || richard.crafts[2].effects[1][3] != 2 {
		t.Fatal("the originals changed")
	}

	// In the game, a change goes there at once, and nothing needs an update after it.
	if err := a.setCrafts(edits{"11703": {"1.1": 40}}); err != nil {
		t.Fatal(err)
	}
	s := a.state()
	if s.Mod != "in" || s.Stale || s.People[0].Crafts[3].Fields[3].Value != 40 || s.People[0].Crafts[3].Fields[3].Orig != 100 || s.People[0].Crafts[3].Fields[3].Name != "Mute" {
		t.Errorf("%+v", s)
	}
	if le.Uint32(craftRow(2)[68:]) != 40 || le.Uint32(craftRow(0)[52:]) != 225 {
		t.Error("not in the game")
	}
	a.setWho([]string{"loewe"})
	if err := a.setCrafts(edits{}); err != nil || a.state().People[1].Joins || a.state().Stale {
		t.Error("Richard joins although he should not", err)
	}

	// Nothing changes if something is wrong.
	was, before := saved(), listing(t, pac)
	for _, bad := range []edits{{"1": {}}, {"11701": {"9.9": 1}}, {"11704": {"power": 1}}, {"11701": {"power": -1}}, {"11701": {"cost": 201}}, {"11701": {"1.3": 0}}, {"11703": {"0.1": 1000}}, {"62": {"cost": 5}}, {"loewe.62": {"power": 5}}, {"10804": {"1.1": 5}}} {
		if a.setCrafts(bad) == nil {
			t.Error("accepted", bad)
		}
	}
	t.Setenv("PLAYASLOEWE_RUNNING", "1")
	if gameRunning() && !errors.Is(a.setCrafts(edits{"11701": {"power": 1}}), errRunning) {
		t.Error("changed the game while it runs")
	}
	if saved() != was || !same(before, listing(t, pac)) || len(a.cfg.Crafts) != 0 {
		t.Error("half a change", saved())
	}

	// Numbers of another version of the app don't stop this one.
	if k := (edits{"1": {"power": 1}, "11701": {"power": 7, "x": 1, "cost": 999}}).known(); len(k) != 1 || len(k["11701"]) != 1 || k["11701"]["power"] != 7 {
		t.Error(k)
	}
}

func TestRealGame(t *testing.T) {
	pac := pacDirOf(os.Getenv("PLAYASLOEWE_GAME"))
	if pac == "" {
		t.Skip("PLAYASLOEWE_GAME is not set")
	}
	for _, wanted := range [][]string{{"loewe", "richard"}, {}} {
		b, err := buildMod(pac, wanted, nil, games{}, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(len(b), "bytes")
	}
	// The reader has to understand every function in the game.
	for _, l := range languages {
		a, err := openArchive(filepath.Join(pac, "script"+l+".pac"))
		if err != nil {
			continue
		}
		n := 0
		for name := range a.files {
			b, err := a.read(name)
			if err != nil {
				t.Fatal(name, err)
			}
			s, err := openScript(b)
			if err != nil {
				t.Fatal(name, err)
			}
			for i := range s.funcs {
				if _, err := s.describe(i); err != nil {
					t.Fatal(name, s.funcs[i].name, err)
				}
				n++
			}
		}
		a.close()
		t.Log("script"+l, n, "functions")
	}
}

func TestPartyListTexts(t *testing.T) {
	for _, l := range languages {
		w, ok := partyList[l]
		if !ok || w.name == "" || w.help == "" || w.in == "" || len(w.says) != len(partyList["_en"].says) {
			t.Error("texts in", l)
		}
		names := map[uint64]string{1: "Joshua", 2: "Scherazard", 3: "Olivier", 4: "Kloe", 5: "Agate", 6: "Tita", 7: "Zin"}
		for _, p := range people {
			names[p.id] = p.name
		}
		s, err := w.say(own("party"), names)
		if err != nil {
			t.Error(l, err)
			continue
		}
		if d, err := s.describe(s.find("UsePartyList")); err != nil || !strings.Contains(d, w.says["TEXT_CLOSE_1"]) {
			t.Error(l, d, err)
		}
	}
	if _, err := (listTexts{says: map[string]string{}}).say(own("party"), nil); err == nil {
		t.Error("texts are missing, and nobody noticed")
	}
}

// The end of a Full Burst, Estelle's and Joshua's blow, runs in the script of whoever started it. Without
// chr_combi there it is left out, and with three people the fight never goes on.
func TestFullBurst(t *testing.T) {
	for _, p := range people {
		src, err := os.ReadFile("scripts/" + p.part + ".ing")
		if err != nil {
			t.Fatal(err)
		}
		_, table, _ := strings.Cut(string(src), "\nfn AnimeClipTable")
		table, _, _ = strings.Cut(table, "\n}")
		if !strings.Contains(table, `chr_merge_ani_script(65534, "chr_combi");`) || !bytes.Contains(own(p.part).b, []byte("chr_combi\x00")) {
			t.Error(p.key, "doesn't load the script of the Full Burst")
		}
	}
}

// Everyone gets Joshua's support abilities, and nobody else's list changes.
func TestSupport(t *testing.T) {
	const dir = "table_en/"
	b := testTables(dir)[dir+"t_support_ability.tbl"]
	before, _ := openTable(b)
	was, err := before.rows("SupportLevelData", 12)
	if err != nil {
		t.Fatal(err)
	}
	tb, _ := openTable(b)
	for _, p := range people {
		if err := p.addSupport(tb); err != nil {
			t.Fatal(p.key, err)
		}
	}
	rows, err := tb.rows("SupportLevelData", 12)
	if err != nil || len(rows) != len(was)+7*len(people) {
		t.Fatal(len(rows), err)
	}
	for i, r := range was {
		if !bytes.Equal(r, rows[i]) {
			t.Error("changed row", i)
		}
	}
	for k, p := range people {
		for i := range 7 {
			r, his := rows[len(was)+7*k+i], was[7+i]
			if uint64(le.Uint16(r)) != p.id || !bytes.Equal(r[2:], his[2:]) {
				t.Error(p.key, i, r, his)
			}
		}
	}
	if err := loewe.addSupport(tb); err != errUnknownGame {
		t.Error("twice:", err)
	}
	for name, change := range map[string]func(r []byte){
		"level":   func(r []byte) { r[2] = 9 },
		"points":  func(r []byte) { le.PutUint32(r[4:], 0) },
		"ability": func(r []byte) { r[8] = 77 },
		"fewer":   func(r []byte) { r[0] = 5 },
	} {
		tb, _ := openTable(b)
		rows, _ := tb.rows("SupportLevelData", 12)
		change(rows[len(rows)-1])
		if err := loewe.addSupport(tb); err != errUnknownGame {
			t.Error(name, err)
		}
	}
	// Each of the kinds has a line, for everyone.
	for _, p := range people {
		calls := p.calls
		if p.guest {
			calls = p.sequel.calls
		}
		for _, k := range []uint32{onBlow, onProtect, onAid, onSpeed} {
			if n := len(slices.DeleteFunc(slices.Clone(calls), func(c shout) bool { return c.kind != k })); n != 1 {
				t.Error(p.key, "has", n, "lines for", k)
			}
		}
		if p.guest {
			for _, c := range calls {
				for _, l := range c.lines {
					if !slices.Contains(p.sequel.voices, l) {
						t.Error(p.key, "has no line", l)
					}
				}
			}
		}
	}
}

func TestOverdrive(t *testing.T) {
	const dir = "table_en/"
	b := testTables(dir)[dir+"t_condition_info.tbl"]
	before, _ := openTable(b)
	was, err := before.rows("OverDriveEffect", 104)
	if err != nil {
		t.Fatal(err)
	}
	tb, _ := openTable(b)
	taken := map[uint64]bool{}
	for _, p := range people {
		if taken[p.like] && p != &shizuna && p != &yun { // Joshua is the one most like her too, and Estelle for him
			t.Error(p.key, "has the same bonuses as someone else")
		}
		taken[p.like] = true
		if err := p.addOverdrive(tb, p.texts["_en"].overdrive); err != nil {
			t.Fatal(p.key, err)
		}
	}
	rows, err := tb.rows("OverDriveEffect", 104)
	if err != nil || len(rows) != len(was)+len(people) {
		t.Fatal(len(rows), err)
	}
	for i, r := range was {
		if !bytes.Equal(r, rows[i]) {
			t.Error("changed row", i)
		}
	}
	for k, p := range people {
		r, like := rows[len(was)+k], was[p.like]
		if uint64(le.Uint32(r)) != p.id || !bytes.Equal(r[4:96], like[4:96]) || tb.at(r, 96) != p.texts["_en"].overdrive || tb.at(r, 48) != "Debuff Immunity" {
			t.Error(p.key, r, tb.at(r, 96))
		}
	}
	if err := loewe.addOverdrive(tb, "x"); err != errUnknownGame {
		t.Error("twice:", err)
	}
	for name, change := range map[string]func(r []byte){
		"nobody like him": func(r []byte) { r[0] = 50 },
		"no bonus":        func(r []byte) { clear(r[4:12]) },
		"other bonus":     func(r []byte) { le.PutUint32(r[12:], 1003) },
		"too much":        func(r []byte) { le.PutUint32(r[16:], 101) },
		"no text":         func(r []byte) { le.PutUint64(r[48:], uint64(len(b)-1)) },
		"no name":         func(r []byte) { le.PutUint64(r[96:], uint64(len(b)-1)) },
	} {
		tb, _ := openTable(b)
		rows, _ := tb.rows("OverDriveEffect", 104)
		change(rows[loewe.like])
		if err := loewe.addOverdrive(tb, "x"); err != errUnknownGame {
			t.Error(name, err)
		}
	}
	// Only party members can have it: the double must not.
	st, _ := openTable(testTables(dir)[dir+"t_status.tbl"])
	if err := loewe.addStats(st, "Loewe", make([]int, len(bonusStats))); err != nil {
		t.Fatal(err)
	}
	all, _ := st.rows("StatusParam", 416)
	if n := len(all); st.at(all[n-2], 8) != "EMD" || st.at(all[n-1], 8) != "M" {
		t.Error(st.at(all[n-2], 8), st.at(all[n-1], 8))
	}
}
