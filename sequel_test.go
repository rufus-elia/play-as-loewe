package main

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// These tests build a tiny 2nd Chapter next to the tiny 1st one.

func short(s string) []byte { return append([]byte{byte(len(s))}, s...) }

func words32(v ...uint32) []byte {
	var b []byte
	for _, x := range v {
		b = le.AppendUint32(b, x)
	}
	return b
}

type part struct {
	kind uint32
	b    []byte
}

func testModel(version uint32, parts ...part) []byte {
	var body []byte
	size := 0
	for _, p := range parts {
		body = append(append(body, words32(p.kind, uint32(len(p.b)))...), p.b...)
		if p.kind != 4 {
			size += 8 + len(p.b)
		}
	}
	return slices.Concat([]byte("MDL "), words32(version, uint32(size)), body, words32(0xFFFFFFFF))
}

// testBones makes two bones, and testMoves a movement of one of them, in either version.
func testBones(version uint32) []byte {
	b := words32(2)
	for i, n := range []string{"Root", "Hand"} {
		b = slices.Concat(b, short(n), words32(1, 0xFFFFFFFF), bytes.Repeat([]byte{byte(10 + i)}, 68))
		if version == 5 {
			b = append(b, words32(77)...)
		}
		if i == 0 {
			b = append(b, words32(1, 1)...)
		} else {
			b = append(b, words32(0)...)
		}
	}
	return b
}

func testMoves(version uint32) []byte {
	channel := func(kind uint32, size, keys int) []byte {
		return slices.Concat(short("Hand_x"), short("Hand"), words32(kind, 0, 0, uint32(keys)), bytes.Repeat([]byte{byte(kind)}, size*keys))
	}
	b := slices.Concat(channel(9, 36, 3), channel(10, 40, 2))
	n := uint32(2)
	if version == 5 {
		b, n = append(channel(16, 28, 4), b...), 3
	}
	return slices.Concat(words32(n), b, words32(0, 0x40000000))
}

func testMaterial(switches []option, values ...value) []byte {
	return writeMaterials([]material{{name: "ice", shader: "monster", kind: "x", pictures: []string{"ef_known"}, picture: [][]byte{make([]byte, 20)},
		values: values, switches: switches, rest: make([]byte, 28)}})
}

// shadersFor returns the names of all shaders for one combination of switches.
func shadersFor(shader string, passes []string, key string) map[string]bool {
	out := map[string]bool{}
	for _, p := range passes {
		k := p + key
		out[fmt.Sprintf("%s#%08x", shader, ^crc32.Update(^uint32(len(k)), crc32.IEEETable, []byte(k)))] = true
	}
	return out
}

var (
	testSwitches = []option{{"SPECULARMODE", 2}, {"SWITCH_DISSOLVE", -1}, {"SWITCH_SPECULAR", -1}}
	oldSwitches  = "SPECULARMODE 1SWITCH_SHADOWRECEIVESWITCH_SPECULAR"
	testValues   = []value{{"Switch_Dissolve", 0, []byte{1, 0, 0, 0}}, {"noOutputMrt_g", 0, make([]byte, 4)}, {"Shine_g", 2, make([]byte, 8)}}
	testPicture  = append([]byte("DDS "), bytes.Repeat([]byte("ice"), 100)...)
)

// packLZ4 packs a file the way the 2nd Chapter does: one real block that repeats itself, and one plain.
func packLZ4() []byte {
	block := append([]byte{0x7F}, testPicture[:7]...)            // seven bytes, then a copy
	block = append(block, 3, 0, 255, byte(300-3-4-15-255-5+3))   // from three back
	block = append(append(block, 0x20), testPicture[302:304]...) // the last ones are plain
	head := slices.Concat(words32(0x184D2204), []byte{0x60, 0x40, 0})
	return slices.Concat(head, words32(uint32(len(block))), block, words32(0))
}

// who is the one of them it belongs to.
func (part *sequelPart) who() string {
	for _, p := range people {
		if p.sequel == part {
			return p.key
		}
	}
	return ""
}

// testFace is lit in the way of the 2nd Chapter.
var testFace = writeMaterials([]material{{name: "face", shader: "chr_skin", kind: "x", pictures: []string{"ef_known", "ef_snow"}, picture: [][]byte{make([]byte, 20), make([]byte, 20)},
	values: []value{{"Switch_Face_Light_Adjust", 0, []byte{1, 0, 0, 0}}, {"Shine_g", 2, make([]byte, 8)}}, switches: []option{{"SWITCH_FACE_LIGHT_ADJUST", -1}, {"SWITCH_TOONMAP", -1}}, rest: make([]byte, 28)}})

var guests = []*person{&walter, &luciola, &mueller, &renne, &bleublanc}

// testFaces is a picture with the faces of someone in the 2nd Chapter: every square of 4 by 4 pixels has its number.
func testFaces() []byte {
	b := make([]byte, 148, 148+2*64*64*16)
	copy(b, "DDS ")
	le.PutUint32(b[12:], 256)
	le.PutUint32(b[16:], 512)
	le.PutUint32(b[128:], 98)
	for i := range 2 * 64 * 64 {
		b = append(le.AppendUint32(b, uint32(i)), make([]byte, 12)...)
	}
	return b
}

// stored is a file packed the way the 2nd Chapter does it, but without making it smaller.
func stored(b []byte) []byte {
	out := []byte{4, 0x22, 0x4D, 0x18, 0x60, 0x70, 0}
	for len(b) > 0 {
		n := min(len(b), 1<<16)
		out = append(le.AppendUint32(out, uint32(n)|1<<31), b[:n]...)
		b = b[n:]
	}
	return append(out, 0, 0, 0, 0)
}

