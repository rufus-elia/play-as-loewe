package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The menu over the game. It is a DLL that the game loads by itself, because it has the name of one
// that the game needs from Windows. overlay/ has its source. The app tells it in a text file which
// numbers there are and where they are in the game's tables, and reads back what the player changed.
const (
	menuFile    = "XINPUT1_4.dll"
	menuMark    = "play-as-loewe-overlay" // is in the DLL, and nothing else has it
	menuList    = "overlay.txt"
	menuChanges = "overlay-changes.txt"
)

//go:embed overlay/xinput1_4.dll
var menuDLL []byte

// The program the menu was made for, 1.06.3. The DLL checks more than this and stays off in any other.
const gameBuilt, gameSize = 0x6A4E2DF3, 0xB67000

type menuInfo struct {
	On    bool `json:"on"`    // the player wants it
	Fits  bool `json:"fits"`  // this is the version of the game it was made for
	Taken bool `json:"taken"` // another mod has a file with this name
}

func gameDir(pac string) string { return filepath.Dir(filepath.Dir(pac)) }

func (a *app) menuInfo(pac string) menuInfo {
	b, err := os.ReadFile(filepath.Join(gameDir(pac), menuFile))
	return menuInfo{!a.cfg.NoMenu, menuFits(pac), err == nil && !bytes.Contains(b, []byte(menuMark))}
}

func menuFits(pac string) bool {
	f, err := os.Open(filepath.Join(gameDir(pac), "sora_1st.exe"))
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, 4096)
	n, _ := f.ReadAt(b, 0)
	if b = b[:n]; len(b) < 64 || string(b[:2]) != "MZ" {
		return false
	}
	at := int(le.Uint32(b[60:]))
	return at > 0 && at+96 < len(b) && string(b[at:at+4]) == "PE\x00\x00" && le.Uint32(b[at+8:]) == gameBuilt && le.Uint32(b[at+80:]) == gameSize
}

// menuStale says if the menu in the game isn't what it should be.
func (a *app) menuStale(pac string, archive []byte, wanted []string) bool {
	i := a.menuInfo(pac)
	if i.Taken {
		return false
	}
	have, err := os.ReadFile(filepath.Join(gameDir(pac), menuFile))
	if !i.On || !i.Fits {
		return err == nil // it is still there
	}
	if err != nil || !bytes.Equal(have, menuDLL) {
		return true
	}
	want, err := a.list(archive, wanted)
	was, err2 := os.ReadFile(filepath.Join(a.dir, menuList))
	return err != nil || err2 != nil || !bytes.Equal(want, was)
}

// placeMenu puts the menu into the game after the archive, or takes it out.
func (a *app) placeMenu(pac string, archive []byte, wanted []string) error {
	i := a.menuInfo(pac)
	if !i.On || !i.Fits || i.Taken {
		return a.removeMenu(pac)
	}
	b, err := a.list(archive, wanted)
	if err == nil {
		err = writeFile(filepath.Join(a.dir, menuList), b)
	}
	if err == nil {
		os.Remove(filepath.Join(a.dir, menuChanges)) // they are in the archive now
		if have, e := os.ReadFile(filepath.Join(gameDir(pac), menuFile)); e != nil || !bytes.Equal(have, menuDLL) {
			err = writeFile(filepath.Join(gameDir(pac), menuFile), menuDLL)
		}
	}
	if err != nil {
		return fmt.Errorf("everyone is in your game, but not the menu for F1: %w. You can switch the menu off in Settings", err)
	}
	return nil
}

func (a *app) removeMenu(pac string) error {
	os.Remove(filepath.Join(a.dir, menuList))
	os.Remove(filepath.Join(a.dir, menuChanges))
	file := filepath.Join(gameDir(pac), menuFile)
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !bytes.Contains(b, []byte(menuMark)) {
		return nil
	} else if err != nil {
		return err
	}
	return os.Remove(file)
}

// setMenu switches the menu on or off.
func (a *app) setMenu(on bool) error {
	before := a.cfg.NoMenu
	a.cfg.NoMenu = !on
	pac := a.findGame()
	m, mine, _ := readMark(filepath.Join(pac, modFile))
	err := a.replace(a.wanted(m, mine))
	if err != nil {
		a.cfg.NoMenu = before
		return err
	}
	return a.saveSettings()
}

