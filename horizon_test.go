package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// These tests build a tiny Trails beyond the Horizon next to the tiny 1st Chapter.

// block4 packs bytes as an LZ4 block that only has plain ones.
func block4(b []byte) []byte {
	out := []byte{0xF0}
	n := len(b) - 15
	for ; n >= 255; n -= 255 {
		out = append(out, 255)
	}
	return append(append(out, byte(n)), b...)
}

// packP3A makes one of its archives, with the files packed in all four ways, one after the other.
func packP3A(t *testing.T, files map[string][]byte) []byte {
	var some [][]byte
	for i := range 40 {
		var b []byte
		for k := range 60 {
			b = fmt.Appendf(b, "asset/%d/model_%d effect %x ", i*k%7, k*k, i*i*k)
		}
		some = append(some, b)
	}
	dict, err := zstd.BuildDict(zstd.BuildDictOptions{ID: 7, Contents: some, History: some[0], Offsets: [3]int{1, 4, 8}})
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1))
	with, err := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1), zstd.WithEncoderDict(dict))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	const each = 320
	head := make([]byte, 48)
	copy(head, "PH3ARCV\x00")
	le.PutUint64(head[16:], uint64(len(names)))
	le.PutUint32(head[40:], 16)
	le.PutUint32(head[44:], each)
	list, data := make([]byte, each*len(names)), []byte(nil)
	start := uint64(len(head) + len(list) + 16 + len(dict))
	for i, n := range names {
		b, kind := files[n], uint64(i%4)
		if len(b) < 20 && kind == 1 {
			kind = 2
		}
		switch kind {
		case 1:
			b = block4(b)
		case 2:
			b = plain.EncodeAll(b, nil)
		case 3:
			b = with.EncodeAll(b, nil)
		}
		e := list[each*i:]
		copy(e, n)
		for k, v := range []uint64{kind, uint64(len(b)), uint64(len(files[n])), start + uint64(len(data))} {
			le.PutUint64(e[256+8*k:], v)
		}
		data = append(data, b...)
	}
	return slices.Concat(head, list, []byte("P3ADICT\x00"), le.AppendUint64(nil, uint64(len(dict))), dict, data)
}

// testBC7 is a picture of one color.
func testBC7(w, h int, color [4]uint8) []byte {
	a := newArt(4, 4)
	b := a.dds()[:148]
	le.PutUint32(b[12:], uint32(h))
	le.PutUint32(b[16:], uint32(w))
	var px [16][4]uint8
	for i := range px {
		px[i] = color
	}
	return append(b, bytes.Repeat(toBC7(px), w*h/16)...)
}

const testEffect = `{"version":3,"name":"cut","on":true,"parts":[{"size":1.5,"model":"ef_ice"},{"size":-2,"off":false}],"empty":{},"none":[]}`

// testLayers is an effect with a part that has to go.
const testLayers = `{"VFX":{"Emitter":[{"name":"light","Module":[{"type":"Spawn"},{"type":"MeshRenderer","color":{"Keys":[{"time":0,"value":[1,2,3,0.5]}]}}]},` +
	`{"name":"HIDDEN","Module":[{"type":"Light","scatter_density":0.75,"model_name":"ef_shp_a204"},{"type":"DecalRenderer","color":{"Keys":[{"time":0,"value":[0,0,0,1]},{"time":1,"value":[0,0,0,0.25]}]}}]}]}}`

func TestClearPart(t *testing.T) {
	b, err := packJSON([]byte(testLayers))
	if err != nil {
		t.Fatal(err)
	}
	was := readJSON(t, b)
	out, err := clearPart(b, layer{"HIDDEN", "color"})
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(strings.Replace(was, "[0 0 0 1 ]", "[0 0 0 0 ]", 1), "[0 0 0 0.25 ]", "[0 0 0 0 ]", 1); was == want || readJSON(t, out) != want {
		t.Error(readJSON(t, out))
	}
	if out, err = clearPart(b, layer{"HIDDEN", "scatter_density"}); err != nil || readJSON(t, out) != strings.Replace(was, "scatter_density:0.75", "scatter_density:0", 1) {
		t.Error("a number", err)
	}
	if _, err := clearPart(b, layer{"HIDDEN", "other"}); err == nil {
		t.Error("cleared a setting that isn't there")
	}
	if readJSON(t, b) != was {
		t.Error("changed what it was given")
	}
	if _, err := clearPart(b, layer{"other", "color"}); err == nil {
		t.Error("cleared something that isn't there")
	}
	for i := range b { // whatever is in it, it must not crash
		c := bytes.Clone(b)
		c[i] ^= 0xFF
		clearPart(c, layer{"HIDDEN", "color"})
		clearPart(b[:i], layer{"HIDDEN", "scatter_density"})
	}
}

func TestSolidMarks(t *testing.T) {
	const both = `{"VFX":{"Emitter":[{"Module":[{"type":"%s"},{"type":"Animation","scale":{"Keys":[{"value":[0,0.6,0]},{"value":[9,-0.2,-1]},{"value":[2,0,0]}]}}]}]}}`
	for kind, want := range map[string]string{
		"DecalRenderer": "[0.001 0.6 -0.001 ] [9 0.2 -1 ] [2 0.001 -0.001 ]",
		"MeshRenderer":  "[0 0.6 0 ] [9 -0.2 -1 ] [2 0 0 ]",
	} {
		b, err := packJSON([]byte(fmt.Sprintf(both, kind)))
		if err != nil {
			t.Fatal(err)
		}
		out, err := solidMarks(b)
		if err != nil {
			t.Fatal(kind, err)
		}
		got := strings.Join(regexp.MustCompile(`\[-?[0-9.]+ -?[0-9.]+ -?[0-9.]+ \]`).FindAllString(readJSON(t, out), -1), " ")
		if got != want {
			t.Error(kind, got)
		}
		for i := range b { // whatever is in it, it must not crash
			c := bytes.Clone(b)
			c[i] ^= 0xFF
			solidMarks(c)
			solidMarks(b[:i])
		}
	}
	if b, err := solidMarks([]byte("JSON")); err == nil {
		t.Error("took half an effect", b)
	}
}

