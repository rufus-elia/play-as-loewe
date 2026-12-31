package main

import (
	"bytes"
	"maps"
	"strconv"
	"strings"
)

// The Party List is an item that lets the player choose in the game who comes along. party.ing has the
// list itself.

const (
	listItem = 956 // after the weapons
	listFrom = 223 // Dorothy's Photo, which runs a script when it is used
	listCall = "system.UsePartyList"

	// The game calls menuClosed when a page of its camp menu closes. The one in party.ing takes its
	// place and calls the game's own under the other name.
	menuClosed, menuClosedOfGame = "OnCampMenuClose", "OnCampMenuCloseOfGame"
	// The same for when someone else takes the lead.
	leaderChanged, leaderChangedOfGame = "OnLeaderChanged", "OnLeaderChangedOfGame"
	// And for the start and the end of a story scene.
	sceneBegins, sceneBeginsOfGame = "OnEventBegin", "OnEventBeginOfGame"
	sceneEnds, sceneEndsOfGame     = "OnEventEnd1", "OnEventEnd1OfGame"
)

// listTexts are the texts of the Party List: its name and description, and what party.ing says.
type listTexts struct {
	name, help string
	says       map[string]string
	in         string // after the name of someone who is in the party
}

var partyList = map[string]listTexts{
	"": {"同行者リスト", "同行できる仲間のリスト。使ってからメニューを閉じると、\n誰を連れていくか選べる。", map[string]string{
		"TEXT_CLOSE_1": "メニューを閉じると、", "TEXT_CLOSE_2": "同行者を選べます。",
		"TEXT_NOBODY_1": "今は誰も", "TEXT_NOBODY_2": "同行できません。",
		"TEXT_CHOOSE": "<C1>誰を連れていく？", "TEXT_PLACES": "空き：", "TEXT_DONE": "決定"}, "（同行中）"},
	"_en": {"Party List", "Everyone who could come along. Use it, then close the menu\nto choose who does.", map[string]string{
		"TEXT_CLOSE_1": "Close the menu to choose", "TEXT_CLOSE_2": "who comes along.",
		"TEXT_NOBODY_1": "Nobody else can come along", "TEXT_NOBODY_2": "right now.",
		"TEXT_CHOOSE": "<C1>Who comes along?", "TEXT_PLACES": "Places: ", "TEXT_DONE": "Done"}, " (in party)"},
	"_de": {"Gruppenliste", "Alle, die mitkommen könnten. Benutze sie und schließe dann das\nMenü, um zu wählen, wer mitkommt.", map[string]string{
		"TEXT_CLOSE_1": "Schließe das Menü, um zu", "TEXT_CLOSE_2": "wählen, wer mitkommt.",
		"TEXT_NOBODY_1": "Im Moment kann sonst", "TEXT_NOBODY_2": "niemand mitkommen.",
		"TEXT_CHOOSE": "<C1>Wer kommt mit?", "TEXT_PLACES": "Plätze: ", "TEXT_DONE": "Fertig"}, " (dabei)"},
	"_es": {"Lista del grupo", "Todos los que podrían acompañarte. Úsala y cierra el menú\npara elegir quién viene.", map[string]string{
		"TEXT_CLOSE_1": "Cierra el menú para elegir", "TEXT_CLOSE_2": "quién te acompaña.",
		"TEXT_NOBODY_1": "Nadie más puede", "TEXT_NOBODY_2": "acompañarte ahora.",
		"TEXT_CHOOSE": "<C1>¿Quién te acompaña?", "TEXT_PLACES": "Plazas: ", "TEXT_DONE": "Listo"}, " (en el grupo)"},
	"_fr": {"Liste du groupe", "Tous ceux qui pourraient vous accompagner. Utilisez-la, puis\nfermez le menu pour choisir qui vient.", map[string]string{
		"TEXT_CLOSE_1": "Fermez le menu pour choisir", "TEXT_CLOSE_2": "qui vous accompagne.",
		"TEXT_NOBODY_1": "Personne d'autre ne peut", "TEXT_NOBODY_2": "venir pour le moment.",
		"TEXT_CHOOSE": "<C1>Qui vous accompagne ?", "TEXT_PLACES": "Places : ", "TEXT_DONE": "Terminé"}, " (dans le groupe)"},
}

// addPartyList adds the item.
func addPartyList(t *table, w listTexts) error {
	const (
		kind, price, script, name, help = 0x18, 0xBC, 0xC0, 0xC8, 0xD0
		valuable                        = 2
	)
	rows, err := t.rows("ItemTableData", 232)
	if err != nil {
		return err
	}
	var from []byte
	for _, r := range rows {
		switch le.Uint32(r) {
		case listFrom:
			from = r
		case listItem:
			return errUnknownGame
		}
	}
	if from == nil || from[kind] != valuable || t.at(from, script) != "system.UsePortraitItem" || le.Uint32(from[price:]) != 0 {
		return errUnknownGame
	}
	r := bytes.Clone(from)
	le.PutUint32(r, listItem)
	le.PutUint64(r[script:], t.text(listCall))
	le.PutUint64(r[name:], t.text(w.name))
	le.PutUint64(r[help:], t.text(w.help))
	return t.add("ItemTableData", 232, r)
}

// say puts the texts and the names of the people into the script.
func (w listTexts) say(s *script, names map[uint64]string) (*script, error) {
	all := maps.Clone(w.says)
	for id, name := range names { // people, and the game's own members, who can sit out
		k := "TEXT_" + strconv.FormatUint(id, 10)
		all[k], all[k+"_IN"] = name, name+w.in
	}
	b, err := s.retext(func(old string) string {
		if new, ok := all[old]; ok {
			return new
		}
		return old
	})
	if err != nil {
		return nil, err
	}
	if s, err = openScript(b); err != nil {
		return nil, err
	}
	for i := range s.funcs { // a text without a translation would be shown as it is
		d, err := s.describe(i)
		if err != nil {
			return nil, err
		}
		if strings.Contains(d, "TEXT_") {
			return nil, errFormat
		}
	}
	return s, nil
}

// rename gives a function another name. Calls by number still find it.
func (s *script) rename(from, to string) error {
	i := s.find(from)
	if i < 0 || s.find(to) >= 0 {
		return errUnknownGame
	}
	s.b = bytes.Clone(s.b)
	s.funcs[i].name, s.funcs[i].nameVal = to, textVal(uint32(len(s.b)))
	s.b = append(append(s.b, to...), 0)
	return nil
}