// testSequel writes the 2nd Chapter next to pac, the 1st one, and returns its archives.
func testSequel(t *testing.T, pac string) string {
	dir := filepath.Join(pac, "..", "..", "..", sequelFolder, "pac", "steam")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(pac, "asset_common_model.pac"), packArchive(map[string][]byte{"asset/common/model/ef_known.mdl": []byte("old")}))
	put(t, filepath.Join(pac, "vfx.pac"), packArchive(map[string][]byte{"vfx/battle/x.vfx": nil}))
	put(t, filepath.Join(pac, "image.pac"), packArchive(map[string][]byte{"asset/dx11/image/ef_known.dds": nil}))
	shaders := map[string][]byte{}
	for _, one := range []map[string]bool{shadersFor("monster", passes, oldSwitches), shadersFor("chr_skin", passes[:4], "SWITCH_TOONMAP"), shadersFor("rock", passes[:4], "SWITCH_ROUND")} {
		for n := range one {
			shaders["asset/dx11/shader/"+n+".fxo"] = nil
		}
	}
	put(t, filepath.Join(pac, "shader.pac"), packArchive(shaders))

	files := map[string]map[string][]byte{}
	add := func(archive, name string, b []byte) {
		if files[archive] == nil {
			files[archive] = map[string][]byte{}
		}
		files[archive][name] = b
	}
	parts := []*sequelPart{&loeweLater, &walterLater, &luciolaLater, &muellerLater, &renneLater, &bleublancLater}
	for _, p := range parts {
		for _, c := range p.clips {
			add("asset_common_model", "asset/common/model/"+p.clip+c+".mdl", testModel(5, part{2, testBones(5)}, part{3, testMoves(5)}))
		}
		for _, e := range p.effects {
			add("vfx", "vfx/battle/"+e+".vfx", []byte("JSON\x05ef_ice\x00\x07ef_known\x00\x07ef_snow\x00"))
		}
	}
	for _, p := range guests {
		for _, m := range p.sequel.models {
			add("asset_common_model", "asset/common/model/"+m+".mdl", testModel(4, part{2, testBones(4)}))
		}
		add("asset_common_model", "asset/common/model/"+p.sequel.models[0]+".mdl", testModel(5, part{0, testFace}, part{2, testBones(5)}, part{4, []byte(p.name)}))
		for _, m := range p.sequel.settings {
			add("asset_common_model_info", "asset/common/model_info/"+m+".mi", []byte("JSON "+p.name))
		}
		for _, n := range p.sequel.pictures {
			add("image", "asset/dx11/image/"+n+".dds", packLZ4())
		}
		for _, n := range p.sequel.portraits {
			b := packLZ4()
			if strings.HasPrefix(n, "fc_") {
				b = stored(testFaces())
			}
			add("image", "asset/dx11/image/"+n+".dds", b)
		}
	}
	add("asset_common_model", "asset/common/model/ef_ice.mdl", testModel(5, part{0, testMaterial(testSwitches, testValues...)}, part{2, testBones(5)}, part{4, []byte("shape")}))
	add("asset_common_model", "asset/common/model/ef_known.mdl", []byte("new"))
	add("asset_common_model_info", "asset/common/model_info/ef_ice.mi", []byte("JSON info"))
	add("image", "asset/dx11/image/ef_snow.dds", packLZ4())
	none := map[string]int{}
	for _, n := range loeweLater.moves {
		none[n] = 1
	}
	theirs := func(p *person) map[string]int {
		out, need := map[string]int{}, called(t, own(p.part))["this"]
		for _, n := range p.sequel.moves {
			out[n] = need[n] // what this app's part gives them
		}
		return out
	}
	said := slices.Concat(loeweLater.voices, walterLater.voices, luciolaLater.voices, muellerLater.voices, renneLater.voices, bleublancLater.voices)
	for _, l := range languages {
		if l != "_en" && l != "_de" {
			continue
		}
		voices := make([][]byte, len(said)+1)
		voices[0] = row(40, map[int]uint32{0: 1})
		for i, v := range said {
			voices[i+1] = row(40, map[int]uint32{0: uint32(v)})
		}
		b := makeTable(block{"VoiceTableData", 40, voices})
		var list []textRow
		for i, v := range said {
			name := fmt.Sprintf("v_%d", v)
			list = append(list, textRow{blockAt(b, 0) + 40*(i+1), 8, name}, textRow{blockAt(b, 0) + 40*(i+1), 32, "Text" + l})
			add("voice", "voice/wav/"+name+".wav", []byte("RIFFjp"))
			add("voice_en", "voice_en/wav/"+name+".wav", []byte("RIFFen"))
		}
		add("table"+l, "table"+l+"/t_voice.tbl", putTexts(b, list))
		change(t, pac, "table"+l+".pac", func(f map[string][]byte) {
			f["table"+l+"/t_voice.tbl"] = makeTable(block{"VoiceTableData", 40, [][]byte{row(40, map[int]uint32{0: 1})}})
		})
		add("script"+l, "script"+l+"/ani/chr0118.dat", testScript(none))
		add("script"+l, "script"+l+"/ani/sound_ani.dat", testScript(map[string]int{loeweLater.sounds[0]: 1, walterLater.sounds[0]: 1, luciolaLater.sounds[0]: 1, muellerLater.sounds[0]: 1, renneLater.sounds[0]: 1, bleublancLater.sounds[0]: 1}))
		for _, p := range guests {
			add("script"+l, "script"+l+"/"+p.sequel.script, testScript(theirs(p)))
		}
		for fight, file := range map[string]string{loeweLater.fight: "boss_later", walterLater.fight: "boss_walter", luciolaLater.fight: "boss_luciola", muellerLater.fight: "boss_mueller", renneLater.fight: "boss_renne", bleublancLater.fight: "boss_bleublanc"} {
			b, err := os.ReadFile("testdata/" + file + ".dat")
			if err != nil {
				t.Fatal(err)
			}
			s, err := openScript(b)
			if err != nil {
				t.Fatal(err)
			}
			if b, err = s.retext(func(s string) string {
				if strings.HasPrefix(s, "Ani") || len(s) < 6 {
					return s
				}
				return s + "script" + l + "/"
			}); err != nil {
				t.Fatal(err)
			}
			add("script"+l, "script"+l+"/"+fight, b)
		}
	}
	files["script_ko"] = nil
	for n, f := range files {
		put(t, filepath.Join(dir, n+".pac"), packArchive(f))
	}

	// The real scripts have fingerprints. These are the ones of the scripts here.
	for i, p := range parts {
		before := p.print
		t.Cleanup(func() { p.print = before })
		p.print = "-"
		_, err := buildMod(pac, []string{p.who()}, nil, games{sequel: dir}, i == 0)
		if m := regexp.MustCompile(`\(([0-9a-f]{8})\)`).FindStringSubmatch(fmt.Sprint(err)); m != nil && errors.Is(err, errUnknownSequel) {
			p.print = m[1]
		} else {
			t.Fatal("took scripts it doesn't know:", err)
		}
	}
	return dir
}

