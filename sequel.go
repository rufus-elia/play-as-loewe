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
// craft and a second S-Craft, and Walter and Luciola, who aren't in the 1st Chapter at all. It is read from the
// player's own copy of that game and changed into what the 1st Chapter understands:
//
//	models.go   the two themselves, animations, and the models that effects use
//	graft.go    the parts of their scripts with these moves
//	this file   effects, pictures, voice lines, and what goes where
//
// Loewe's coat and his other animations are in both games, so he keeps the ones he has.

const sequelFolder = "Trails in the Sky 2nd Chapter"

// sequelPart is what one of them gets from the 2nd Chapter.
type sequelPart struct {
	clip  string   // what his animations start with
	clips []string // gs is the camera and where everyone stands
	// The 1st Chapter has a model and animations with the names of Mueller's, but not the same ones. So his
	// get another name here: was is the one in the 2nd Chapter.
	was, now string

	models   []string // those he needs himself. The ones of the effects are found through those
	settings []string // of these models. Walter's replace some that nothing uses
	drawn    []string // pictures of this app that these models need
	pictures []string // besides those on the models and in the effects

	// Which of his pictures for the menus the 2nd Chapter has: st_, fc_, avf and sn_. The rest are drawings
	// of this app. If its fc_ doesn't have all three parts, frame is the drawing for the others.
	portraits []string
	frame     string

	// The effects of his moves that the 1st Chapter doesn't have. The moves also use some that both
	// games have. Of those, the 1st Chapter's own stay.
	effects []string

	voices []uint64 // what he says during the moves, by number
	up     uint64   // added to these numbers, if the 1st Chapter uses them for someone else
	calls  []shout  // what he says when something happens in a fight

	script, fight string   // his scripts. The one for the fight against him has the names of his crafts
	moves, sounds []string // the actions taken from his script, and the sounds they start
	print         string   // a fingerprint of these, so the app only uses them if it knows them
	detours       []detour
	texts         map[string]string // the names of other functions, where the 1st Chapter has another one for it
}

// shout is what someone says when something happens in a fight.
type shout struct {
	kind  uint32 // what happened. 22 is an art, 40 the S-Craft, 15 and 16 how the fight goes
	with  uint32 // the party member it is about, or anyone
	lines []uint64
}

const anyone = 65535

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
	settings: []string{"chr0120"},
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
	calls: []shout{{22, anyone, []uint64{5071}}, {40, anyone, []uint64{5068}}, {15, anyone, []uint64{5091}}, {16, anyone, []uint64{5093}}},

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

