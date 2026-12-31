// How the overlay gets into the game. The game loads XINPUT1_4.dll for controllers, and takes the one
// in its own folder first. This is one, and it passes everything on to the real one of Windows. On the
// way it swaps a few pointers in the game's memory. No code of the game is changed, and no file.
#include "overlay.h"
#include <atomic>
#include <cstring>

namespace real {
SHORT (WINAPI *key)(int);
BOOL (WINAPI *cursor)(POINT *);
static BOOL (WINAPI *peek)(MSG *, HWND, UINT, UINT, UINT);
static BOOL (WINAPI *setCursor)(int, int);
static BOOL (WINAPI *clip)(const RECT *);
static UINT (WINAPI *raw)(HRAWINPUT, UINT, void *, UINT *, UINT);
static int64_t (*present)(uintptr_t, bool);
}

static HMODULE self;
static DWORD mainThread = 0;
static POINT held;                 // where the game thinks the mouse is
static RECT clipped;
static bool isClipped = false;
static std::atomic<bool> blocked{false};

// guard runs a part of the overlay. If it fails, the menu is off until the game starts again, and the
// game goes on.
static int note(EXCEPTION_POINTERS *e, const char *where) {
	menu::dead = true;
	logLine("%s failed: %08lx at %p (game %p)", where, e->ExceptionRecord->ExceptionCode, e->ExceptionRecord->ExceptionAddress, (void *)game::base);
	return EXCEPTION_EXECUTE_HANDLER;
}
static void guard(void (*f)(uintptr_t), uintptr_t a, const char *where) {
	if (menu::dead) return;
	__try { f(a); } __except (note(GetExceptionInformation(), where)) {}
}

static void block(bool on) {
	if (on == blocked) return;
	if (on) {
		real::cursor(&held);
		if (isClipped) real::clip(nullptr);
	} else if (isClipped) real::clip(&clipped);
	blocked = on;
}

// ---- in place of functions of Windows, but only for the game

static BOOL WINAPI peek(MSG *m, HWND w, UINT from, UINT to, UINT how) {
	if (!mainThread) mainThread = GetCurrentThreadId();
	BOOL r = real::peek(m, w, from, to, how);
	if (GetCurrentThreadId() != mainThread) return r;
	if (!r) { // nothing more to handle, so a frame comes next
		guard(game::tick, 0, "tables");
		if (!menu::dead) game::requests(); // not guarded: this runs code of the game
		return r;
	}
	if (!blocked || !(how & PM_REMOVE)) return r;
	switch (m->message) {
	case WM_MOUSEWHEEL: menu::wheel((float)GET_WHEEL_DELTA_WPARAM(m->wParam) / WHEEL_DELTA); break;
	case WM_CHAR: menu::typed((unsigned)m->wParam); break;
	case WM_KEYDOWN: TranslateMessage(m); break; // for the line above
	case WM_LBUTTONDOWN: case WM_RBUTTONDOWN: case WM_MBUTTONDOWN: case WM_XBUTTONDOWN: case WM_MOUSEHWHEEL:
	case WM_LBUTTONDBLCLK: case WM_RBUTTONDBLCLK: case WM_MBUTTONDBLCLK: case WM_XBUTTONDBLCLK: break;
	default: return r;
	}
	m->message = WM_NULL; // the game doesn't see it. Letting go of a key always gets through
	m->wParam = 0;
	m->lParam = 0;
	return r;
}

static SHORT WINAPI key(int k) { return blocked ? 0 : real::key(k); }

static BOOL WINAPI cursor(POINT *p) {
	if (!blocked || !p) return real::cursor(p);
	*p = held;
	return TRUE;
}

static BOOL WINAPI setCursor(int x, int y) { return blocked ? TRUE : real::setCursor(x, y); }

static BOOL WINAPI clip(const RECT *r) {
	isClipped = r != nullptr;
	if (r) clipped = *r;
	return blocked ? TRUE : real::clip(r);
}

