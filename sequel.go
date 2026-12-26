package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// What comes from the 2nd Chapter: Loewe as he is there, with new versions of three crafts, a new
// craft and a second S-Craft, and Walter, who isn't in the 1st Chapter at all. It is read from the
// player's own copy of that game and changed into what the 1st Chapter understands:
//
//	models.go   Walter himself, animations, and the models that effects use
//	graft.go    the parts of their scripts with these moves
//	this file   effects, pictures, voice lines, and what goes where
//
// Loewe's coat and his other animations are in both games, so he keeps the ones he has.

const sequelFolder = "Trails in the Sky 2nd Chapter"

// sequelPart is what one of them gets from the 2nd Chapter.
type sequelPart struct {
	clip  string   // what his animations start with
	clips []string // gs is the camera and where everyone stands

	models   []string // those he needs himself. The ones of the effects are found through those
	settings string   // of his model, which replace some that nothing uses
	pictures []string // besides those on the models and in the effects

	// The effects of his moves that the 1st Chapter doesn't have. The moves also use some that both
	// games have. Of those, the 1st Chapter's own stay.
	effects []string

	voices []uint64          // what he says during the moves, by number
	up     uint64            // added to these numbers, if the 1st Chapter uses them for someone else
	calls  map[uint32]uint64 // what he says when something happens in a fight

	script, fight string   // his scripts. The one for the fight against him has the names of his crafts
	moves, sounds []string // the actions taken from his script, and the sounds they start
	print         string   // a fingerprint of these, so the app only uses them if it knows them
	detours       []detour
}

var loeweLater = sequelPart{
	clip: "chr0118_m_btl_",
	clips: []string{
		"craft01b_01", "craft01b_01_2", "craft01b_02", "craft01b_01_gs", "craft01b_02_gs",
		"craft02b_01", "craft02b_01_2", "craft02b_01_gs",
		"craft03b_01", "craft03b_02", "craft03b_01_gs", "craft03b_02_gs",
		"chain_01", "chain_01_2", "chain_01_gs",
		"s_craft10_00", "s_craft10_01", "s_craft10_02", "s_craft10_03", "s_craft10_04", "s_craft10_05", "s_craft10_06", "s_craft10_07",
		"s_craft10_00_gs", "s_craft10_01_gs", "s_craft10_02_gs", "s_craft10_03_gs", "s_craft10_04_gs", "s_craft10_05_gs", "s_craft10_06_gs", "s_craft10_07_gs",
	},
	effects: []string{
		"cr0118_10_10", "cr0118_10_10b", "cr0118_10_11", "cr0118_10_11b",
		"cr0118_20_3", "cr0118_20_50", "cr0118_20_51", "cr0118_20_52", "cr0118_20_53", "cr0118_20_54",
		"cr0118_30_10", "cr0118_30_11", "cr0118_30_50", "cr0118_30_51", "cr0118_30_52", "scrn_distort_blur",
		"sc0118_20_1", "sc0118_20_2", "sc0118_20_3", "sc0118_20_4", "sc0118_20_5", "sc0118_20_6", "sc0118_20_7", "sc0118_20_8",
		"sc0118_20_9", "sc0118_20_10", "sc0118_20_11", "sc0118_20_12", "sc0118_20_13", "sc0118_20_14", "sc0118_20_15", "sc0118_20_16",
	},
	voices: []uint64{5294, 5295, 5296, 5297, 5298, 5299, 5305, 5306, 5307, 5308, 5309, 5331, 5333},

	script: "ani/chr0118.dat", fight: "ai/ai_chr0118_e00.dat",
	moves: []string{"AniBtlCraft01", "AniBtlCraft02", "AniBtlCraft03", "AniBtlSCraft10", "AniBtlChain1",
		"AniBtlChainRePos", "AniBtlChainMultiHit", "AniBtlChainHit", "ImpactFrame", "DynamicJointOnLow"},
	sounds:  []string{"SeBattleChr0118"},
	print:   "866223b68cc97f5e10aac4583585b4f1d50c83addaaf716c076d0024b9313acc",
	detours: []detour{{"AniBtlSCraft10", "chr_set_flag", 0, everyone, "AniBtlHideForScene"}},
}