// All of Luciola, without her story scenes too.
var luciolaLater = sequelPart{
	clip: "chr5122_m_",
	clips: []string{
		"wait", "sit_wait",
		"btl_wait", "btl_wait_action", "btl_attack", "btl_armed", "btl_disarm", "btl_walk", "btl_dash", "btl_backstep", "btl_turn_l", "btl_turn_r",
		"btl_aria_st", "btl_aria", "btl_arts_st", "btl_arts", "btl_arts_ed", "btl_damage", "btl_weak",
		"btl_knockdown_st", "btl_knockdown", "btl_knockdown_ed", "btl_dead_st", "btl_dead", "btl_dead_ed",
		"btl_craft01_01", "btl_craft01_01_2", "btl_craft01_02", "btl_craft01_02_2", "btl_craft01_01_gs", "btl_craft01_02_gs",
		"btl_craft02_01", "btl_craft02_01_gs",
		"btl_craft03_01", "btl_craft03_02", "btl_craft03_01_gs", "btl_craft03_02_gs",
		"btl_craft04_01", "btl_craft04_01_gs", "btl_craft04_02_gs",
		"btl_s_craft00_00", "btl_s_craft00_01", "btl_s_craft00_01_2", "btl_s_craft00_02", "btl_s_craft00_02_2", "btl_s_craft00_03", "btl_s_craft00_03_2",
		"btl_s_craft00_04", "btl_s_craft00_04_2", "btl_s_craft00_ed",
		"btl_s_craft00_00_gs", "btl_s_craft00_01_gs", "btl_s_craft00_02_gs", "btl_s_craft00_03_gs", "btl_s_craft00_04_gs", "btl_s_craft00_ed_gs",
	},
	// Herself, how her face moves, a fan for each hand, her orbment, the bell, and the giant of fire in her S-Craft.
	models:   []string{"chr5122", "chr5122_face", "equ0135", "equ0135_c00", "equ0303_c00", "equ0136", "chr5122_c99"},
	settings: []string{"chr5122", "equ0136", "chr5122_c99"},
	drawn:    []string{"ef_luciola_fire"},
	pictures: []string{"at_c5122"}, // in the turn order
	effects: []string{
		"atk5122_00", "atk5122_01", "atk5122_04", "scrn_distort_blur", "ui_scrnlight",
		"cr5122_10_0", "cr5122_10_1", "cr5122_10_2", "cr5122_10_3", "cr5122_10_4", "cr5122_10_5", "cr5122_10_6", "cr5122_10_7", "cr5122_10_8",
		"cr5122_20_0", "cr5122_20_1", "cr5122_20_2", "cr5122_20_3", "cr5122_20_4", "cr5122_20_5",
		"cr5122_30_0", "cr5122_30_1", "cr5122_30_2", "cr5122_30_3", "cr5122_30_4", "cr5121_10_1",
		"cr5122_40_0", "cr5122_40_1", "cr5122_40_2", "cr5122_40_3", "cr5122_40_4",
		"sc5122_10_0", "sc5122_10_1", "sc5122_10_2", "sc5122_10_3", "sc5122_10_4", "sc5122_10_5", "sc5122_10_6", "sc5122_10_7",
		"sc5122_10_8", "sc5122_10_10", "sc5122_10_11", "sc5122_10_12", "sc5122_10_13", "sc5122_10_14", "sc5122_10_15",
	},
	voices: []uint64{5130, 5131, 5132, 5133, 5134, 5135, 5136, 5137, 5138, 5139, 5140, 5141, 5142, 5143, 5144, 5145, 5146, 5147,
		5148, 5149, 5150, 5151, 5152, 5153, 5155, 5156, 5157, 5159},
	up:    7000,
	calls: []shout{{22, anyone, []uint64{5141}}, {40, anyone, []uint64{5138}}, {15, anyone, []uint64{5157}}, {16, anyone, []uint64{5159}}},

	script: "ani/chr5122.dat", fight: "ai/ai_chr5122_e00.dat",
	moves: []string{
		"Init", "AniReset", "LoadEquip", "LoadDefaultEffect", "AdjustSpeed", "AdjustBlend", "AniAttachWeapon", "AniDetachWeapon", "CommonGetMotionSpeedMem",
		"CommonSetMotionSpeedMem", "DefaultFace", "DefaultBtlFace", "DefaultWeakFace", "DefaultGuruFace", "DynamicJointOn", "DynamicJointOffLow", "DynamicJointLow",
		"DynamicJointLowFoot", "FootPinOff", "IsWoman", "AniDamageSmall", "AniDamageSmallEndHook", "AniDash", "AniRun", "AniSitWait", "AniTurnL", "AniTurnEndHook",
		"AniTurnL35", "AniTurnL140", "AniTurnR", "AniTurnR35", "AniTurnR140", "AniWait", "AniWalk", "AniBtlRelease", "AniBtlArmed", "AniBtlAria", "AniBtlArts",
		"AniBtlBackStep", "AniBtlCharge", "AniBtlDash", "AniBtlKnockDown", "AniBtlKnockDownLoop", "AniBtlKnockDownEnd", "AniBtlMove", "AniBtlRun", "AniBtlStun",
		"AniBtlTurnL", "AniBtlTurnR", "AniBtlWait", "AniBtlWalk", "AniBtlWeak", "AniBtlSleep", "AniBtlAttack", "AniBulletEff_fattack", "AniBulletEff_TurnBtlHit",
		"AniBtlChaseAttack", "AniBtlCounterAttack", "AniBtlCraft01", "AniBtlCraft02", "AniBtlCraft03", "AniBtlCraft04", "AniBtlSCraft00", "AniBtlSCraft_camera",
		"AniBtlConditionSleep", "AniBtlConditionSleepEnd", "AniEvArmed", "AniAttachOrbmentAria", "AniDetachOrbmentAria",
	},
	sounds: []string{"SeBattleChr5122"},
	print:  "f407019a5f97ab0f71a8ba661e4b61433cafaaf4d65de61c9bf83a27dfb89759",
	detours: []detour{
		{"AniBtlSCraft00", "chr_set_flag", 0, everyone, "AniBtlHideForScene"},
		{"AniBtlSCraft00", "chr_set_alpha", 0, 59900, "GiantFade"},
		{"AniBtlCraft01", "btl_monster_create", 0, 65511, "MakeCopy"},
		{"AniBtlCraft01", "chr_face", 0, 59901, "FaceAndLetGo"},
		{"AniBtlCraft01", "chr_status_set", 1, 19, "LeaveCopy"},
		{"AniBtlCraft03", "chr_info", 1, 41, "NobodyHolds"},
		{"AniBtlCraft04", "chr_set_dissolve", 0, 59901, "BellFade"},
		// These numbers are places and not effects. Nothing has them in the 2nd Chapter.
		{"AniBtlAttack", "effect_release", 1, 31, "ReleaseNothing"},
		{"AniBtlAttack", "effect_release", 1, 32, "ReleaseNothing"},
		{"AniBulletEff_TurnBtlHit", "effect_release", 1, 31, "ReleaseNothing"},
		{"AniBulletEff_TurnBtlHit", "effect_release", 1, 32, "ReleaseNothing"},
	},
}

