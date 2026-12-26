package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// fakeExe is a program with the marks the app looks for.
func fakeExe(built, size uint32) []byte {
	b := make([]byte, 4096)
	copy(b, "MZ")
	le.PutUint32(b[60:], 0x100)
	copy(b[0x100:], "PE\x00\x00")
	le.PutUint32(b[0x108:], built)
	le.PutUint32(b[0x150:], size)
	return b
}

// menuApp is a copy of the game that the menu fits, with everyone from the 1st Chapter in it.
func menuApp(t *testing.T) (a *app, pac, dll string) {
	a, pac, _ = testApp(t)
	dir := gameDir(pac)
	put(t, filepath.Join(dir, "sora_1st.exe"), fakeExe(gameBuilt, gameSize))
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	return a, pac, filepath.Join(dir, menuFile)
}

func TestMenu(t *testing.T) {
	a, pac, dll := menuApp(t)
	list, changes := filepath.Join(a.dir, menuList), filepath.Join(a.dir, menuChanges)
	there := func(f string) bool { _, err := os.Stat(f); return err == nil }
	if s := a.state(); s.Mod != "in" || s.Stale || s.Menu != (menuInfo{true, true, false}) {
		t.Fatalf("%+v", s)
	}
	if b, _ := os.ReadFile(dll); !bytes.Equal(b, menuDLL) || !there(list) {
		t.Fatal("the menu isn't there")
	}
	// Something took the DLL away, such as an antivirus.
	os.Remove(dll)
	if !a.state().Stale {
		t.Error("nobody noticed that it is gone")
	}
	if a.install() != nil || !there(dll) || a.state().Stale {
		t.Error("not back")
	}
	if a.setMenu(false) != nil || there(dll) || there(list) || a.state().Stale || a.state().Menu.On {
		t.Error("not off")
	}
	if a.setMenu(true) != nil || !there(dll) || a.state().Stale {
		t.Error("not on")
	}
	os.WriteFile(changes, nil, 0o644)
	if a.remove() != nil || there(dll) || there(list) || there(changes) || a.state().Mod != "out" {
		t.Error("something is left")
	}

	// The file of another mod stays, and everything else works without the menu.
	put(t, dll, []byte("another mod"))
	if err := a.install(); err != nil {
		t.Fatal(err)
	}
	if s := a.state(); s.Mod != "in" || s.Stale || !s.Menu.Taken {
		t.Errorf("%+v", s)
	}
	if b, _ := os.ReadFile(dll); a.remove() != nil || string(b) != "another mod" || !there(dll) {
		t.Error("touched the file of another mod")
	}
	os.Remove(dll)

	// Another version of the game.
	for _, b := range [][]byte{nil, []byte("MZ"), fakeExe(gameBuilt+1, gameSize), fakeExe(gameBuilt, gameSize+4096)} {
		put(t, filepath.Join(gameDir(pac), "sora_1st.exe"), b)
		if err := a.install(); err != nil {
			t.Fatal(err)
		}
		if s := a.state(); there(dll) || s.Stale || s.Menu.Fits {
			t.Errorf("%+v", s)
		}
	}
	// After an update of the game, the menu goes with the next update here.
	put(t, dll, menuDLL)
	if !a.state().Stale || a.install() != nil || there(dll) || a.state().Stale {
		t.Error("the menu stayed in a game it doesn't fit")
	}
}

