package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui
var uiFiles embed.FS

// version is set when a release is built. See .github/workflows/build.yml.
var version = "development build"

const (
	appName    = "Play as Loewe and Richard" // in the archive. The window says "and others"
	firstName  = "Play as Loewe"             // and before Richard
	gameFolder = "Trails in the Sky 1st Chapter"
)

type config struct {
	GamePath  string   `json:"gamePath,omitempty"`
	SavesPath string   `json:"savesPath,omitempty"`
	Away      []string `json:"away,omitempty"` // who should not join
	Crafts    edits    `json:"crafts,omitempty"`
	Sequel    bool     `json:"sequel,omitempty"` // Loewe as he is in the 2nd Chapter
	NoMenu    bool     `json:"noMenu,omitempty"` // no menu over the game
}

type app struct {
	mu      sync.Mutex
	dir     string
	cfg     config
	token   string
	host    string
	windows atomic.Int32
	seen    atomic.Bool

	built map[string]build // what the archive should hold, by who joins
	saves map[string]found // by file
}

// build is an archive made from one state of the game's files.
type build struct {
	stamp string
	b     []byte
	err   error
}

func (a *app) saveSettings() error {
	b, err := json.MarshalIndent(a.cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(a.dir, "settings.json"), b)
}

func clean(p string) string { return strings.Trim(strings.TrimSpace(p), `"`) }

// pacDirOf returns the folder with the game's archives, given the game folder or one inside it.
func pacDirOf(p string) string {
	if p = clean(p); p == "" {
		return ""
	}
	for _, d := range []string{filepath.Join(p, "pac", "steam"), filepath.Join(p, "steam"), p} {
		if _, err := os.Stat(filepath.Join(d, "table_en.pac")); err == nil {
			return d
		}
	}
	return ""
}

var libPath = regexp.MustCompile(`"path"\s+"([^"]+)"`)