// All of Mueller. He is in the party there, so this is more than for the others: his attacks on the field,
// and what he says to the others in a fight.
var muellerLater = sequelPart{
	clip: "chr0112_m_", was: "chr0112", now: "chr0161",
	clips: []string{
		"dash", "dash_st", "ladder_ed", "ladder_ed_l", "ladder_ed_r", "ladder_st", "ladder_up_l", "ladder_up_r", "land", "run", "sit_wait", "stop_run",
		"wait", "wait2", "wait2_ed", "wait2_st", "walk", "btl_aria", "btl_aria_st", "btl_armed", "btl_arts", "btl_arts_ed", "btl_arts_st", "btl_backstep",
		"btl_damage", "btl_dash", "btl_dead", "btl_dead_ed", "btl_dead_st", "btl_disarm", "btl_disarm_short", "btl_fattack1", "btl_fattack1_jump",
		"btl_fattack2", "btl_fattack3", "btl_fattack3to1", "btl_fattack_charge", "btl_guard", "btl_item", "btl_jump_attack", "btl_knockdown",
		"btl_knockdown_ed", "btl_knockdown_st", "btl_rolling", "btl_rolling_back", "btl_run", "btl_stop_run", "btl_turn_l", "btl_turn_r", "btl_wait",
		"btl_wait_action_ed", "btl_wait_action_st", "btl_wait_u", "btl_wait_action", "btl_walk", "btl_weak", "btl_weak_ed", "buff", "buff_ed",
		"ev31400_st", "btl_burst_cutin", "btl_craft01_01", "btl_craft01_02", "btl_craft01_03", "btl_craft02_00", "btl_craft02_01", "btl_craft02_01a",
		"btl_craft02_02", "btl_craft02_03", "btl_craft03_01", "btl_craft04_01", "btl_craft04_02", "btl_craft04b_02", "btl_s_craft00_01",
		"btl_s_craft00_02", "btl_s_craft00_03", "btl_s_craft00_04", "btl_burst_cutin_gs", "btl_craft01_01_gs", "btl_craft01_02_gs", "btl_craft01_03_gs",
		"btl_craft02_01_gs", "btl_craft02_02_gs", "btl_craft02_03_gs", "btl_craft03_01_gs", "btl_craft04_01_gs", "btl_craft04b_02_gs",
		"btl_s_craft00_01_gs", "btl_s_craft00_02_gs", "btl_s_craft00_03_gs", "btl_s_craft00_04_gs", "btl_s_craft00_05_gs", "btl_s_craft00_06_gs",
	},
	// Himself, his sword, and the dagger he throws. His face moves like the one in the 1st Chapter.
	models:    []string{"chr0112", "equ0100", "equ0101"},
	settings:  []string{"chr0112", "equ0100"},
	pictures:  []string{"at_c0112"}, // in the turn order
	portraits: []string{"st_c0112", "fc_c0112", "avfc0112", "sn_c0112"},
	effects: []string{
		"atk0112_00", "atk0112_01", "atk0112_02", "atk0112_03", "atk0112_04", "atk0112_05", "atk0112_06", "atk0112_07", "atk0112_08", "atk0112_09",
		"atk5106_10", "atk5000_08c", "scrn_distort_blur", "cr0112_10_0", "cr0112_10_1", "cr0112_10_2", "cr0112_10_3", "cr0112_10_4", "cr0112_10_5",
		"cr0112_20_0", "cr0112_20_1", "cr0112_20_2", "cr0112_20_3", "cr0112_20_4", "cr0112_20_5", "cr0112_20_6", "cr0112_30_0", "cr0112_30_1",
		"cr0112_30_2", "cr0112_30_3", "cr0112_40_0", "cr0112_40_1", "cr0112_40_3", "cr0112_40_4", "cr0112_40_5", "cr0112_40_50", "cr0112_40_51",
		"sc0112_10_0", "sc0112_10_1", "sc0112_10_2", "sc0112_10_3", "sc0112_10_4", "sc0112_10_5", "sc0112_10_6", "sc0112_10_8", "sc0112_10_9",
		"sc0112_10_10", "sc0112_10_11", "sc0112_10_12", "sc0112_10_13", "sc0112_10_14", "sc0112_10_15", "sc0112_10_16", "sc0112_10_17",
	},
	voices: []uint64{
		3412, 3413, 3416, 3429, 3430, 3431, 3432, 3433, 3434, 3435, 3436, 3437, 3438, 3439, 3440, 3441, 3442, 3443, 3444, 3445, 3446, 3447, 3448,
		3449, 3450, 3451, 3452, 3453, 3454, 3456, 3457, 3458, 3459, 3460, 3461, 3462, 3463, 3464, 3465, 3466, 3467, 3468, 3469, 3485, 3486, 3488,
		3489, 3490, 3491, 3492, 3493, 3494, 3495, 3496, 3497, 3498, 3499, 3500, 3501, 3502, 3503, 3504, 3505, 3506, 3507, 3508, 3509, 3510, 3511,
		3512, 3513, 3514, 3515, 3516, 3517, 3518, 3519, 3520, 3521, 3522, 3523, 3524, 3525, 3526, 3527, 3528, 3529, 3530, 3531, 3532, 3533, 3534,
		3535, 3536, 3537, 3538, 3539, 3540, 3541, 3542, 3543, 3546, 3547, 3548, 6810, 6811, 6818,
	},
	up: 7000,
	calls: []shout{
		{19, anyone, []uint64{3447, 3448}},
		{20, anyone, []uint64{3449}},
		{0, anyone, []uint64{3450, 3451}},
		{2, anyone, []uint64{3452}},
		{3, anyone, []uint64{3453}},
		{4, anyone, []uint64{3443, 3444}},
		{6, anyone, []uint64{3454}},
		{7, anyone, []uint64{3462, 3463}},
		{1, anyone, []uint64{3456, 3457}},
		{1, 0, []uint64{3458}},
		{1, 1, []uint64{3459}},
		{1, 3, []uint64{3460, 3461}},
		{22, anyone, []uint64{3492, 3493}},
		{53, anyone, []uint64{3498}},
		{54, anyone, []uint64{3499}},
		{55, anyone, []uint64{6818}},
		{8, anyone, []uint64{3500}},
		{9, anyone, []uint64{3501}},
		{10, anyone, []uint64{3502}},
		{11, anyone, []uint64{3503}},
		{12, anyone, []uint64{3504}},
		{13, anyone, []uint64{3505}},
		{17, anyone, []uint64{3507}},
		{40, anyone, []uint64{3464, 3465}},
		{41, anyone, []uint64{3466, 3467}},
		{27, anyone, []uint64{3486}},
		{26, anyone, []uint64{3485}},
		{33, anyone, []uint64{3488, 3489}},
		{62, anyone, []uint64{3534, 3535}},
		{63, anyone, []uint64{3536, 3534}},
		{64, anyone, []uint64{3537}},
		{65, anyone, []uint64{3538, 3539}},
		{65, 0, []uint64{3540}},
		{65, 1, []uint64{3541}},
		{65, 3, []uint64{3542}},
		{65, 7, []uint64{3543}},
		{66, anyone, []uint64{3546, 3547}},
		{67, anyone, []uint64{3548}},
	},

	script: "ani/chr0112.dat", fight: "ai/ai_chr0112_e00.dat",
	moves: []string{
		"AniReset", "LoadDefaultEffect", "AdjustSpeed", "AdjustBlend", "AniAttachWeapon", "AniDetachWeapon", "AniAttachWeaponDisarm",
		"CommonGetMotionSpeedMem", "CommonSetMotionSpeedMem", "DefaultFace", "DefaultBtlFace", "DefaultWeakFace", "DefaultGuruFace", "DynamicJointOn",
		"DynamicJointOffLow", "DynamicJointSusoInfluence", "DynamicJointSusoInfluence3", "DynamicJointSusoOn", "DynamicJointMantInfluence", "AniCampWait",
		"AniCampBtlWait", "AniDamage", "AniDamageSmall", "AniDamageSmallEndHook", "AniDead", "AniDash", "AniFall", "AniLand", "AniSitWait", "AniRun",
		"AniStopRun", "AniStopRunEndHook", "AniTurnL", "AniTurnEndHook", "AniTurnL35", "AniTurnL140", "AniTurnLLever", "AniTurnAfter",
		"AniTurnLeverEndHook", "AniTurnR", "AniTurnR35", "AniTurnR140", "AniTurnRLever", "AniWait", "AniWalk", "AniBtlReinit", "AniBtlArmed", "AniBtlAria",
		"AniBtlArts", "AniBtlBackStep", "AniBtlCharge", "AniBtlChangeCharaIn", "AniBtlChangeCharaOut", "AniBtlCounterAttack", "AniBtlDash", "AniBtlDefend",
		"AniBtlDisarm", "AniBtlDisarmEndHook", "AniBtlDisarmShort", "AniBtlGuard", "AniBtlKnockDown", "AniBtlKnockDownLoop", "AniBtlKnockDownEnd",
		"AniBtlMove", "AniBtlRun", "AniBtlStartBackStep", "AniBtlStartExpand", "AniBtlStopRun", "AniBtlStun", "AniBtlTurnL", "AniBtlTurnLLever",
		"AniBtlTurnR", "AniBtlTurnRLever", "AniBtlWait", "AniBtlWaitEndHook", "AniBtlWait2", "AniBtlWalk", "AniBtlWalkBack", "AniBtlWalkBackEndHook",
		"AniBtlWalkLeft", "AniBtlWalkRight", "AniBtlWeak", "AniBtlSleep", "AniFieldAttackEntry", "AniFieldAttack", "AniFieldAttack2", "AniFieldAttack3",
		"AniFieldGroundShockEff", "AniFieldAttackEndHook", "AniFieldAttackMoveStop", "AniFieldAttackJump", "AniFieldjumpGroundShockEff",
		"AniFieldAttackJumpEndHook", "AniFieldChargeAttack", "AniFieldChargeAttackEndHook", "AniBtlAttack", "AniBtlAttackEndHook", "AniBtlChaseAttack",
		"AniBtlCraft01", "AniBtlCraft01EndHook", "AniBtlCraft01_TargetScl", "AniBtlCraft01_TargetSclReset", "AniBtlCraft02", "AniBtlCraft03",
		"AniBtlCraft04B", "AniBtlCraft04EndHook", "AniBtlSCraft00", "AniBtlSCraft_TargetScl", "AniBtlSCraft_TargetSclAnim", "AniBtlSCraft_TargetSclReset",
		"AniBtlSCraft_Relocation", "AniBtlBraveAtkBurstSub", "AniBtlBraveAtkBurstSub2", "AniBtlSupportAttack", "AniBtlSupportGuard",
		"AniBtlConditionSleep", "AniBtlConditionSleepEnd", "AniEvArmed", "AniEvBuff", "AniAttachOrbmentAria", "AniDetachOrbmentAria",
		"AniBtlVoiceAvoidSuccess", "AniBtlVoiceBreak", "AniBtlVoiceDamage", "AniBtlVoiceArts",
	},
	sounds: []string{"SeBattleChr0112"},
	print:  "53b275f6e38b68efeab532b6e193ccdb1950c0e5300cfde834053a803809f582",
	detours: []detour{
		{"", "btl_check_condition", 1, 55, "NotAPom"},
		{"AniBtlWait", "chr_wait_animeclip", 1, 0, "WaitForClip"},
		{"AniBtlSCraft00", "chr_set_flag", 0, everyone, "AniBtlHideForScene"},
		{"", "chr_info", 1, 41, "NobodyHolds"},
	},
	texts: map[string]string{
		"btlpom_common":                 "this", // never called, see NotAPom
		"btlcom.OnFieldAttackHitCharge": "btlcom.OnFieldAttackPartyBlowCharge",
	},
}

