package main

// The people this app brings along, and everything that is their own. What they share is in
// mod.go and crafts.go.

// person is someone from the game who becomes a party member.
type person struct {
	key  string // what the settings and the window call him
	name string // in the window

	id   uint64 // in the game's tables
	from uint64 // the row in the list of characters he is made from. It can be his own
	slot uint64 // where saves keep his level and gear. The game uses 1 to 24

	base  string // the scripts and the model he has in that row
	body  string // his model in the fight against him
	look  string // his model in the party
	part  string // his scripts and stats as a party member
	moves string // this app's part of his script
	more  string // and what it adds if he has moves from the 2nd Chapter
	boss  string // his stats and script in the fight against him
	icon  string // the turn order

	stats []growth
	ep    uint32
	like  uint64 // the party member whose bonuses he gets in an Overdrive

	crafts  []craft
	instead map[uint16]uint16 // the crafts that only take the place of another one for a while, and which one
	sword   uint32            // the ID of his sword. The game has weapons from 500 to 901, and nothing up to 1000
	texts   map[string]words

	double   string // the stats and script of the double he makes, if he can
	doubleID uint64
	pictures [4]string

	sequel *sequelPart // what he gets from the 2nd Chapter
	guest  bool        // he is only in another game. from, base, body, boss and icon are those of a stand-in
	face   string      // how his face moves and his battle voice, if they aren't those of boss
	voice  uint32

	ownVoice uint32  // the voice of boss, and the lines it needs besides those it has
	calls    []shout // in the numbers of the 1st Chapter
}

const storyID = 157 // Loewe as the story shows him. See sceneOfLoewe in mod.go

var people = []*person{&loewe, &richard, &walter, &luciola, &mueller, &renne, &bleublanc, &shizuna, &yun}