// All of Walter. His story scenes stay in the 2nd Chapter.
var walterLater = sequelPart{
	clip: "chr0120_m_",
	clips: []string{
		"wait", "wait2", "wait2_st", "wait2_ed", "sit_wait",
		"btl_wait", "btl_wait_step", "btl_wait_action", "btl_attack", "btl_armed", "btl_disarm", "btl_walk", "btl_dash", "btl_backstep",
		"btl_turn_l", "btl_turn_r", "btl_aria_st", "btl_aria", "btl_arts_st", "btl_arts", "btl_arts_ed", "btl_damage", "btl_weak",
		"btl_knockdown_st", "btl_knockdown", "btl_knockdown_ed", "btl_dead_st", "btl_dead", "btl_dead_ed",
		"btl_craft01_01", "btl_craft01_02", "btl_craft01_03", "btl_craft01_01_gs", "btl_craft01_02_gs", "btl_craft01_03_gs",
		"btl_craft02_01", "btl_craft02_02", "btl_craft02_03", "btl_craft02_01_gs", "btl_craft02_02_gs", "btl_craft02_03_gs",
		"btl_craft03_01", "btl_craft03_02", "btl_craft03_01_gs", "btl_craft03_02_gs",
		"btl_craft04_01", "btl_craft04_02", "btl_craft04_03", "btl_craft04_01_gs", "btl_craft04_02_gs", "btl_craft04_03_gs",
		"btl_s_craft00_00", "btl_s_craft00_01", "btl_s_craft00_02", "btl_s_craft00_03", "btl_s_craft00_04", "btl_s_craft00_05", "btl_s_craft00_06", "btl_s_craft00_ed",
		"btl_s_craft00_00_gs", "btl_s_craft00_01_gs", "btl_s_craft00_02_gs", "btl_s_craft00_03_gs", "btl_s_craft00_04_gs", "btl_s_craft00_05_gs", "btl_s_craft00_06_gs", "btl_s_craft00_ed_gs",
	},
	// Himself, how his face moves, his cigarette (once it burns, it is one both games have), and his glasses when
	// the light doesn't catch them.
	models:   []string{"chr0120", "chr0120_face", "equ0314_c00", "fc_chr0120_99"},
	settings: "chr0120",
	pictures: []string{"at_c0120"}, // in the turn order
	effects: []string{
		"atk0120_01",
		"cr0120_10_0", "cr0120_10_1", "cr0120_10_2", "cr0120_10_3", "cr0120_10_4", "cr0120_10_5",
		"cr0120_20_0", "cr0120_20_1", "cr0120_20_2", "cr0120_20_3", "cr0120_20_4", "cr0120_20_5", "cr0120_20_6", "scrn_distort_blur",
		"cr0120_30_0", "cr0120_30_1", "cr0120_30_2", "cr0120_30_3", "cr0120_30_4", "cr0120_30_5", "cr0120_30_6", "cr5004_10_59",
		"cr0120_40_0", "cr0120_40_1", "cr0120_40_2", "cr0120_40_3", "cr0120_40_4", "cr0120_40_5", "cr0120_40_6",
		"sc0120_10_0", "sc0120_10_1", "sc0120_10_2", "sc0120_10_3", "sc0120_10_4", "sc0120_10_5", "sc0120_10_6", "sc0120_10_7",
		"sc0120_10_8", "sc0120_10_9", "sc0120_10_10", "sc0120_10_11", "sc0120_10_12", "sc0120_10_13", "sc0120_10_14", "sc0120_10_15",
		"sc0120_10_16", "sc0120_10_17", "sc0120_10_18", "sc0120_10_19", "sc0120_10_20", "sc0120_10_21",
	},
	voices: []uint64{5060, 5061, 5062, 5063, 5064, 5065, 5066, 5067, 5068, 5069, 5070, 5071, 5072, 5073, 5074, 5075, 5076, 5077, 5078,
		5079, 5080, 5081, 5082, 5083, 5084, 5085, 5086, 5087, 5088, 5089, 5091, 5093, 5113},
	up:    7000,
	calls: map[uint32]uint64{22: 5071, 40: 5068, 15: 5091, 16: 5093}, // the kinds that Richard has too

	script: "ani/chr0120.dat", fight: "ai/ai_chr0120_e00.dat",
	moves: []string{
		"Init", "AniReset", "LoadEquip", "LoadDefaultEffect", "AdjustSpeed", "AdjustBlend", "AniAttachWeapon", "AniDetachWeapon", "CommonGetMotionSpeedMem",
		"CommonSetMotionSpeedMem", "DefaultFace", "DefaultBtlFace", "DefaultWeakFace", "DefaultGuruFace", "SanglassClearnessOn", "SanglassClearnessOff",
		"DynamicJointOn", "DynamicSusoJointInfuluence", "DynamicSusoJointSmallOff", "DynamicSusoJointSmallOn", "DynamicJointOffLow", "FootPinOff",
		"AniDamageSmall", "AniDamageSmallEndHook", "AniDash", "AniRun", "AniSitWait", "AniTurnL", "AniTurnEndHook", "AniTurnL35", "AniTurnL140", "AniTurnR",
		"AniTurnR35", "AniTurnR140", "AniWait", "AniWalk", "AniBtlReinit", "AniBtlRelease", "AniBtlArmed", "AniBtlAria", "AniBtlArts", "AniBtlCharge",
		"AniBtlDash", "AniBtlKnockDown", "AniBtlKnockDownLoop", "AniBtlKnockDownEnd", "AniBtlMove", "AniBtlRun", "AniBtlStun", "AniBtlTurnL", "AniBtlTurnR",
		"AniBtlWait", "AniBtlWaitSub", "AniBtlWalk", "AniBtlWeak", "AniBtlSleep", "AniBtlAttack", "AniBtlAttackEndHook", "AniBtlChaseAttack", "AniBtlCounterAttack",
		"AniBtlCraft01", "AniBtlCraft02", "AniBtlCraft03", "AniBtlCraft04", "AniBtlSCraft00", "AniBtlConditionSleep", "AniBtlConditionSleepEnd", "AniEvArmed",
		"AniAttachEqu0314", "AniDetachEqu0314", "AniAttachEqu0314_c00", "AniDetachEqu0314_c00",
	},
	sounds: []string{"SeBattleChr0120"},
	print:  "d01add7d5b00f645f96a59311d6d785e2a3aba1f4aed51b6375d66ec65201147",
	detours: []detour{
		{"AniBtlSCraft00", "chr_set_flag", 0, everyone, "AniBtlHideForScene"},
		{"AniBtlCraft03", "chr_info", 1, 41, "NobodyHolds"},
		{"AniBtlCraft04", "chr_info", 1, 41, "NobodyHolds"},
		{"AniBtlSCraft00", "flag", 0, 24022, "NotInTheStory"},
		{"AniBtlSCraft00", "flag", 0, 24025, "NotInTheStory"},
	},
}