// steamLibraries returns the folders where Steam keeps games.
func steamLibraries() []string {
	roots := steamRoots()
	for _, r := range append([]string(nil), roots...) {
		b, err := os.ReadFile(filepath.Join(r, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for _, m := range libPath.FindAllStringSubmatch(string(b), -1) {
			roots = append(roots, strings.ReplaceAll(m[1], `\\`, `\`))
		}
	}
	return roots
}

func (a *app) findGame() string {
	for _, p := range []string{os.Getenv("PLAYASLOEWE_GAME"), a.cfg.GamePath} {
		if d := pacDirOf(p); d != "" {
			return d
		}
	}
	for _, r := range steamLibraries() {
		if d := pacDirOf(filepath.Join(r, "steamapps", "common", gameFolder)); d != "" {
			return d
		}
	}
	return ""
}

// savesDirOf returns the savedata folder, given it or a folder above it.
func savesDirOf(p string) string {
	if p = clean(p); p == "" {
		return ""
	}
	for _, d := range []string{p, filepath.Join(p, "savedata"), filepath.Join(p, gameFolder, "savedata"), filepath.Join(p, "Falcom", gameFolder, "savedata")} {
		es, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		if strings.EqualFold(filepath.Base(d), "savedata") {
			return d
		}
		for _, e := range es {
			if e.IsDir() && slotName.MatchString(e.Name()) {
				return d
			}
		}
	}
	return ""
}

// findSequel returns the archives of the 2nd Chapter, which is next to the 1st or in another Steam library.
func (a *app) findSequel() string {
	if d := sequelDirOf(os.Getenv("PLAYASLOEWE_SEQUEL")); d != "" {
		return d
	}
	places := []string{filepath.Join(a.findGame(), "..", "..", "..", sequelFolder)}
	for _, r := range steamLibraries() {
		places = append(places, filepath.Join(r, "steamapps", "common", sequelFolder))
	}
	for _, p := range places {
		if d := sequelDirOf(p); d != "" {
			return d
		}
	}
	return ""
}

// findHorizon returns the folder of Trails beyond the Horizon, in the same way.
func (a *app) findHorizon() string {
	if d := horizonDirOf(os.Getenv("PLAYASLOEWE_HORIZON")); d != "" {
		return d
	}
	places := []string{filepath.Join(a.findGame(), "..", "..", "..", horizonFolder)}
	for _, r := range steamLibraries() {
		places = append(places, filepath.Join(r, "steamapps", "common", horizonFolder))
	}
	for _, p := range places {
		if d := horizonDirOf(p); d != "" {
			return d
		}
	}
	return ""
}

// otherGames are the player's copies of the games that some of them come from.
func (a *app) otherGames() games { return games{a.findSequel(), a.findHorizon()} }

func (a *app) findSaves() string {
	home, _ := os.UserHomeDir()
	for _, p := range []string{os.Getenv("PLAYASLOEWE_SAVES"), a.cfg.SavesPath, savedGames(), filepath.Join(home, "Saved Games")} {
		if d := savesDirOf(p); d != "" {
			return d
		}
	}
	return ""
}

// expected returns what the archive should hold for the game files as they are now.
func (a *app) expected(pac string, wanted []string) ([]byte, error) {
	var stamp strings.Builder
	for _, l := range languages {
		for _, k := range []string{"table", "script"} {
			if st, err := os.Stat(filepath.Join(pac, k+l+".pac")); err == nil {
				fmt.Fprintf(&stamp, "%s%s %x %x\n", k, l, st.ModTime().UnixNano(), st.Size())
			}
		}
	}
	need, from := a.needs(wanted), games{}
	if need.horizon != "" {
		if from.horizon = a.findHorizon(); from.horizon == "" {
			return nil, errNoHorizon
		}
		for _, n := range horizonFiles {
			if st, err := os.Stat(filepath.Join(from.horizon, n+".p3a")); err == nil {
				fmt.Fprintf(&stamp, "%s %x %x\n", n, st.ModTime().UnixNano(), st.Size())
			}
		}
	}
	if need.sequel != "" {
		if from.sequel = a.findSequel(); from.sequel == "" {
			return nil, errNoSequel
		}
		names := slices.Clone(sequelFiles)
		for _, l := range languages {
			names = append(names, "table"+l, "script"+l)
		}
		for _, n := range names {
			if st, err := os.Stat(filepath.Join(from.sequel, n+".pac")); err == nil {
				fmt.Fprintf(&stamp, "%s %x %x\n", n, st.ModTime().UnixNano(), st.Size())
			}
		}
	}
	own, _ := os.ReadDir(portraits)
	for _, f := range own {
		if st, err := f.Info(); err == nil {
			fmt.Fprintf(&stamp, "%s %x %x\n", f.Name(), st.ModTime().UnixNano(), st.Size())
		}
	}
	e, _ := json.Marshal(a.cfg.Crafts)
	fmt.Fprintf(&stamp, "%s\n%s\n%s %t\n%s", pac, from.horizon, from.sequel, a.cfg.Sequel, e)
	who := strings.Join(wanted, ",")
	if c, ok := a.built[who]; ok && c.stamp == stamp.String() {
		return c.b, c.err
	}
	b, err := buildMod(pac, wanted, a.cfg.Crafts, from, a.cfg.Sequel)
	a.built = map[string]build{}                                           // one is enough: they can be over 100 MB
	if err == nil || !errors.Is(err, fs.ErrPermission) && !isLocked(err) { // those can pass
		a.built[who] = build{stamp.String(), b, err}
	}
	return b, err
}

func friendly(err error) string {
	switch {
	case isLocked(err):
		return "The game or Steam is using its files. Close the game, then try again."
	case errors.Is(err, fs.ErrPermission):
		return "Windows blocked access to the game folder. Close the game and try again. If you use controlled folder access, allow this app in Windows Security."
	}
	s := err.Error()
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

// state is everything the window shows.
type state struct {
	AppVersion  string `json:"appVersion"`
	GamePath    string `json:"gamePath"`
	SavesPath   string `json:"savesPath"`
	CustomGame  bool   `json:"customGame"`
	CustomSaves bool   `json:"customSaves"`
	Running     bool   `json:"running"`

	Mod     string `json:"mod"`     // "out", "in", "taken" by another mod, or "" without a game
	Stale   bool   `json:"stale"`   // the archive no longer fits the game or this app
	Problem string `json:"problem"` // why they can't be added to this copy of the game
	File    string `json:"file"`

	People  []personInfo `json:"people"`
	Sequel  sequelInfo   `json:"sequel"`
	Horizon bool         `json:"horizon"` // Trails beyond the Horizon is on this PC
	Menu    menuInfo     `json:"menu"`

	Saves  []saveInfo `json:"saves"`  // the ones someone is in
	Unread int        `json:"unread"` // how many could not be read
}

// sequelInfo is about the 2nd Chapter, and the Loewe from there.
type sequelInfo struct {
	Found bool `json:"found"` // the 2nd Chapter is on this PC
	On    bool `json:"on"`
}

type personInfo struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Joins  bool        `json:"joins"`
	From   string      `json:"from"`  // the game he needs: "sequel", "horizon" or none
	Stats  craftInfo   `json:"stats"` // the bonuses the player gives him
	Crafts []craftInfo `json:"crafts"`
}

// game is where someone comes from who isn't in the 1st Chapter, like in personInfo.
func (p *person) game() string {
	switch {
	case !p.guest:
		return ""
	case p.sequel.newer:
		return "horizon"
	}
	return "sequel"
}

// comesFrom says if someone among them needs this game.
func comesFrom(game string, who []string) bool {
	return slices.ContainsFunc(people, func(p *person) bool { return p.game() == game && slices.Contains(who, p.key) })
}

// needs says which games these need, with any text for yes.
func (a *app) needs(who []string) (g games) {
	if a.cfg.Sequel || comesFrom("sequel", who) {
		g.sequel = "yes"
	}
	if comesFrom("horizon", who) {
		g.horizon = "yes"
	}
	return g
}

// without returns those who don't need a game that isn't there.
func (g games) without(who []string) []string {
	return slices.DeleteFunc(slices.Clone(who), func(k string) bool { p := known(k); return p.guest && !g.has(p.sequel) })
}

// chosen returns who the player wants in the party. Nobody can come from a game that isn't there.
func (a *app) chosen() []string {
	out := []string{}
	for _, p := range people {
		if !slices.Contains(a.cfg.Away, p.key) {
			out = append(out, p.key)
		}
	}
	return a.otherGames().without(out)
}

// wanted returns who joins: those in the archive if there is one, or those the player chose.
func (a *app) wanted(m mark, there bool) []string {
	if !there {
		return a.chosen()
	}
	out := []string{}
	for _, p := range people {
		if slices.Contains(m.People, p.key) {
			out = append(out, p.key)
		}
	}
	return out
}

func (a *app) state() state {
	a.takeNumbers()
	pac, dir := a.findGame(), a.findSaves()
	s := state{AppVersion: version, SavesPath: dir, CustomGame: a.cfg.GamePath != "", CustomSaves: a.cfg.SavesPath != "",
		GamePath: strings.TrimSuffix(pac, filepath.Join(string(filepath.Separator), "pac", "steam")), Running: gameRunning()}
	if dir != "" {
		s.Saves, s.Unread, _ = a.savesWithPeople(dir)
	}
	if s.Saves == nil {
		s.Saves = []saveInfo{}
	}
	from := a.otherGames()
	s.Sequel, s.Horizon = sequelInfo{from.sequel != "", a.cfg.Sequel}, from.horizon != ""
	s.File = filepath.Join(pac, modFile)
	m, mine, err := readMark(s.File)
	wanted := a.wanted(m, mine)
	numbers, _ := a.numbers()
	for _, p := range people {
		s.People = append(s.People, personInfo{p.key, p.name, slices.Contains(wanted, p.key), p.game(), numbers.stats(p), numbers.info(p)})
	}
	if pac == "" {
		s.File = ""
		return s
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		s.Mod = "out"
	case !mine:
		s.Mod = "taken"
	default:
		s.Mod = "in"
	}
	s.Menu = a.menuInfo(pac)
	if _, err := a.expected(pac, wanted); err != nil {
		s.Problem = friendly(err)
	} else if s.Mod == "in" {
		s.Stale = a.stale(pac, wanted)
	}
	return s
}

var errRunning = errors.New("the game is open. Close it first, because it only looks for changes when it starts")

// install writes the archive, or replaces the one this app made before.
func (a *app) install() error {
	pac := a.findGame()
	if pac == "" {
		return errors.New("the game was not found")
	}
	if gameRunning() {
		return errRunning
	}
	file := filepath.Join(pac, modFile)
	m, mine, err := readMark(file)
	if !mine && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("another mod already uses %s, so nothing was changed", modFile)
	}
	return a.put(pac, a.wanted(m, mine))
}

// put writes the archive and what belongs to it.
func (a *app) put(pac string, wanted []string) error {
	b, err := a.expected(pac, wanted)
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(pac, modFile), b); err != nil {
		return err
	}
	return a.placeMenu(pac, b, wanted)
}

// setWho keeps who should join, and puts that into the game if the archive is there.
func (a *app) setWho(who []string) error {
	for _, k := range who {
		if known(k) == nil {
			return errors.New("the app doesn't know one of them")
		}
	}
	away, sequel := a.cfg.Away, a.cfg.Sequel
	from := a.otherGames()
	m, mine, _ := readMark(filepath.Join(a.findGame(), modFile))
	before := a.wanted(m, mine)
	// Without one of the games, all that comes from it goes together. If only one of them went, the others would
	// still need it, and nobody could go. That goes for both games at once, for the same reason.
	stay := from.without(before)
	oldLoewe := a.cfg.Sequel && from.sequel == ""
	if slices.ContainsFunc(before, func(k string) bool {
		return !slices.Contains(who, k) && (!slices.Contains(stay, k) || k == loewe.key && oldLoewe)
	}) {
		who = from.without(who)
		if from.sequel == "" {
			a.cfg.Sequel = false
		}
	}
	if from.sequel == "" && comesFrom("sequel", who) {
		return errNoSequel
	} else if from.horizon == "" && comesFrom("horizon", who) {
		return errNoHorizon
	}
	if from.sequel == "" && !slices.Contains(who, loewe.key) {
		a.cfg.Sequel = false
	}
	a.cfg.Away = nil
	for _, p := range people {
		if !slices.Contains(who, p.key) {
			a.cfg.Away = append(a.cfg.Away, p.key)
		}
	}
	err := a.replace(a.chosen())
	if err != nil {
		a.cfg.Away, a.cfg.Sequel = away, sequel
		return err
	}
	return a.saveSettings()
}

// setSequel chooses between Loewe as he is in the 1st and in the 2nd Chapter, in the same way.
// Without the 2nd Chapter, those who are only there leave with that version of him.
func (a *app) setSequel(on bool) error {
	if on && a.findSequel() == "" {
		return errNoSequel
	}
	away, before := a.cfg.Away, a.cfg.Sequel
	a.cfg.Sequel = on
	m, mine, _ := readMark(filepath.Join(a.findGame(), modFile))
	wanted := a.wanted(m, mine)
	if stay := a.otherGames().without(wanted); !on && a.findSequel() == "" && comesFrom("sequel", wanted) {
		a.cfg.Away = slices.Clone(away)
		for _, k := range wanted {
			if !slices.Contains(stay, k) && !slices.Contains(away, k) {
				a.cfg.Away = append(a.cfg.Away, k)
			}
		}
		wanted = stay
	}
	err := a.replace(wanted)
	if err == nil && !mine { // find out now if it can't be made
		_, err = a.expected(a.findGame(), a.chosen())
	}
	if err != nil {
		a.cfg.Away, a.cfg.Sequel = away, before
		return err
	}
	return a.saveSettings()
}

// replace writes the archive again after a change in the settings, if it is there.
func (a *app) replace(wanted []string) error {
	pac := a.findGame()
	file := filepath.Join(pac, modFile)
	if _, mine, _ := readMark(file); pac == "" || !mine {
		return nil
	}
	if gameRunning() {
		return errRunning
	}
	return a.put(pac, wanted)
}

// setCrafts keeps new numbers for the crafts, and puts them into the game if the archive is there.
func (a *app) setCrafts(e edits) error {
	if err := e.check(); err != nil {
		return err
	}
	before := a.cfg.Crafts
	a.cfg.Crafts = e.known()
	err := a.saveSettings()
	if err == nil {
		if _, mine, _ := readMark(filepath.Join(a.findGame(), modFile)); mine {
			err = a.install()
		}
	}
	if err != nil {
		a.cfg.Crafts = before
		a.saveSettings()
	}
	return err
}

func (a *app) remove() error {
	if gameRunning() {
		return errRunning
	}
	file := filepath.Join(a.findGame(), modFile)
	_, mine, err := readMark(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	} else if err == nil && !mine {
		return fmt.Errorf("%s belongs to another mod, so it was not removed", modFile)
	}
	if e := a.removeMenu(a.findGame()); e != nil { // first, because it asks the archive's scripts for things
		return e
	}
	if err != nil { // it is already gone
		return nil
	}
	return os.Remove(file)
}

func (a *app) allowed(r *http.Request, token string) bool {
	return r.Host == a.host && token == a.token
}

func (a *app) api(fn func(r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.allowed(r, r.Header.Get("X-Token")) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		a.mu.Lock()
		defer a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if fn != nil {
			err := a.keepNumbers()
			if err == nil {
				err = fn(r)
			}
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": friendly(err)})
				return
			}
		}
		json.NewEncoder(w).Encode(a.state())
	}
}

func (a *app) routes() http.Handler {
	m := http.NewServeMux()
	sub, _ := fs.Sub(uiFiles, "ui")
	files := http.FileServer(http.FS(sub))
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != a.host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
	m.HandleFunc("GET /api/state", a.api(nil))
	m.HandleFunc("GET /api/news", func(w http.ResponseWriter, r *http.Request) {
		if !a.allowed(r, r.Header.Get("X-Token")) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		json.NewEncoder(w).Encode(a.menuNews())
	})
	m.HandleFunc("POST /api/add", a.api(func(*http.Request) error { return a.install() }))
	m.HandleFunc("POST /api/who", a.api(func(r *http.Request) error {
		var b struct{ Who []string }
		if json.NewDecoder(r.Body).Decode(&b) != nil || b.Who == nil {
			return errors.New("the app didn't understand who should join")
		}
		return a.setWho(b.Who)
	}))
	m.HandleFunc("POST /api/sequel", a.api(func(r *http.Request) error {
		var b struct{ On *bool }
		if json.NewDecoder(r.Body).Decode(&b) != nil || b.On == nil {
			return errors.New("the app didn't understand which Loewe to use")
		}
		return a.setSequel(*b.On)
	}))
	m.HandleFunc("POST /api/menu", a.api(func(r *http.Request) error {
		var b struct{ On *bool }
		if json.NewDecoder(r.Body).Decode(&b) != nil || b.On == nil {
			return errors.New("the app didn't understand if you want the menu")
		}
		return a.setMenu(*b.On)
	}))
	m.HandleFunc("POST /api/remove", a.api(func(*http.Request) error { return a.remove() }))
	m.HandleFunc("POST /api/crafts", a.api(func(r *http.Request) error {
		var b struct{ Crafts edits }
		if json.NewDecoder(r.Body).Decode(&b) != nil {
			return errors.New("these are not whole numbers")
		}
		return a.setCrafts(b.Crafts)
	}))
	m.HandleFunc("POST /api/path", a.api(func(r *http.Request) error {
		var b struct{ Game, Saves *string }
		json.NewDecoder(r.Body).Decode(&b)
		// An empty path goes back to finding the folder automatically.
		if b.Game != nil {
			if *b.Game = clean(*b.Game); *b.Game != "" && pacDirOf(*b.Game) == "" {
				return errors.New("no game files in that folder. Choose the one that contains sora_1st.exe")
			}
			a.cfg.GamePath = *b.Game
		}
		if b.Saves != nil {
			if *b.Saves = clean(*b.Saves); *b.Saves != "" && savesDirOf(*b.Saves) == "" {
				return errors.New("no saves in that folder. Choose the one named savedata")
			}
			a.cfg.SavesPath = *b.Saves
		}
		return a.saveSettings()
	}))
	// The screenshot the game stored with a save.
	m.HandleFunc("GET /shot", func(w http.ResponseWriter, r *http.Request) {
		slot := r.URL.Query().Get("slot")
		if !a.allowed(r, r.URL.Query().Get("t")) || !slotName.MatchString(slot) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		a.mu.Lock()
		dir := a.findSaves()
		a.mu.Unlock()
		http.ServeFile(w, r, filepath.Join(dir, slot, "icon0.png"))
	})
	// Held open by the window, so the app knows when to quit.
	m.HandleFunc("GET /alive", func(w http.ResponseWriter, r *http.Request) {
		if !a.allowed(r, r.URL.Query().Get("t")) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": ok\n\n")
		w.(http.Flusher).Flush()
		a.windows.Add(1)
		a.seen.Store(true)
		<-r.Context().Done()
		a.windows.Add(-1)
	})
	return m
}

func openWindow(url, dir string) {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		for _, exe := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			p := filepath.Join(root, exe)
			if _, err := os.Stat(p); root == "" || err != nil {
				continue
			}
			// A guest window never signs in, so Edge doesn't offer to sync a new profile.
			c := exec.Command(p, "--app="+url, "--guest", "--user-data-dir="+filepath.Join(dir, "browser"),
				"--disable-sync", "--no-first-run", "--no-default-browser-check", "--window-size=1000,760")
			if c.Start() == nil {
				go c.Wait()
				return
			}
		}
	}
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		alert("Could not open a browser window. Open this address yourself:\n\n" + url)
	}
}

func main() {
	base, err := os.UserConfigDir()
	if err != nil {
		alert("Could not find a place to keep settings: " + err.Error())
		return
	}
	if exe, err := os.Executable(); err == nil {
		portraits = filepath.Join(filepath.Dir(exe), "portraits")
	}
	a := &app{dir: filepath.Join(base, "PlayAsLoewe")}
	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		alert("Could not create the settings folder: " + err.Error())
		return
	}
	if b, err := os.ReadFile(filepath.Join(a.dir, "settings.json")); err == nil {
		json.Unmarshal(b, &a.cfg)
	}
	a.cfg.Crafts = a.cfg.Crafts.known()
	k := make([]byte, 16)
	rand.Read(k)
	a.token = hex.EncodeToString(k)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		alert("Could not start: " + err.Error())
		return
	}
	a.host = l.Addr().String()
	url := "http://" + a.host + "/#" + a.token
	if os.Getenv("PLAYASLOEWE_NOOPEN") != "" {
		fmt.Println(url)
	} else {
		cache, err := os.UserCacheDir()
		if err != nil {
			cache = base
		}
		openWindow(url, filepath.Join(cache, "PlayAsLoewe"))
	}
	go func() {
		idle := 0
		for range time.Tick(time.Second) {
			if a.windows.Load() > 0 {
				idle = 0
			} else if idle++; (a.seen.Load() && idle > 6) || idle > 180 {
				a.mu.Lock() // let a change in progress finish
				os.Exit(0)
			}
		}
	}()
	http.Serve(l, a.routes())
}
