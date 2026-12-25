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

	base string // the scripts and the model he has in that row
	body string // his model
	part string // his scripts and stats as a party member
	boss string // his stats and script in the fight against him
	icon string // the turn order. It also names the pictures

	stats []growth
	ep    uint32

	crafts []craft
	sword  uint32 // the ID of his sword. The game has weapons from 500 to 901, and nothing up to 1000
	texts  map[string]words

	double   string // the stats and script of the double he makes, if he can
	pictures [3]string
}

const (
	doubleID = 59940 // what the game calls a copy of a party member: the first of the IDs it has for fighters one brings
	storyID  = 157   // Loewe as the story shows him. See sceneOfLoewe in mod.go
)

var people = []*person{&loewe, &richard}

var loewe = person{
	key: "loewe", name: "Loewe",
	id: 117, from: 117, slot: 25,
	base: "chr0118", body: "chr0118_c11", part: "chr0118p", boss: "chr0118_c11_e00", icon: "c0118_c11",
	double:   "chr0118p_e01",
	pictures: [3]string{"sword", "emblem", "name"},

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
	ep: 65,

	sword: 950,
	crafts: []craft{
		{id: normalAttack, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{11701, "1002", "AniBtlCraft01", "BEC", 2, "C", 294, 4, 2.5, [][4]uint32{{12, 225}, {86, 100, 3, 2}, {87, 100, 3, 2}}, 160, 125, 40, 0},
		{11702, "1004", "AniBtlCraft03", "BEC", 2, "C", 278, 20, 3.5, [][4]uint32{{12, 200}, {47, 100}, {45, 100, 40}, {94, 100}}, 140, 125, 50, 0},
		{11703, "1005", "AniBtlCraft04", "BEC", 2, "C", 257, 100, 1, [][4]uint32{{47, 100}, {37, 100, 3}, {88, 100, 3, 3}, {89, 100, 3, 3}}, 0, 100, 50, 321},
		{11704, "1003", "AniBtlCraft02", "BSCI", 2, "C", 257, 0, 0, [][4]uint32{{135, 128, 1}}, 0, 100, 80, 0},
		{11705, "1007", "AniBtlSCraft00", "BECI", 3, "CM", 294, 100, 6, [][4]uint32{{12, 350}, {35, 100, 3}, {221, 100}}, 200, 150, 100, 0},
	},
	texts: map[string]words{
		"": {"", "ケルンバイター", "レーヴェだけが扱える、金色の魔剣。", []string{
			"守りごと敵を打ち砕く、渾身の一撃。",
			"剣気の嵐を巻き起こし、直線上の敵を吹き飛ばす。",
			"敵のアーツを封じ、魔力を弱める。",
			"倒れるまで共に戦う分身を作り出す。",
			"炎をまとう剣で、周囲の敵を斬り伏せる。"}},
		"_en": {"", "Kernviter", "A golden demon sword that only Loewe can wield.", []string{
			"Shatter an enemy's guard with a single crushing blow.",
			"Unleash a storm of sword energy that sweeps foes aside.",
			"Seal an enemy's arts and drain its magical strength.",
			"Create a double that fights at your side until it falls.",
			"Cut down all nearby foes in a storm of demonic flames."}},
		"_de": {"", "Kernviter", "Goldenes Dämonenschwert, das nur Loewe führen kann.", []string{
			"Zertrümmere die Deckung eines Feindes mit einem einzigen Hieb.",
			"Entfessle einen Sturm aus Schwertenergie, der Feinde hinwegfegt.",
			"Versiegle die Künste eines Feindes und schwäche seine magische Kraft.",
			"Erschaffe einen Doppelgänger, der mitkämpft, bis er fällt.",
			"Strecke alle Feinde in der Nähe mit dämonischen Flammen nieder."}},
		"_es": {"", "Kernviter", "Espada demoníaca dorada que solo Loewe puede blandir.", []string{
			"Destroza la guardia de un enemigo con un golpe demoledor.",
			"Desata una tormenta de energía que arrasa a los enemigos.",
			"Sella las artes de un enemigo y debilita su poder mágico.",
			"Crea un doble que lucha a tu lado hasta caer.",
			"Abate a los enemigos cercanos con llamas demoníacas."}},
		"_fr": {"", "Kernviter", "Une épée démoniaque dorée que seul Loewe peut manier.", []string{
			"Brise la garde d'un ennemi d'un seul coup dévastateur.",
			"Libère une tempête d'énergie qui balaie les ennemis.",
			"Scelle les arts d'un ennemi et affaiblit sa puissance magique.",
			"Crée un double qui combat à vos côtés jusqu'à sa chute.",
			"Fauche les ennemis proches dans un torrent de flammes."}},
	},
}

// Story scenes use Richard's own ID (108) in hundreds of places, so he gets another one here.
var richard = person{
	key: "richard", name: "Richard",
	id: 158, from: 108, slot: 26,
	base: "chr0108", body: "chr0108", part: "chr0108p", boss: "chr0108_e00", icon: "c0108",
	pictures: [3]string{"tachi", "tachi_emblem", "tachi_name"},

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
	ep: 55,

	sword: 951,
	crafts: []craft{
		{id: normalAttack, reach: 5, effects: [][4]uint32{{12, 100}}, stun: 100, delay: 100},
		{10801, "1001", "AniBtlCraft01", "BEC", 2, "C", 294, 4, 3, [][4]uint32{{12, 175}, {47, 100}}, 120, 110, 30, 0},
		{10802, "1002", "AniBtlCraft02", "BEC", 2, "C", 257, 4, 1, [][4]uint32{{12, 225}, {93, 100, 4, 2}}, 160, 120, 50, 0},
		{10803, "1003", "AniBtlCraft03", "BEC", 2, "C", 294, 4, 2, [][4]uint32{{12, 250}, {45, 100, 50}}, 160, 125, 60, 0},
		{10804, "1004", "AniBtlSCraft00", "BECI", 3, "CM", 257, 100, 1, [][4]uint32{{12, 450}}, 200, 150, 100, 0},
	},
	texts: map[string]words{
		"": {"リシャール", "光輪の太刀", "リシャールだけが扱える、抜刀術のための太刀。", []string{
			"閃光の斬撃で周囲を薙ぎ、敵のアーツを妨げる。",
			"気迫を込めた一太刀で、敵の全ての力を削ぐ。",
			"目にも留まらぬ連撃で、敵の行動を遅らせる。",
			"必ず命中する、最速の居合で一体の敵を斬り捨てる。"}},
		"_en": {"Richard", "Luminous Blade", "A sword made for swift draws. Only Richard can wield it.", []string{
			"Sweep through foes with a flash of light and break their arts.",
			"Overwhelm an enemy with one strike that saps all its strength.",
			"Strike faster than the eye can follow, and leave foes reeling.",
			"Cut down a single enemy with a perfect draw that never misses."}},
		"_de": {"Richard", "Leuchtende Klinge", "Ein Schwert für schnelle Züge. Nur Richard kann es führen.", []string{
			"Fege mit einem Lichtblitz durch die Feinde und unterbrich ihre Künste.",
			"Überwältige einen Feind mit einem Hieb, der ihm alle Kraft raubt.",
			"Schlage schneller zu, als das Auge folgen kann, und wirf Feinde zurück.",
			"Strecke einen einzelnen Feind mit einem Hieb nieder, der nie verfehlt."}},
		"_es": {"Richard", "Hoja luminosa", "Una espada para desenvainar veloz. Solo Richard puede blandirla.", []string{
			"Barre a los enemigos con un destello e interrumpe sus artes.",
			"Doblega a un enemigo con un tajo que mina todas sus fuerzas.",
			"Ataca más rápido que la vista y retrasa a los enemigos.",
			"Abate a un solo enemigo con un tajo perfecto que nunca falla."}},
		"_fr": {"Richard", "Lame lumineuse", "Une épée faite pour dégainer vite. Seul Richard peut la manier.", []string{
			"Balaie les ennemis d'un éclair et interrompt leurs arts.",
			"Terrasse un ennemi d'un coup qui sape toutes ses forces.",
			"Frappe plus vite que l'œil et retarde les ennemis.",
			"Abat un seul ennemi d'un coup parfait qui ne rate jamais."}},
	},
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