// What the player changes in the game shows up in the app.
func TestNumbersFromTheGame(t *testing.T) {
	a, pac, _ := menuApp(t)
	a.setCrafts(edits{"11702": {"cost": 30}, "11705": {"power": 400}})
	changes := filepath.Join(a.dir, menuChanges)
	stamp := func() string {
		b, _ := os.ReadFile(filepath.Join(a.dir, menuList))
		return strings.Split(strings.SplitN(string(b), "\n", 2)[0], "\t")[2]
	}
	write := func(stamp, rest string) {
		put(t, changes, []byte("play-as-loewe-changes\t1\t"+stamp+"\r\n"+rest))
	}
	said := "11701\tpower\t600\r\n11705\tpower\t350\r\nloewe.stats\tHP\t3700\r\n11701\tcost\t9999\r\nnobody\tpower\t5\r\n11701\tpower\r\n"
	was := fmt.Sprint(a.cfg.Crafts)
	write("another", said)
	if a.state(); fmt.Sprint(a.cfg.Crafts) != was {
		t.Error("took numbers that belong to something else")
	}
	t.Setenv("PLAYASLOEWE_RUNNING", "1")
	write(stamp(), said)
	if a.state(); gameRunning() && fmt.Sprint(a.cfg.Crafts) != was {
		t.Error("took numbers while the game runs")
	}
	t.Setenv("PLAYASLOEWE_RUNNING", "")
	s := a.state()
	if want := (edits{"11701": {"power": 600}, "11702": {"cost": 30}, "loewe.stats": {"HP": 3700}}); s.Stale || fmt.Sprint(a.cfg.Crafts) != fmt.Sprint(want) {
		t.Error(a.cfg.Crafts, s.Stale)
	}
	if _, err := os.Stat(changes); err == nil {
		t.Error("the changes are still there")
	}
	b, _ := os.ReadFile(filepath.Join(a.dir, "settings.json"))
	if !strings.Contains(string(b), "3700") {
		t.Error("not saved")
	}
	// If something else has to be updated first, the numbers wait.
	write(stamp(), "11701\tpower\t700\r\n")
	m, _ := os.ReadFile(filepath.Join(pac, modFile))
	put(t, filepath.Join(pac, modFile), append(m, 0))
	if s := a.state(); !s.Stale || a.cfg.Crafts["11701"]["power"] != 600 {
		t.Error("updated without asking")
	}
}

func TestMenuList(t *testing.T) {
	a, pac, _ := menuApp(t)
	if err := a.setCrafts(edits{"11701": {"power": 100, "stun": 30, "1.3": 1}, "richard.stats": {"HP": 500}}); err != nil {
		t.Fatal(err)
	}
	s := checkList(t, a, pac)
	if !strings.Contains(s, "\nperson\trichard\t158\tRichard\n") || strings.Contains(s, "Regulus Raid") || strings.Contains(s, "Walter") {
		t.Error("the wrong people or crafts")
	}
}

// Every number the player can change has to reach the game, for everyone and for both versions of Loewe.
func TestEveryNumber(t *testing.T) {
	a, pac, _ := menuApp(t)
	t.Setenv("PLAYASLOEWE_SEQUEL", testSequel(t, pac))
	all, everyone := edits{}, []string{}
	for _, p := range people {
		everyone = append(everyone, p.key)
		all[p.statsKey()] = map[string]int{}
		for i, s := range bonusStats {
			all[p.statsKey()][s.key] = 11 + i
		}
		for _, c := range p.crafts {
			all[p.craftKey(c)] = map[string]int{}
			for _, f := range c.fields() {
				v := f.Orig + 1
				if v > f.max {
					v = f.Orig - 1
				}
				all[p.craftKey(c)][f.Key] = v
			}
		}
	}
	for _, later := range []bool{false, true} {
		if err := a.setSequel(later); err != nil {
			t.Fatal(err)
		}
		if err := a.setWho(everyone); err != nil {
			t.Fatal(err)
		}
		if err := a.setCrafts(all); err != nil {
			t.Fatal(err)
		}
		if s := checkList(t, a, pac); strings.Contains(s, "Regulus Raid") != later || strings.Count(s, "\nperson\t") != len(people) {
			t.Error("the wrong people or crafts")
		}
	}
}