func testMaterialWith(pictures ...string) []byte {
	m := material{name: "sword", shader: "monster", kind: "x", pictures: pictures, rest: make([]byte, 28)}
	for range pictures {
		m.picture = append(m.picture, make([]byte, 20))
	}
	return writeMaterials([]material{m})
}

// testHorizon writes that game next to pac, and returns its folder.
func testHorizon(t *testing.T, pac string) string {
	dir := filepath.Join(pac, "..", "..", "..", horizonFolder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(pac, "shader.pac")) {
		for _, n := range []string{"asset_common_model", "vfx", "image", "shader"} {
			put(t, filepath.Join(pac, n+".pac"), packArchive(map[string][]byte{"x/" + n: nil}))
		}
		for _, l := range []string{"_en", "_de"} {
			change(t, pac, "table"+l+".pac", func(f map[string][]byte) {
				f["table"+l+"/t_voice.tbl"] = makeTable(block{"VoiceTableData", 40, [][]byte{row(40, map[int]uint32{0: 1})}})
			})
		}
	}
	change(t, pac, "shader.pac", func(f map[string][]byte) { // for her sword
		for n := range shadersFor("monster", append(slices.Clone(passes), movingPasses...), "") {
			f["asset/dx11/shader/"+n+".fxo"] = nil
		}
	})
	files := map[string]map[string][]byte{}
	for _, n := range horizonFiles {
		files[n] = map[string][]byte{}
	}
	clip := testModel(2, part{2, testBones(4)}, part{3, testMoves(4)})
	tone, err := os.ReadFile("testdata/tone.opus")
	if err != nil {
		t.Fatal(err)
	}
	theirs := []*person{&shizuna, &yun}
	for _, who := range theirs {
		p := who.sequel
		for _, c := range p.clips {
			files["asset_common_model"]["asset/common/model/"+p.clip+c+".mdl"] = clip
		}
		for _, m := range p.models {
			files["asset_common_model"]["asset/common/model/"+m+".mdl"] = testModel(4, part{2, testBones(4)}, part{4, []byte(m)})
		}
		for _, m := range p.settings {
			files["asset_common_model_info"]["asset/common/model_info/"+m+".mi"] = []byte("\ufeff{\"" + m + "\": 1}")
		}
		if p.art.whole != "" {
			files["asset_image"]["asset/dx11/image/"+p.art.whole+".dds"] = testBC7(2048, 2048, [4]uint8{200, 100, 50, 255})
		}
		files["asset_image"]["asset/dx11/image/"+p.art.talks+".dds"] = testBC7(256, 256, [4]uint8{1, 2, 3, 255})
		for _, e := range p.effects {
			if !strings.Contains(e, "/") {
				e = "battle/" + e
			}
			files["vfx"]["vfx/"+e+".vfx"] = []byte(testEffect)
			if l, there := p.clear[e]; there {
				files["vfx"]["vfx/"+e+".vfx"] = []byte(strings.ReplaceAll(testLayers, "HIDDEN", l.part))
			}
		}
	}
	files["asset_common_model"]["asset/common/model/ef_shp_a204.mdl"] = testModel(4, part{2, testBones(4)}, part{4, []byte("the shape of a spark")})
	files["asset_common_model"]["asset/common/model/equ0110.mdl"] = testModel(4, part{0, testMaterialWith("equ0110_00", "equ0110_01")}, part{2, testBones(4)}, part{4, []byte("equ0110")})
	for _, n := range []string{"equ0110_00", "equ0110_01"} {
		files["asset_image"]["asset/dx11/image/"+n+".dds"] = []byte("DDS her " + n)
	}
	// One of his effects has a picture with a name that is taken in the 1st Chapter.
	files["vfx"]["vfx/battle/cr0129_10_1.vfx"] = []byte(strings.Replace(testEffect, "ef_ice", "efet_w002", 1))
	files["asset_image"]["asset/dx11/image/efet_w002.dds"] = []byte("DDS his smoke")
	for _, l := range []string{"", "_eng"} {
		var voices [][]byte
		var said []textRow
		crafts, sounds := [][]byte{row(176, map[int]uint32{0: 2800 | 11<<16})}, map[string]int{}
		for _, who := range theirs {
			need, moves := called(t, own(who.part))["this"], map[string]int{}
			for _, n := range who.sequel.moves {
				moves[n] = need[n]
			}
			files["script"+l]["script"+l+"/"+who.sequel.script] = testScript(moves)
			sounds[who.sequel.sounds[0]] = 1
		}
		at := func(i int) int {
			return blockAt(makeTable(block{"VoiceTableData", 40, [][]byte{row(40, nil)}}), 0) + 40*i
		}
		for _, who := range theirs {
			for _, v := range who.sequel.voices {
				name := fmt.Sprintf("v%s_%d", map[*person]string{&shizuna: "010", &yun: "147"}[who], v)
				said = append(said, textRow{at(len(voices)), 8, name}, textRow{at(len(voices)), 32, "Text" + l})
				voices = append(voices, row(40, map[int]uint32{0: uint32(v)}))
				files["voice"+l]["voice"+l+"/opus/"+name+".opus"] = tone
			}
		}
		for _, c := range shizuna.crafts[1:] {
			n := uint32(0)
			fmt.Sscan(c.boss, &n)
			crafts = append(crafts, row(176, map[int]uint32{0: n | shizunaThere<<16}))
		}
		files["script"+l]["table"+l+"/t_voice.tbl"] = putTexts(makeTable(block{"VoiceTableData", 40, voices}), said)
		b := makeTable(block{"SkillParam", 176, crafts})
		called := []textRow{{blockAt(b, 0), 152, "Someone else's"}}
		for i, c := range shizuna.crafts[1:] {
			called = append(called, textRow{blockAt(b, 0) + 176*(i+1), 152, c.later + l})
		}
		files["script"+l]["table"+l+"/t_skill.tbl"] = putTexts(b, called)
		files["script"+l]["script"+l+"/ani/sound_ani.dat"] = testScript(sounds)
		// The names of his are in the script of the fight against him.
		fight, err := os.ReadFile("testdata/boss_yun.dat")
		if err != nil {
			t.Fatal(err)
		}
		s, err := openScript(fight)
		if err != nil {
			t.Fatal(err)
		}
		if fight, err = s.retext(func(s string) string {
			if strings.HasPrefix(s, "Ani") || len(s) < 5 {
				return s
			}
			return s + "script" + l + "/"
		}); err != nil {
			t.Fatal(err)
		}
		files["script"+l]["script"+l+"/"+yun.sequel.fight] = fight
	}
	for n, f := range files {
		put(t, filepath.Join(dir, n+".p3a"), packP3A(t, f))
	}
	for _, who := range theirs {
		p := who.sequel
		before := p.print
		t.Cleanup(func() { p.print = before })
		p.print = "-"
		_, err = buildMod(pac, []string{who.key}, nil, games{horizon: dir}, false)
		m := regexp.MustCompile(`\(([0-9a-f]{8})\)`).FindStringSubmatch(fmt.Sprint(err))
		if m == nil || !errors.Is(err, errUnknownHorizon) {
			t.Fatal("took scripts it doesn't know:", err)
		}
		p.print = m[1]
	}
	return dir
}

