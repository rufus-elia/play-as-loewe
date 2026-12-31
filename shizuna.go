package main

// Shizuna is from Trails beyond the Horizon, a later game than the other two. Like those who are only in the 2nd
// Chapter, she has a stand-in unless she should join. She has the numbers of her crafts from there.
//
// Spirit Unification makes all her crafts stronger there, with a command that the 1st Chapter doesn't have. Here
// she forgets the normal ones and knows the stronger ones instead, for a few turns. chr5117p.ing does that.
var shizuna = person{
	key: "shizuna", name: "Shizuna",
	id: 164, from: 108, slot: 32,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr5117p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	pictures: [4]string{"", "", "", "katana_name"},
	sequel:   &shizunaLater, guest: true,

	// She hits harder and moves faster than anyone, but she can't take much, and arts are not for her.
	stats: []growth{
		{0xE4, 215, 93},   // HP
		{0xF8, 40, 6.6},   // STR
		{0x100, 12, 4.5},  // DEF
		{0x108, 26, 4.8},  // ATS
		{0x110, 14, 4.5},  // ADF
		{0x118, 25, 0.72}, // SPD
		{0x120, 20, 0.58}, // ACC
		{0x128, 20, 0.6},  // EVA
	},
	ep: 50, like: 1,

	sword: 958,
	crafts: []craft{
		{id: normalAttack, reach: 5, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{id: 12601, boss: "2800", move: "AniBtlCraft01", flags: "BEC", kind: 2, view: "C", target: 278, reach: 20, size: 4,
			effects: [][4]uint32{{12, 150}, {94, 100}, {45, 100, 20}}, stun: 120, delay: 110, cost: 40, later: "Duality"},
		{id: 12602, boss: "2801", move: "AniBtlCraft02", flags: "BEC", kind: 2, view: "C", target: 294, reach: 4, size: 2.5,
			effects: [][4]uint32{{12, 175}, {32, 75, 2}}, stun: 130, delay: 125, cost: 50, later: "Raging Blizzard"},
		{id: 12603, boss: "2802", move: "AniBtlCraft03", flags: "BEC", kind: 2, view: "C", target: 294, reach: 4, size: 5,
			effects: [][4]uint32{{12, 200}}, stun: 150, delay: 135, cost: 60, later: "Ninety-Nine Gales"},
		{id: 12604, boss: "2804", move: "AniBtlCraft20", flags: "BEC", kind: 2, view: "C", target: 257, reach: 4, size: 1,
			effects: [][4]uint32{{12, 275}, {93, 100, 3, 1}}, stun: 200, delay: 135, cost: 70, later: "Oni-Kagura"},
		{id: unification, boss: "2805", move: "AniBtlCraft21", flags: "BSCI", kind: 2, view: "C", target: 257,
			effects: [][4]uint32{{80, 100, 4, 2}, {84, 100, 4, 2}, {85, 100, 4, 2}}, delay: 50, cost: 100, later: "Spirit Unification"},
		{id: 12606, boss: "2803", move: "AniBtlSCraft00", flags: "BECI", kind: 3, view: "CM", target: 166, reach: 100, size: 100,
			effects: [][4]uint32{{12, 375}, {45, 100, 30}, {221, 100}}, stun: 200, delay: 150, cost: 100, later: "Zeroth Gleam"},
		{id: 12607, boss: "3750", move: "AniBtlCraft01", flags: "BEC", kind: 2, view: "C", target: 278, reach: 20, size: 4,
			effects: [][4]uint32{{12, 180}, {94, 100}, {45, 100, 30}}, stun: 150, delay: 110, cost: 40, later: "Deep Duality"},
		{id: 12608, boss: "3751", move: "AniBtlCraft02", flags: "BEC", kind: 2, view: "C", target: 294, reach: 4, size: 2.5,
			effects: [][4]uint32{{12, 220}, {32, 100, 2}}, stun: 160, delay: 125, cost: 50, later: "Deep Raging Blizzard"},
		{id: 12609, boss: "3752", move: "AniBtlCraft03B", flags: "BEC", kind: 2, view: "C", target: 294, reach: 4, size: 5,
			effects: [][4]uint32{{12, 265}}, stun: 190, delay: 135, cost: 60, later: "Hundred-Demon Gales"},
		{id: 12610, boss: "3754", move: "AniBtlCraft20B", flags: "BEC", kind: 2, view: "C", target: 257, reach: 4, size: 1,
			effects: [][4]uint32{{12, 370}, {93, 100, 3, 2}}, stun: 250, delay: 135, cost: 70, later: "Shiki-Kagura"},
		{id: 12611, boss: "3753", move: "AniBtlSCraft00B", flags: "BECI", kind: 3, view: "CM", target: 166, reach: 100, size: 100,
			effects: [][4]uint32{{12, 460}, {45, 100, 40}, {221, 100}}, stun: 250, delay: 150, cost: 100, later: "Nilmoon Gleam"},
	},
	instead: map[uint16]uint16{12607: 12601, 12608: 12602, 12609: 12603, 12610: 12604, 12611: 12606},
	texts: map[string]words{
		"": {"シズナ", "月影の太刀", "シズナだけが抜き放てる、月の光を宿した長い太刀。", []string{
			"分け身と共に放つ、交差する二つの閃き。強化を消し、行動を遅らせる。",
			"吹雪をまとった一太刀で、周囲の敵を凍らせる。",
			"目にも留まらぬ無数の斬撃で、周囲の敵を切り刻む。",
			"蒼い炎の太刀で舞い、一体の敵の全能力を下げる。",
			"内なる力を解き放つ。しばらくの間、全てのクラフトが強くなる。",
			"月ごと虚空を断つ居合で、全ての敵を斬り伏せる。",
			"分け身と共に放つ、さらに鋭い二つの閃き。強化を消し、行動を遅らせる。",
			"荒れ狂う吹雪の一太刀で、周囲の敵を必ず凍らせる。",
			"限界を超えた無数の斬撃で、周囲の敵を切り刻む。",
			"紫の炎の太刀で舞い、一体の敵の全能力を大きく下げる。",
			"至境の居合で、全ての敵を月ごと斬り伏せる。"}, "白銀の剣聖"},
		"_en": {"Shizuna", "Moonlit Tachi", "A long blade that holds the light of the moon. Only Shizuna can draw it.", []string{
			"Two flashes that cross in a line. Removes buffs and delays foes.",
			"A cut wrapped in a blizzard. Can freeze an enemy and those near it.",
			"Countless cuts, too fast to see, for all foes around her.",
			"A dance with a blade of blue fire. Lowers all stats of one enemy.",
			"Unleash the power within. All her crafts are stronger for a while.",
			"One draw that cuts through the void, the moon and every enemy.",
			"Two sharper flashes in a line. Removes buffs and delays foes more.",
			"A raging blizzard. Freezes an enemy and those near it.",
			"Cuts beyond all limits, for all foes around her.",
			"A dance with a blade of violet fire. Lowers all stats a lot.",
			"The perfect draw. Nothing under the moon is left standing."}, "Silver Sword Saint"},
		"_de": {"Shizuna", "Mondscheinklinge", "Eine lange Klinge voller Mondlicht. Nur Shizuna kann sie ziehen.", []string{
			"Zwei sich kreuzende Blitze in einer Linie. Hebt Stärkungen auf und wirft zurück.",
			"Ein Hieb im Schneesturm. Kann einen Feind und die um ihn einfrieren.",
			"Unzählige Schnitte, zu schnell fürs Auge, gegen alle Feinde ringsum.",
			"Ein Tanz mit blauem Feuer. Senkt alle Werte eines Feindes.",
			"Entfesselt ihre innere Kraft. Alle Techniken sind eine Weile stärker.",
			"Ein Zug, der die Leere, den Mond und alle Feinde zerteilt.",
			"Zwei schärfere Blitze in einer Linie. Hebt Stärkungen auf und wirft weiter zurück.",
			"Ein tobender Schneesturm. Friert einen Feind und die um ihn ein.",
			"Schnitte jenseits aller Grenzen gegen alle Feinde ringsum.",
			"Ein Tanz mit violettem Feuer. Senkt alle Werte stark.",
			"Der vollkommene Zug. Unter dem Mond bleibt nichts stehen."}, "Silberne Schwertheilige"},
		"_es": {"Shizuna", "Tachi lunar", "Una hoja larga que guarda la luz de la luna. Solo Shizuna la desenvaina.", []string{
			"Dos destellos que se cruzan en línea. Elimina mejoras y retrasa.",
			"Un tajo envuelto en ventisca. Puede congelar a los enemigos cercanos.",
			"Incontables tajos, invisibles a la vista, a todos a su alrededor.",
			"Una danza de fuego azul. Baja todos los atributos de un enemigo.",
			"Libera su poder interior. Sus técnicas son más fuertes un tiempo.",
			"Un desenvaine que corta el vacío, la luna y a todos los enemigos.",
			"Dos destellos más afilados en línea. Elimina mejoras y retrasa más.",
			"Una ventisca furiosa. Congela a los enemigos cercanos.",
			"Tajos más allá de todo límite a todos a su alrededor.",
			"Una danza de fuego violeta. Baja mucho todos los atributos.",
			"El desenvaine perfecto. Nada queda en pie bajo la luna."}, "Santa de la Espada Plateada"},
		"_fr": {"Shizuna", "Tachi lunaire", "Une longue lame emplie de clair de lune. Seule Shizuna peut la dégainer.", []string{
			"Deux éclairs croisés en ligne. Dissipe les renforts et retarde.",
			"Un coup porté dans le blizzard. Peut geler les ennemis proches.",
			"D'innombrables entailles, trop rapides pour l'œil, tout autour d'elle.",
			"Une danse de feu bleu. Baisse tous les attributs d'un ennemi.",
			"Libère sa force intérieure. Ses techniques sont plus fortes un moment.",
			"Une frappe qui tranche le vide, la lune et tous les ennemis.",
			"Deux éclairs plus vifs en ligne. Dissipe les renforts et retarde plus.",
			"Un blizzard furieux. Gèle les ennemis proches.",
			"Des entailles au-delà de toute limite, tout autour d'elle.",
			"Une danse de feu violet. Baisse fortement tous les attributs.",
			"La frappe parfaite. Rien ne reste debout sous la lune."}, "Sainte à l'épée d'argent"},
	},
}

const unification = 12605

// All of her, without her story scenes and what the fights there have and the ones here don't: attacks with a
// shard, and with someone she is linked to.
var shizunaLater = sequelPart{
	newer: true,
	clip:  "chr5117_m_",
	clips: []string{
		"damage", "dash", "dash2", "fall", "ladder_ed", "ladder_ed_l", "ladder_ed_r", "ladder_st", "ladder_up_l", "ladder_up_r", "land", "run",
		"run2", "sit_wait", "stop_run", "turn_l", "turn_r", "wait", "wait2", "wait2_ed", "wait2_st", "walk", "walk2", "btl_aria", "btl_armed",
		"btl_arts", "btl_arts_st", "btl_backstep", "btl_damage", "btl_dash", "btl_dead", "btl_dead_st", "btl_disarm", "btl_fattack1",
		"btl_fattack2", "btl_fattack3", "btl_fattack3b", "btl_fattack_charge", "btl_frontstep", "btl_item", "btl_jump_attack", "btl_knockdown",
		"btl_knockdown_ed", "btl_knockdown_st", "btl_rolling", "btl_rolling_back", "btl_run", "btl_stop_run", "btl_trans", "btl_turn_l",
		"btl_turn_r", "btl_wait", "btl_wait_action", "btl_walk", "btl_walk_back", "btl_walk_left", "btl_walk_right", "btl_weak", "btl_craft01_01",
		"btl_craft01_02", "btl_craft01_02a", "btl_craft01_02b", "btl_craft01_02c", "btl_craft01_02d", "btl_craft01_03", "btl_craft01_03a",
		"btl_craft01_03b", "btl_craft01_03c", "btl_craft01_04", "btl_craft01_04_ed", "btl_craft01_04b", "btl_craft01_04c", "btl_craft02_01",
		"btl_craft02_02", "btl_craft02_02_ed", "btl_craft02_03", "btl_craft03_01", "btl_craft03_02", "btl_craft03_02_ed", "btl_craft20_01",
		"btl_craft20_02", "btl_craft21_00", "btl_craft21_01", "btl_s_craft00_01", "btl_s_craft00_02", "btl_s_craft00_03", "btl_s_craft00_04",
		"btl_s_craft00_05", "btl_s_craft00_06", "btl_s_craft00_07", "btl_s_craft00_09", "btl_s_craft00_10", "btl_s_craft00_10b", "btl_s_craft00_11",
		"btl_scraft_cutin", "btl_craft01_02b_gs", "btl_craft01_02c_gs", "btl_craft01_03b_gs", "btl_craft01_04b_gs", "btl_craft02_01_gs",
		"btl_craft02_02_gs", "btl_craft02_03_gs", "btl_craft03_01_gs", "btl_craft03_02_gs", "btl_craft20_01_gs", "btl_craft20_02_gs",
		"btl_craft21_01_gs", "btl_s_craft00_01_gs", "btl_s_craft00_02_gs", "btl_s_craft00_03_gs", "btl_s_craft00_04_gs", "btl_s_craft00_05_gs",
		"btl_s_craft00_06_gs", "btl_s_craft00_07_gs", "btl_s_craft00_09_gs", "btl_s_craft00_10_gs", "btl_s_craft00_10b_gs", "btl_scraft_cutin_gs",
	},
	// Herself, how her face moves, her sword and its sheath, and her eyes in Spirit Unification.
	models:   []string{"chr5117_c10", "chr5117_face", "equ0110", "equ0110_c00", "fc_chr5117_50"},
	settings: []string{"chr5117_c10", "equ0110"},
	names: map[string]string{ // the 1st or the 2nd Chapter has others with these names
		"equ0110": "equ0164", "equ0110_c00": "equ0164_c00",
		"equ0110_00": "equ0164_00", "equ0110_00_n": "equ0164_00_n", "equ0110_00_p": "equ0164_00_p", "equ0110_00_g": "equ0164_00_g",
		"battle/cr0123_40_0": "battle/cr5117_40_0", "ef_shp_a204": "ef_shp_h204",
	},
	art: &portraitArt{whole: "lp_c5117_c10", talks: "avfc5117_c10", icon: "c5117_c10", x: 1062, y: 380, r: 128},
	effects: []string{
		"atk_chr0002_2", "atk_chr5007_2", "atk_chr5117_0", "atk_chr5117_1", "atk_chr5117_2", "atk_chr5117_3", "atk_chr5117_4", "atk_chr5117_5",
		"atk_chr5117_6", "atk_chr5117_7", "atk_chr5117_8", "atk_chr5117_11", "awake_chr0123", "battle_sys/charge_flash", "battle_sys/cond_renki_st",
		"battle_sys/s_ctscrn", "battle_sys/s_cutineff_l", "cr0123_20_05", "cr0123_40_0", "cr0129_30_2", "cr5117_10_0", "cr5117_10_1", "cr5117_10_2",
		"cr5117_10_3", "cr5117_10_4", "cr5117_10_5", "cr5117_10_7", "cr5117_10_8", "cr5117_20_0", "cr5117_20_1", "cr5117_20_2", "cr5117_20_3",
		"cr5117_20_4", "cr5117_20_5", "cr5117_30_0", "cr5117_30_1", "cr5117_30_2", "cr5117_30_3", "cr5117_30_4", "cr5117_30_10", "cr5117_30_11",
		"cr5117_40_1", "cr5117_40_2", "cr5117_40_3", "cr5117_40_4", "cr5117_40_5", "cr5117_40_6", "cr5117_40_7", "cr5117_40_8", "cr5117_41_1",
		"cr5117_41_2", "cr5117_50_1", "cr5117_50_2", "cr5117_50_3", "cr5117_50_4", "event/ev3ryu_06", "ex0000_00_0", "sc0000_00_19", "sc5117_00_00",
		"sc5117_00_01", "sc5117_00_02", "sc5117_00_03", "sc5117_00_04", "sc5117_00_05", "sc5117_00_06", "sc5117_00_07", "sc5117_00_08",
		"sc5117_00_09", "sc5117_00_10", "sc5117_00_11", "sc5117_00_12", "sc5117_00_13", "sc5117_00_14", "sc5117_00_15", "sc5117_00_16",
		"sc5117_00_17", "sc5117_00_18", "sc5117_00_19", "scrl02",
	},
	// The dark on her blade in Shiki-Kagura lies on every character it touches. Monsters aren't characters in her
	// game, but they are in the 1st Chapter, so its last cut put a black box on them.
	//
	// The last cut itself has a light that makes fog, thick and nearly black. The 1st Chapter draws fog in blocks
	// that can be seen, so it was a dark box around the enemy.
	clear: map[string]layer{"battle/cr5117_41_1": {"glow03", "color"}, "battle/cr5117_41_2": {"p_light", "scatter_density"}},
	voices: []uint64{
		2814, 2822, 2828, 2829, 2830, 2831, 2832, 2833, 2834, 2835, 2836, 2837, 2838, 2839, 2840, 2841, 2842, 2843, 2844, 2845, 2846, 2847, 2852,
		2853, 2854, 2855, 2856, 2857, 2858, 2859, 2860, 2861, 2884, 2885, 2888, 2890, 2891, 2892, 2893, 2894, 2895, 2896, 2899, 2900, 2901, 2902,
		2903, 2904, 2905, 2906, 2907, 2908, 2909, 2910, 2912, 2913, 2914, 2915, 2916, 2917, 2918, 2919, 2920, 2921, 2922, 2923, 2924, 2926, 2927,
		2928, 2929, 2933, 2934, 2935, 2936, 2937, 2938, 2939, 2940, 2941, 2993, 3014, 3028, 3029, 3030, 3031, 3032, 3033, 3034, 3035, 3036, 3037,
		3038, 3039, 3040, 3041, 3042, 3043, 3046, 3047, 3090, 3093, 3094, 3095, 3105, 3106, 3107, 3108, 3112, 3113, 3114, 3115, 3116, 3117, 3118,
		3119, 3120, 3121, 3122, 3123, 3124, 3125, 3126, 3127, 3128, 3129, 3130, 3131, 3132, 3133, 3134, 3135, 3136, 3137, 3138, 3139, 3140, 3141,
		3142, 3143, 3193,
	},
	up: 17000, shoutsAs: "v164",
	calls: []shout{
		{19, anyone, []uint64{2853}},
		{20, anyone, []uint64{2854}},
		{0, anyone, []uint64{2860, 2861}},
		{1, anyone, []uint64{2857}},
		{2, anyone, []uint64{2858}},
		{3, anyone, []uint64{2855}},
		{4, anyone, []uint64{2844, 2845}},
		{6, anyone, []uint64{2856}},
		{7, anyone, []uint64{2822, 2855}},
		{8, anyone, []uint64{2899}},
		{9, anyone, []uint64{2900}},
		{10, anyone, []uint64{2901}},
		{13, anyone, []uint64{2902}},
		{15, anyone, []uint64{2904}},
		{17, anyone, []uint64{2904}},
		{22, anyone, []uint64{2891, 2892}},
		{40, anyone, []uint64{2852}},
		{41, anyone, []uint64{2905, 2906}},
		{onBlow, anyone, []uint64{2909}},
		{onProtect, anyone, []uint64{2910}},
		{onAid, anyone, []uint64{2907}},
		{onSpeed, anyone, []uint64{2857}},
		{53, anyone, []uint64{2896}},
		{60, anyone, []uint64{2903}},
		{62, anyone, []uint64{2904}},
		{63, anyone, []uint64{2859}},
		{64, anyone, []uint64{2854}},
		{65, anyone, []uint64{2904}},
		{66, anyone, []uint64{2859}},
	},

	script: "ani/chr5117.dat",
	moves: []string{
		"AniReset", "AdjustSpeed", "AdjustBlend", "AniAttachWeapon", "AniDetachWeapon", "AniAttachWeaponDisarm", "CommonGetMotionSpeedMem",
		"CommonSetMotionSpeedMem", "DefaultFace", "DefaultBtlFace", "DefaultWeakFace", "DynamicJointOn", "DynamicJointOffLow",
		"DynamicJointSusoInfluence", "DynamicJointSusoOn", "DynamicJointSusoOff", "DynamicJointOff", "ArmIKOff", "IsWoman",
		"AniSusoDinamicJointOff", "AniBackhairDinamicJointOff", "LockBackHair", "LockBackHair2", "AniEriDinamicJointOff",
		"AniBackhairDinamicJointOff2", "AniBackhairDinamicJointOn", "AniBtlAuraEffSt", "AniBtlAuraEffEnd", "AniCampWait", "AniCampBtlWait",
		"AniDamage", "AniDamageSmall", "AniDamageSmallEndHook", "AniDead", "AniDash", "AniDashEndHook", "AniFall", "AniLand", "AniRun",
		"AniStopRun", "AniTurnL", "AniTurnL35", "AniTurnL140", "AniTurnLLever", "AniTurnAfter", "AniTurnLeverEndHook", "AniTurnR", "AniTurnR35",
		"AniTurnR140", "AniTurnRLever", "AniWait", "AniWalk", "AniBtlArmed", "AniBtlAria", "AniBtlArts", "AniBtlBackStep", "AniBtlCharge",
		"AniBtlChangeCharaIn", "AniBtlChangeCharaOut", "AniBtlCounterAttack", "AniBtlDash", "AniBtlDisarm", "AniBtlDisarmEndHook",
		"AniBtlDisarmShort", "AniBtlKnockDown", "AniBtlKnockDownLoop", "AniBtlKnockDownEnd", "AniBtlMove", "AniBtlRun", "AniBtlStartBackStep",
		"AniBtlStartExpand", "AniBtlStopRun", "AniBtlStun", "AniBtlTurnL", "AniBtlTurnLLever", "AniBtlTurnR", "AniBtlTurnRLever", "AniBtlWait",
		"AniBtlWalk", "AniBtlWalkBack", "AniBtlWalkLeft", "AniBtlWalkRight", "AniBtlWeak", "AniFieldAttackEntry", "AniFieldAttack",
		"AniFieldAttack2", "AniFieldAttack3", "AniFieldAttackEndHook", "AniFieldAttackMoveStop", "AniFieldAttackJump", "AniFieldChargeAttack",
		"AniFieldChargeAttackDamage", "AniFieldChargeAttackEndHook", "OnFieldAttackPartyShotM", "AniBtlAttack", "AniBtlChaseAttack",
		"AniBtlChaseImpl", "AniBtlCraft01", "AniBtlCraft01Endhook", "AniBtlCraft02", "AniBtlCraft02EndHook", "AniBtlCraft03", "AniBtlCraft03B",
		"AniBtlCraft03Main", "AniBtlCraft03Endhook", "AniBtlCraft20", "AniBtlCraft20Endhook", "AniBtlCraft20B", "AniBtlCraft20BEndhook",
		"AniBtlCraft21", "AniBtlSCraft00", "AniBtlSCraft00B", "AniBtlSCraftCutIn", "AniBtlSCraft00Main", "AniBtlSCraft00EndHook",
		"AniBtlSCraft00_Cut0Camera", "AniEvArmed", "AniBtlVoiceAvoidSuccess", "AniBtlVoiceBreak", "AniBtlVoiceDamage", "AniBtlVoiceArts",
		"AniBtlItem", "AniFieldAttack3B", "AniFieldAttack3BDamage",
	},
	sounds: []string{"SeBattleChr5117"},
	print:  "8f19b400bb6991f07577c8dd51d50450b62f9fec685f0d06fe9b9545b00d4f83",
	detours: []detour{
		{"AniBtlCraft21", "btl_damage", 0, 65516, "UnifyNow"},
		{"AniBtlSCraftCutIn", "ui_create_cutin", 2, 8, "CutinPicture"},
		{"AniBtlSCraftCutIn", "event_maya_scene_set_camera", 0, 8, "CutinCamera"},
		{"", "btl_arrange_chr_in_skill_space", 0, 65534, "LineUpThere"},
		{"", "set_flag", 0, 5304, "Unify"},
		{"", "flag", 0, 5304, "Unified"},
		{"", "flag", 0, 34353, "NotInTheStory"}, // the save has no room for this one
		{"", "reset_flag", 0, 34353, "LeaveFlag"},
	},
	texts: map[string]string{
		"btlcom.AniBtlCraftEnd":            "this.CraftEnds",
		"btlcom.AniBtlSCraftEnd":           "this.SCraftEnds",
		"btlcom.AniBtlSCraftPreCutin":      "this.CutinComes",
		"btlcom.AniBtlStartExpand":         "this.ExpandStarts",
		"btlcom.AniBtlChaseAttackBegin":    "this.ChaseBegins",
		"btlcom.AniBtlChaseAttackEnd":      "this.ChaseEnds",
		"btlcom.AniFieldChargeAttackFlash": "this.ChargeFlash",
		"battle_sys/s_cutineff_L":          "battle_sys/s_cutineff_l",
		"battle_sys/s_cutineff_enemy_L":    "battle_sys/s_cutineff_l", // for when she is an enemy
		"sc5117.json":                      "scraft_mon5103.json",     // the light in her S-Craft, in words that the 1st Chapter knows
	},
}
