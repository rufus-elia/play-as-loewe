#include "overlay.h"
#include <cstdarg>
#include <cstdio>
#include <cstdlib>
#include <cstring>

// What differs between the versions of the game: when sora_1st.exe was built and how big it is, addresses
// from the start of the program, and sums of the code this relies on.
struct Version {
	const char *name;
	uint32_t built, size;
	uintptr_t scripts, field, battle, tables, startEvent, show, showSlot;
	uintptr_t moves[4]; // what the player's own steps run: standing, running, dashing, stopping
	struct { uint32_t at, size; uint64_t sum; } code[8];
};
static const Version versions[] = {
	{"1.06.3", 0x6A4E2DF3, 0xB67000, 0xAE32A8, 0xAE3258, 0xADFCD8, 0xADFCE8, 0x3EC1A0, 0x51B720, 0x9D3A58, {0x276810, 0x2768C0, 0x277170, 0x277860}, {
		{0x51B720, 0x68, 0x8a695bb1a933b090ull}, {0x3EC1A0, 0x112, 0x0cf1a7902ed3ffe5ull}, {0x3EC0F0, 0xA4, 0x54c0af5027e77487ull},
		{0x3EC800, 0x80, 0x537179c2ba1833d0ull}, {0x275130, 0x100, 0x3cf1b64ae523cadfull}, {0x24EBE0, 0x100, 0xf29a15adea2e748bull},
		{0x23E8B0, 0x180, 0x7c593ce1564c1215ull}, {0x6919E0, 0x600, 0x0a6fb4a61fd8ef59ull}}},
	{"1.08", 0x6AE2D9EB, 0xB6C000, 0xAE7558, 0xAE7508, 0xAE3F88, 0xAE3F98, 0x3EF080, 0x51EFB0, 0x9D7360, {0x2789F0, 0x278AA0, 0x279370, 0x279A60}, {
		{0x51EFB0, 0x68, 0xf5be2c62fbcf9950ull}, {0x3EF080, 0x112, 0x490a72ff888aa087ull}, {0x3EEFD0, 0xA4, 0xd9371f94c91dfce3ull},
		{0x3EF6E0, 0x80, 0x4bf0524dcbe82418ull}, {0x2772C0, 0x100, 0x6d401e12a1c6fea0ull}, {0x250E30, 0x100, 0x6d9a684315ea4622ull},
		{0x2407A0, 0x180, 0x75ed0c114869a565ull}, {0x696C60, 0x600, 0xa15aad6db0a1c640ull}}},
};
static const Version *at = nullptr; // the one that runs

namespace mem {
bool read(uintptr_t a, void *to, size_t n) {
	SIZE_T got = 0;
	return a > 0xFFFF && ReadProcessMemory(GetCurrentProcess(), (void *)a, to, n, &got) && got == n;
}
bool write(uintptr_t a, const void *from, size_t n) {
	SIZE_T got = 0;
	return a > 0xFFFF && WriteProcessMemory(GetCurrentProcess(), (void *)a, from, n, &got) && got == n;
}
}

static std::wstring folder() {
	wchar_t b[MAX_PATH];
	DWORD n = GetEnvironmentVariableW(L"APPDATA", b, MAX_PATH);
	return n && n < MAX_PATH - 40 ? std::wstring(b, n) + L"\\PlayAsLoewe\\" : L"";
}

static bool readFile(const std::wstring &name, std::string &out) {
	HANDLE f = CreateFileW(name.c_str(), GENERIC_READ, FILE_SHARE_READ, nullptr, OPEN_EXISTING, 0, nullptr);
	if (f == INVALID_HANDLE_VALUE) return false;
	DWORD n = GetFileSize(f, nullptr), got = 0;
	bool ok = n < 1 << 20;
	if (ok) { out.resize(n); ok = !n || (ReadFile(f, &out[0], n, &got, nullptr) && got == n); }
	CloseHandle(f);
	return ok;
}

static bool writeFile(const std::wstring &name, const std::string &s, DWORD how, DWORD access) {
	HANDLE f = CreateFileW(name.c_str(), access, FILE_SHARE_READ, nullptr, how, 0, nullptr);
	if (f == INVALID_HANDLE_VALUE) return false;
	DWORD got = 0;
	bool ok = WriteFile(f, s.data(), (DWORD)s.size(), &got, nullptr) && got == s.size();
	CloseHandle(f);
	return ok;
}