func TestShizuna(t *testing.T) {
	pac := testGame(t)
	if _, err := buildMod(pac, []string{"shizuna"}, nil, games{}, false); !errors.Is(err, errNoHorizon) {
		t.Error("made her without her game", err)
	}
	dir := testHorizon(t, pac)
	if horizonDirOf(dir) != dir || horizonDirOf(pac) != "" || horizonDirOf("") != "" {
		t.Error("where is it")
	}
	was := listing(t, dir)
	wanted := []string{"loewe", "shizuna"}
	b, err := buildMod(pac, wanted, edits{"12605": {"0.2": 6}, "12607": {"power": 999}}, games{horizon: dir}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !same(was, listing(t, dir)) {
		t.Error("the other game changed")
	}
	if b, err = buildMod(pac, wanted, nil, games{horizon: dir}, false); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if again, _ := buildMod(pac, wanted, nil, games{horizon: dir}, false); !bytes.Equal(again, b) {
			t.Fatal("building twice gives different files")
		}
	}
	path := filepath.Join(t.TempDir(), "mod.pac")
	put(t, path, b)
	a, err := openArchive(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.close()
	for _, l := range []string{"_en", "_de"} {
		b, _ := a.read("table" + l + "/t_skill.tbl")
		tb, _ := openTable(b)
		rows, _ := tb.rows("SkillParam", 176)
		levels := ""
		for _, r := range rows {
			if le.Uint16(r[2:]) == 164 && r[16] != 1 {
				levels += fmt.Sprint(le.Uint16(r[138:]), " ", le.Uint16(r[140:]), " ", tb.at(r, 152), ", ")
			}
		}
		if want := "1 0 Duality_eng, 1 1 Raging Blizzard_eng, 1 2 Ninety-Nine Gales_eng, 1 3 Oni-Kagura_eng, 1 4 Spirit Unification_eng, 1 5 Zeroth Gleam_eng, " +
			"200 0 Deep Duality_eng, 200 1 Deep Raging Blizzard_eng, 200 2 Hundred-Demon Gales_eng, 200 3 Shiki-Kagura_eng, 200 5 Nilmoon Gleam_eng, "; levels != want {
			t.Error(levels)
		}
		b, _ = a.read("table" + l + "/t_voice.tbl")
		tb, _ = openTable(b)
		if rows, err := tb.rows("VoiceTableData", 40); err != nil && len(rows) != 0 || !strings.Contains(string(tb.b), "v164_2814\x00") || strings.Contains(string(tb.b), "v010_") {
			t.Error("her lines have the names of others", err)
		}
		// Her turn, her fall and the end of a fight.
		btl, err := a.script("script" + l + "/battle/btlsys.dat")
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"BattleTurnEnd", "BattleDead", "BattlePreEnd"} {
			i, j := btl.find(n), btl.find(n+"OfGame")
			if i < 0 || j < 0 || btl.funcs[i].args != btl.funcs[j].args {
				t.Fatal(n, i, j)
			}
			if d, _ := btl.describe(i); !strings.Contains(d, "btlsys."+n+"OfGame") {
				t.Error(d)
			}
		}
		hers, err := a.script("script" + l + "/ani/chr5117p.dat")
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"AniBtlCraft21", "AniBtlSCraft00B", "SpiritOn", "OnMyTurnEnd", "OnMyFall", "OnFightWon", "SeBattleChr5117"} {
			if hers.find(n) < 0 {
				t.Error("no", n)
			}
		}
		if d, _ := hers.describe(hers.find("SpiritTurns")); !strings.Contains(d, " 4\n") || strings.Contains(d, "90164") {
			t.Error("how long it lasts:", d)
		}
	}
	for _, n := range []string{"st_c5117_c10", "fc_c5117_c10", "avfc5117_c10", "sn_c5117_c10", "at_c5117_c10", "st_c0118_c11"} {
		if b, err := a.read("asset/dx11/image/" + n + ".dds"); err != nil || !bytes.HasPrefix(b, []byte("DDS ")) {
			t.Error(n, err)
		}
	}
	if b, err := a.read("asset/common/model/equ0164.mdl"); err != nil || !bytes.HasSuffix(b, append([]byte("equ0110"), 255, 255, 255, 255)) {
		t.Error("her sword", err)
	}
	if b, err := a.read("asset/common/model/chr5117_m_btl_wait.mdl"); err != nil || !bytes.Equal(b, testModel(4, part{2, testBones(4)}, part{3, testMoves(4)})) {
		t.Error("how she stands", err)
	}
	for _, n := range []string{"asset/common/model_info/chr5117_c10.mi", "asset/common/model_info/equ0164.mi", "vfx/battle/atk_chr5117_0.vfx", "vfx/battle_sys/charge_flash.vfx", "voice/wav/v164_2814.wav", "voice_en/wav/v164_2814.wav"} {
		if b, err := a.read(n); err != nil || !bytes.HasPrefix(b, []byte("JSON")) && !bytes.HasPrefix(b, []byte("RIFF")) {
			t.Error(n, err)
		}
	}
	// The other games have different things with these names.
	if b, err := a.read("asset/common/model/equ0164.mdl"); err != nil || !slices.Equal(modelPictures(b), []string{"equ0164_00", "equ0110_01"}) || le.Uint32(b[8:]) != uint32(len(b)-12-8-len("equ0110")-4) {
		t.Error("the pictures of her sword", modelPictures(b), err)
	}
	if b, err := a.read("asset/dx11/image/equ0164_00.dds"); err != nil || string(b) != "DDS her equ0110_00" {
		t.Error("the picture of her sword", string(b), err)
	}
	if _, there := a.files["vfx/battle/cr0123_40_0.vfx"]; there {
		t.Error("her effect has the name of one of Luciola's")
	}
	if _, err := a.read("vfx/battle/cr5117_40_0.vfx"); err != nil {
		t.Error(err)
	}
	if b, err := a.read("vfx/battle/cr5117_41_2.vfx"); err != nil || !strings.Contains(readJSON(t, b), "scatter_density:0 ") || !strings.Contains(readJSON(t, b), "ef_shp_h204") || strings.Contains(readJSON(t, b), "ef_shp_a204") {
		t.Error("the last cut", err)
	}
	if b, err := a.read("asset/common/model/ef_shp_h204.mdl"); err != nil || !bytes.Contains(b, []byte("the shape of a spark")) {
		t.Error("the shape of the sparks", err)
	}
	if b, err := a.read("vfx/battle/cr5117_41_1.vfx"); err != nil || !strings.Contains(readJSON(t, b), "0.5") || strings.Contains(readJSON(t, b), "0.25") {
		t.Error("the dark on her blade", err)
	}
	for n := range a.files {
		if strings.Contains(n, "equ0110") && !strings.Contains(n, "equ0110_01") || strings.Contains(n, "v010_") {
			t.Error("has the name of something else:", n)
		}
	}

	// Without her, nothing of that game is needed, and fights stay as they are.
	b, err = buildMod(pac, []string{"loewe"}, nil, games{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := readArchive(bytes.NewReader(b), func() {}); err != nil {
		t.Error(err)
	} else if _, there := m.files["script_en/battle/btlsys.dat"]; there {
		t.Error("changed how fights run")
	}
}

// Yun only fights against the party there, so more of him is made here.
func TestYun(t *testing.T) {
	pac := testGame(t)
	if _, err := buildMod(pac, []string{"yun"}, nil, games{}, false); !errors.Is(err, errNoHorizon) {
		t.Error("made him without his game", err)
	}
	dir := testHorizon(t, pac)
	b, err := buildMod(pac, []string{"richard", "shizuna", "yun"}, edits{"12704": {"power": 700, "1.1": 150}}, games{horizon: dir}, false)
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
		b, _ := a.read("table" + l + "/t_skill.tbl")
		tb, _ := openTable(b)
		rows, _ := tb.rows("SkillParam", 176)
		got := ""
		for _, r := range rows {
			if le.Uint16(r[2:]) == 165 {
				got += fmt.Sprint(tb.at(r, 144), " ", tb.at(r, 152), ", ")
			}
		}
		if want := "AniBtlAttack , AniBtlCraft04 Kunaiscript_eng/, AniBtlCraft01 Three Wise Monkeysscript_eng/, AniBtlCraft02 Scattered Cloudsscript_eng/, AniBtlSCraft00 Black Tachi: Flamebinderscript_eng/, "; !strings.HasSuffix(got, want[13:]) {
			t.Error(got)
		}
		his, err := a.script("script" + l + "/ani/chr0129p.dat")
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"AniBtlCraft03", "AniBtlSCraft00", "AniFieldAttack", "CraftBegins", "CraftEnds", "SceneStarts", "SeBattleChr0129"} {
			if his.find(n) < 0 {
				t.Error("no", n)
			}
		}
	}
	for _, n := range []string{"st_c0129", "fc_c0129", "avfc0129", "sn_c0129", "at_c0129"} {
		if b, err := a.read("asset/dx11/image/" + n + ".dds"); err != nil || !bytes.HasPrefix(b, []byte("DDS ")) {
			t.Error(n, err)
		}
	}
	// The 1st Chapter has other things with these names.
	if b, err := a.read("asset/common/model/ef_obj_h001.mdl"); err != nil || !bytes.Contains(b, []byte("ef_obj_w001")) {
		t.Error("the dragon", err)
	}
	if b, err := a.read("asset/common/model_info/ef_obj_h001.mi"); err != nil || !bytes.HasPrefix(b, []byte("JSON")) {
		t.Error("the dragon", err)
	}
	if b, err := a.read("asset/dx11/image/efet_h002.dds"); err != nil || string(b) != "DDS his smoke" {
		t.Error("his smoke", string(b), err)
	}
	if b, err := a.read("vfx/battle/cr0129_10_1.vfx"); err != nil || !strings.Contains(readJSON(t, b), "efet_h002") || strings.Contains(readJSON(t, b), "efet_w002") {
		t.Error("his smoke", err)
	}
	for n := range a.files {
		if strings.Contains(n, "ef_obj_w001.") || strings.Contains(n, "efet_w002") || strings.Contains(n, "v147_") {
			t.Error("has the name of something else:", n)
		}
	}
}

