package main

// Yun Ka-fai is from Trails beyond the Horizon too, but nobody has him in their party there: he only fights against
// it. So he is made like Walter, and what a party member needs besides that is in chr0129p.ing.
//
// He has no S-Craft there. Black Tachi: Flamebinder takes its place, because its scene is as long as one.
var yun = person{
	key: "yun", name: "Yun",
	id: 165, from: 108, slot: 33,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr0129p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	pictures: [4]string{"tachi", "tachi_faces", "tachi_emblem", "hermit_name"},
	sequel:   &yunLater, guest: true,

	// He knows where a blow will land before it is struck: nobody hits as surely or is as hard to hit. But he is old.
	stats: []growth{
		{0xE4, 215, 92},   // HP
		{0xF8, 40, 6.6},   // STR
		{0x100, 13, 4.7},  // DEF
		{0x108, 30, 5.3},  // ATS
		{0x110, 17, 5},    // ADF
		{0x118, 24, 0.7},  // SPD
		{0x120, 22, 0.63}, // ACC
		{0x128, 24, 0.68}, // EVA
	},
	ep: 60, like: 0,

	sword: 959,
	crafts: []craft{
		{id: normalAttack, reach: 5, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{id: 12701, boss: "1004", move: "AniBtlCraft04", flags: "BEC", kind: 2, view: "C", target: 278, reach: 15, size: 4,
			effects: [][4]uint32{{12, 150}, {47, 100}}, stun: 100, delay: 105, cost: 30, later: "Kunai"},
		{id: 12702, boss: "1001", move: "AniBtlCraft01", flags: "BEC", kind: 2, view: "C", target: 278, reach: 15, size: 4,
			effects: [][4]uint32{{12, 175}, {37, 75, 2}, {38, 75, 2}, {39, 50, 2}}, stun: 130, delay: 125, cost: 50, later: "Three Wise Monkeys"},
		{id: 12703, boss: "1002", move: "AniBtlCraft02", flags: "BEC", kind: 2, view: "C", target: 166, reach: 100, size: 100,
			effects: [][4]uint32{{12, 200}, {45, 100, 20}}, stun: 150, delay: 140, cost: 80, later: "Scattered Clouds"},
		{id: 12704, boss: "1003", move: "AniBtlSCraft00", named: "AniBtlCraft03", flags: "BECI", kind: 3, view: "CM", target: 257, reach: 100, size: 1,
			effects: [][4]uint32{{12, 450}, {35, 100, 3}, {221, 100}}, stun: 200, delay: 150, cost: 100, later: "Black Tachi: Flamebinder"},
	},
	texts: map[string]words{
		"": {"ユン", "無銘の白鞘", "白木の鞘に収まる無銘の太刀。ユンだけが抜き放てる。", []string{
			"どこからともなく取り出した苦無を放ち、直線上の敵を射抜いてアーツを妨げる。",
			"見ざる、言わざる、聞かざる。三連の太刀で敵を封技・暗闇・混乱に陥れる。",
			"散歩のような足取りから、全ての敵を千切れ雲のように斬り散らす。",
			"太刀に炎の龍を呼び、一体の敵を焼き尽くす黒き一刀。"}, "剣仙"},
		"_en": {"Yun", "Nameless Tachi", "A blade in plain white wood, with no name on it. Only Yun can draw it.", []string{
			"Throws knives he had up his sleeve down a line. Interrupts arts.",
			"See, speak and hear no evil. Three cuts that may mute, blind and confuse.",
			"A short stroll, and every foe is scattered like clouds in the wind.",
			"A black blade calls up a dragon of fire that burns one enemy."}, "Sword Hermit"},
		"_de": {"Yun", "Namenloses Tachi", "Eine Klinge in schlichtem Weißholz, ohne Namen. Nur Yun kann sie ziehen.", []string{
			"Wirft Messer aus dem Ärmel in einer Linie. Unterbricht Künste.",
			"Nichts sehen, sagen, hören. Drei Hiebe, die blenden, verstummen lassen und verwirren.",
			"Ein kurzer Spaziergang, und alle Feinde zerstreuen sich wie Wolken im Wind.",
			"Eine schwarze Klinge ruft einen Feuerdrachen, der einen Feind verbrennt."}, "Schwerteremit"},
		"_es": {"Yun", "Tachi sin nombre", "Una hoja en madera blanca, sin nombre alguno. Solo Yun la desenvaina.", []string{
			"Lanza en línea los cuchillos que guardaba en la manga. Interrumpe artes.",
			"No ver, no hablar, no oír. Tres tajos que pueden silenciar, cegar y confundir.",
			"Un breve paseo, y todos los enemigos se dispersan como nubes al viento.",
			"Una hoja negra llama a un dragón de fuego que abrasa a un enemigo."}, "Ermitaño de la Espada"},
		"_fr": {"Yun", "Tachi sans nom", "Une lame dans du simple bois blanc, sans nom. Seul Yun peut la dégainer.", []string{
			"Lance en ligne les couteaux cachés dans sa manche. Interrompt les arts.",
			"Ne pas voir, dire ni entendre. Trois coups qui peuvent bâillonner, aveugler et troubler.",
			"Une courte promenade, et les ennemis se dispersent comme des nuages.",
			"Une lame noire appelle un dragon de feu qui consume un ennemi."}, "Ermite de l'épée"},
	},
}

// All of him, without his story scenes and the end of the fight against him.
var yunLater = sequelPart{
	newer: true,
	clip:  "chr0129_m_",
	clips: []string{
		"dash", "run", "sit_wait", "wait", "wait2", "wait2_ed", "wait2_st", "walk", "ev_armed", "ev_disarm", "btl_aria", "btl_arts", "btl_arts_st",
		"btl_attack", "btl_attack2", "btl_backstep", "btl_damage", "btl_dash", "btl_dead", "btl_dead_st", "btl_knockdown", "btl_knockdown_ed",
		"btl_knockdown_st", "btl_turn_l", "btl_turn_r", "btl_wait", "btl_wait_action", "btl_walk", "btl_weak", "btl_craft01_01", "btl_craft01_02",
		"btl_craft01_03", "btl_craft01_03_ed", "btl_craft02_01", "btl_craft02_02", "btl_craft02_03", "btl_craft02_04", "btl_craft02_05",
		"btl_craft03_01", "btl_craft03_02", "btl_craft03_02a", "btl_craft03_02b", "btl_craft03_03", "btl_attack2_gs", "btl_craft01_01_gs",
		"btl_craft01_02_gs", "btl_craft01_03_gs", "btl_craft02_01_gs", "btl_craft02_02_gs", "btl_craft02_03_gs", "btl_craft02_04_gs",
		"btl_craft02_05_gs", "btl_craft03_01_gs", "btl_craft03_02_gs", "btl_craft03_02a_gs", "btl_craft03_02b_gs", "btl_craft03_03_gs",
	},
	// Himself, how his face moves, his sword and its sheath, what he throws, and the dragon.
	models:   []string{"chr0129", "chr0129_face", "equ0175", "equ0175_c00", "equ0259", "ef_obj_w001"},
	settings: []string{"chr0129", "ef_obj_w001"},
	// The 1st Chapter has others with these names: the dragon would be a small stone.
	names: map[string]string{
		"ef_obj_w001": "ef_obj_h001", "ef_shp_a204": "ef_shp_h204", "efau_a022": "efau_h022",
		"efet_w002": "efet_h002", "efet_w003": "efet_h003", "efet_w004": "efet_h004", "efet_w005": "efet_h005",
	},
	art: &portraitArt{talks: "btlface0_c0129", icon: "c0129", x: 112, y: 148, r: 56},
	effects: []string{
		"atk_chr0129_0", "atk_chr0129_2", "atk_chr5110_1", "atk_chr5117_0", "cr0000_10_2", "cr0123_10_01b", "cr0123_20_05", "cr0129_10_1", "cr0129_10_2",
		"cr0129_10_3", "cr0129_20_1", "cr0129_20_2", "cr0129_20_3", "cr0129_20_4", "cr0129_20_5", "cr0129_20_6", "cr0129_30_1", "cr0129_30_2",
		"cr0129_30_3", "cr0129_30_4", "cr0129_30_5", "cr0129_30_6", "cr0129_30_7", "cr0129_30_7b", "cr0129_30_8", "cr0129_30_9", "cr5117_10_7",
		"event/ev3ryu_06", "sc0125_00_02b", "sc5117_00_06",
	},
	voices: []uint64{
		7720, 7721, 7722, 7723, 7724, 7725, 7726, 7727, 7728, 7729, 7730, 7731, 7732, 7733, 7734, 7735, 7736, 7737, 7738, 7739, 7740, 7741, 7742, 7743,
	},
	up: 17000, shoutsAs: "v165",
	calls: []shout{
		{15, anyone, []uint64{7742}},
		{16, anyone, []uint64{7741}},
		{22, anyone, []uint64{7722}},
		{40, anyone, []uint64{7743}},
		{onBlow, anyone, []uint64{7738}},
		{onProtect, anyone, []uint64{7739}},
		{onAid, anyone, []uint64{7742}},
		{onSpeed, anyone, []uint64{7740}},
	},

	script: "ani/chr0129.dat", fight: "ai/ai_chr0129_10b.dat",
	moves: []string{
		"AniReset", "AdjustSpeed", "AdjustBlend", "AniAttachWeapon", "AniDetachWeapon", "CommonGetMotionSpeedMem", "CommonSetMotionSpeedMem",
		"DefaultFace", "DefaultBtlFace", "DefaultWeakFace", "DynamicJointOn", "DynamicJointOffLow", "DynamicJointSusoInfluence", "DynamicJointSusoOn",
		"FootPinOff", "AniDamageSmall", "AniDamageSmallEndHook", "AniDash", "AniRun", "AniSitWait", "AniTurnR", "AniTurnR35", "AniTurnR140", "AniTurnL",
		"AniTurnL35", "AniTurnL140", "AniWait", "AniWalk", "AniBtlAria", "AniBtlArts", "AniBtlAttack", "AniBtlCharge", "AniBtlChaseAttack",
		"AniBtlCounterAttack", "AniBtlDash", "AniBtlKnockDown", "AniBtlKnockDownLoop", "AniBtlKnockDownEnd", "AniBtlMove", "AniBtlRun", "AniBtlStun",
		"AniBtlTurnL", "AniBtlTurnR", "AniBtlWait", "AniBtlWalk", "AniBtlWeak", "AniBtlCraft01", "AniBtlCraft02", "AniBtlCraft03", "AniBtlCraft04",
		"AniEvArmed", "AniEvDisarm",
	},
	sounds: []string{"SeBattleChr0129"},
	print:  "f67825d19d6ebe19fb1bd0652feab821a8e3c20ae6863bc7c31f3e058314ced2",
	detours: []detour{
		{"AniBtlCraft03", "event_maya_scene_set_origin", 0, 65534, "SceneStarts"},
		{"AniBtlCraft04", "btl_arrange_chr_in_skill_space", 0, 65534, "LineUpForKunai"},
		{"AniBtlCraft04", "chr_move_to_chr", 0, 65534, "BackFromKunai"},
	},
	texts: map[string]string{
		"btlcom.AniBtlCraftBegin":       "this.CraftBegins",
		"btlcom.AniBtlCraftEnd":         "this.CraftEnds",
		"btlcom.AniBtlChaseAttackBegin": "this.ChaseBegins",
		"btlcom.AniBtlChaseAttackEnd":   "this.ChaseEnds",
		"ef_obj_w001":                   "ef_obj_h001",
	},
}