var (
	errNoSequel      = errors.New("the 2nd Chapter was not found on this PC")
	errUnknownSequel = errors.New("this version of the 2nd Chapter is different from the one this app was made for")
)

// inSequel says which game a problem is in, unless the message does already.
func inSequel(err error) error {
	if err == nil || errors.Is(err, errUnknownSequel) || errors.Is(err, fs.ErrPermission) || isLocked(err) {
		return err
	}
	return fmt.Errorf("%w (%v)", errUnknownSequel, err)
}

// sequelFiles are the archives the app reads from the 2nd Chapter, without those in a language.
var sequelFiles = []string{"asset_common_model", "asset_common_model_info", "vfx", "image", "voice", "voice_en"}

// addSequel adds everything that isn't in a language. pac is the 1st Chapter's folder.
func addSequel(files map[string][]byte, pac, sequel string, parts []*sequelPart) error {
	open := func(dir string, names ...string) (map[string]*archive, func(), error) {
		out := map[string]*archive{}
		done := func() {
			for _, a := range out {
				a.close()
			}
		}
		for _, n := range names {
			a, err := openArchive(filepath.Join(dir, n+".pac"))
			if err != nil {
				done()
				return nil, nil, err
			}
			out[n] = a
		}
		return out, done, nil
	}
	old, done, err := open(pac, "asset_common_model", "vfx", "image", "shader")
	if err != nil {
		return err
	}
	defer done()
	later, done, err := open(sequel, sequelFiles...)
	if err != nil {
		return inSequel(err)
	}
	defer done()

	// add keeps to names that the 1st Chapter doesn't use, so nothing in it can change.
	add := func(name string, b []byte) error {
		for _, a := range old {
			if _, there := a.files[name]; there {
				return errUnknownGame
			}
		}
		files[name] = b
		return nil
	}
	shaders := shaderNames(old["shader"])
	// addPicture brings one along, unless the 1st Chapter has it.
	addPicture := func(name string) error {
		file := "asset/dx11/image/" + name + ".dds"
		if inGame(old["image"], files, file) {
			return nil
		}
		b, err := later["image"].read(file)
		if err == nil {
			b, err = unLZ4(b)
		}
		if err != nil || !bytes.HasPrefix(b, []byte("DDS ")) {
			return errUnknownSequel
		}
		files[file] = b
		return nil
	}
	addSettings := func(model string) error {
		info := "asset/common/model_info/" + model + ".mi"
		b, err := later["asset_common_model_info"].read(info)
		if err != nil || !bytes.HasPrefix(b, []byte("JSON")) {
			return errUnknownSequel
		}
		files[info] = b
		return nil
	}
	// addModel brings one along that is drawn, with its pictures.
	addModel := func(name string) error {
		file := "asset/common/model/" + name + ".mdl"
		b, err := later["asset_common_model"].read(file)
		if err == nil {
			b, err = oldModel(b, shaders)
		}
		if err != nil {
			return inSequel(err)
		}
		for _, t := range modelPictures(b) {
			if err := addPicture(t); err != nil {
				return err
			}
		}
		return add(file, b)
	}
	for _, p := range parts {
		for _, c := range p.clips {
			name := "asset/common/model/" + p.clip + c + ".mdl"
			b, err := later["asset_common_model"].read(name)
			if err == nil {
				b, err = oldModel(b, nil)
			}
			if err != nil {
				return inSequel(err)
			}
			if err := add(name, b); err != nil {
				return err
			}
		}
		for _, m := range p.models {
			if err := addModel(m); err != nil {
				return err
			}
		}
		if p.settings != "" {
			if err := addSettings(p.settings); err != nil {
				return err
			}
		}
		for _, n := range p.pictures {
			if err := addPicture(n); err != nil {
				return err
			}
		}
		for _, e := range p.effects {
			name := "vfx/battle/" + e + ".vfx"
			b, err := later["vfx"].read(name)
			if err != nil || !bytes.HasPrefix(b, []byte("JSON")) {
				return errUnknownSequel
			}
			if err := add(name, b); err != nil {
				return err
			}
			// Bring along the models and pictures it uses that the 1st Chapter doesn't have.
			for _, w := range fileWords(b) {
				model, info, picture := "asset/common/model/"+w+".mdl", "asset/common/model_info/"+w+".mi", "asset/dx11/image/"+w+".dds"
				if _, there := later["asset_common_model"].files[model]; there && !inGame(old["asset_common_model"], files, model) {
					if err := addModel(w); err != nil {
						return err
					}
					if _, there := later["asset_common_model_info"].files[info]; there {
						if err := addSettings(w); err != nil {
							return err
						}
					}
				}
				if _, there := later["image"].files[picture]; there {
					if err := addPicture(w); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func inGame(a *archive, files map[string][]byte, name string) bool {
	_, there := a.files[name]
	return there || files[name] != nil
}

// fileWords returns every text in an effect that could be the name of a file, once each.
func fileWords(b []byte) []string {
	seen := map[string]bool{}
	var out []string
	for i := 0; i < len(b); {
		j := i
		for j < len(b) && (b[j] >= 'a' && b[j] <= 'z' || b[j] >= 'A' && b[j] <= 'Z' || b[j] >= '0' && b[j] <= '9' || b[j] == '_') {
			j++
		}
		if j-i > 5 && j < len(b) && b[j] == 0 {
			// The byte in front of a name can look like a part of it, so try it without that too.
			for _, k := range []int{i, i + 1, i + 2, i + 3, i + 4} {
				if w := string(b[k:j]); len(w) > 5 && !seen[w] {
					seen[w] = true
					out = append(out, w)
				}
			}
		}
		i = j + 1
	}
	return out
}

// tableOf opens a table that may have changed already.
func tableOf(files map[string][]byte, a *archive, name string) (*table, error) {
	b := files[name]
	if b == nil {
		var err error
		if b, err = a.read(name); err != nil {
			return nil, err
		}
	}
	return openTable(b)
}

// addVoices adds his voice lines to the table of one language, and the recordings of both.
func (p *sequelPart) addVoices(files map[string][]byte, dir string, tables, laterTables *archive, sequel string) error {
	const (
		file, text = 8, 32
		size       = 40
	)
	open := func(files map[string][]byte, a *archive) (*table, [][]byte, error) {
		t, err := tableOf(files, a, dir+"t_voice.tbl")
		if err != nil {
			return nil, nil, err
		}
		rows, err := t.rows("VoiceTableData", size)
		return t, rows, err
	}
	mine, rows, err := open(files, tables)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if id := le.Uint64(r); id >= p.up && slices.Contains(p.voices, id-p.up) {
			return errUnknownGame
		}
	}
	from, rows, err := open(nil, laterTables)
	if err != nil {
		return inSequel(err)
	}
	var more [][]byte
	var names []string
	for _, r := range rows {
		id := le.Uint64(r)
		if !slices.Contains(p.voices, id) {
			continue
		}
		n := bytes.Clone(r)
		name := from.at(r, file)
		names = append(names, name)
		le.PutUint64(n, id+p.up)
		le.PutUint64(n[file:], mine.text(name))
		le.PutUint64(n[text:], mine.text(from.at(r, text)))
		more = append(more, n)
	}
	if len(more) != len(p.voices) {
		return errUnknownSequel
	}
	if err := mine.add("VoiceTableData", size, more...); err != nil {
		return err
	}
	files[dir+"t_voice.tbl"] = mine.b
	for _, spoken := range []string{"voice", "voice_en"} {
		a, err := openArchive(filepath.Join(sequel, spoken+".pac"))
		if err != nil {
			return inSequel(err)
		}
		defer a.close()
		for _, n := range names {
			path := spoken + "/wav/" + n + ".wav"
			if files[path] != nil {
				continue
			}
			b, err := a.read(path)
			if err != nil || !bytes.HasPrefix(b, []byte("RIFF")) {
				return errUnknownSequel
			}
			files[path] = b
		}
	}
	return nil
}

// addCalls adds what he says when something happens in a fight. The rows are those of someone else,
// with his lines in them.
func (p *sequelPart) addCalls(files map[string][]byte, dir string, tables *archive, from, to uint32) error {
	const (
		size        = 88
		kind, lines = 12, 48
	)
	t, err := tableOf(files, tables, dir+"t_btl_voice.tbl")
	if err != nil {
		return err
	}
	rows, err := t.rows("BTLVoiceTable", size)
	if err != nil {
		return err
	}
	var more [][]byte
	for _, r := range rows {
		switch le.Uint32(r) {
		case to:
			return errUnknownGame
		case from:
			line := p.calls[le.Uint32(r[kind:])]
			if line == 0 || le.Uint32(r[lines+8:]) != 1 {
				return errUnknownGame
			}
			n := bytes.Clone(r)
			le.PutUint32(n, to)
			le.PutUint64(n[lines:], t.data(le.AppendUint32(nil, uint32(line+p.up))))
			more = append(more, n)
		}
	}
	if len(more) != len(p.calls) {
		return errUnknownGame
	}
	if err := t.add("BTLVoiceTable", size, more...); err != nil {
		return err
	}
	files[dir+"t_btl_voice.tbl"] = t.b
	return nil
}

// graftMoves puts the moves into his script b.
func (p *sequelPart) graftMoves(b []byte, from *archive, dir string) ([]byte, error) {
	sum := sha256.New()
	for _, part := range []struct {
		file  string
		names []string
	}{{p.script, p.moves}, {"ani/sound_ani.dat", p.sounds}} {
		s, err := from.script(dir + part.file)
		if err != nil {
			return nil, inSequel(err)
		}
		base, err := openScript(b)
		if err != nil {
			return nil, err
		}
		if b, err = p.graft(base, s, part.names, sum); err != nil {
			return nil, inSequel(err)
		}
	}
	if got := hex.EncodeToString(sum.Sum(nil)); !strings.HasPrefix(got, p.print) {
		return nil, fmt.Errorf("%w (%s)", errUnknownSequel, got[:8])
	}
	return b, nil
}

// craftNames returns the names of his crafts in the 2nd Chapter, in the player's language.
func (p *sequelPart) craftNames(from *archive, dir string) (map[string]string, error) {
	s, err := from.script(dir + p.fight)
	if err != nil {
		return nil, inSequel(err)
	}
	m, err := crafts(s)
	return m, inSequel(err)
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// sequelDirOf returns the folder with the archives of the 2nd Chapter, given its folder.
func sequelDirOf(p string) string {
	d := filepath.Join(p, "pac", "steam")
	if p == "" || !exists(filepath.Join(d, "asset_common_model.pac")) || !exists(filepath.Join(d, "script_ko.pac")) {
		return ""
	}
	return d
}