// Anything unexpected in that game stops the app too, and it says which game it is.
func TestShizunaRefuses(t *testing.T) {
	pac := testGame(t)
	dir := testHorizon(t, pac)
	good := map[string][]byte{}
	for _, n := range horizonFiles {
		good[n], _ = os.ReadFile(filepath.Join(dir, n+".p3a"))
	}
	for what, c := range map[string]struct {
		file string
		fn   func(b []byte) []byte
	}{
		"another kind of archive": {"vfx", func(b []byte) []byte { b[0] = 'X'; return b }},
		"far too many files":      {"vfx", func(b []byte) []byte { b[20] = 1; return b }},
		"other entries":           {"vfx", func(b []byte) []byte { b[44] = 8; return b }},
		"half an archive":         {"asset_image", func(b []byte) []byte { return b[:len(b)/2] }},
		"nothing in it":           {"script", func(b []byte) []byte { return b[:20] }},
		"packed in a new way":     {"voice", func(b []byte) []byte { b[48+256] = 9; return b }},
		"another dictionary":      {"script_eng", func(b []byte) []byte { i := bytes.Index(b, []byte("P3ADICT")); b[i+16]++; return b }},
		"a file with another end": {"asset_common_model", func(b []byte) []byte {
			le.PutUint64(b[bytes.Index(b, []byte("asset/common/model/chr5117_c10.mdl"))+256+16:], 3)
			return b
		}},
	} {
		put(t, filepath.Join(dir, c.file+".p3a"), c.fn(bytes.Clone(good[c.file])))
		if _, err := buildMod(pac, []string{"shizuna"}, nil, games{horizon: dir}, false); !errors.Is(err, errUnknownHorizon) {
			t.Error("did not notice:", what, err)
		}
		put(t, filepath.Join(dir, c.file+".p3a"), good[c.file])
	}
	if _, err := buildMod(pac, []string{"shizuna"}, nil, games{horizon: dir}, false); err != nil {
		t.Error(err)
	}
	// The 1st Chapter has another script for fights.
	change(t, pac, "script_de.pac", func(f map[string][]byte) {
		f["script_de/battle/btlsys.dat"] = testScript(map[string]int{"BattleTurnEnd": 0})
	})
	if _, err := buildMod(pac, []string{"shizuna"}, nil, games{horizon: dir}, false); !errors.Is(err, errUnknownGame) {
		t.Error("did not notice other fights:", err)
	}
	if _, err := buildMod(pac, []string{"loewe"}, nil, games{}, false); err != nil {
		t.Error("the others need it:", err)
	}
}