func TestSequel(t *testing.T) {
	pac := testGame(t)
	dir := testSequel(t, pac)
	was := listing(t, dir)
	for _, wanted := range [][]string{{"loewe", "richard"}, {}} {
		b, err := buildMod(pac, wanted, nil, games{sequel: dir}, true)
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
		if m, ok, err := readMark(path); !ok || err != nil || !m.Sequel || !slices.Equal(m.People, wanted) {
			t.Error(m, ok, err)
		}
		if n := 2*(12+2+3+4+3+5+3+2) + 8 + 1 + len(loeweLater.clips) + len(loeweLater.effects) + 1 + 1 + 1 + 2*len(loeweLater.voices); len(a.files) != n {
			t.Error(len(a.files), "files, not", n)
		}
		for _, l := range []string{"_en", "_de"} {
			checkBuilt(t, a, "table"+l+"/", "script"+l+"/", wanted, true)
			v, _ := a.read("table" + l + "/t_voice.tbl")
			tb, _ := openTable(v)
			rows, err := tb.rows("VoiceTableData", 40)
			if err != nil || len(rows) != 1+len(loeweLater.voices) || le.Uint64(rows[1]) != 5294 || tb.at(rows[1], 8) != "v_5294" || tb.at(rows[1], 32) != "Text"+l {
				t.Error("voices", len(rows), err)
			}
		}
		is := func(name string, want []byte) {
			if got, err := a.read(name); err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s: %q %v, want %q", name, got, err, want)
			}
		}
		is("asset/common/model/chr0118_m_btl_chain_01.mdl", testModel(4, part{2, testBones(4)}, part{3, testMoves(4)}))
		is("asset/common/model/ef_ice.mdl", testModel(4, part{0, testMaterial([]option{{"SPECULARMODE", 1}, {"SWITCH_SHADOWRECEIVE", -1}, {"SWITCH_SPECULAR", -1}},
			value{"Switch_Dissolve", 0, make([]byte, 4)}, testValues[2])}, part{2, testBones(4)}, part{4, []byte("shape")}))
		is("asset/common/model_info/ef_ice.mi", []byte("JSON info"))
		is("asset/dx11/image/ef_snow.dds", testPicture)
		is("voice/wav/v_5333.wav", []byte("RIFFjp"))
		is("voice_en/wav/v_5333.wav", []byte("RIFFen"))
		if _, there := a.files["asset/common/model/ef_known.mdl"]; there {
			t.Error("replaced a model of the 1st Chapter")
		}
	}
	if !same(was, listing(t, dir)) {
		t.Error("the 2nd Chapter changed")
	}
}

// Anything unexpected in the 2nd Chapter stops the app too.
func TestSequelRefuses(t *testing.T) {
	clip, ice := "asset/common/model/chr0118_m_btl_chain_01.mdl", "asset/common/model/ef_ice.mdl"
	set := func(name string, b []byte) func(map[string][]byte) { return func(f map[string][]byte) { f[name] = b } }
	drop := func(name string) func(map[string][]byte) { return func(f map[string][]byte) { delete(f, name) } }
	for what, c := range map[string]struct {
		one bool // the archive is one of the 1st Chapter
		pac string
		fn  func(map[string][]byte)
	}{
		"no clip":                {false, "asset_common_model", drop(clip)},
		"a newer model":          {false, "asset_common_model", set(clip, testModel(6, part{2, testBones(5)}))},
		"other bones":            {false, "asset_common_model", set(clip, testModel(5, part{2, testBones(4)}))},
		"half a model":           {false, "asset_common_model", set(clip, testModel(5, part{2, testBones(5)})[:90])},
		"a wrong size":           {false, "asset_common_model", func(f map[string][]byte) { f[clip][8]++ }},
		"a new movement":         {false, "asset_common_model", func(f map[string][]byte) { f[clip] = bytes.Replace(f[clip], words32(16, 0, 0), words32(17, 0, 0), 1) }},
		"no shader":              {false, "asset_common_model", set(ice, testModel(5, part{0, testMaterial([]option{{"SWITCH_NEW", -1}})}))},
		"a picture nobody has":   {false, "asset_common_model", func(f map[string][]byte) { f[ice] = bytes.Replace(f[ice], []byte("ef_known"), []byte("ef_other"), 1) }},
		"no effect":              {false, "vfx", drop("vfx/battle/sc0118_20_1.vfx")},
		"an effect like the old": {false, "vfx", set("vfx/battle/sc0118_20_1.vfx", []byte("XXXX"))},
		"a broken picture":       {false, "image", func(f map[string][]byte) { f["asset/dx11/image/ef_snow.dds"] = packLZ4()[:20] }},
		"not a picture":          {false, "image", set("asset/dx11/image/ef_snow.dds", []byte("PNG"))},
		"no voice":               {false, "voice_en", drop("voice_en/wav/v_5333.wav")},
		"no voice row": {false, "table_de", func(f map[string][]byte) {
			le.PutUint32(f["table_de/t_voice.tbl"][blockAt(f["table_de/t_voice.tbl"], 0)+40:], 2)
		}},
		"other moves": {false, "script_de", set("script_de/ani/chr0118.dat", testScript(map[string]int{"AniBtlCraft01": 1}))},
		"changed moves": {false, "script_en", func(f map[string][]byte) {
			m := map[string]int{}
			for _, n := range loeweLater.moves {
				m[n] = 2
			}
			f["script_en/ani/chr0118.dat"] = testScript(m)
		}},
		"no fight":               {false, "script_en", drop("script_en/ai/ai_chr0118_e00.dat")},
		"the 1st has the clip":   {true, "asset_common_model", set(clip, nil)},
		"the 1st has the effect": {true, "vfx", set("vfx/battle/sc0118_20_1.vfx", nil)},
		"the 1st has the voice": {true, "table_en", func(f map[string][]byte) {
			le.PutUint32(f["table_en/t_voice.tbl"][blockAt(f["table_en/t_voice.tbl"], 0):], 5333)
		}},
		"the 1st has other shaders": {true, "shader", func(f map[string][]byte) { clear(f); f["x"] = nil }},
	} {
		pac := testGame(t)
		dir := testSequel(t, pac)
		if _, err := buildMod(pac, []string{"loewe"}, nil, games{sequel: dir}, true); err != nil {
			t.Fatal(what, err)
		}
		where := dir
		if c.one {
			where = pac
		}
		change(t, where, c.pac+".pac", c.fn)
		if _, err := buildMod(pac, []string{"loewe"}, nil, games{sequel: dir}, true); err == nil {
			t.Error("did not notice:", what)
		} else if !c.one && !errors.Is(err, errUnknownSequel) {
			t.Error("does not say that it is the 2nd Chapter:", what, err)
		}
		if _, err := buildMod(pac, []string{"loewe"}, nil, games{}, false); err != nil {
			t.Error("the other Loewe needs it:", what, err)
		}
	}
}