// logLine notes what happened in overlay.log, which starts over with every start of the game.
void logLine(const char *fmt, ...) {
	static bool first = true;
	static int lines = 0;
	if (lines++ > 500) return;
	char b[600];
	SYSTEMTIME t;
	GetLocalTime(&t);
	int n = snprintf(b, 32, "%02d:%02d:%02d ", t.wHour, t.wMinute, t.wSecond);
	va_list v;
	va_start(v, fmt);
	vsnprintf(b + n, sizeof b - n - 2, fmt, v);
	va_end(v);
	writeFile(folder() + L"overlay.log", std::string(b) + "\r\n", first ? CREATE_ALWAYS : OPEN_ALWAYS, first ? GENERIC_WRITE : FILE_APPEND_DATA);
	first = false;
}

namespace game {
uintptr_t base = 0;
std::vector<Person> people;
std::string problem;

bool identify() {
	base = (uintptr_t)GetModuleHandleW(nullptr);
	auto dos = (IMAGE_DOS_HEADER *)base;
	if (!base || dos->e_magic != IMAGE_DOS_SIGNATURE) return false;
	auto nt = (IMAGE_NT_HEADERS64 *)(base + dos->e_lfanew);
	if (nt->Signature != IMAGE_NT_SIGNATURE) return false;
	for (auto &v : versions) {
		if (nt->FileHeader.TimeDateStamp != v.built || nt->OptionalHeader.SizeOfImage != v.size) continue;
		for (auto &c : v.code) {
			uint64_t h = 0xcbf29ce484222325ull;
			for (uint32_t i = 0; i < c.size; i++) h = (h ^ *(uint8_t *)(base + c.at + i)) * 0x100000001b3ull;
			if (h != c.sum) return false;
		}
		at = &v;
		return true;
	}
	return false;
}

const char *version() { return at->name; }
uintptr_t show() { return base + at->show; }
uintptr_t showSlot() { return base + at->showSlot; }

// ---- what the app left: one thing per line, with tabs in between

static std::string stamp; // which file the numbers belong to
static std::vector<std::pair<int, int>> letters; // from this power on, this icon
std::vector<Rank> ranks;

static const char *plainLetter(int icon) {
	switch (icon) {
	case 283: return "D";
	case 281: return "C";
	case 279: return "B";
	case 277: return "A";
	case 275: return "S";
	case 273: return "SS";
	}
	return nullptr;
}

static std::vector<std::vector<std::string>> split(const std::string &s) {
	std::vector<std::vector<std::string>> out;
	std::vector<std::string> line;
	std::string word;
	for (char c : s + "\n") {
		if (c == '\r') continue;
		if (c != '\t' && c != '\n') { word += c; continue; }
		line.push_back(word);
		word.clear();
		if (c == '\n') { if (line.size() > 1) out.push_back(line); line.clear(); }
	}
	return out;
}

static Slider *find(const std::string &group, const std::string &key) {
	for (auto &p : people) for (auto &g : p.groups) if (g.id == group) for (auto &s : g.sliders) if (s.key == key) return &s;
	return nullptr;
}

static int clamp(int v, int lo, int hi) { return v < lo ? lo : v > hi ? hi : v; }

bool load() {
	std::string s;
	people.clear();
	letters.clear();
	ranks.clear();
	if (!readFile(folder() + L"overlay.txt", s)) { problem = "Open the Play as Loewe app and press Update, then start the game again."; return false; }
	auto lines = split(s);
	auto num = [](const std::vector<std::string> &l, size_t i) { return i < l.size() ? atoi(l[i].c_str()) : 0; };
	auto str = [](const std::vector<std::string> &l, size_t i) { return i < l.size() ? l[i] : std::string(); };
	if (lines.empty() || lines[0][0] != "play-as-loewe-overlay" || num(lines[0], 1) != 1) { problem = "The app and this menu don't fit together. Open the app and press Update."; return false; }
	stamp = str(lines[0], 2);
	for (auto &l : lines) {
		auto &what = l[0];
		if (what == "letter") {
			letters.push_back({num(l, 1), num(l, 2)});
			if (auto name = plainLetter(num(l, 2))) ranks.push_back({num(l, 1), name});
		} else if (what == "person") { Person p; p.key = str(l, 1); p.id = num(l, 2); p.name = str(l, 3); people.push_back(p); }
		else if (people.empty()) continue;
		else if (what == "group") people.back().groups.push_back({str(l, 1), str(l, 2), {}});
		else if (people.back().groups.empty()) continue;
		else if (what == "slider") {
			Slider v;
			v.key = str(l, 1); v.label = str(l, 2); v.format = str(l, 3);
			v.soft = num(l, 4); v.step = num(l, 5); v.min = num(l, 6); v.max = num(l, 7); v.orig = num(l, 8); v.was = v.now = num(l, 9);
			if (v.step < 1) v.step = 1;
			if (v.format != "%d%%" && v.format.compare(0, 4, "tier")) v.format = "%d";
			people.back().groups.back().sliders.push_back(v);
		} else if ((what == "stats" || what == "craft" || what == "rank") && !people.back().groups.back().sliders.empty()) {
			Place p;
			p.stats = what == "stats";
			if (p.stats) { p.part = str(l, 1); p.at = num(l, 2); p.base = num(l, 3); }
			else { p.id = num(l, 1); p.who = num(l, 2); p.kind = num(l, 3); p.at = num(l, 4); p.type = str(l, 5).empty() ? 'u' : l[5][0]; }
			auto &v = people.back().groups.back().sliders.back();
			(what == "rank" ? v.letters : v.places).push_back(p);
		}
	}
	s.clear();
	if (readFile(folder() + L"overlay-changes.txt", s)) {
		auto more = split(s);
		if (!more.empty() && more[0][0] == "play-as-loewe-changes" && str(more[0], 2) == stamp)
			for (auto &l : more) if (Slider *v = l.size() == 3 ? find(l[0], l[1]) : nullptr) v->now = clamp(num(l, 2), v->min, v->max);
	}
	return true;
}

static bool unsaved = false;
static ULONGLONG lastChange = 0;

void save(bool now) {
	if (!unsaved || (!now && GetTickCount64() - lastChange < 1500)) return;
	unsaved = false;
	std::string s = "play-as-loewe-changes\t1\t" + stamp + "\r\n";
	for (auto &p : people) for (auto &g : p.groups) for (auto &v : g.sliders)
		if (v.now != v.was) s += g.id + "\t" + v.key + "\t" + std::to_string(v.now) + "\r\n";
	std::wstring name = folder() + L"overlay-changes.txt";
	if (!writeFile(name + L".new", s, CREATE_ALWAYS, GENERIC_WRITE) || !MoveFileExW((name + L".new").c_str(), name.c_str(), MOVEFILE_REPLACE_EXISTING)) logLine("could not save the numbers: %lu", GetLastError());
}

// ---- the tables, which the game reads where they are

struct Table { uintptr_t at = 0; std::vector<uint8_t> rows; uint32_t size = 0, count = 0; };

static uintptr_t tableAt(int slot) {
	uintptr_t holder = mem::get<uintptr_t>(mem::get<uintptr_t>(base + at->tables) + slot);
	return mem::get<uintptr_t>(mem::get<uintptr_t>(holder + 8) + 16);
}

static bool openTable(uintptr_t file, const char *name, uint32_t size, Table &t) {
	char head[8];
	if (!mem::read(file, head, 8) || memcmp(head, "#TBL", 4)) return false;
	uint32_t n = *(uint32_t *)(head + 4);
	for (uint32_t i = 0; i < n && i < 64; i++) {
		struct { char name[64]; uint32_t sum, start, size, count; } b;
		if (!mem::read(file + 8 + 80 * i, &b, sizeof b)) return false;
		if (strncmp(b.name, name, 64)) continue;
		if (b.size != size || !b.count || b.count > 20000) return false;
		t.at = file + b.start; t.size = size; t.count = b.count;
		t.rows.resize((size_t)size * b.count);
		return mem::read(t.at, t.rows.data(), t.rows.size());
	}
	return false;
}

static uintptr_t locate(const Place &p, const Table &crafts, const Table &stats) {
	const Table &t = p.stats ? stats : crafts;
	if (p.at < 0 || p.at > (int)t.size - 4) return 0;
	for (uint32_t i = 0; i < t.count; i++) {
		const uint8_t *r = &t.rows[(size_t)i * t.size];
		if (p.stats) {
			char name[32] = {};
			if (mem::read(*(uint64_t *)r, name, sizeof name - 1) && p.part == name) return t.at + (size_t)i * t.size + p.at;
		} else if (*(uint16_t *)r == p.id && *(uint16_t *)(r + 2) == p.who && r[16] == p.kind) return t.at + (size_t)i * t.size + p.at;
	}
	return 0;
}

static bool holds(const Place &p, int v) {
	if (p.type == 'f') { float f; return mem::read(p.address, &f, 4) && f == (float)v; }
	if (p.type == 'w') { uint16_t w; return mem::read(p.address, &w, 2) && w == (uint16_t)v; }
	uint32_t u;
	return mem::read(p.address, &u, 4) && u == (uint32_t)(p.base + v);
}

static void put(const Place &p, int v) {
	if (p.type == 'f') mem::put(p.address, (float)v);
	else if (p.type == 'w') mem::put(p.address, (uint16_t)v);
	else mem::put(p.address, (uint32_t)(p.base + v));
}

static void write(Slider &s) {
	if (!s.found) return;
	for (auto &p : s.places) put(p, s.now);
	int icon = -1, from = 0;
	for (auto &l : letters) if (icon < 0 || (l.first <= s.now && (l.first > from || from > s.now)) || (s.now < from && l.first < from)) { from = l.first; icon = l.second; }
	if (icon >= 0) for (auto &p : s.letters) put(p, icon);
}

static uintptr_t seen[2];

// settle finds every number in the tables and puts the kept ones in. The game reads its tables once, at
// the start, but this looks again every second in case it does so another time.
static void settle() {
	uintptr_t now[2] = {tableAt(0x30), tableAt(0x28)};
	if (!now[0] || !now[1] || (now[0] == seen[0] && now[1] == seen[1])) return;
	Table crafts, stats;
	if (!openTable(now[0], "SkillParam", 176, crafts) || !openTable(now[1], "StatusParam", 416, stats)) return;
	int found = 0, missing = 0, other = 0;
	for (auto &p : people) for (auto &g : p.groups) for (auto &s : g.sliders) {
		s.found = false;
		bool all = !s.places.empty(), fits = true;
		for (auto &l : {&s.places, &s.letters}) for (auto &x : *l) all &= (x.address = locate(x, crafts, stats)) != 0;
		if (!all) { missing++; continue; }
		for (auto &x : s.places) fits &= holds(x, s.was) || holds(x, s.now) || holds(x, s.orig);
		if (!fits) { other++; continue; }
		s.found = true;
		found++;
		write(s);
	}
	static int tries = 0;
	if (missing && tries++ < 20 && !found) return; // still loading
	seen[0] = now[0]; seen[1] = now[1];
	if (missing || other) problem = "Some numbers here don't fit what is in the game. Close the game, open the app and press Update.";
	logLine("tables: %d numbers found, %d missing, %d different", found, missing, other);
}

void changed(Slider &s) {
	write(s);
	unsaved = true;
	lastChange = GetTickCount64();
}

// ---- the party

static bool flag(int n) { return mem::get<uint8_t>(mem::get<uintptr_t>(base + at->scripts) + 0x100 + n / 8) >> n % 8 & 1; }

static bool setFlag(int n, bool on) {
	uintptr_t a = mem::get<uintptr_t>(base + at->scripts) + 0x100 + n / 8;
	uint8_t b;
	return mem::read(a, &b, 1) && mem::put<uint8_t>(a, on ? b | 1 << n % 8 : b & ~(1 << n % 8));
}

// party counts the places like Places and MayCome in scripts/party.ing: four can fight, one of them is
// always Estelle, or Joshua without her. People of this mod only come along with one of the two, and
// never when the story has a guest in the party. A story member with the mark 64 can't fight. It is ours
// if flag 31200 + ID is set.
Party party() {
	static const int ours[9] = {117, 158, 159, 160, 161, 162, 163, 164, 165};
	Party out;
	uintptr_t f = mem::get<uintptr_t>(base + at->field), list = mem::get<uintptr_t>(f + 0x630);
	uint32_t n = mem::get<uint32_t>(list + 0x208, 999);
	if (!list || n > 64 || mem::get<uint32_t>(f + 0x638, 1)) return out;
	bool guest = false;
	int away = 0;
	unsigned ready = 0, aside = 0; // by ID
	for (uint32_t i = 0; i < n; i++) {
		uint32_t who[2];
		if (!mem::read(list + 8 * i, who, 8)) return out;
		int mine = -1;
		for (int k = 0; k < 9; k++) if ((int)who[0] == ours[k]) mine = k;
		if (mine >= 0) { out.here |= 1 << mine; continue; }
		if (who[1] & (1 | 512 | 1024)) guest = true;
		bool sits = who[0] >= 1 && who[0] <= 7 && flag(31200 + who[0]);
		if (who[1] & 64 && !sits) away++;
		if (who[0] > 7 || who[1] & (1 | 2 | 512 | 1024)) continue;
		if (sits) aside |= 1 << who[0];
		else if (who[1] & 64) out.away |= 1 << (8 + who[0]);
		else ready |= 1 << who[0];
	}
	out.known = n > 0;
	if (!(ready & 3) || guest || away >= 7) return out;
	out.places = 3;
	out.base = ready & 1 ? 0 : 1;
	for (int k = 1; k < 8; k++) {
		if (k == out.base) continue;
		if ((ready | aside) >> k & 1) out.choose |= 1 << (8 + k);
		if (ready >> k & 1) out.here |= 1 << (8 + k);
	}
	return out;
}

// free asks what the game asks before it opens the camp menu, and a bit more.
bool free() {
	uintptr_t f = mem::get<uintptr_t>(base + at->field), scripts = mem::get<uintptr_t>(base + at->scripts), player = mem::get<uintptr_t>(f + 0x640);
	if (!f || !scripts || !player) return false;
	for (int n : {1, 2, 3, 8, 13, 48}) if (flag(n)) return false;                                  // held still, no menus, a story scene
	int32_t level = mem::get<int32_t>(f + 0xEC, -1);
	if (level < 0 || level > 3 || level != mem::get<int32_t>(f + 0xE8, -1)) return false;          // the game is about to do something else
	if (mem::get<int32_t>(f + 0xB8 + 12 * level) != 2 || mem::get<int32_t>(f + 0xBC + 12 * level) != 2) return false; // not walking around
	if (mem::get<uint32_t>(f + 0x1BA0, 1) || mem::get<uint32_t>(mem::get<uintptr_t>(f + 0x738) + 0x1F4540, 1)) return false;
	if (mem::get<uintptr_t>(f + 0x6F0, 1) || mem::get<uintptr_t>(f + 0x718, 1)) return false;      // the camp menu, the notebook
	if (mem::get<uint8_t>(mem::get<uintptr_t>(base + at->battle) + 0x2D24, 1)) return false;       // a fight
	uintptr_t event = mem::get<uintptr_t>(scripts + 0x11688);
	if (mem::get<uint8_t>(event + 0x408, 1) || mem::get<uint32_t>(event + 0x74, 1)) return false;  // a chest, a warp, a map change
	if (!mem::get<uint8_t>(player + 0x30C) || !mem::get<uint32_t>(player + 0x2EC)) return false;
	int32_t depth = mem::get<int32_t>(player + 0x274, -1), top = mem::get<int32_t>(player + 0x270, -1);
	if (depth != top || depth < 0 || depth > 3) return false;
	int32_t state = mem::get<int32_t>(player + 0x240 + 12 * depth, -1);
	if (state < 0 || state > 40 || state != mem::get<int32_t>(player + 0x244 + 12 * depth, -2)) return false;
	uintptr_t code = mem::get<uintptr_t>(player + 0xF8 + 8 * state) - base;
	for (uintptr_t ok : at->moves) if (code == ok) return true;
	return false;
}

static long wanted = -1;
static bool recount = false;

void askParty(unsigned who) { wanted = who; }
bool asking() { return wanted >= 0; }
void changedStats() { recount = true; }

// start runs a function of scripts/party.ing where the game runs treasure chests and warps.
static bool start(const char *name) {
	typedef bool (*Start)(uintptr_t scripts, unsigned thread, const char *name, void *who, void *a, void *b, unsigned c);
	bool ok = ((Start)(base + at->startEvent))(mem::get<uintptr_t>(base + at->scripts), 0xF0, name, nullptr, nullptr, nullptr, 0);
	logLine("%s: %s", name, ok ? "started" : "not started");
	return ok;
}

void tick(uintptr_t) {
	static ULONGLONG last = 0;
	ULONGLONG t = GetTickCount64();
	if (t - last < 1000) return;
	last = t;
	settle();
	save(false);
}

void requests() {
	if (wanted >= 0) {
		if (free()) {
			bool ok = true;
			for (int k = 0; k < 16; k++) ok &= setFlag(k < 9 ? 31001 + k : 31002 + k, wanted >> k & 1); // 31001 to 31009, 31011 to 31017
			if (!ok || !start("system.OverlayParty")) for (int k = 0; k < 16; k++) setFlag(k < 9 ? 31001 + k : 31002 + k, false);
		}
		wanted = -1;
	} else if (recount && free()) {
		recount = false;
		start("system.OverlayStats");
	}
}
}