static UINT WINAPI raw(HRAWINPUT h, UINT what, void *to, UINT *size, UINT head) {
	UINT n = real::raw(h, what, to, size, head);
	if (!blocked || what != RID_INPUT || !to || n == (UINT)-1 || n < sizeof(RAWINPUTHEADER)) return n;
	auto r = (RAWINPUT *)to;
	if (r->header.dwType == RIM_TYPEKEYBOARD) r->data.keyboard.Flags |= RI_KEY_BREAK; // every key counts as let go
	else if (r->header.dwType == RIM_TYPEMOUSE) {
		r->data.mouse.usButtonFlags &= RI_MOUSE_LEFT_BUTTON_UP | RI_MOUSE_RIGHT_BUTTON_UP | RI_MOUSE_MIDDLE_BUTTON_UP | RI_MOUSE_BUTTON_4_UP | RI_MOUSE_BUTTON_5_UP;
		r->data.mouse.usButtonData = 0;
		r->data.mouse.usFlags = MOUSE_MOVE_RELATIVE;
		r->data.mouse.lLastX = r->data.mouse.lLastY = 0;
	}
	return n;
}

// ---- in place of the game's own function that shows a finished frame

static int64_t present(uintptr_t graphics, bool wait) {
	if (GetCurrentThreadId() == mainThread) {
		guard(menu::present, graphics, "menu");
		block(!menu::dead && menu::blocks());
	}
	return real::present(graphics, wait);
}

static bool swap(uintptr_t at, void *to) {
	DWORD before;
	if (!VirtualProtect((void *)at, 8, PAGE_READWRITE, &before)) return false;
	*(void *volatile *)at = to;
	VirtualProtect((void *)at, 8, before, &before);
	return true;
}

// pointerTo finds the pointer the game uses for a function of Windows.
static uintptr_t pointerTo(const char *dll, const char *name) {
	auto nt = (IMAGE_NT_HEADERS64 *)(game::base + ((IMAGE_DOS_HEADER *)game::base)->e_lfanew);
	auto d = (IMAGE_IMPORT_DESCRIPTOR *)(game::base + nt->OptionalHeader.DataDirectory[IMAGE_DIRECTORY_ENTRY_IMPORT].VirtualAddress);
	for (; d->Name; d++) {
		if (_stricmp((char *)(game::base + d->Name), dll)) continue;
		auto n = (uint64_t *)(game::base + d->OriginalFirstThunk), p = (uint64_t *)(game::base + d->FirstThunk);
		for (; *n; n++, p++)
			if (!(*n & IMAGE_ORDINAL_FLAG64) && !strcmp(((IMAGE_IMPORT_BY_NAME *)(game::base + *n))->Name, name)) return (uintptr_t)p;
	}
	return 0;
}

static void start() {
	const uintptr_t slot = game::showSlot();
	struct { const char *name; void *to; void **was; uintptr_t at; } all[] = {
		{"PeekMessageA", (void *)peek, (void **)&real::peek, 0},
		{"GetAsyncKeyState", (void *)key, (void **)&real::key, 0},
		{"GetCursorPos", (void *)cursor, (void **)&real::cursor, 0},
		{"SetCursorPos", (void *)setCursor, (void **)&real::setCursor, 0},
		{"ClipCursor", (void *)clip, (void **)&real::clip, 0},
		{"GetRawInputData", (void *)raw, (void **)&real::raw, 0},
	};
	if (*(uintptr_t *)slot != game::show()) { logLine("another mod shows the frames, so the menu stays off"); return; }
	for (auto &a : all) if (!(a.at = pointerTo("USER32.dll", a.name)) || !*(void **)a.at) { logLine("%s is missing, so the menu stays off", a.name); return; }
	for (auto &a : all) *a.was = *(void **)a.at;
	real::present = (int64_t (*)(uintptr_t, bool))*(uintptr_t *)slot;
	bool ok = true;
	for (auto &a : all) ok = ok && swap(a.at, a.to);
	if (ok && swap(slot, (void *)present)) return;
	for (auto &a : all) swap(a.at, *a.was);
	logLine("could not get into the game, so the menu stays off");
}