// She joins and leaves like the others, and each game only matters for those who are from there.
func TestShizunaJoins(t *testing.T) {
	a, pac, _ := testApp(t)
	t.Setenv("PLAYASLOEWE_HORIZON", "")
	if s := a.state(); s.Horizon || s.People[7].Joins || s.People[7].From != "horizon" || !errors.Is(a.setWho([]string{"shizuna"}), errNoHorizon) || len(a.cfg.Away) != 0 {
		t.Error("joins from a game that isn't there")
	}
	later, dir := testSequel(t, pac), testHorizon(t, pac)
	if s := a.state(); !s.Horizon || !s.People[7].Joins || s.Problem != "" {
		t.Errorf("%+v", s)
	}
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	if err := a.setCrafts(edits{"12611": {"power": 600, "1.2": 80}, "12605": {"0.2": 9}, "shizuna.62": {"power": 150}, "shizuna.stats": {"STR": 100}}); err != nil || a.state().Stale {
		t.Error(err)
	}
	if a.setCrafts(edits{"12605": {"power": 100}}) == nil {
		t.Error("gave power to a craft without damage")
	}
	a.setCrafts(edits{})
	everyone := []string{}
	for _, p := range people {
		everyone = append(everyone, p.key)
	}
	without := func(keys ...string) []string {
		return slices.DeleteFunc(slices.Clone(everyone), func(k string) bool { return slices.Contains(keys, k) })
	}
	joins := func() (out []string) {
		for _, p := range a.state().People {
			if p.Joins {
				out = append(out, p.ID)
			}
		}
		return out
	}
	from2nd := []string{"walter", "luciola", "mueller", "renne", "bleublanc"}
	for _, c := range []struct {
		gone      []string // these games
		off       string
		want      []string // who is still there
		stillLate bool     // Loewe is still the one from the 2nd Chapter
	}{
		{[]string{dir}, "shizuna", without("shizuna", "yun"), true},
		{[]string{dir}, "yun", without("shizuna", "yun"), true},
		{[]string{later}, "walter", without(from2nd...), false},
		{[]string{later, dir}, "walter", []string{"loewe", "richard"}, false},
		{[]string{later, dir}, "shizuna", []string{"loewe", "richard"}, false},
	} {
		if err := errors.Join(a.setWho(everyone), a.setSequel(true)); err != nil {
			t.Fatal(err)
		}
		for _, d := range c.gone {
			os.Rename(d, d+"x")
		}
		if s := a.state(); s.Problem == "" || s.Mod != "in" {
			t.Errorf("%+v", s)
		}
		if err := a.setWho(without("richard")); err == nil {
			t.Error("changed something else while a game is missing", c)
		}
		if err := a.setWho(without(c.off)); err != nil {
			t.Fatal(c, err)
		}
		if s := a.state(); s.Problem != "" || s.Stale || s.Sequel.On != c.stillLate || !slices.Equal(joins(), c.want) {
			t.Error(c, joins(), s.Problem, s.Stale, s.Sequel)
		}
		for _, d := range c.gone {
			os.Rename(d+"x", d)
		}
	}
	// Loewe goes back to his own version, and she stays.
	if err := errors.Join(a.setWho(everyone), a.setSequel(true)); err != nil {
		t.Fatal(err)
	}
	os.Rename(later, later+"x")
	if err := a.setSequel(false); err != nil || !slices.Equal(joins(), without(from2nd...)) {
		t.Error(err, joins())
	}
	os.Rename(later+"x", later)

	// An update of that game is noticed.
	if err := a.setWho(everyone); err != nil {
		t.Fatal(err)
	}
	change := filepath.Join(dir, "script_eng.p3a")
	b, _ := os.ReadFile(change)
	put(t, change, b[:len(b)-9])
	if s := a.state(); !strings.Contains(s.Problem, "Trails beyond the Horizon") || s.Mod != "in" {
		t.Errorf("%+v", s)
	}
}