// checkList makes sure that everything in the list is in the tables, with the number that the list
// says, and returns the list.
func checkList(t *testing.T, a *app, pac string) string {
	t.Helper()
	m, err := openArchive(filepath.Join(pac, modFile))
	if err != nil {
		t.Fatal(err)
	}
	defer m.close()
	b, _ := os.ReadFile(filepath.Join(a.dir, menuList))
	seen := 0
	for _, l := range languages {
		if _, ok := m.files["table"+l+"/t_skill.tbl"]; !ok {
			continue
		}
		seen++
		rows := map[string][]byte{}
		for name, block := range map[string]string{"t_skill": "SkillParam", "t_status": "StatusParam"} {
			raw, err := m.read("table" + l + "/" + name + ".tbl")
			if err != nil {
				t.Fatal(err)
			}
			tb, _ := openTable(raw)
			rs, err := tb.rows(block, map[string]int{"SkillParam": 176, "StatusParam": 416}[block])
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rs {
				if name == "t_skill" {
					rows[fmt.Sprint(le.Uint16(r), " ", le.Uint16(r[2:]), " ", r[16])] = r
				} else {
					rows[tb.at(r, 0)] = r
				}
			}
		}
		n, value, group := 0, 0, ""
		for _, l := range strings.Split(string(b), "\n") {
			w := strings.Split(l, "\t")
			num := func(i int) int { v, _ := strconv.Atoi(w[i]); return v }
			switch w[0] {
			case "group":
				if group = w[1]; w[2] == "" {
					t.Error("no name for", group)
				}
			case "slider":
				if len(w) != 10 || w[2] == "" || w[3] == "" || num(4) == 0 || num(5) == 0 || num(9) < num(6) || num(9) > num(7) {
					t.Error(w)
				}
				value = num(9)
			case "stats":
				if r := rows[w[1]]; r == nil || int(le.Uint32(r[num(2):])) != num(3)+value {
					t.Error(group, w, value)
				}
				n++
			case "craft":
				r, have := rows[w[1]+" "+w[2]+" "+w[3]], -1
				if r == nil {
					t.Fatal(group, w)
				}
				switch at := num(4); w[5] {
				case "u":
					have = int(le.Uint32(r[at:]))
				case "w":
					have = int(le.Uint16(r[at:]))
				case "f":
					have = int(math.Float32frombits(le.Uint32(r[at:])))
				}
				if have != value {
					t.Error(group, w, have, value)
				}
				n++
			case "rank":
				if rows[w[1]+" "+w[2]+" "+w[3]] == nil {
					t.Error(group, w)
				}
			}
		}
		if n < 60 {
			t.Error("only", n, "numbers")
		}
	}
	if seen < 2 {
		t.Error("only", seen, "languages")
	}
	return string(b)
}

// The window and the menu call things the same, and the DLL is made for the game the app looks for.
func TestMenuFits(t *testing.T) {
	js, err := os.ReadFile("ui/app.js")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range regexp.MustCompile(`(?m)^  '?([a-z0-9.]+)'?: \['([^']+)', `).FindAllStringSubmatch(string(js), -1) {
		if title, ok := craftTitles[m[1]]; ok {
			if n++; title != m[2] {
				t.Error(m[1], title, m[2])
			}
		}
	}
	if n != len(craftTitles) {
		t.Error("the window has", n, "of", len(craftTitles))
	}
	for _, p := range people {
		for _, c := range p.crafts {
			if craftTitles[p.craftKey(c)] == "" {
				t.Error("no name for", p.craftKey(c))
			}
			for _, f := range c.fields() {
				if k, ok := sliders[f.Kind]; !ok || !regexp.MustCompile(`\b`+f.Kind+`: \{[^}]*max: `+strconv.Itoa(k.soft)+`\b`).Match(js) {
					t.Error("another range in the window for", f.Kind)
				}
			}
		}
	}
	if !bytes.Contains(menuDLL, []byte(menuMark)) || string(menuDLL[:2]) != "MZ" {
		t.Error("this isn't the menu")
	}
	src, _ := os.ReadFile("overlay/game.cpp")
	for _, s := range []string{fmt.Sprintf("0x%X", gameBuilt), fmt.Sprintf("0x%X", gameSize), menuMark, menuList, menuChanges} {
		if !bytes.Contains(src, []byte(s)) {
			t.Error("the menu's source doesn't have", s)
		}
	}
}