// All of Renne, without her story scenes too, and without the two moves that only make her stronger.
var renneLater = sequelPart{
	clip: "chr5121_m_",
	clips: []string{
		"wait", "wait2_st", "wait2", "wait2_ed", "sit_wait", "walk", "dash", "turn_l", "turn_r", "ladder_st", "ladder_up_l", "ladder_up_r", "ladder_ed",
		"ladder_ed_l", "ladder_ed_r", "btl_wait", "btl_wait_action", "btl_attack", "btl_armed", "btl_disarm", "btl_walk", "btl_dash", "btl_backstep",
		"btl_turn_l", "btl_turn_r", "btl_aria_st", "btl_aria", "btl_arts_st", "btl_arts", "btl_arts_ed", "btl_damage", "btl_weak", "btl_weak_damage",
		"btl_knockdown_st", "btl_knockdown", "btl_knockdown_ed", "btl_dead_st", "btl_dead", "btl_dead_ed", "btl_craft01_00", "btl_craft01_01",
		"btl_craft01_02", "btl_craft02_01", "btl_craft02_02", "btl_s_craft00_00", "btl_s_craft00_01", "btl_s_craft00_02", "btl_s_craft00_03",
		"btl_s_craft00_04", "btl_s_craft00_ed", "btl_craft01_01_gs", "btl_craft01_02_gs", "btl_craft02_01_gs", "btl_craft02_02_gs", "btl_s_craft00_00_gs",
		"btl_s_craft00_01_gs", "btl_s_craft00_02_gs", "btl_s_craft00_03_gs", "btl_s_craft00_04_gs", "btl_s_craft00_ed_gs",
	},
	// Herself, how her face moves, her scythe, and her orbment.
	models:    []string{"chr5121", "chr5121_face", "equ0130", "equ0303_c00"},
	settings:  []string{"chr5121"},
	pictures:  []string{"at_c5121"}, // in the turn order
	portraits: []string{"fc_c5121", "avfc5121"},
	frame:     "scythe_faces",
	effects: []string{
		"atk5121_01", "cr0120_40_5", "cr5121_10_0", "cr5121_10_1", "cr5121_10_10", "cr5121_10_2", "cr5121_10_3", "cr5121_10_4", "cr5121_10_5",
		"cr5121_10_6", "cr5121_10_7", "cr5121_10_8", "cr5121_10_9", "cr5121_20_0", "cr5121_20_1", "cr5121_20_2", "cr5121_20_3", "cr5121_20_4",
		"cr5121_20_5", "cr5121_20_6", "cr5121_20_7", "cr5121_20_8", "cr5121_20_9", "sc5121_10_0", "sc5121_10_1", "sc5121_10_10", "sc5121_10_11",
		"sc5121_10_12", "sc5121_10_13", "sc5121_10_14", "sc5121_10_15", "sc5121_10_16", "sc5121_10_17", "sc5121_10_18", "sc5121_10_19", "sc5121_10_2",
		"sc5121_10_3", "sc5121_10_4", "sc5121_10_5", "sc5121_10_6", "sc5121_10_7", "sc5121_10_8", "sc5121_10_9", "scrn_distort_blur",
	},
	voices: []uint64{
		5200, 5201, 5202, 5203, 5204, 5205, 5206, 5207, 5208, 5209, 5210, 5211, 5212, 5214, 5215, 5216, 5217, 5218, 5224, 5225, 5226, 5227, 5228, 5229,
		5230, 5231, 5233, 5235, 5236,
	},
	up:    7000,
	calls: []shout{{22, anyone, []uint64{5210}}, {40, anyone, []uint64{5208}}, {27, anyone, []uint64{5212}}, {15, anyone, []uint64{5231}}, {16, anyone, []uint64{5233}}},

	script: "ani/chr5121.dat", fight: "ai/ai_chr5121_e00.dat",
	moves: []string{
		"AniReset", "LoadDefaultEffect", "AdjustSpeed", "AdjustBlend", "AniAttachWeapon", "AniDetachWeapon", "CommonGetMotionSpeedMem",
		"CommonSetMotionSpeedMem", "DefaultFace", "DefaultBtlFace", "DefaultWeakFace", "DefaultGuruFace", "DynamicJointOn", "DynamicJointOffLow",
		"FootPinOff", "IsWoman", "AniDamageSmall", "AniDamageSmallEndHook", "AniDamage", "AniDash", "AniRun", "AniStopRun", "AniStopRunEndHook",
		"AniSitWait", "AniFall", "AniLand", "AniTurnL", "AniTurnEndHook", "AniTurnL35", "AniTurnL140", "AniTurnLLever", "AniTurnAfter",
		"AniTurnLeverEndHook", "AniTurnR", "AniTurnR35", "AniTurnR140", "AniTurnRLever", "AniWait", "AniWalk", "AniBtlReinit", "AniBtlRelease", "AniBtlArmed",
		"AniBtlAria", "AniBtlArts", "AniBtlBackStep", "AniBtlCharge", "AniBtlDash", "AniBtlDisarm", "AniBtlDisarmEndHook", "AniBtlDisarmShort",
		"AniBtlKnockDown", "AniBtlKnockDownLoop", "AniBtlKnockDownEnd", "AniBtlMove", "AniBtlRun", "AniBtlStartBackStep", "AniBtlStun", "AniBtlTurnL",
		"AniBtlTurnR", "AniBtlWait", "AniBtlWalk", "AniBtlWeak", "AniBtlSleep", "AniBtlAttack", "AniBtlChaseAttack", "AniBtlCounterAttack",
		"AniBtlCraft01", "ImpactFrameCraft01", "AniBtlCraft02", "AniBtlSCraft00", "AniBtlConditionSleep", "AniBtlConditionSleepEnd", "AniEvArmed",
		"AniAttachOrbmentAria", "AniDetachOrbmentAria", "AniBtlVoiceDamage", "AniBtlVoiceArts",
	},
	sounds: []string{"SeBattleChr5121"},
	print:  "3a44ab6ea1c51f527f9b14dd82b8110bea3aaca8281a746b7807ff8450884023",
	detours: []detour{
		{"AniBtlSCraft00", "chr_set_flag", 0, everyone, "AniBtlHideForScene"},
		{"", "party_check_flag", 0, 158, "NotAGuest"},
		{"", "flag", 0, 7223, "NotInTheStory"},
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
	addSettings := func(model, as string) error {
		b, err := later["asset_common_model_info"].read("asset/common/model_info/" + model + ".mi")
		if err != nil || !bytes.HasPrefix(b, []byte("JSON")) {
			return errUnknownSequel
		}
		files["asset/common/model_info/"+as+".mi"] = b
		return nil
	}
	// addModel brings one along that is drawn, with its pictures.
	addModel := func(name, as string) error {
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
		return add("asset/common/model/"+as+".mdl", b)
	}
	for _, p := range parts {
		for _, n := range p.drawn {
			if err := add("asset/dx11/image/"+n+".dds", picture(n)); err != nil {
				return err
			}
		}
		for _, c := range p.clips {
			name := "asset/common/model/" + p.clip + c + ".mdl"
			b, err := later["asset_common_model"].read(name)
			if err == nil {
				b, err = oldModel(b, nil)
			}
			if err != nil {
				return inSequel(err)
			}
			if err := add("asset/common/model/"+p.renamed(p.clip+c)+".mdl", b); err != nil {
				return err
			}
		}
		for _, m := range p.models {
			if err := addModel(m, p.renamed(m)); err != nil {
				return err
			}
		}
		for _, m := range p.settings {
			if err := addSettings(m, p.renamed(m)); err != nil {
				return err
			}
		}
		for _, n := range p.pictures {
			if err := addPicture(n); err != nil {
				return err
			}
		}
		for _, n := range p.portraits {
			if err := addPicture(n); err != nil {
				return err
			}
			if strings.HasPrefix(n, "fc_") {
				file := "asset/dx11/image/" + n + ".dds"
				b, err := oldFaces(files[file], p.frame)
				if err != nil {
					return err
				}
				files[file] = b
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
					if err := addModel(w, w); err != nil {
						return err
					}
					if _, there := later["asset_common_model_info"].files[info]; there {
						if err := addSettings(w, w); err != nil {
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

// renamed returns the name that a model or an animation of his has here.
func (p *sequelPart) renamed(name string) string {
	if rest, there := strings.CutPrefix(name, p.was); there && p.was != "" && (rest == "" || strings.HasPrefix(rest, "_m_")) {
		return p.now + rest
	}
	return name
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

// addCalls adds what he says when something happens in a fight. The rows are copies of one of someone
// else, with his lines in them.
func (p *sequelPart) addCalls(files map[string][]byte, dir string, tables *archive, from, to uint32) error {
	const (
		size                                    = 88
		with, kind, lines, count, odds, chances = 4, 12, 48, 56, 72, 80
	)
	t, err := tableOf(files, tables, dir+"t_btl_voice.tbl")
	if err != nil {
		return err
	}
	rows, err := t.rows("BTLVoiceTable", size)
	if err != nil {
		return err
	}
	var like []byte
	for _, r := range rows {
		switch le.Uint32(r) {
		case to:
			return errUnknownGame
		case from:
			if like == nil {
				like = bytes.Clone(r)
			}
		}
	}
	if like == nil || le.Uint32(like[with:]) != anyone || le.Uint64(like[count:]) != 1 || le.Uint64(like[chances:]) != 1 {
		return errUnknownGame
	}
	var more [][]byte
	for _, c := range p.calls {
		n := bytes.Clone(like)
		le.PutUint32(n, to)
		le.PutUint32(n[with:], c.with)
		le.PutUint32(n[kind:], c.kind)
		var ids []byte
		for _, l := range c.lines {
			ids = le.AppendUint32(ids, uint32(l+p.up))
		}
		le.PutUint64(n[lines:], t.data(ids))
		if len(c.lines) > 1 { // one of them, each as often as the others
			le.PutUint64(n[count:], uint64(len(c.lines)))
			le.PutUint64(n[odds:], t.data(bytes.Repeat([]byte{byte(100 / len(c.lines))}, len(c.lines))))
			le.PutUint64(n[chances:], uint64(len(c.lines)))
		}
		more = append(more, n)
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
	if got := hex.EncodeToString(sum.Sum(nil)); len(p.print) < 8 || !strings.HasPrefix(got, p.print) {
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