func TestSequelSwitch(t *testing.T) {
	a, pac, _ := testApp(t)
	t.Setenv("PLAYASLOEWE_SEQUEL", "")
	a.cfg.Away = []string{"walter", "luciola", "mueller", "renne", "bleublanc", "shizuna", "yun"} // they need other games too
	if s := a.state(); s.Sequel != (sequelInfo{}) || !errors.Is(a.setSequel(true), errNoSequel) || a.cfg.Sequel {
		t.Error("switched to something that isn't there")
	}
	dir := testSequel(t, pac)
	game := listing(t, pac)
	if err := a.setSequel(true); err != nil {
		t.Fatal(err)
	}
	if s := a.state(); s.Sequel != (sequelInfo{true, true}) || s.Mod != "out" || s.Problem != "" || !same(game, listing(t, pac)) {
		t.Errorf("%+v", s)
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(pac, modFile)
	later, _ := os.ReadFile(file)
	if err := a.setCrafts(edits{"11707": {"power": 500}, "11706": {"1.3": 3}}); err != nil || a.state().Stale {
		t.Error(err)
	}
	a.setCrafts(edits{})
	if err := a.setWho([]string{"richard"}); err != nil || a.state().Stale {
		t.Error(err)
	}
	// Back to the other one, without a change in who joins, and forth again.
	if err := a.setSequel(false); err != nil {
		t.Fatal(err)
	}
	m, _, _ := readMark(file)
	if s := a.state(); m.Sequel || s.Stale || s.People[0].Joins || !s.People[1].Joins || s.Sequel.On {
		t.Errorf("%+v %+v", m, s)
	}
	a.setWho([]string{"loewe", "richard"})
	if err := a.setSequel(true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, later) {
		t.Error("not the same as before")
	}
	b, _ := os.ReadFile(filepath.Join(a.dir, "settings.json"))
	if !strings.Contains(string(b), `"sequel": true`) {
		t.Error(string(b))
	}

	// The 2nd Chapter is gone: what is in the game stays, and he can still be switched back or removed.
	os.Rename(dir, dir+"x")
	if s := a.state(); s.Mod != "in" || s.Problem == "" || s.Sequel != (sequelInfo{false, true}) {
		t.Errorf("%+v", s)
	}
	if a.install() == nil || a.setWho([]string{"loewe"}) == nil || a.setCrafts(edits{"11701": {"power": 1}}) == nil {
		t.Error("changed it without the 2nd Chapter")
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, later) || len(a.cfg.Away) != 7 || len(a.cfg.Crafts) != 0 {
		t.Error("half a change")
	}
	if err := a.setSequel(false); err != nil || a.state().Problem != "" {
		t.Error(err)
	}
	os.Rename(dir+"x", dir)
	a.setSequel(true)

	// An update of the 2nd Chapter is noticed, and one the app doesn't know changes nothing.
	change(t, dir, "script_en.pac", func(f map[string][]byte) { f["script_en/ani/chr0118.dat"] = testScript(map[string]int{"x": 1}) })
	os.Chtimes(filepath.Join(dir, "script_en.pac"), time.Now(), time.Now().Add(time.Hour))
	if s := a.state(); s.Problem == "" || !strings.Contains(s.Problem, "2nd Chapter") {
		t.Errorf("%+v", s)
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, later) {
		t.Error("half a change")
	}
	a.setSequel(false)
	if a.setSequel(true) == nil || a.cfg.Sequel || a.state().Stale {
		t.Error("switched to one it doesn't know")
	}
	if err := a.remove(); err != nil || !same(game, listing(t, pac)) {
		t.Error("something is left", err)
	}

	h := a.routes()
	for body, code := range map[string]int{`{}`: 400, `{"on":false}`: 200, `{"on":"yes"}`: 400} {
		r := httptest.NewRequest("POST", "http://"+a.host+"/api/sequel", strings.NewReader(body))
		r.Header.Set("X-Token", "t")
		w := httptest.NewRecorder()
		if h.ServeHTTP(w, r); w.Code != code {
			t.Error(body, w.Code, w.Body)
		}
	}
}

func TestLZ4(t *testing.T) {
	if b, err := unLZ4(packLZ4()); err != nil || !bytes.Equal(b, testPicture) {
		t.Fatalf("%d %v", len(b), err)
	}
	if b, err := unLZ4([]byte("DDS plain")); err != nil || string(b) != "DDS plain" {
		t.Error(err)
	}
	whole := packLZ4()
	for n := 7; n < len(whole); n++ {
		if _, err := unLZ4(whole[:n]); err == nil {
			t.Error("took the first", n)
		}
	}
	for i := range whole { // never crashes, whatever is in it
		for _, v := range []byte{0, 1, 0x7F, 0xFF} {
			b := bytes.Clone(whole)
			b[i] = v
			unLZ4(b)
		}
	}
}

// The numbers of the effects, as the two games have them.
func TestNumbers(t *testing.T) {
	for from, to := range map[int]int{263: 163, 201: 101, 5040: 5020, 5080: 5060, 5096: 5020, 5101: 5025, 5110: 5020, 5001: 5001, 341: 241, 163: 0, 5060: 0, 5120: 0} {
		if n, ok := oldEffect(from); n != to || ok != (to != 0) {
			t.Error(from, n, ok)
		}
	}
	for from, to := range map[int]int{30: 16, 45: 31, 70: 48, 86: 32, 95: 35, 103: 19, 152: 70, 87: 36, 91: 38, 46: 39, 48: 41, 1: 1, 226: 126, 248: 148, 60: 0, 130: 0} {
		if n, ok := oldPlace(from); n != to || ok != (to != 0) {
			t.Error(from, n, ok)
		}
	}
}

// The second S-Craft may only hide those in the fight. Hiding everyone on the map left the enemies of
// the next fight invisible (0.7.0). Walter's does the same.
func TestHidesOnlyFighters(t *testing.T) {
	b, err := os.ReadFile("testdata/scraft_later.dat")
	if err != nil {
		t.Fatal(err)
	}
	s, err := openScript(b)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := s.describe(s.find("AniBtlSCraft10"))
	changed := s.detour(loeweLater.detours[0])
	after, err := changed.describe(changed.find("AniBtlSCraft10"))
	if err != nil || strings.Count(before, "chr_set_flag") != 6 || strings.Count(after, "chr_set_flag") != 4 || strings.Count(after, "AniBtlHideForScene") != 2 { // in the code and in the list of calls
		t.Error(before, after, err)
	}
	if again, _ := s.describe(s.find("AniBtlSCraft10")); again != before {
		t.Error("the original changed")
	}
	// The second value works too, and one that isn't there changes nothing.
	d := detour{"AniBtlSCraft10", "chr_set_flag", 1, 16, "Other"}
	if changed = s.detour(d); strings.Count(func() string { d, _ := changed.describe(changed.find("AniBtlSCraft10")); return d }(), "Other") != 2 {
		t.Error("the second value")
	}
	d.is = 17
	if changed = s.detour(d); func() string { d, _ := changed.describe(changed.find("AniBtlSCraft10")); return d }() != before {
		t.Error("another value")
	}
	for _, p := range people {
		if p.sequel == nil {
			continue
		}
		mine := own(p.fromSequel().more)
		for _, d := range p.sequel.detours {
			if mine.find(d.to) < 0 {
				t.Error("nothing takes over", d)
			}
		}
	}
	if d := walterLater.detours[0]; d.call != "chr_set_flag" || d.is != everyone {
		t.Error("his S-Craft hides everyone")
	}
}

// Walter is only in the 2nd Chapter.
func TestWalter(t *testing.T) {
	pac := testGame(t)
	if _, err := buildMod(pac, []string{"walter"}, nil, games{}, false); !errors.Is(err, errNoSequel) {
		t.Error("made him without the 2nd Chapter", err)
	}
	dir := testSequel(t, pac)
	open := func(wanted []string, later bool) *archive {
		b, err := buildMod(pac, wanted, nil, games{sequel: dir}, later)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "mod.pac")
		put(t, path, b)
		a, err := openArchive(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(a.close)
		if m, ok, _ := readMark(path); !ok || m.Sequel != later || !slices.Equal(m.People, wanted) {
			t.Error(m)
		}
		return a
	}
	for _, later := range []bool{false, true} {
		wanted := []string{"loewe", "walter"}
		a := open(wanted, later)
		for _, l := range []string{"_en", "_de"} {
			checkBuilt(t, a, "table"+l+"/", "script"+l+"/", wanted, later)
			b, _ := a.read("table" + l + "/t_btl_voice.tbl")
			tb, _ := openTable(b)
			rows, err := tb.rows("BTLVoiceTable", 88)
			if err != nil || len(rows) != 5+4+4+8 || le.Uint32(rows[13]) != 59055 || le.Uint32(rows[13][12:]) != 22 || le.Uint32(tb.b[le.Uint32(rows[13][48:]):]) != 12071 {
				t.Error("what he says in a fight", len(rows), err)
			}
			b, _ = a.read("table" + l + "/t_voice.tbl")
			tb, _ = openTable(b)
			n := len(walterLater.voices)
			if later {
				n += len(loeweLater.voices)
			}
			if rows, err = tb.rows("VoiceTableData", 40); err != nil || len(rows) != 1+n || le.Uint64(rows[len(rows)-1]) != 12113 || tb.at(rows[len(rows)-1], 8) != "v_5113" {
				t.Error("voices", len(rows), err)
			}
		}
		for _, n := range []string{"st_c0120", "fc_c0120", "avfc0120", "sn_c0120", "at_c0120", "st_c0108"} {
			if b, err := a.read("asset/dx11/image/" + n + ".dds"); err != nil || !bytes.HasPrefix(b, []byte("DDS ")) {
				t.Error(n, err)
			}
		}
		if b, err := a.read("asset/common/model_info/chr0120.mi"); err != nil || string(b) != "JSON Walter" {
			t.Error(string(b), err)
		}
		// His face is drawn like the others here.
		face := writeMaterials([]material{{name: "face", shader: "chr_skin", kind: "x", pictures: []string{"ef_known", "ef_snow"}, picture: [][]byte{make([]byte, 20), make([]byte, 20)},
			values: []value{{"Shine_g", 2, make([]byte, 8)}}, switches: []option{{"SWITCH_TOONMAP", -1}}, rest: make([]byte, 28)}})
		if b, err := a.read("asset/common/model/chr0120.mdl"); err != nil || !bytes.Equal(b, testModel(4, part{0, face}, part{2, testBones(4)}, part{4, []byte("Walter")})) {
			t.Error("his model", err)
		}
		if _, there := a.files["asset/common/model/chr0118_m_btl_chain_01.mdl"]; there != later {
			t.Error("the other Loewe")
		}
	}
	// If he doesn't join, there is only someone in his place, and nothing of the 2nd Chapter.
	a := open([]string{"loewe"}, false)
	for n := range a.files {
		if strings.Contains(n, "chr0120") && !strings.Contains(n, "chr0120p") || strings.Contains(n, "c0120") {
			t.Error(n)
		}
	}
	for what, c := range map[string]struct {
		pac string
		fn  func(map[string][]byte)
	}{
		"no model":    {"asset_common_model", func(f map[string][]byte) { delete(f, "asset/common/model/chr0120_face.mdl") }},
		"no settings": {"asset_common_model_info", func(f map[string][]byte) { delete(f, "asset/common/model_info/chr0120.mi") }},
		"no icon":     {"image", func(f map[string][]byte) { delete(f, "asset/dx11/image/at_c0120.dds") }},
		"a new way to draw him": {"asset_common_model", func(f map[string][]byte) {
			f["asset/common/model/chr0120.mdl"] = bytes.Replace(f["asset/common/model/chr0120.mdl"], []byte("SWITCH_TOONMAP"), []byte("SWITCH_TOONMAX"), 1)
		}},
		"other moves": {"script_de", func(f map[string][]byte) {
			f["script_de/ani/chr0120.dat"] = testScript(map[string]int{"AniBtlCraft01": 1})
		}},
		"no fight": {"script_en", func(f map[string][]byte) { delete(f, "script_en/"+walterLater.fight) }},
	} {
		pac := testGame(t)
		dir := testSequel(t, pac)
		change(t, dir, c.pac+".pac", c.fn)
		if _, err := buildMod(pac, []string{"walter"}, nil, games{sequel: dir}, false); !errors.Is(err, errUnknownSequel) {
			t.Error("did not notice:", what, err)
		}
		if _, err := buildMod(pac, []string{"loewe", "richard"}, nil, games{sequel: dir}, false); err != nil {
			t.Error("the others need it:", what, err)
		}
	}
}

func TestWalterJoins(t *testing.T) {
	a, pac, _ := testApp(t)
	t.Setenv("PLAYASLOEWE_SEQUEL", "")
	if s := a.state(); s.People[2].Joins || s.People[2].From != "sequel" || s.Problem != "" || !errors.Is(a.setWho([]string{"walter"}), errNoSequel) || len(a.cfg.Away) != 0 {
		t.Error("joins from a game that isn't there")
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	dir := testSequel(t, pac)
	if s := a.state(); s.People[2].Joins || s.Stale || s.Problem != "" { // he is new, so the player decides
		t.Errorf("%+v", s)
	}
	if err := a.setWho([]string{"richard", "walter"}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(pac, modFile)
	with, _ := os.ReadFile(file)
	if s := a.state(); !s.People[2].Joins || s.Stale || s.Sequel.On || s.Problem != "" {
		t.Errorf("%+v", s)
	}
	if err := a.setCrafts(edits{"12002": {"power": 500, "2.3": 1}, "walter.62": {"power": 150}, "walter.stats": {"STR": 100}}); err != nil || a.state().Stale {
		t.Error(err)
	}
	if a.setCrafts(edits{"12001": {"1.1": 1000}}) == nil || a.setCrafts(edits{"12006": {"power": 1}}) == nil {
		t.Error("took anything")
	}
	if err := a.setCrafts(edits{"12001": {"1.1": 999}}); err != nil {
		t.Error("a chance can be higher than 100:", err)
	}
	a.setCrafts(edits{})
	if b, _ := os.ReadFile(file); !bytes.Equal(b, with) {
		t.Error("not the same as before")
	}

	// The 2nd Chapter is gone: he stays as he is in the game, and can still leave.
	os.Rename(dir, dir+"x")
	if s := a.state(); s.Problem == "" || !s.People[2].Joins || s.Sequel.Found {
		t.Errorf("%+v", s)
	}
	if a.setWho([]string{"walter"}) == nil || a.install() == nil {
		t.Error("changed it without the 2nd Chapter")
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, with) {
		t.Error("half a change")
	}
	if err := a.setWho([]string{"richard"}); err != nil {
		t.Fatal(err)
	}
	if s := a.state(); s.Problem != "" || s.Stale || s.People[2].Joins || !s.People[1].Joins {
		t.Errorf("%+v", s)
	}

	// With both from there, switching one off has to work, or neither could go.
	for i, off := range []func() error{
		func() error { return a.setWho([]string{"loewe", "richard"}) },
		func() error { return a.setSequel(false) },
		func() error { return a.setWho(nil) },
	} {
		os.Rename(dir+"x", dir)
		if err := errors.Join(a.setWho([]string{"loewe", "richard", "walter"}), a.setSequel(true)); err != nil {
			t.Fatal(err)
		}
		os.Rename(dir, dir+"x")
		if err := off(); err != nil {
			t.Fatal(i, err)
		}
		if s := a.state(); s.Problem != "" || s.Stale || s.Sequel.On || s.People[2].Joins || s.People[0].Joins != (i < 2) || s.People[1].Joins != (i < 2) || !slices.Contains(a.cfg.Away, "walter") {
			t.Errorf("%d %+v", i, s)
		}
	}
}

// Luciola comes from there too, with her copy, and with a giant whose flames the app has to draw itself.
func TestLuciola(t *testing.T) {
	giant := func(pictures ...string) []byte {
		m := material{name: "body", shader: "fdk_new", kind: "x", pictures: pictures, values: testValues[2:], switches: []option{{"SWITCH_NEW", -1}}, rest: make([]byte, 28)}
		for range pictures {
			m.picture = append(m.picture, make([]byte, 20))
		}
		return testModel(5, part{0, writeMaterials([]material{m})}, part{2, testBones(5)})
	}
	pac := testGame(t)
	dir := testSequel(t, pac)
	wanted := []string{"loewe", "walter", "luciola"}
	b, err := buildMod(pac, wanted, nil, games{sequel: dir}, false)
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
	for _, l := range []string{"_en", "_de"} {
		checkBuilt(t, a, "table"+l+"/", "script"+l+"/", wanted, false)
		b, _ := a.read("table" + l + "/t_btl_voice.tbl")
		tb, _ := openTable(b)
		rows, err := tb.rows("BTLVoiceTable", 88)
		if err != nil || len(rows) != 5+4+4+8+8 {
			t.Error("what they say in a fight", len(rows), err)
		}
		for i, line := range []uint32{12141, 12138, 12157, 12159, 12145, 12147, 12141, 12153} {
			if r := rows[21+i]; le.Uint32(r) != 59057 || le.Uint32(tb.b[le.Uint32(r[48:]):]) != line {
				t.Error("what she says in a fight", i, le.Uint32(r), le.Uint32(tb.b[le.Uint32(r[48:]):]))
			}
		}
		hers, err := a.script("script" + l + "/ani/chr5122p.dat")
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"MakeCopy", "FaceAndLetGo", "AniBtlReinit", "AniBtlShadowPlace", "AniBtlSCraft00", "AniBtlCraft04"} {
			if hers.find(n) < 0 {
				t.Error("no", n)
			}
		}
		if s, err := a.script("script" + l + "/ai/ai_chr5122p.dat"); err != nil || s.find("SummonTable") < 0 {
			t.Error("no copy", err)
		}
		copied, err := a.script("script" + l + "/ai/ai_chr5122p_e01.dat")
		if err != nil {
			t.Fatal(err)
		}
		if c, err := crafts(copied); err != nil || len(c) != 2 || c["1002 AniBtlCraft02"] != "Firestorm"+"script"+l+"/" || c["1003 AniBtlCraft03"] != "Tempest Dance"+"script"+l+"/" {
			t.Error("crafts of her copy", c, err)
		}
	}
	for _, n := range []string{"st_c5122", "fc_c5122", "avfc5122", "sn_c5122", "at_c5122", "ef_luciola_fire", "st_c0120"} {
		if b, err := a.read("asset/dx11/image/" + n + ".dds"); err != nil || !bytes.HasPrefix(b, []byte("DDS ")) {
			t.Error(n, err)
		}
	}
	// Without her, there is only someone in her place.
	b, _ = buildMod(pac, []string{"walter"}, nil, games{sequel: dir}, false)
	put(t, path+"2", b)
	if a, err = openArchive(path + "2"); err != nil {
		t.Fatal(err)
	}
	defer a.close()
	for n := range a.files {
		if strings.Contains(n, "luciola") || strings.Contains(n, "5122") && !strings.Contains(n, "chr5122p") {
			t.Error(n)
		}
	}
	// A giant that is drawn in another way stops the app.
	change(t, dir, "asset_common_model.pac", func(f map[string][]byte) { f["asset/common/model/chr5122_c99.mdl"] = giant("ef_known") })
	if _, err := buildMod(pac, []string{"luciola"}, nil, games{sequel: dir}, false); !errors.Is(err, errUnknownSequel) {
		t.Error("did not notice", err)
	}
}

// Bleublanc brings a copy too, whose picture comes after those of the other two.
func TestBleublanc(t *testing.T) {
	pac := testGame(t)
	dir := testSequel(t, pac)
	for _, wanted := range [][]string{{"luciola", "bleublanc"}, {"bleublanc"}} {
		b, err := buildMod(pac, wanted, nil, games{sequel: dir}, false)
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
		for _, l := range []string{"_en", "_de"} {
			checkBuilt(t, a, "table"+l+"/", "script"+l+"/", wanted, false)
			b, _ := a.read("table" + l + "/t_btl_voice.tbl")
			tb, _ := openTable(b)
			rows, err := tb.rows("BTLVoiceTable", 88)
			if err != nil {
				t.Fatal(err)
			}
			for i, line := range []uint32{11998, 12000, 12022, 12024, 12021, 11999, 12001, 12021} {
				if r := rows[len(rows)-8+i]; le.Uint32(r) != 59054 || le.Uint32(tb.b[le.Uint32(r[48:]):]) != line {
					t.Error("what he says in a fight", i, le.Uint32(r), le.Uint32(tb.b[le.Uint32(r[48:]):]))
				}
			}
			his, err := a.script("script" + l + "/ani/chr0123p.dat")
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range []string{"MakeCopy", "ShadeAndLetGo", "GrowsBig", "AniBtlReinit", "AniBtlShadowPlace", "AniBtlSCraft00", "AniBtlCraft07"} {
				if his.find(n) < 0 {
					t.Error("no", n)
				}
			}
			if s, err := a.script("script" + l + "/ai/ai_chr0123p.dat"); err != nil || s.find("SummonTable") < 0 {
				t.Error("no copy", err)
			}
			copied, err := a.script("script" + l + "/ai/ai_chr0123p_e01.dat")
			if err != nil {
				t.Fatal(err)
			}
			if c, err := crafts(copied); err != nil || len(c) != 2 || c["1003 AniBtlCraft03"] != "Wild Card"+"script"+l+"/" || c["1005 AniBtlCraft05"] != "Magic-A-Pom"+"script"+l+"/" {
				t.Error("crafts of his copy", c, err)
			}
		}
		for _, n := range []string{"st_c0123", "fc_c0123", "avfc0123", "sn_c0123", "at_c0123"} {
			if b, err := a.read("asset/dx11/image/" + n + ".dds"); err != nil || !bytes.HasPrefix(b, []byte("DDS ")) {
				t.Error(n, err)
			}
		}
	}
}

// Mueller has a model and animations with names that the 1st Chapter uses for others, pictures from there, and
// crafts that do something to himself. Renne has some of her pictures from there.
func TestMuellerAndRenne(t *testing.T) {
	pac := testGame(t)
	dir := testSequel(t, pac)
	taken := map[string][]byte{"asset/common/model/ef_known.mdl": []byte("old"), "asset/common/model/chr0112.mdl": []byte("someone else")}
	for _, c := range muellerLater.clips {
		taken["asset/common/model/chr0112_m_"+c+".mdl"] = []byte("someone else")
	}
	put(t, filepath.Join(pac, "asset_common_model.pac"), packArchive(taken))
	wanted := []string{"mueller", "renne"}
	b, err := buildMod(pac, wanted, nil, games{sequel: dir}, false)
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
	for n := range a.files {
		if strings.HasPrefix(n, "asset/common/") && strings.Contains(n, "chr0112") {
			t.Error("replaces", n)
		}
	}
	for _, n := range []string{"model/chr0161.mdl", "model_info/chr0161.mi", "model/chr0161_m_wait.mdl", "model/chr5121.mdl", "model/chr5121_m_wait.mdl", "model/equ0130.mdl"} {
		if _, there := a.files["asset/common/"+n]; !there {
			t.Error("no", n)
		}
	}
	for _, l := range []string{"_en", "_de"} {
		checkBuilt(t, a, "table"+l+"/", "script"+l+"/", wanted, false)
		b, _ := a.read("table" + l + "/t_btl_voice.tbl")
		tb, _ := openTable(b)
		rows, err := tb.rows("BTLVoiceTable", 88)
		if err != nil || len(rows) != 5+4+4+len(muellerLater.calls)+len(renneLater.calls) {
			t.Fatal("what they say in a fight", len(rows), err)
		}
		for i, c := range muellerLater.calls {
			r := rows[5+4+4+i]
			if le.Uint32(r) != 59060 || le.Uint32(r[4:]) != c.with || le.Uint32(r[12:]) != c.kind || int(le.Uint64(r[56:])) != len(c.lines) || int(le.Uint64(r[80:])) != len(c.lines) {
				t.Error("row", i, r)
			}
			for k, v := range c.lines {
				if !slices.Contains(muellerLater.voices, v) || uint64(le.Uint32(tb.b[int(le.Uint64(r[48:]))+4*k:])) != v+7000 || len(c.lines) > 1 && int(tb.b[int(le.Uint64(r[72:]))+k]) != 100/len(c.lines) {
					t.Error("line", i, k)
				}
			}
		}
		his, err := a.script("script" + l + "/ani/chr0112p.dat")
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"NotAPom", "WaitForClip", "AniFieldAttack3", "AniBtlCraft04B", "AniBtlSCraft00"} {
			if his.find(n) < 0 {
				t.Error("no", n)
			}
		}
	}
	// His own faces, moved to where the 1st Chapter looks for them.
	b, _ = a.read("asset/dx11/image/fc_c0112.dds")
	at := func(b []byte, x, y int) uint32 { return le.Uint32(b[148+16*(y/4*64+x/4):]) }
	if len(b) != 148+64*64*16 || le.Uint32(b[16:]) != 256 || at(b, 0, 0) != 0 || at(b, 132, 4) != 128+33 || at(b, 144, 32) != 52*128+2 || at(b, 112, 104) != 26*128+28 || at(b, 252, 252) != 63*128+63 || at(b, 4, 160) != 64 {
		t.Error("faces of Mueller", len(b))
	}
	b, _ = a.read("asset/dx11/image/fc_c5121.dds")
	mine := picture("scythe_faces")
	if len(b) != len(mine) || at(b, 112, 104) != 26*128+28 || !bytes.Equal(b[:148+16*64*26], mine[:148+16*64*26]) {
		t.Error("faces of Renne", len(b))
	}
	for n, mine := range map[string]string{"st_c0112": "", "sn_c0112": "", "avfc0112": "", "at_c0112": "", "avfc5121": "", "at_c5121": "", "st_c5121": "scythe", "sn_c5121": "scythe_name"} {
		want := testPicture
		if mine != "" {
			want = picture(mine)
		}
		if b, err := a.read("asset/dx11/image/" + n + ".dds"); err != nil || !bytes.Equal(b, want) {
			t.Error(n, err)
		}
	}
	for _, change := range []func([]byte){func(b []byte) { le.PutUint32(b[16:], 256) }, func(b []byte) { le.PutUint32(b[128:], 71) }} {
		b := testFaces()
		change(b)
		if _, err := oldFaces(b, ""); err == nil {
			t.Error("took another kind of picture")
		}
	}
}

// Without its fingerprint, the app would take any script.
func TestPrints(t *testing.T) {
	for _, p := range people {
		if p.sequel != nil && !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(p.sequel.print) {
			t.Error(p.key, p.sequel.print)
		}
		if p.sequel == nil {
			continue
		}
		for _, c := range p.sequel.calls {
			for _, v := range c.lines {
				if !slices.Contains(p.sequel.voices, v) {
					t.Error(p.key, "has no line", v)
				}
			}
		}
	}
}

// Parts with bones need other shaders than the rest.
func TestMovingMaterials(t *testing.T) {
	mesh := func(material, bones uint32) []byte {
		in := le.AppendUint32(le.AppendUint32(le.AppendUint32(le.AppendUint32(le.AppendUint32(nil, 1), material), 30), 4), bones)
		b := le.AppendUint32([]byte("\x04part"), uint32(len(in)))
		return append(le.AppendUint32(append(b, in...), 4), 0, 0, 0, 0)
	}
	b := testModel(5, part{1, slices.Concat([]byte{3, 0, 0, 0}, mesh(0, 0), mesh(2, 6), mesh(1, 0))})
	if m := movingMaterials(b); len(m) != 1 || !m[2] {
		t.Error(m)
	}
}

// With two from the 2nd Chapter and that game gone, each of them can still be switched off. Both go.
func TestBothGuests(t *testing.T) {
	a, pac, _ := testApp(t)
	dir := testSequel(t, pac)
	if s := a.state(); len(s.People) != 9 || s.People[7].Joins || !s.People[3].Joins || s.Problem != "" {
		t.Errorf("%+v", s)
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	if err := a.setCrafts(edits{"12204": {"cost": 40, "0.1": 90, "1.1": 0, "2.3": 3}, "12201": {"recovery": 50}, "luciola.62": {"power": 150}, "luciola.stats": {"ATS": 100}}); err != nil || a.state().Stale {
		t.Error(err)
	}
	if a.setCrafts(edits{"12201": {"power": 100}}) == nil || a.setCrafts(edits{"12204": {"power": 100}}) == nil {
		t.Error("gave power to a craft without damage")
	}
	a.setCrafts(edits{})
	for i, who := range [][]string{{"loewe", "richard", "luciola"}, {"loewe", "richard", "walter"}, {"walter"}, {}} {
		for _, later := range []bool{false, true} {
			if err := errors.Join(a.setWho([]string{"loewe", "richard", "walter", "luciola", "mueller", "renne", "bleublanc"}), a.setSequel(later)); err != nil {
				t.Fatal(i, err)
			}
			os.Rename(dir, dir+"x")
			if err := a.setWho(who); err != nil {
				t.Fatal(i, later, err)
			}
			if s := a.state(); s.Problem != "" || s.Stale || s.Sequel.On || s.People[2].Joins || s.People[3].Joins || s.People[4].Joins || s.People[5].Joins || s.People[6].Joins || s.People[0].Joins != (i < 2) ||
				!slices.Contains(a.cfg.Away, "walter") || !slices.Contains(a.cfg.Away, "luciola") {
				t.Errorf("%d %+v", i, s)
			}
			os.Rename(dir+"x", dir)
		}
	}
	// But nobody can come from there.
	os.Rename(dir, dir+"x")
	if !errors.Is(a.setWho([]string{"loewe", "luciola"}), errNoSequel) {
		t.Error("joins from a game that isn't there")
	}
}

// With both real games, everything gets built, in every language.
func TestRealSequel(t *testing.T) {
	pac, dir := pacDirOf(os.Getenv("PLAYASLOEWE_GAME")), sequelDirOf(os.Getenv("PLAYASLOEWE_SEQUEL"))
	if pac == "" || dir == "" {
		t.Skip("PLAYASLOEWE_GAME and PLAYASLOEWE_SEQUEL are not set")
	}
	for _, wanted := range [][]string{{"loewe", "richard", "walter", "luciola", "mueller", "renne", "bleublanc"}, {"walter"}, {}} {
		b, err := buildMod(pac, wanted, nil, games{sequel: dir}, len(wanted) != 1)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(len(b), "bytes")
	}
}

// The 1st Chapter waits for whatever is playing, so Mueller would run on the spot when he goes back to standing.
func TestMuellerStopsRunning(t *testing.T) {
	if !slices.Contains(muellerLater.detours, detour{"AniBtlWait", "chr_wait_animeclip", 1, 0, "WaitForClip"}) {
		t.Error("he waits for the clip that plays")
	}
	// Where a call is sent has to be one of our own functions, or it would be the game's under another name.
	for part, p := range map[string]*sequelPart{"chr0118p2": &loeweLater, "chr0120p": &walterLater, "chr5122p": &luciolaLater, "chr0112p": &muellerLater, "chr5121p": &renneLater, "chr0123p": &bleublancLater} {
		b, err := ownScripts.ReadFile("scripts/" + part + ".dat")
		if err != nil {
			t.Fatal(err)
		}
		own, err := openScript(b)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range p.detours {
			if own.find(d.to) < 0 {
				t.Error(part, "has no", d.to)
			}
		}
	}
}