// The numbers of commands, effects, threads and voice lines are other ones there.
func TestOldCommands(t *testing.T) {
	b, err := os.ReadFile("testdata/moves_there.dat")
	if err != nil {
		t.Fatal(err)
	}
	from, err := openScript(b)
	if err != nil {
		t.Fatal(err)
	}
	p := shizunaLater
	base, err := p.graft(own("chr5117p"), from, []string{"Cut"}, discard{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := openScript(base)
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.describe(s.find("Cut"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{" Unify\n", " Unified\n", " 19828\n", " 5021\n", " 133\n", " 5034\n", " this.CraftEnds 0\n", " btlcom.AniBtlCraftBegin 0\n", " \"SeBattleChr5117\"\n"} {
		if !strings.Contains(d, want) {
			t.Errorf("no %q in %s", want, d)
		}
	}
	for _, not := range []string{" 5304\n4 ", " 2828\n", " 5031\n", " 33\n", " 75\n", "btlcom.AniBtlCraftEnd", " 5\n"} {
		if strings.Contains(d, not) && not != " 5304\n4 " {
			t.Errorf("%q is still in %s", not, d)
		}
	}
	if i := s.find("ui_create_cutin"); i < 0 {
		t.Error("no command")
	} else if d, _ := s.describe(i); !strings.Contains(d, "[22 11 ") {
		t.Error("the number of a command", d)
	}
}

type discard struct{}

func (discard) Write(b []byte) (int, error) { return len(b), nil }
func (discard) Sum(b []byte) []byte         { return b }
func (discard) Reset()                      {}
func (discard) Size() int                   { return 0 }
func (discard) BlockSize() int              { return 1 }

// readJSON reads the packed kind back, and checks that the game would find everything in it.
func readJSON(t *testing.T, b []byte) string {
	if string(b[:4]) != "JSON" {
		t.Fatal(b[:16])
	}
	var out strings.Builder
	var read func(at uint32, named bool)
	read = func(at uint32, named bool) {
		kind := b[at]
		at++
		if named != (kind&16 == 0) {
			t.Error("a name where there should be none, or none")
		}
		if named {
			k := uint64(le.Uint32(b[at:]))
			at += 4
			if n := cstr(b, k+4); le.Uint32(b[k:]) != nameHash(n) {
				t.Error("the hash of", n)
			} else if n != "" {
				out.WriteString(n + ":")
			}
		}
		switch kind & 15 {
		case 2:
			fmt.Fprintf(&out, "%q", cstr(b, uint64(at)))
		case 3:
			fmt.Fprint(&out, math.Float64frombits(le.Uint64(b[at:])))
		case 6:
			fmt.Fprint(&out, b[at] == 1)
		case 4, 5:
			out.WriteByte("{["[kind&15-4])
			last := uint32(0)
			for i := range le.Uint32(b[at:]) {
				x := le.Uint32(b[at+4+4*i:])
				if kind&15 == 4 {
					h := le.Uint32(b[le.Uint32(b[x+1:]):])
					if i > 0 && h <= last {
						t.Error("the game looks names up by halving, so they have to be in order")
					}
					last = h
				}
				read(x, kind&15 == 4)
				out.WriteByte(' ')
			}
			out.WriteByte("}]"[kind&15-4])
		default:
			t.Error("kind", kind)
		}
	}
	read(uint32(le.Uint64(b[8:])), true)
	return out.String()
}

func TestPackJSON(t *testing.T) {
	b, err := packJSON([]byte(testEffect))
	if err != nil {
		t.Fatal(err)
	}
	got := readJSON(t, b)
	for _, want := range []string{"version:3", `name:"cut"`, "on:true", `model:"ef_ice"`, "size:1.5", "size:-2", "off:false", "empty:{}", "none:[]"} {
		if !strings.Contains(got, want) {
			t.Error("no", want, "in", got)
		}
	}
	if again, err := packJSON(b); err != nil || !bytes.Equal(again, b) {
		t.Error("changed one that is packed already", err)
	}
	if _, err := packJSON([]byte("{")); err == nil {
		t.Error("took half a file")
	}
}

func TestOpusToWAV(t *testing.T) {
	tone, err := os.ReadFile("testdata/tone.opus") // a tenth of a second at 440 Hz
	if err != nil {
		t.Fatal(err)
	}
	w, err := opusToWAV(tone)
	if err != nil {
		t.Fatal(err)
	}
	if string(w[:4]) != "RIFF" || int(le.Uint32(w[4:])) != len(w)-8 || le.Uint32(w[24:]) != 48000 || le.Uint16(w[22:]) != 1 || le.Uint16(w[34:]) != 16 || int(le.Uint32(w[40:])) != len(w)-44 {
		t.Fatal(w[:44])
	}
	sound := make([]int16, (len(w)-44)/2)
	binary.Read(bytes.NewReader(w[44:]), le, sound)
	if len(sound) != 4800 {
		t.Error("as long as", len(sound))
	}
	ups := 0
	for i := 1; i < len(sound); i++ {
		if sound[i-1] < 0 && sound[i] >= 0 {
			ups++
		}
	}
	if ups < 42 || ups > 46 {
		t.Error("another tone:", ups)
	}
	for _, bad := range [][]byte{nil, []byte("OggS"), tone[:60], bytes.Repeat([]byte("x"), 500)} {
		if _, err := opusToWAV(bad); err == nil {
			t.Error("took something else for a voice line")
		}
	}
}

func TestBC7(t *testing.T) {
	b, err := os.ReadFile("testdata/bc7.bin") // squares of all eight kinds, and their pixels as another decoder reads them
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(b); i += 80 {
		px := unBC7(b[i:][:16])
		for k, p := range px {
			if !bytes.Equal(p[:], b[i+16+4*k:][:4]) {
				t.Fatal("square", i/80, "of kind", i/80/12, "pixel", k, p, b[i+16+4*k:][:4])
			}
		}
	}
	if unBC7(make([]byte, 16)) != [16][4]uint8{} {
		t.Error("a kind that doesn't exist")
	}
	// What the app packs comes out nearly the same.
	var px [16][4]uint8
	for i := range px {
		px[i] = [4]uint8{uint8(10 + 12*i), uint8(200 - 9*i), uint8(60 + 3*i), uint8(255 - 10*(i%2))}
	}
	for i, p := range unBC7(toBC7(px)) {
		for c := range p {
			if d := int(p[c]) - int(px[i][c]); d > 9 || d < -9 {
				t.Error("pixel", i, p, px[i])
			}
		}
	}
	for _, c := range [][4]uint8{{}, {255, 255, 255, 255}, {200, 100, 50, 255}, {0, 0, 0, 255}} {
		for i := range px {
			px[i] = c
		}
		for _, p := range unBC7(toBC7(px)) {
			for k := range p {
				if d := int(p[k]) - int(c[k]); d > 1 || d < -1 {
					t.Error(p, c)
				}
			}
		}
	}
}

func TestPortraits(t *testing.T) {
	whole, err := openArt(testBC7(2048, 2048, [4]uint8{200, 100, 50, 255}))
	if err != nil {
		t.Fatal(err)
	}
	p := shizunaLater.art
	seen := func(a *art, x, y int) bool { return a.px[y*a.w+x][3] > .99 }
	f := p.faces(whole)
	for _, c := range []struct {
		x, y int
		want bool
	}{{178, 193, true}, {178, 140, true}, {178, 254, false}, {118, 252, false}, {69, 71, true}, {69, 23, true}, {15, 15, false}, {184, 53, true}, {240, 53, false}, {184, 80, false}} {
		if seen(f, c.x, c.y) != c.want {
			t.Error("the faces at", c.x, c.y)
		}
	}
	if a := p.turn(whole); !seen(a, 100, 64) || seen(a, 200, 64) || a.w != 256 || a.h != 128 {
		t.Error("the one for the turn order")
	}
	b := f.dds()
	if again, err := openArt(b); err != nil || len(b) != 148+256*256 || !seen(again, 178, 193) {
		t.Error(err, len(b))
	}
	for _, bad := range [][]byte{nil, []byte("DDS "), b[:1000]} {
		if _, err := openArt(bad); err == nil {
			t.Error("took another kind of picture")
		}
	}
}

// Her stronger crafts are the ones the script gives her, and nobody learns them.
func TestInstead(t *testing.T) {
	s := own("chr5117p")
	names := func(id uint16) bool {
		for _, n := range []string{"SpiritOn", "SpiritOff"} {
			if d, err := s.describe(s.find(n)); err != nil || !strings.Contains(d, fmt.Sprint(" ", id, "\n")) {
				return false
			}
		}
		return true
	}
	for strong, normal := range shizuna.instead {
		i := slices.IndexFunc(shizuna.crafts, func(c craft) bool { return c.id == strong })
		j := slices.IndexFunc(shizuna.crafts, func(c craft) bool { return c.id == normal })
		if i < 0 || j < 0 {
			t.Fatal(strong, normal)
		}
		a, b := shizuna.crafts[i], shizuna.crafts[j]
		if a.kind != b.kind || a.target != b.target || a.size != b.size || a.cost != b.cost || a.effects[0][1] <= b.effects[0][1] {
			t.Error("not a stronger version of the same:", a, b)
		}
		if !names(strong) || !names(normal) {
			t.Error("the script swaps others than", strong, normal)
		}
	}
	if !names(unification) {
		t.Error("Spirit Unification itself")
	}
}

// With the real games, she gets built in every language.
func TestRealHorizon(t *testing.T) {
	pac, dir := pacDirOf(os.Getenv("PLAYASLOEWE_GAME")), horizonDirOf(os.Getenv("PLAYASLOEWE_HORIZON"))
	if pac == "" || dir == "" {
		t.Skip("PLAYASLOEWE_GAME and PLAYASLOEWE_HORIZON are not set")
	}
	b, err := buildMod(pac, []string{"shizuna"}, nil, games{horizon: dir}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(len(b), "bytes")
}

// Crafts are played far from the fight. Whoever lines up over there before the game has taken everyone along stays there.
func TestLinesUpThere(t *testing.T) {
	pac := pacDirOf(os.Getenv("PLAYASLOEWE_GAME"))
	g := games{sequel: sequelDirOf(os.Getenv("PLAYASLOEWE_SEQUEL")), horizon: horizonDirOf(os.Getenv("PLAYASLOEWE_HORIZON"))}
	if pac == "" || g.sequel == "" || g.horizon == "" {
		t.Skip("PLAYASLOEWE_GAME, PLAYASLOEWE_SEQUEL and PLAYASLOEWE_HORIZON aren't the folders of the games")
	}
	var all []string
	for _, p := range people {
		all = append(all, p.key)
	}
	b, err := buildMod(pac, all, nil, g, true)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), modFile)
	if err := os.WriteFile(file, b, 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := openArchive(file)
	if err != nil {
		t.Fatal(err)
	}
	lined, back := 0, 0
	for _, p := range people {
		s, err := a.script("script_en/ani/" + p.part + ".dat")
		if err != nil {
			t.Fatal(err)
		}
		hands := func(i int, command byte) bool { // does it hand over to this command of fights
			d, _ := s.describe(i)
			return strings.Contains(d, fmt.Sprintf("\n36 [13 %d ", command))
		}
		for i, f := range s.funcs {
			if f.flags&isCommand != 0 {
				continue
			}
			ops, err := s.ops(i)
			if err != nil {
				t.Fatal(err)
			}
			// The end of a craft lets the next turn begin, or ends the fight. Whoever is still over there when it does
			// never comes back, so nothing may wait between that end and the way back.
			there, ended, later := false, false, false
			for _, o := range ops {
				if o.kind == opNamed {
					switch s.text(le.Uint32(s.b[o.at+1:])) + "." + s.text(le.Uint32(s.b[o.at+5:])) {
					case "btlcom.AniBtlCraftEnd", "btlcom.AniBtlSCraftEnd":
						ended = there
					case "this.CraftEnds":
						if p.key == "yun" && f.name != "AniBtlSCraft00" { // his goes back first, or does nothing yet
							there = later
						} else {
							ended = there
						}
					}
				}
				if o.kind != opCall {
					continue
				}
				c := int(le.Uint16(s.b[o.at+1:]))
				switch {
				case s.funcs[c].name == "LineUpThere":
					lined, there = lined+1, true
				case s.funcs[c].name == "LineUpForKunai":
					if later = true; !there {
						t.Errorf("%s: %s lines up too early", p.key, f.name)
					}
				case s.funcs[c].name == "BackFromKunai":
					later, back = false, back+1
				case s.funcs[c].flags&isCommand == 0:
				case hands(c, 47):
					there = true
				case hands(c, 48):
					there, ended = false, false
				case hands(c, 10):
					ended = there
				case hands(c, 80) && !there && f.name != "LineUpForKunai":
					t.Errorf("%s: %s lines up too early", p.key, f.name)
				case ended && strings.Contains(s.funcs[c].name, "wait"):
					t.Errorf("%s: %s ends over there, and %s comes before the way back", p.key, f.name, s.funcs[c].name)
				}
			}
			if later {
				t.Errorf("%s: %s never ends", p.key, f.name)
			}
		}
	}
	if lined != 2 {
		t.Error("lines up over there", lined, "times")
	}
	if back != 1 {
		t.Error("Kunai comes back", back, "times")
	}
}

// Yun's crafts end over there. He goes back first, and Kunai, which waits after its end, ends only on the way back.
func TestComesHomeFirst(t *testing.T) {
	s := own("chr0129p")
	order := func(in string, want ...string) {
		d, err := s.describe(s.find(in))
		at := 0
		for _, w := range want {
			i := strings.Index(d[at:], w)
			if err != nil || i < 0 {
				t.Fatal(in, "without", w, "in its place", err)
			}
			at += i + len(w)
		}
	}
	order("CraftBegins", "away", "AniBtlCraftBegin")
	order("CraftEnds", "away", "AniBtlSCraftEnd", " ComeHome\n", "AniBtlCraftEnd") // an S-Craft ends over there
	order("ComeHome", " btl_reset_move_skill_space\n", " chr_move_to_chr\n", " chr_move_to_chr\n")
	order("LineUpForKunai", "away", " btl_arrange_chr_in_skill_space\n")
	order("BackFromKunai", "away", " CraftEnds\n", " chr_move_to_chr\n")
	var to []string
	for _, d := range yunLater.detours {
		if d.in == "AniBtlCraft04" {
			to = append(to, d.to)
		}
	}
	if !slices.Equal(to, []string{"LineUpForKunai", "BackFromKunai"}) {
		t.Error(to)
	}
}

// The black flames of the dragon keep the picture that cuts most of them, with its movement, and get no brighter.
func TestOneCut(t *testing.T) {
	number := func(v ...float32) (b []byte) {
		for _, x := range v {
			b = le.AppendUint32(b, math.Float32bits(x))
		}
		return b
	}
	place := func(n uint32) []byte { return append(le.AppendUint32(nil, n), make([]byte, 16)...) }
	m := material{pictures: []string{"flame", "thin", "holes", "light"}, picture: [][]byte{place(0), place(1), place(2), place(7)}, values: []value{
		{"emissive_g", 0, number(3)}, {"uvScroll1_g", 5, number(0, 0)}, {"uvScroll2_g", 5, number(0, 1)}, {"diffuseMapColor0_g", 6, number(.5, .5, .5)}}}
	m.oneCut()
	if !slices.Equal(m.pictures, []string{"flame", "holes", "thin", "light"}) || !bytes.Equal(m.values[1].b, number(0, 1)) || !bytes.Equal(m.values[0].b, number(1.5)) {
		t.Error(m)
	}
	m.values = m.values[1:] // nothing to go by: it stays as it is
	if m.oneCut(); m.pictures[1] != "holes" {
		t.Error(m)
	}
}

// What the S-Craft of someone who has none there needs: it hides the enemy before it begins, and the game notes
// that and puts it back at the end. So everyone has to be visible when it begins.
func TestSceneStarts(t *testing.T) {
	d, err := own("chr0129p").describe(own("chr0129p").find("SceneStarts"))
	begins, visible, hidden := strings.Index(d, "btlcom.AniBtlSCraftBegin"), strings.Index(d, " chr_reset_flag\n"), strings.LastIndex(d, " chr_set_flag\n")
	if err != nil || begins < 0 || visible < 0 || visible > begins || hidden < begins {
		t.Error(visible, begins, hidden, err)
	}
}