var loewe = person{
	key: "loewe", name: "Loewe",
	id: 117, from: 117, slot: 25,
	base: "chr0118", body: "chr0118_c11", look: "chr0118_c11", part: "chr0118p", moves: "chr0118p", boss: "chr0118_c11_e00", icon: "c0118_c11",
	double: "chr0118p_e01", doubleID: 59940, // the first of the IDs the game has for fighters one brings
	pictures: [4]string{"sword", "faces", "emblem", "name"},
	sequel:   &loeweLater,
	ownVoice: 59033,
	calls:    []shout{{onBlow, anyone, []uint64{2533}}, {onProtect, anyone, []uint64{2538}}, {onAid, anyone, []uint64{2530}}, {onSpeed, anyone, []uint64{2543}}},

	// A bit above the others, like the bonuses of his orbment. His sword comes on top.
	stats: []growth{
		{0xE4, 230, 99},   // HP
		{0xF8, 38, 6.4},   // STR
		{0x100, 14, 4.9},  // DEF
		{0x108, 33, 5.75}, // ATS
		{0x110, 16, 4.8},  // ADF
		{0x118, 22, 0.67}, // SPD
		{0x120, 18, 0.55}, // ACC
		{0x128, 17, 0.54}, // EVA
	},
	ep: 65, like: 0,

	sword: 950,
	crafts: []craft{
		{id: normalAttack, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{11701, "1002", "AniBtlCraft01", "BEC", 2, "C", 294, 4, 2.5, [][4]uint32{{12, 225}, {86, 100, 3, 2}, {87, 100, 3, 2}}, 160, 125, 40, 0, "", nil, nil, ""},
		{11702, "1004", "AniBtlCraft03", "BEC", 2, "C", 278, 20, 3.5, [][4]uint32{{12, 200}, {47, 100}, {45, 100, 40}, {94, 100}}, 140, 125, 50, 0, "", nil, nil, ""},
		{11703, "1005", "AniBtlCraft04", "BEC", 2, "C", 257, 100, 1, [][4]uint32{{47, 100}, {37, 100, 3}, {88, 100, 3, 3}, {89, 100, 3, 3}}, 0, 100, 50, 321, "", nil, nil, ""},
		{11704, "1003", "AniBtlCraft02", "BSCI", 2, "C", 257, 0, 0, [][4]uint32{{135, 128, 1}}, 0, 100, 80, 0, "", nil, nil, ""},
		{11705, "1007", "AniBtlSCraft00", "BECI", 3, "CM", 294, 100, 6, [][4]uint32{{12, 350}, {35, 100, 3}, {221, 100}}, 200, 150, 100, 0, "", nil, nil, ""},
		{id: 11706, boss: "1013", move: "AniBtlChain1", flags: "BEC", kind: 2, view: "C", target: 294, reach: 15, size: 5,
			effects: [][4]uint32{{15, 150}, {88, 100, 3, 2}, {89, 100, 3, 2}, {90, 100, 3, 2}}, stun: 110, delay: 125, cost: 60,
			later: "Regulus Raid", again: [][4]uint32{{12, 150}, {86, 100, 3, 2}, {87, 100, 3, 2}}},
		{id: 11707, boss: "1008", move: "AniBtlSCraft10", flags: "BECI", kind: 3, view: "CM", target: 294, reach: 100, size: 8,
			effects: [][4]uint32{{15, 350}, {32, 100, 3}, {221, 100}}, stun: 200, delay: 150, cost: 100, later: "Dead Emperor Sword"},
	},
	texts: map[string]words{
		"": {"", "ケルンバイター", "レーヴェだけが扱える、金色の魔剣。", []string{
			"守りごと敵を打ち砕く、渾身の一撃。",
			"剣気の嵐を巻き起こし、直線上の敵を吹き飛ばす。",
			"敵のアーツを封じ、魔力を弱める。",
			"倒れるまで共に戦う分身を作り出す。",
			"炎をまとう剣で、周囲の敵を斬り伏せる。",
			"分身と共に斬りかかり、敵の力を削ぐ二連撃。",
			"全てを凍てつかせる剣で、敵を氷ごと打ち砕く。"}, "剣帝"},
		"_en": {"", "Kernviter", "A golden demon sword that only Loewe can wield.", []string{
			"Shatter an enemy's guard with a single crushing blow.",
			"Unleash a storm of sword energy that sweeps foes aside.",
			"Seal an enemy's arts and drain its magical strength.",
			"Create a double that fights at your side until it falls.",
			"Cut down all nearby foes in a storm of demonic flames.",
			"Strike twice together with a double, and wear foes down.",
			"Freeze every foe around you, then shatter them with the ice."}, "Bladelord"},
		"_de": {"", "Kernviter", "Goldenes Dämonenschwert, das nur Loewe führen kann.", []string{
			"Zertrümmere die Deckung eines Feindes mit einem einzigen Hieb.",
			"Entfessle einen Sturm aus Schwertenergie, der Feinde hinwegfegt.",
			"Versiegle die Künste eines Feindes und schwäche seine magische Kraft.",
			"Erschaffe einen Doppelgänger, der mitkämpft, bis er fällt.",
			"Strecke alle Feinde in der Nähe mit dämonischen Flammen nieder.",
			"Schlage zusammen mit einem Doppelgänger zweimal zu und schwäche Feinde.",
			"Friere alle Feinde ringsum ein und zerschmettere sie mitsamt dem Eis."}, "Klingenherrscher"},
		"_es": {"", "Kernviter", "Espada demoníaca dorada que solo Loewe puede blandir.", []string{
			"Destroza la guardia de un enemigo con un golpe demoledor.",
			"Desata una tormenta de energía que arrasa a los enemigos.",
			"Sella las artes de un enemigo y debilita su poder mágico.",
			"Crea un doble que lucha a tu lado hasta caer.",
			"Abate a los enemigos cercanos con llamas demoníacas.",
			"Ataca dos veces junto a un doble y debilita a los enemigos.",
			"Congela a todos los enemigos cercanos y hazlos añicos con el hielo."}, "Señor de la Espada"},
		"_fr": {"", "Kernviter", "Une épée démoniaque dorée que seul Loewe peut manier.", []string{
			"Brise la garde d'un ennemi d'un seul coup dévastateur.",
			"Libère une tempête d'énergie qui balaie les ennemis.",
			"Scelle les arts d'un ennemi et affaiblit sa puissance magique.",
			"Crée un double qui combat à vos côtés jusqu'à sa chute.",
			"Fauche les ennemis proches dans un torrent de flammes.",
			"Frappe deux fois avec un double et affaiblit les ennemis.",
			"Gèle tous les ennemis alentour, puis les brise avec la glace."}, "Seigneur à l'épée"},
	},
}

// Story scenes use Richard's own ID (108) in hundreds of places, so he gets another one here.
var richard = person{
	key: "richard", name: "Richard",
	id: 158, from: 108, slot: 26,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr0108p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	pictures: [4]string{"tachi", "tachi_faces", "tachi_emblem", "tachi_name"},
	ownVoice: 59035,
	calls:    []shout{{onBlow, anyone, []uint64{2607}}, {onProtect, anyone, []uint64{2605}}, {onAid, anyone, []uint64{2600}}, {onSpeed, anyone, []uint64{2612}}},

	// Faster than Loewe, and weaker with arts.
	stats: []growth{
		{0xE4, 225, 97},   // HP
		{0xF8, 38, 6.4},   // STR
		{0x100, 14, 4.8},  // DEF
		{0x108, 27, 4.9},  // ATS
		{0x110, 15, 4.6},  // ADF
		{0x118, 24, 0.7},  // SPD
		{0x120, 19, 0.56}, // ACC
		{0x128, 18, 0.56}, // EVA
	},
	ep: 55, like: 1,

	sword: 951,
	crafts: []craft{
		{id: normalAttack, reach: 5, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{10801, "1001", "AniBtlCraft01", "BEC", 2, "C", 294, 4, 3, [][4]uint32{{12, 175}, {47, 100}}, 120, 110, 30, 0, "", nil, nil, ""},
		{10802, "1002", "AniBtlCraft02", "BEC", 2, "C", 257, 4, 1, [][4]uint32{{12, 225}, {93, 100, 4, 2}}, 160, 120, 50, 0, "", nil, nil, ""},
		{10803, "1003", "AniBtlCraft03", "BEC", 2, "C", 294, 4, 2, [][4]uint32{{12, 250}, {45, 100, 50}}, 160, 125, 60, 0, "", nil, nil, ""},
		{10804, "1004", "AniBtlSCraft00", "BECI", 3, "CM", 257, 100, 1, [][4]uint32{{12, 450}}, 200, 150, 100, 0, "", nil, nil, ""},
	},
	texts: map[string]words{
		"": {"リシャール", "光輪の太刀", "リシャールだけが扱える、抜刀術のための太刀。", []string{
			"閃光の斬撃で周囲を薙ぎ、敵のアーツを妨げる。",
			"気迫を込めた一太刀で、敵の全ての力を削ぐ。",
			"目にも留まらぬ連撃で、敵の行動を遅らせる。",
			"必ず命中する、最速の居合で一体の敵を斬り捨てる。"}, "憂国の士"},
		"_en": {"Richard", "Luminous Blade", "A sword made for swift draws. Only Richard can wield it.", []string{
			"Sweep through foes with a flash of light and break their arts.",
			"Overwhelm an enemy with one strike that saps all its strength.",
			"Strike faster than the eye can follow, and leave foes reeling.",
			"Cut down a single enemy with a perfect draw that never misses."}, "Patriot's Heart"},
		"_de": {"Richard", "Leuchtende Klinge", "Ein Schwert für schnelle Züge. Nur Richard kann es führen.", []string{
			"Fege mit einem Lichtblitz durch die Feinde und unterbrich ihre Künste.",
			"Überwältige einen Feind mit einem Hieb, der ihm alle Kraft raubt.",
			"Schlage schneller zu, als das Auge folgen kann, und wirf Feinde zurück.",
			"Strecke einen einzelnen Feind mit einem Hieb nieder, der nie verfehlt."}, "Patriotenherz"},
		"_es": {"Richard", "Hoja luminosa", "Una espada para desenvainar veloz. Solo Richard puede blandirla.", []string{
			"Barre a los enemigos con un destello e interrumpe sus artes.",
			"Doblega a un enemigo con un tajo que mina todas sus fuerzas.",
			"Ataca más rápido que la vista y retrasa a los enemigos.",
			"Abate a un solo enemigo con un tajo perfecto que nunca falla."}, "Corazón patriota"},
		"_fr": {"Richard", "Lame lumineuse", "Une épée faite pour dégainer vite. Seul Richard peut la manier.", []string{
			"Balaie les ennemis d'un éclair et interrompt leurs arts.",
			"Terrasse un ennemi d'un coup qui sape toutes ses forces.",
			"Frappe plus vite que l'œil et retarde les ennemis.",
			"Abat un seul ennemi d'un coup parfait qui ne rate jamais."}, "Cœur patriote"},
	},
}

// Walter is only in the 2nd Chapter. The numbers of his that a save has work without it: he is always
// in the tables, or a save with him would crash. Unless he should join, Richard stands in for him
// there until he has left, which is as soon as a map has loaded.
var walter = person{
	key: "walter", name: "Walter",
	id: 159, from: 108, slot: 27,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr0120p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	pictures: [4]string{"shades", "shades_faces", "shades_emblem", "shades_name"},
	sequel:   &walterLater, guest: true,

	// The strongest and toughest of the three, but slower than Richard and worse with arts than Loewe.
	stats: []growth{
		{0xE4, 245, 103},  // HP
		{0xF8, 40, 6.6},   // STR
		{0x100, 15, 5},    // DEF
		{0x108, 28, 5.1},  // ATS
		{0x110, 14, 4.5},  // ADF
		{0x118, 22, 0.68}, // SPD
		{0x120, 17, 0.54}, // ACC
		{0x128, 17, 0.55}, // EVA
	},
	ep: 55, like: 5,

	sword: 952,
	crafts: []craft{
		{id: normalAttack, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{12001, "1001", "AniBtlCraft01", "BEC", 2, "C", 257, 8, 1, [][4]uint32{{12, 225}, {45, 100, 50}}, 180, 120, 40, 0, "Infinity Combo", nil, nil, ""},
		{12002, "1002", "AniBtlCraft02", "BEC", 2, "C", 278, 20, 3, [][4]uint32{{15, 175}, {37, 100, 3}, {86, 100, 3, 2}}, 130, 125, 50, 0, "Laser Bullet", nil, nil, ""},
		{12003, "1003", "AniBtlCraft03", "BEC", 2, "C", 278, 20, 2, [][4]uint32{{15, 200}, {47, 100}, {87, 100, 3, 2}}, 130, 125, 50, 0, "Sonic Shot", nil, nil, ""},
		{12004, "1004", "AniBtlCraft04", "BEC", 2, "C", 257, 8, 1, [][4]uint32{{12, 300}, {94, 100}}, 250, 130, 70, 0, "Zero Impact", nil, nil, ""},
		{12005, "1007", "AniBtlSCraft00", "BECI", 3, "CM", 294, 100, 6, [][4]uint32{{12, 400}, {221, 100}}, 250, 150, 100, 0, "Ultimate Blow", nil, nil, ""},
	},
	texts: map[string]words{
		"": {"ヴァルター", "餓狼の拳", "ヴァルターだけが使いこなせる、鋼を仕込んだ革手袋。", []string{
			"止まらぬ拳の連打で一体の敵を打ちのめし、行動を遅らせる。",
			"宙を裂く蹴りの弾丸で直線上の敵を貫き、アーツを封じてＳＴＲを下げる。",
			"無数の拳圧を飛ばし、直線上の敵のアーツを妨げてＤＥＦを下げる。",
			"触れるほどの間合いから放つ一撃。強化を全て打ち消す。",
			"渾身の拳で、周囲の敵をまとめて叩き潰す。"}, "痩せ狼"},
		"_en": {"Walter", "Hungry Wolf", "Leather gloves lined with steel. Only Walter can use them.", []string{
			"Pummel an enemy with a storm of blows, and leave it reeling.",
			"Kick bullets of air through a line of foes. Seals arts, lowers STR.",
			"Punch the air to hit a line of foes. Breaks arts, lowers DEF.",
			"Strike from an inch away, right through every buff of an enemy.",
			"Put everything into one punch, and flatten all nearby foes."}, "Direwolf"},
		"_de": {"Walter", "Hungriger Wolf", "Lederhandschuhe mit Stahleinlage. Nur Walter kann sie tragen.", []string{
			"Deckt einen Feind mit Schlägen ein und wirft ihn zurück.",
			"Tritt Luftgeschosse durch eine Reihe von Feinden. Versiegelt Künste, senkt STR.",
			"Trifft eine Reihe von Feinden mit Fausthieben in die Luft. Unterbricht Künste, senkt DEF.",
			"Ein Schlag aus nächster Nähe, der alle Stärkungen eines Feindes aufhebt.",
			"Legt alles in einen Hieb und streckt alle Feinde in der Nähe nieder."}, "Schattenwolf"},
		"_es": {"Walter", "Lobo hambriento", "Guantes de cuero reforzados con acero. Solo Walter puede usarlos.", []string{
			"Aporrea a un enemigo con una lluvia de golpes y lo retrasa.",
			"Patea balas de aire contra una fila de enemigos. Sella artes y baja STR.",
			"Golpea el aire y alcanza a una fila de enemigos. Interrumpe artes y baja DEF.",
			"Un golpe a quemarropa que elimina las mejoras de un enemigo.",
			"Lo da todo en un puñetazo y aplasta a los enemigos cercanos."}, "Lobo Sombrío"},
		"_fr": {"Walter", "Loup affamé", "Des gants de cuir doublés d'acier. Seul Walter peut les utiliser.", []string{
			"Roue un ennemi de coups et le retarde.",
			"Tire des balles d'air du pied sur une ligne d'ennemis. Scelle les arts, baisse STR.",
			"Frappe l'air et touche une ligne d'ennemis. Interrompt les arts, baisse DEF.",
			"Un coup à bout portant qui dissipe les renforts d'un ennemi.",
			"Met toute sa force dans un coup et écrase les ennemis proches."}, "Loup sinistre"},
	},
}

// Luciola is only in the 2nd Chapter too, and has the same stand-in as Walter.
//
// Her copy is made in the same way as Loewe's double. The game gives a copy the first free ID, and that
// decides which picture it has. MakeCopy in chr5122p.ing keeps the first one free for Loewe's.
var luciola = person{
	key: "luciola", name: "Luciola",
	id: 160, from: 108, slot: 28,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr5122p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	double: "chr5122p_e01", doubleID: 59941,
	pictures: [4]string{"fan", "fan_faces", "fan_emblem", "fan_name"},
	sequel:   &luciolaLater, guest: true,

	// The fastest and the best with arts, but she can't take much.
	stats: []growth{
		{0xE4, 205, 90},   // HP
		{0xF8, 34, 5.9},   // STR
		{0x100, 12, 4.4},  // DEF
		{0x108, 36, 6.1},  // ATS
		{0x110, 18, 5.2},  // ADF
		{0x118, 25, 0.72}, // SPD
		{0x120, 18, 0.56}, // ACC
		{0x128, 20, 0.6},  // EVA
	},
	ep: 75, like: 3,

	sword: 953,
	crafts: []craft{
		{id: normalAttack, reach: 8, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{12201, "1001", "AniBtlCraft01", "BSCI", 2, "C", 257, 0, 0, [][4]uint32{{135, 128, 1}}, 0, 100, 80, 0, "Shadow Replication", nil, nil, ""},
		{12202, "1002", "AniBtlCraft02", "BEC", 2, "C", 278, 20, 3, [][4]uint32{{15, 200}, {35, 100, 3}}, 130, 125, 50, 0, "Firestorm", nil, nil, ""},
		{12203, "1003", "AniBtlCraft03", "BEC", 2, "C", 294, 15, 4, [][4]uint32{{15, 225}, {47, 100}}, 140, 125, 60, 0, "Tempest Dance", nil, nil, ""},
		{12204, "1004", "AniBtlCraft04", "BEC", 2, "C", 166, 100, 100, [][4]uint32{{34, 50, 2}, {39, 50, 2}, {93, 100, 3, 1}}, 0, 125, 70, 321, "Dreaming Bell Toll", nil, nil, ""},
		{12205, "1007", "AniBtlSCraft00", "BECI", 3, "CM", 294, 100, 6, [][4]uint32{{15, 375}, {35, 100, 3}, {34, 100, 3}, {221, 100}}, 200, 150, 100, 0, "Hellfire", nil, nil, ""},
	},
	texts: map[string]words{
		"": {"ルシオラ", "蛍火の双扇", "ルシオラだけが使いこなせる、一対の紅い扇。", []string{
			"共に戦う影の分身を作り出す。",
			"舞い上がる炎で、直線上の敵を焼き払う。",
			"花びら舞う烈風で敵を切り裂き、アーツを妨げる。",
			"鈴の音で全ての敵を眠りと混乱に誘い、全能力を下げる。",
			"自らの姿をした炎の巨人を呼び出し、周囲の敵を焼き尽くす。"}, "幻惑の鈴"},
		"_en": {"Luciola", "Firefly Fans", "A pair of crimson fans. Only Luciola can use them.", []string{
			"Create a shadow of herself that fights at her side.",
			"Send a wave of flames through a line of foes. Burns them.",
			"Cut through foes with a storm of petals and break their arts.",
			"Ring a bell that lulls or bewilders all foes. Lowers all stats.",
			"Call a giant of fire in her own image that burns nearby foes."}, "Bewitching Bell"},
		"_de": {"Luciola", "Leuchtkäferfächer", "Ein Paar purpurroter Fächer. Nur Luciola kann sie führen.", []string{
			"Erschafft einen Schatten ihrer selbst, der an ihrer Seite kämpft.",
			"Schickt eine Flammenwelle durch eine Reihe von Feinden. Verbrennt sie.",
			"Zerschneidet Feinde mit einem Blütensturm und unterbricht ihre Künste.",
			"Eine Glocke, die alle Feinde einschläfert oder verwirrt. Senkt alle Werte.",
			"Ruft eine Riesin aus Feuer, ihr Ebenbild, die nahe Feinde verbrennt."}, "Verzaubernde Glocke"},
		"_es": {"Luciola", "Abanicos de luciérnaga", "Un par de abanicos carmesí. Solo Luciola puede usarlos.", []string{
			"Crea una sombra de sí misma que lucha a su lado.",
			"Lanza una ola de llamas contra una fila de enemigos y los quema.",
			"Corta a los enemigos con una tormenta de pétalos e interrumpe sus artes.",
			"Una campana que duerme o confunde a todos. Baja todos los atributos.",
			"Invoca a una gigante de fuego, su propia imagen, que abrasa a los enemigos."}, "Cascabel Ilusorio"},
		"_fr": {"Luciola", "Éventails luciole", "Une paire d'éventails pourpres. Seule Luciola peut les manier.", []string{
			"Crée une ombre d'elle-même qui combat à ses côtés.",
			"Projette une vague de flammes sur une ligne d'ennemis et les brûle.",
			"Lacère les ennemis d'une tempête de pétales et interrompt leurs arts.",
			"Une cloche qui endort ou trouble tous les ennemis. Baisse tous les attributs.",
			"Invoque une géante de feu à son image qui brûle les ennemis proches."}, "Ensorceleuse"},
	},
}

// Mueller is in the 1st Chapter, but only in its story and without any moves. Like the others, he comes from
// the 2nd Chapter, where he is in the party, and has the numbers of his crafts from there. He has an ID (112),
// but story scenes use it, so he joins as another one. He has the same stand-in as Walter.
var mueller = person{
	key: "mueller", name: "Mueller",
	id: 161, from: 108, slot: 29,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr0112p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	sequel: &muellerLater, guest: true,

	// The one who takes the most, and not good with arts.
	stats: []growth{
		{0xE4, 250, 106},  // HP
		{0xF8, 39, 6.5},   // STR
		{0x100, 17, 5.4},  // DEF
		{0x108, 25, 4.6},  // ATS
		{0x110, 15, 4.7},  // ADF
		{0x118, 21, 0.65}, // SPD
		{0x120, 18, 0.55}, // ACC
		{0x128, 16, 0.52}, // EVA
	},
	ep: 50, like: 7,

	sword: 954,
	crafts: []craft{
		{id: normalAttack, reach: 5, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{id: 12301, boss: "1001", move: "AniBtlCraft01", flags: "BEC", kind: 2, view: "C", target: 294, reach: 4, size: 3,
			effects: [][4]uint32{{12, 150}}, stun: 120, delay: 125, cost: 50, later: "Hound Gale", self: [][4]uint32{{80, 100, 4, 2}, {81, 100, 4, 2}}},
		{id: 12302, boss: "1002", move: "AniBtlCraft02", flags: "BEC", kind: 2, view: "C", target: 294, reach: 4, size: 1.5,
			effects: [][4]uint32{{12, 200}, {45, 100, 40}}, stun: 120, delay: 125, cost: 50, later: "Blade Dancer", self: [][4]uint32{{83, 100, 4, 2}, {84, 100, 4, 2}}},
		{id: 12303, boss: "1003", move: "AniBtlCraft03", flags: "BEC", kind: 2, view: "C", target: 293, reach: 8, size: 6,
			effects: [][4]uint32{{12, 150}, {47, 100}, {37, 80, 2, 1}}, stun: 120, delay: 125, cost: 50, later: "Mirage Edge"},
		{id: 12304, boss: "1004", move: "AniBtlCraft04B", flags: "BEC", kind: 2, view: "C", target: 257, reach: 8, size: 1,
			effects: [][4]uint32{{12, 275}, {36, 80, 2, 1}, {212, 30}}, stun: 180, delay: 130, cost: 60, later: "Ragna Bind", named: "AniBtlCraft04"},
		{id: 12305, boss: "1005", move: "AniBtlSCraft00", flags: "BECI", kind: 3, view: "CM", target: 294, reach: 100, size: 8,
			effects: [][4]uint32{{12, 375}, {47, 100}, {94, 100}, {221, 100}}, stun: 200, delay: 150, cost: 100, later: "Righteous Witness"},
	},
	texts: map[string]words{
		"": {"ミュラー", "帝国の大剣", "ミュラーだけが扱える、飾り気のない重い大剣。", []string{
			"三連の斬撃で敵を薙ぎ、自らのＳＴＲとＤＥＦを上げる。",
			"影を残すほどの連撃で敵を遅らせ、自らのＡＤＦとＳＰＤを上げる。",
			"短剣を放ち、周囲の敵の動きを妨げてアーツを封じる。",
			"雷で縛った敵を一刀で断ち、ＣＰを奪う。",
			"全てを込めた大剣の一撃で、周囲の敵を叩き伏せる。"}, "降魔の利剣"},
		"_en": {"Mueller", "Imperial Greatsword", "A plain and heavy sword. Only Mueller can wield it.", []string{
			"Three wide slashes. Raises Mueller's own STR and DEF.",
			"Strike so fast that shadows stay behind. Raises own ADF and SPD.",
			"Throw a dagger that breaks and seals the arts of nearby foes.",
			"Bind an enemy with lightning, cut through it and take its CP.",
			"Bring the sword down with all his might on the foes around it."}, "Demonbane"},
		"_de": {"Mueller", "Kaiserliches Großschwert", "Ein schlichtes, schweres Schwert. Nur Mueller kann es führen.", []string{
			"Drei weite Hiebe. Erhöht Muellers eigene STR und DEF.",
			"Schlägt so schnell zu, dass Schatten zurückbleiben. Erhöht eigene ADF und SPD.",
			"Wirft einen Dolch, der die Künste naher Feinde unterbricht und versiegelt.",
			"Fesselt einen Feind mit Blitzen, zerschneidet ihn und raubt seine CP.",
			"Lässt das Schwert mit aller Kraft auf die Feinde ringsum niederfahren."}, "Dämonenruin"},
		"_es": {"Mueller", "Mandoble imperial", "Una espada sencilla y pesada. Solo Mueller puede blandirla.", []string{
			"Tres tajos amplios. Aumenta STR y DEF de Mueller.",
			"Ataca tan rápido que deja sombras tras de sí. Aumenta ADF y SPD propias.",
			"Lanza una daga que interrumpe y sella las artes de los enemigos cercanos.",
			"Ata a un enemigo con rayos, lo parte de un tajo y le roba CP.",
			"Descarga la espada con todas sus fuerzas sobre los enemigos cercanos."}, "Perdición demoníaca"},
		"_fr": {"Mueller", "Espadon impérial", "Une épée simple et lourde. Seul Mueller peut la manier.", []string{
			"Trois larges coups. Augmente STR et DEF de Mueller.",
			"Frappe si vite que des ombres restent derrière lui. Augmente ses ADF et SPD.",
			"Lance une dague qui interrompt et scelle les arts des ennemis proches.",
			"Lie un ennemi par la foudre, le tranche et lui prend des CP.",
			"Abat son épée de toutes ses forces sur les ennemis alentour."}, "Fléau des démons"},
	},
}

// Renne is only in the 2nd Chapter, with the same stand-in as Walter. There she only fights against the
// party, with two crafts and an S-Craft. Misfortune, which one of them causes, doesn't exist in the 1st
// Chapter, so it lowers SPD instead.
var renne = person{
	key: "renne", name: "Renne",
	id: 162, from: 108, slot: 30,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr5121p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	pictures: [4]string{"scythe", "", "", "scythe_name"},
	sequel:   &renneLater, guest: true,

	// Quick, hard to hit and good with arts, but with little to take a hit with.
	stats: []growth{
		{0xE4, 200, 88},   // HP
		{0xF8, 36, 6.2},   // STR
		{0x100, 12, 4.4},  // DEF
		{0x108, 35, 6},    // ATS
		{0x110, 17, 5.1},  // ADF
		{0x118, 25, 0.71}, // SPD
		{0x120, 19, 0.57}, // ACC
		{0x128, 21, 0.62}, // EVA
	},
	ep: 70, like: 2,

	sword: 955,
	crafts: []craft{
		{id: normalAttack, reach: 4, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{12401, "1001", "AniBtlCraft01", "BEC", 2, "C", 294, 15, 6, [][4]uint32{{15, 200}, {94, 100}, {41, 20}}, 130, 125, 60, 0, "Blood Circle", nil, nil, ""},
		{12402, "1002", "AniBtlCraft02", "BEC", 2, "C", 278, 15, 3.5, [][4]uint32{{12, 225}, {41, 20}, {90, 100, 3, 2}}, 140, 125, 50, 0, "Calamity Throw", nil, nil, ""},
		{12403, "1003", "AniBtlSCraft00", "BECI", 3, "CM", 294, 100, 6, [][4]uint32{{15, 375}, {41, 50}, {45, 100, 50}, {221, 100}}, 200, 150, 100, 0, "Rennede", nil, nil, ""},
	},
	texts: map[string]words{
		"": {"レン", "天使の大鎌", "レンだけが軽々と振り回せる、身の丈を超える大鎌。", []string{
			"大鎌を手に舞い、周囲の敵を刈り取って強化を打ち消す。",
			"大鎌を投げ放ち、直線上の敵を切り裂いてＳＰＤを下げる。",
			"周囲の敵を死のお茶会に招き、大鎌の一振りで締めくくる。"}, "殲滅天使"},
		"_en": {"Renne", "Angel's Scythe", "Far taller than she is. Only Renne can swing it with ease.", []string{
			"Dance through the foes around her. Removes their buffs.",
			"Throw the scythe through a line of foes. Lowers their SPD.",
			"Play with all nearby foes, and end it with a single swing."}, "Angel of Slaughter"},
		"_de": {"Renne", "Engelssense", "Viel größer als sie selbst. Nur Renne schwingt sie mühelos.", []string{
			"Tanzt durch die Feinde ringsum. Hebt ihre Stärkungen auf.",
			"Wirft die Sense durch eine Reihe von Feinden. Senkt deren SPD.",
			"Spielt mit allen nahen Feinden und beendet es mit einem Schwung."}, "Engel des Gemetzels"},
		"_es": {"Renne", "Guadaña del ángel", "Mucho más alta que ella. Solo Renne la blande con soltura.", []string{
			"Baila entre los enemigos cercanos y elimina sus mejoras.",
			"Lanza la guadaña contra una fila de enemigos. Baja su SPD.",
			"Juega con los enemigos cercanos y termina con un solo tajo."}, "Ángel de la Muerte"},
		"_fr": {"Renne", "Faux de l'ange", "Bien plus grande qu'elle. Seule Renne la manie avec aisance.", []string{
			"Danse parmi les ennemis alentour et dissipe leurs renforts.",
			"Lance la faux sur une ligne d'ennemis. Baisse leur SPD.",
			"Joue avec les ennemis proches et conclut d'un seul coup."}, "Ange du massacre"},
	},
}

// Bleublanc is only in the 2nd Chapter too, with the same stand-in as Walter, and with a copy like Luciola's.
//
// He also calls a demon there, which is a whole monster of its own that the 1st Chapter doesn't have, so that
// craft is missing. Two others cause what only the 2nd Chapter has: Abracadabra makes an enemy swell up and
// Magic-A-Pom turns some into Poms. Here they slow down and silence instead.
var bleublanc = person{
	key: "bleublanc", name: "Bleublanc",
	id: 163, from: 108, slot: 31,
	base: "chr0108", body: "chr0108", look: "chr0108", part: "chr0123p", moves: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	double: "chr0123p_e01", doubleID: 59942,
	pictures: [4]string{"cards", "cards_faces", "cards_emblem", "cards_name"},
	sequel:   &bleublancLater, guest: true,

	// Hard to hit and good with arts. He is there to hold enemies up, and hits less hard than the others.
	stats: []growth{
		{0xE4, 215, 93},   // HP
		{0xF8, 36, 6.1},   // STR
		{0x100, 13, 4.5},  // DEF
		{0x108, 35, 5.95}, // ATS
		{0x110, 19, 5.3},  // ADF
		{0x118, 25, 0.71}, // SPD
		{0x120, 20, 0.58}, // ACC
		{0x128, 22, 0.64}, // EVA
	},
	ep: 75, like: 4,

	sword: 957,
	crafts: []craft{
		{id: normalAttack, reach: 8, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{12501, "1001", "AniBtlCraft01", "BEC", 2, "C", 257, 8, 1, [][4]uint32{{12, 200}, {45, 100, 50}}, 140, 110, 40, 0, "Magic Knife", nil, nil, ""},
		{12502, "1002", "AniBtlCraft02", "BSCI", 2, "C", 257, 0, 0, [][4]uint32{{135, 128, 1}}, 0, 100, 80, 0, "Shadow Cast", nil, nil, ""},
		{12503, "1003", "AniBtlCraft03", "BEC", 2, "C", 294, 8, 2, [][4]uint32{{15, 175}, {33, 30, 2}, {32, 50, 2}, {38, 50, 2}}, 130, 125, 50, 0, "Wild Card", nil, nil, ""},
		{12504, "1004", "AniBtlCraft04", "BECI", 2, "C", 257, 8, 1, [][4]uint32{{45, 100, 50}, {47, 100}, {90, 100, 3, 3}, {91, 100, 3, 3}}, 0, 100, 40, 321, "Abracadabra", nil, nil, ""},
		{12505, "1005", "AniBtlCraft05", "BECI", 2, "C", 294, 8, 3, [][4]uint32{{36, 75, 3}, {37, 75, 3}, {86, 100, 3, 2}, {88, 100, 3, 2}}, 0, 110, 60, 321, "Magic-A-Pom", nil, nil, ""},
		{12506, "1007", "AniBtlCraft07", "BEC", 2, "C", 166, 100, 100, [][4]uint32{{15, 150}, {47, 100}, {36, 50, 3}, {37, 50, 3}}, 120, 130, 80, 0, "Akashic Rain", nil, nil, ""},
		{12507, "1019", "AniBtlSCraft00", "BECI", 3, "CM", 257, 100, 1, [][4]uint32{{12, 450}, {39, 100, 3}, {93, 100, 3, 2}, {221, 100}}, 200, 150, 100, 0, "Death Magic", nil, nil, ""},
	},
	texts: map[string]words{
		"": {"ブルブラン", "怪盗のステッキ", "ブルブランだけが優雅に扱える、漆黒のステッキ。", []string{
			"何処からともなく取り出したナイフで一体の敵を射抜き、行動を遅らせる。",
			"共に戦う影の分身を作り出す。",
			"舞い飛ぶカードで敵を切り裂き、石化・凍結・暗闇のいずれかに陥れる。",
			"奇術で一体の敵を膨らませ、動きを大きく鈍らせる。",
			"奇術で敵をからかい、クラフトとアーツを封じて力を奪う。",
			"光の雨を全ての敵に降らせ、アーツを妨げ、技を封じる。",
			"一体の敵を棺に閉じ込める、死の大魔術。"}, "怪盗紳士"},
		"_en": {"Bleublanc", "Phantom Cane", "A jet-black cane. Only Bleublanc can use it in style.", []string{
			"Pin down an enemy with knives from nowhere, and delay it.",
			"Create a shadow of himself that fights at his side.",
			"Throw cards that petrify, freeze or blind an enemy and those near it.",
			"Swell up an enemy until it can hardly move. Lowers SPD and MOV.",
			"Make fools of some enemies. Seals crafts and arts, lowers STR and ATS.",
			"Rain light on all foes. Breaks arts, and may seal crafts and arts.",
			"Lock a single enemy in a coffin, for one last magic trick."}, "Phantom Thief"},
		"_de": {"Bleublanc", "Phantomstock", "Ein pechschwarzer Stock. Nur Bleublanc führt ihn mit Stil.", []string{
			"Nagelt einen Feind mit Messern aus dem Nichts fest und wirft ihn zurück.",
			"Erschafft einen Schatten seiner selbst, der an seiner Seite kämpft.",
			"Wirft Karten, die nahe Feinde versteinern, einfrieren oder blenden.",
			"Bläst einen Feind auf, bis er sich kaum noch regt. Senkt SPD und MOV.",
			"Macht Feinde lächerlich. Versiegelt Techniken und Künste, senkt STR und ATS.",
			"Lässt Licht auf alle Feinde regnen. Unterbricht und versiegelt Künste.",
			"Sperrt einen Feind für einen letzten Zaubertrick in einen Sarg."}, "Phantomdieb"},
		"_es": {"Bleublanc", "Bastón fantasma", "Un bastón negro azabache. Solo Bleublanc lo usa con estilo.", []string{
			"Clava a un enemigo con cuchillos salidos de la nada y lo retrasa.",
			"Crea una sombra de sí mismo que lucha a su lado.",
			"Lanza cartas que petrifican, congelan o ciegan a los enemigos cercanos.",
			"Infla a un enemigo hasta que apenas se mueve. Baja SPD y MOV.",
			"Ridiculiza a los enemigos. Sella técnicas y artes, baja STR y ATS.",
			"Una lluvia de luz sobre todos. Interrumpe artes y puede sellarlas.",
			"Encierra a un enemigo en un ataúd para un último truco de magia."}, "Ladrón Fantasma"},
		"_fr": {"Bleublanc", "Canne fantôme", "Une canne noire de jais. Seul Bleublanc la manie avec style.", []string{
			"Cloue un ennemi avec des couteaux surgis de nulle part et le retarde.",
			"Crée une ombre de lui-même qui combat à ses côtés.",
			"Lance des cartes qui pétrifient, gèlent ou aveuglent les ennemis proches.",
			"Gonfle un ennemi jusqu'à le figer presque. Baisse SPD et MOV.",
			"Ridiculise des ennemis. Scelle techniques et arts, baisse STR et ATS.",
			"Une pluie de lumière sur tous. Interrompt les arts et peut les sceller.",
			"Enferme un ennemi dans un cercueil pour un dernier tour de magie."}, "Voleur fantôme"},
	},
}

// fromSequel returns him as he is in the 2nd Chapter, or in Trails beyond the Horizon.
func (p *person) fromSequel() *person {
	q := *p
	switch p {
	case &loewe:
		q.look, q.more = "chr0118", "chr0118p2"
	case &walter:
		q.look, q.more, q.face, q.voice, q.icon = "chr0120", "chr0120p", "chr0120_face", 59055, "c0120"
	case &luciola:
		q.look, q.more, q.face, q.voice, q.icon = "chr5122", "chr5122p", "chr5122_face", 59057, "c5122"
	case &mueller:
		q.look, q.more, q.face, q.voice, q.icon = "chr0161", "chr0112p", "chr0112_face", 59060, "c0112"
	case &renne:
		q.look, q.more, q.face, q.voice, q.icon = "chr5121", "chr5121p", "chr5121_face", 59056, "c5121"
	case &bleublanc:
		q.look, q.more, q.face, q.voice, q.icon = "chr0123", "chr0123p", "chr0123_face", 59054, "c0123"
	case &shizuna:
		q.look, q.more, q.face, q.voice, q.icon = "chr5117_c10", "chr5117p", "chr5117_face", 59061, "c5117_c10"
	case &yun:
		q.look, q.more, q.face, q.voice, q.icon = "chr0129", "chr0129p", "chr0129_face", 59062, "c0129"
	}
	return &q
}

// known finds someone by what the settings call him, or returns nil.
func known(key string) *person {
	for _, p := range people {
		if p.key == key {
			return p
		}
	}
	return nil
}