BOOL WINAPI DllMain(HINSTANCE me, DWORD why, void *) {
	if (why != DLL_PROCESS_ATTACH) return TRUE;
	self = me;
	DisableThreadLibraryCalls(self);
	if (!game::identify()) return TRUE; // another version, or another program: only pass on the controllers
	game::load();
	logLine("the menu is ready, for %d people, in %s", (int)game::people.size(), game::version());
	start();
	return TRUE;
}

// ---- the real XINPUT1_4.dll

static FARPROC pass(const char *name) {
	static std::atomic<HMODULE> dll{nullptr};
	HMODULE h = dll;
	if (!h) {
		wchar_t p[MAX_PATH + 20];
		UINT n = GetSystemDirectoryW(p, MAX_PATH);
		if (!n || n >= MAX_PATH) return nullptr;
		wcscpy(p + n, L"\\XINPUT1_4.dll");
		if (!(h = LoadLibraryW(p)) || h == self) return nullptr;
		dll = h;
	}
	return GetProcAddress(h, name);
}

struct Pad { WORD buttons; BYTE left, right; SHORT x, y, u, v; };
struct PadState { DWORD packet; Pad pad; };

#define PASS(name, how, types, args, none) \
	extern "C" DWORD WINAPI name types { \
		static auto f = (DWORD (WINAPI *) types)pass(how); \
		return f ? f args : none; \
	}
#define ORDINAL(n) ((const char *)(uintptr_t)(n))
static const DWORD unplugged = ERROR_DEVICE_NOT_CONNECTED;

static DWORD still(DWORD r, PadState *s) {
	if (r == ERROR_SUCCESS && s && blocked) memset(&s->pad, 0, sizeof s->pad);
	return r;
}
extern "C" DWORD WINAPI PadGetState(DWORD i, PadState *s) {
	static auto f = (DWORD (WINAPI *)(DWORD, PadState *))pass("XInputGetState");
	return f ? still(f(i, s), s) : unplugged;
}
extern "C" DWORD WINAPI PadGetStateEx(DWORD i, PadState *s) {
	static auto f = (DWORD (WINAPI *)(DWORD, PadState *))pass(ORDINAL(100));
	return f ? still(f(i, s), s) : unplugged;
}
PASS(PadSetState, "XInputSetState", (DWORD i, void *v), (i, v), unplugged)
PASS(PadGetCapabilities, "XInputGetCapabilities", (DWORD i, DWORD flags, void *c), (i, flags, c), unplugged)
PASS(PadGetBatteryInformation, "XInputGetBatteryInformation", (DWORD i, BYTE type, void *b), (i, type, b), unplugged)
PASS(PadGetKeystroke, "XInputGetKeystroke", (DWORD i, DWORD reserved, void *k), (i, reserved, k), unplugged)
PASS(PadGetAudioDeviceIds, "XInputGetAudioDeviceIds", (DWORD i, LPWSTR out, UINT *n, LPWSTR in, UINT *m), (i, out, n, in, m), unplugged)
PASS(PadWaitForGuideButton, ORDINAL(101), (DWORD i, DWORD flags, void *s), (i, flags, s), unplugged)
PASS(PadCancelGuideButtonWait, ORDINAL(102), (DWORD i), (i), unplugged)
PASS(PadPowerOffController, ORDINAL(103), (DWORD i), (i), unplugged)
PASS(PadGetCapabilitiesEx, ORDINAL(108), (DWORD a, DWORD i, DWORD flags, void *c), (a, i, flags, c), unplugged)
extern "C" void WINAPI PadEnable(BOOL on) {
	static auto f = (void (WINAPI *)(BOOL))pass("XInputEnable");
	if (f) f(on);
}