// takeNumbers takes over what the player changed in the menu while playing, and puts the same numbers
// into the archive. The game doesn't need that, because the menu puts them in at every start, but
// otherwise the app would show old numbers.
func (a *app) takeNumbers() {
	b, err := os.ReadFile(filepath.Join(a.dir, menuChanges))
	if err != nil || gameRunning() {
		return
	}
	list, err := os.ReadFile(filepath.Join(a.dir, menuList))
	if err != nil {
		return
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	stamp := strings.Split(strings.SplitN(string(list), "\n", 2)[0], "\t")
	if head := strings.Split(lines[0], "\t"); len(head) != 3 || len(stamp) != 3 || head[0] != "play-as-loewe-changes" || head[2] != stamp[2] {
		return // they belong to an older list
	}
	pac := a.findGame()
	m, mine, _ := readMark(filepath.Join(pac, modFile))
	if pac == "" || !mine || a.stale(pac, a.wanted(m, mine)) {
		return // first the player has to update
	}
	now := edits{}
	for k, v := range a.cfg.Crafts {
		now[k] = map[string]int{}
		for f, n := range v {
			now[k][f] = n
		}
	}
	for _, l := range lines[1:] {
		w := strings.Split(l, "\t")
		if len(w) != 3 {
			continue
		}
		if n, err := strconv.Atoi(w[2]); err == nil {
			if now[w[0]] == nil {
				now[w[0]] = map[string]int{}
			}
			now[w[0]][w[1]] = n
		}
	}
	before := a.cfg.Crafts
	a.cfg.Crafts = now.known()
	if err := a.install(); err != nil {
		a.cfg.Crafts = before
		return
	}
	a.saveSettings()
}

// stale says if what is in the game isn't what this app would put there now.
func (a *app) stale(pac string, wanted []string) bool {
	want, err := a.expected(pac, wanted)
	if err != nil {
		return true
	}
	have, err := os.ReadFile(filepath.Join(pac, modFile))
	return err != nil || !bytes.Equal(have, want) || a.menuStale(pac, want, wanted)
}

// craftTitles are the names of the crafts in the menu. The window has them too, see CRAFTS in ui/app.js.
var craftTitles = map[string]string{
	"62": "Basic attack", "11701": "Smashing Sword", "11702": "Zero Storm", "11703": "Anti-Sept Zero", "11704": "Body-Split", "11705": "Demon Flames",
	"11706": "Regulus Raid", "11707": "Dead Emperor Sword",
	"richard.62": "Basic attack", "10801": "Luminous Ring", "10802": "Luminous Ogre", "10803": "Luminous Divider", "10804": "Afterglow Smasher",
	"walter.62": "Basic attack", "12001": "Infinity Combo", "12002": "Laser Bullet", "12003": "Sonic Shot", "12004": "Zero Impact", "12005": "Ultimate Blow",
	"luciola.62": "Basic attack", "12201": "Shadow Replication", "12202": "Firestorm", "12203": "Tempest Dance", "12204": "Dreaming Bell Toll", "12205": "Hellfire",
	"mueller.62": "Basic attack", "12301": "Hound Gale", "12302": "Blade Dancer", "12303": "Mirage Edge", "12304": "Ragna Bind", "12305": "Righteous Witness",
	"renne.62": "Basic attack", "12401": "Blood Circle", "12402": "Calamity Throw", "12403": "Rennede",
}

// sliders says how the menu shows each kind of number: its name, how the number is written, where the
// slider ends, its steps, and the highest number that can be typed. The window has the same, see kinds in ui/app.js.
var sliders = map[string]struct {
	label, format string
	soft, step    int
}{
	"power": {"Power", "%d", 500, 5}, "cost": {"CP cost", "%d", 200, 5}, "recovery": {"Recovery time", "%d", 200, 5}, "stun": {"Stun", "%d", 500, 10},
	"chance": {"chance", "%d%%", 100, 5}, "turns": {"turns", "%d", 10, 1}, "delay": {"amount", "%d", 150, 5}, "tier": {"strength", "tier", 3, 1},
	"hp": {"HP", "%d", 10000, 100}, "stat": {"", "%d", 3000, 10}, "speed": {"SPD", "%d", 300, 5}, "acc": {"ACC", "%d", 200, 5},
	"crt": {"CRT", "%d%%", 100, 5}, "eva": {"EVA", "%d", 200, 5}, "aev": {"AEV", "%d%%", 100, 5},
}

// list writes down everything the menu can change, one thing per line, with tabs in between. It takes
// what isn't a craft or a bonus from the archive, so that it fits what the game will have.
func (a *app) list(packed []byte, wanted []string) ([]byte, error) {
	from, err := readArchive(bytes.NewReader(packed), func() {})
	if err != nil {
		return nil, err
	}
	var stats, crafts *table
	for _, l := range append([]string{"_en"}, languages...) {
		if _, ok := from.files["table"+l+"/t_status.tbl"]; !ok {
			continue
		}
		for _, t := range []struct {
			to   **table
			name string
		}{{&stats, "t_status"}, {&crafts, "t_skill"}} {
			b, err := from.read("table" + l + "/" + t.name + ".tbl")
			if err != nil {
				return nil, err
			}
			if *t.to, err = openTable(b); err != nil {
				return nil, err
			}
		}
		break
	}
	if stats == nil {
		return nil, errFormat
	}
	var out strings.Builder
	line := func(v ...any) {
		for i, x := range v {
			if i > 0 {
				out.WriteByte('\t')
			}
			fmt.Fprint(&out, x)
		}
		out.WriteByte('\n')
	}
	icons, err := crafts.rows("SkillPowerIcon", 16)
	if err != nil {
		return nil, err
	}
	for _, r := range icons {
		line("letter", le.Uint32(r), le.Uint32(r[4:]))
	}
	rows, err := stats.rows("StatusParam", 416)
	if err != nil {
		return nil, err
	}
	for _, p := range people {
		if !slices.Contains(wanted, p.key) {
			continue
		}
		line("person", p.key, p.id, p.name)
		s := a.cfg.Crafts.stats(p)
		line("group", s.ID, "Bonus stats")
		for i, f := range s.Fields {
			k := sliders[f.Kind]
			line("slider", f.Key, f.Key, k.format, k.soft, k.step, 0, highest(f.Kind), 0, f.Value)
			for _, r := range rows {
				if n := stats.at(r, 0); n == p.part || n == p.double && n != "" {
					line("stats", n, bonusStats[i].at, int(le.Uint32(r[bonusStats[i].at:]))-f.Value)
				}
			}
		}
		for i, info := range a.cfg.Crafts.info(p) {
			c := p.crafts[i]
			if info.Later && !a.cfg.Sequel {
				continue
			}
			line("group", info.ID, craftTitles[info.ID])
			own := c.fields()
			for j, f := range info.Fields {
				k := sliders[f.Kind]
				label := k.label
				if f.Name != "" {
					label = f.Name + " " + label
				} else if f.Kind == "cost" && c.kind == 3 {
					label = "CP needed"
				}
				line("slider", f.Key, label, k.format, k.soft, k.step, own[j].min, own[j].max, f.Orig, f.Value)
				at, how := 0, "u"
				switch f.Kind {
				case "power":
					at = 52
				case "cost":
					at, how = 136, "w"
				case "recovery":
					at, how = 134, "w"
				case "stun":
					at, how = 128, "f"
				default:
					var slot, value int
					if _, err := fmt.Sscanf(f.Key, "%d.%d", &slot, &value); err != nil {
						return nil, err
					}
					at = 48 + 16*slot + 4*value
				}
				kinds := []byte{c.kind}
				if c.id == normalAttack {
					kinds = []byte{1}
				}
				if c.again != nil && (f.Kind == "power" || f.Kind == "stun") {
					kinds = append(kinds, secondHit)
				}
				for _, kind := range kinds {
					line("craft", c.id, p.id, kind, at, how)
				}
				if f.Kind == "power" && c.id != normalAttack {
					for _, kind := range kinds {
						line("rank", c.id, p.id, kind, 142, "w")
					}
				}
			}
		}
	}
	h := sha256.Sum256([]byte(out.String()))
	return []byte(menuMark + "\t1\t" + hex.EncodeToString(h[:8]) + "\n" + out.String()), nil
}
