// The window over the game, drawn with Dear ImGui.
#include "overlay.h"
#include <d3d11.h>
#include <dxgi.h>
#include <d3dcompiler.h> // D3DCompile is overlay_compile here, see build.sh
#include <cstdio>
#include "imgui.h"
#include "imgui_impl_dx11.h"

static const unsigned char sans[] = {
#embed "sans.ttf"
};
static const unsigned char bold[] = {
#embed "bold.ttf"
};

extern "C" void overlay_assert(const char *what, int line) {
	logLine("assert %s in line %d", what, line);
	RaiseException(0xE0000001, 0, 0, nullptr); // guard in hooks.cpp catches it
}

// Windows has had this DLL since 8.1. Loading it here and not with the overlay means that the game
// starts without it too.
extern "C" HRESULT WINAPI overlay_compile(LPCVOID a, SIZE_T b, LPCSTR c, const D3D_SHADER_MACRO *d, ID3DInclude *e, LPCSTR f, LPCSTR g, UINT h, UINT i, ID3DBlob **j, ID3DBlob **k) {
	HMODULE m = LoadLibraryExW(L"d3dcompiler_47.dll", nullptr, LOAD_LIBRARY_SEARCH_SYSTEM32);
	auto p = m ? (decltype(&overlay_compile))GetProcAddress(m, "D3DCompile") : nullptr;
	return p ? p(a, b, c, d, e, f, g, h, i, j, k) : E_NOTIMPL;
}

namespace menu {
volatile bool dead = false;
static bool open = false, letGo = false; // letGo: closed, but the keys that closed it are still down
static ULONGLONG closedAt = 0;
static float wheels = 0;
static std::string text;

bool blocks() { return open || letGo; }
void wheel(float y) { wheels += y; }
void typed(unsigned c) { if (c >= 32 && c < 127) text += (char)c; }

static ID3D11Device *device = nullptr;
static ID3D11DeviceContext *context = nullptr;
static float scaled = 0;

static const ImVec4 night(.078f, .106f, .208f, .97f), panel(.110f, .145f, .278f, 1), lift(.153f, .200f, .373f, 1), line(.208f, .259f, .478f, 1),
	light(.941f, .918f, .851f, 1), dim(.663f, .698f, .827f, 1), brass(.847f, .698f, .404f, 1), dark(.106f, .102f, .149f, 1), bad(.941f, .604f, .525f, 1);
static ImFont *strong = nullptr;

static void look(float scale) {
	ImGuiStyle s;
	s.WindowRounding = s.PopupRounding = 4;
	s.FrameRounding = s.GrabRounding = s.TabRounding = s.ScrollbarRounding = 3;
	s.WindowPadding = {20, 16};
	s.FramePadding = {10, 5};
	s.ItemSpacing = {10, 9};
	s.WindowBorderSize = 1;
	s.FrameBorderSize = 0;
	s.GrabMinSize = 14;
	s.ScrollbarSize = 12;
	s.ScaleAllSizes(scale);
	s.FontSizeBase = 21;
	s.FontScaleMain = scale;
	ImVec4 *c = s.Colors;
	for (int i = 0; i < ImGuiCol_COUNT; i++) c[i] = i == ImGuiCol_Text ? light : ImVec4(0, 0, 0, 0);
	c[ImGuiCol_TextDisabled] = dim;
	c[ImGuiCol_WindowBg] = night;
	c[ImGuiCol_PopupBg] = panel;
	c[ImGuiCol_Border] = c[ImGuiCol_Separator] = line;
	c[ImGuiCol_FrameBg] = panel;
	c[ImGuiCol_FrameBgHovered] = c[ImGuiCol_FrameBgActive] = lift;
	c[ImGuiCol_Button] = c[ImGuiCol_Header] = lift;
	c[ImGuiCol_ButtonHovered] = c[ImGuiCol_ButtonActive] = c[ImGuiCol_HeaderHovered] = c[ImGuiCol_HeaderActive] = line;
	c[ImGuiCol_CheckMark] = c[ImGuiCol_SliderGrab] = brass;
	c[ImGuiCol_SliderGrabActive] = light;
	c[ImGuiCol_Tab] = panel;
	c[ImGuiCol_TabHovered] = line;
	c[ImGuiCol_TabSelected] = lift;
	c[ImGuiCol_TabSelectedOverline] = brass;
	c[ImGuiCol_ScrollbarGrab] = lift;
	c[ImGuiCol_ScrollbarGrabHovered] = c[ImGuiCol_ScrollbarGrabActive] = line;
	c[ImGuiCol_TextSelectedBg] = line;
	c[ImGuiCol_NavCursor] = brass;
	ImGui::GetStyle() = s;
	scaled = scale;
}

static void begin(ID3D11Device *d) {
	if (device) { // the game made a new one
		ImGui_ImplDX11_Shutdown();
		ImGui::DestroyContext();
		context->Release();
		device->Release();
		device = nullptr;
	}
	ImGui::CreateContext();
	ImGuiIO &io = ImGui::GetIO();
	io.IniFilename = io.LogFilename = nullptr;
	io.BackendPlatformName = "overlay";
	ImFontConfig f;
	f.FontDataOwnedByAtlas = false;
	io.Fonts->AddFontFromMemoryTTF((void *)sans, sizeof sans, 20, &f);
	strong = io.Fonts->AddFontFromMemoryTTF((void *)bold, sizeof bold, 20, &f);
	d->AddRef();
	device = d;
	d->GetImmediateContext(&context);
	if (!ImGui_ImplDX11_Init(device, context)) { logLine("the graphics are not ready"); dead = true; }
	scaled = 0;
}

static bool down(int k) { return real::key(k) & 0x8000; }

// input tells ImGui about the mouse and the keyboard, which the game doesn't see in the meantime.
static void input(HWND window, float w, float h) {
	static LARGE_INTEGER rate, last;
	LARGE_INTEGER now;
	QueryPerformanceCounter(&now);
	if (!rate.QuadPart) QueryPerformanceFrequency(&rate);
	float t = last.QuadPart ? (float)((double)(now.QuadPart - last.QuadPart) / rate.QuadPart) : 1.f / 60;
	last = now;
	ImGuiIO &io = ImGui::GetIO();
	io.DeltaTime = t < .0001f ? .0001f : t > .1f ? .1f : t;
	io.DisplaySize = {w, h};
	bool here = GetForegroundWindow() == window;
	POINT p;
	RECT r;
	if (here && real::cursor(&p) && ScreenToClient(window, &p) && GetClientRect(window, &r) && r.right > 0 && r.bottom > 0)
		io.AddMousePosEvent(p.x * w / r.right, p.y * h / r.bottom); // the picture can have another size than the window
	else io.AddMousePosEvent(-FLT_MAX, -FLT_MAX);
	bool swapped = GetSystemMetrics(SM_SWAPBUTTON);
	io.AddMouseButtonEvent(0, here && down(swapped ? VK_RBUTTON : VK_LBUTTON));
	io.AddMouseButtonEvent(1, here && down(swapped ? VK_LBUTTON : VK_RBUTTON));
	if (wheels != 0) io.AddMouseWheelEvent(0, wheels);
	wheels = 0;
	static const struct { int vk; ImGuiKey key; } keys[] = {
		{VK_CONTROL, ImGuiMod_Ctrl}, {VK_SHIFT, ImGuiMod_Shift}, {VK_RETURN, ImGuiKey_Enter}, {VK_BACK, ImGuiKey_Backspace}, {VK_DELETE, ImGuiKey_Delete},
		{VK_LEFT, ImGuiKey_LeftArrow}, {VK_RIGHT, ImGuiKey_RightArrow}, {VK_HOME, ImGuiKey_Home}, {VK_END, ImGuiKey_End}, {VK_TAB, ImGuiKey_Tab}, {'A', ImGuiKey_A},
	};
	for (auto &k : keys) io.AddKeyEvent(k.key, here && down(k.vk));
	for (char c : text) io.AddInputCharacter(c);
	text.clear();
	CURSORINFO c = {};
	c.cbSize = sizeof c;
	io.MouseDrawCursor = here && !(GetCursorInfo(&c) && c.flags & CURSOR_SHOWING && c.hCursor);
}

// ---- what is in the window

static bool primary(const char *label) {
	ImGui::PushStyleColor(ImGuiCol_Button, brass);
	ImGui::PushStyleColor(ImGuiCol_ButtonHovered, ImVec4(.910f, .788f, .533f, 1));
	ImGui::PushStyleColor(ImGuiCol_ButtonActive, light);
	ImGui::PushStyleColor(ImGuiCol_Text, dark);
	bool r = ImGui::Button(label);
	ImGui::PopStyleColor(4);
	return r;
}

static int bit(const Person &p) {
	static const int ids[] = {117, 158, 159, 160, 161, 162};
	for (int k = 0; k < 6; k++) if (ids[k] == p.id) return 1 << k;
	return 0;
}

static int count(unsigned v) { int n = 0; for (; v; v &= v - 1) n++; return n; }

static void party() {
	static unsigned pick = 0, before = ~0u;
	auto p = game::party();
	unsigned ours = 0;
	for (auto &x : game::people) ours |= bit(x);
	p.here &= ours;
	if (p.here != before) { pick = p.here; before = p.here; }
	bool free = game::free() && !game::asking();
	ImGui::PushFont(strong, 0);
	ImGui::TextUnformatted("Party");
	ImGui::PopFont();
	ImGui::SameLine();
	if (!p.known) ImGui::TextColored(dim, "Load a save first");
	else if (!p.places) ImGui::TextColored(dim, "No room for anyone right now");
	else ImGui::TextColored(dim, "%d of %d places taken", count(pick), p.places);
	float width = ImGui::GetContentRegionAvail().x / 3, left = ImGui::GetCursorPosX();
	int i = 0;
	for (auto &x : game::people) {
		if (i % 3) ImGui::SameLine(left + width * (i % 3));
		i++;
		unsigned b = bit(x);
		bool on = pick & b;
		ImGui::BeginDisabled(!p.places || (!on && count(pick) >= p.places));
		ImGui::PushStyleVar(ImGuiStyleVar_FrameBorderSize, 1);
		if (ImGui::Checkbox(x.name.c_str(), &on)) pick ^= b;
		ImGui::PopStyleVar();
		ImGui::EndDisabled();
	}
	bool other = pick != p.here;
	ImGui::BeginDisabled(!other || !free);
	if (other ? primary("Change party") : ImGui::Button("Change party")) game::askParty(pick);
	ImGui::EndDisabled();
	if (other) {
		ImGui::SameLine();
		if (ImGui::Button("Undo")) pick = p.here;
	}
	if (p.known && !free) {
		ImGui::SameLine();
		ImGui::AlignTextToFramePadding();
		ImGui::TextColored(dim, "Possible when you can walk around");
	}
}

static bool edited(const Group &g) { for (auto &s : g.sliders) if (s.now != s.orig) return true; return false; }

static bool newStats = false; // the game counts them again when the mouse lets go

static bool isStats(const Group &g) { return g.id.size() > 6 && g.id.substr(g.id.size() - 6) == ".stats"; }

static void set(Group &g, Slider &s, int v) {
	v = v < s.min ? s.min : v > s.max ? s.max : v;
	if (v == s.now || !s.found) return;
	s.now = v;
	game::changed(s);
	if (isStats(g)) newStats = true;
}

static void slider(Group &g, Slider &s) {
	ImGui::PushID(s.key.c_str());
	bool changed = s.now != s.orig;
	ImGui::AlignTextToFramePadding();
	ImGui::PushStyleColor(ImGuiCol_Text, changed ? brass : light);
	ImGui::TextUnformatted(s.label.c_str());
	ImGui::PopStyleColor();
	const float em = ImGui::GetFontSize(), field = 3.4f * em, gap = ImGui::GetStyle().ItemSpacing.x;
	ImGui::SameLine(ImGui::GetCursorStartPos().x + 8.6f * em);
	ImGui::BeginDisabled(!s.found);
	int v = s.now, top = s.soft > s.now ? s.soft : s.now; // a number that was typed can be higher than the slider goes
	ImGui::SetNextItemWidth(ImGui::GetContentRegionAvail().x - field - gap);
	if (ImGui::SliderInt("##slider", &v, s.min, top, "", ImGuiSliderFlags_NoInput)) {
		if (v < top && v > s.min) v = (v + s.step / 2) / s.step * s.step;
		set(g, s, v);
	}
	if (changed && s.orig && ImGui::IsItemHovered(ImGuiHoveredFlags_DelayNormal) && !ImGui::IsItemActive()) ImGui::SetTooltip("Original: %d", s.orig);
	ImGui::SameLine();
	v = s.now;
	if (s.format == "tier") {
		ImGui::AlignTextToFramePadding();
		ImGui::Text(" -%d%%", 15 * v);
	} else {
		ImGui::SetNextItemWidth(field);
		if (ImGui::InputScalar("##number", ImGuiDataType_S32, &v, nullptr, nullptr, s.format.c_str(), ImGuiInputTextFlags_AutoSelectAll)) set(g, s, v);
	}
	ImGui::EndDisabled();
	ImGui::PopID();
}

static void numbers(Person &p) {
	for (auto &g : p.groups) {
		ImGui::PushID(g.id.c_str());
		bool changed = edited(g);
		ImGui::PushStyleColor(ImGuiCol_Text, changed ? brass : light);
		bool shown = ImGui::CollapsingHeader(((changed ? g.title + ", edited" : g.title) + "###g").c_str());
		ImGui::PopStyleColor();
		if (shown) {
			ImGui::Indent(ImGui::GetStyle().FramePadding.x);
			for (auto &s : g.sliders) slider(g, s);
			if (changed && ImGui::Button(isStats(g) ? "Remove bonuses" : "Back to original")) for (auto &s : g.sliders) set(g, s, s.orig);
			ImGui::Unindent(ImGui::GetStyle().FramePadding.x);
			ImGui::Spacing();
		}
		ImGui::PopID();
	}
}

static void window(float w, float h) {
	static const char note[] = "New numbers count at once and are kept. F1 or Esc closes this.";
	float s = scaled;
	ImGui::SetNextWindowPos({24 * s, 24 * s}, ImGuiCond_FirstUseEver);
	ImGui::SetNextWindowSize({540 * s, h - 48 * s < 860 * s ? h - 48 * s : 860 * s}, ImGuiCond_FirstUseEver);
	ImGui::SetNextWindowSizeConstraints({420 * s, 300 * s}, {w, h});
	if (ImGui::Begin("Play as Loewe", nullptr, ImGuiWindowFlags_NoTitleBar | ImGuiWindowFlags_NoCollapse)) {
		if (game::people.empty()) ImGui::TextWrapped("%s", game::problem.empty() ? "Nobody is switched on. Choose people in the app first." : game::problem.c_str());
		else {
			party();
			ImGui::Spacing();
			ImGui::Separator();
			ImGui::Spacing();
			if (!game::problem.empty()) { ImGui::PushStyleColor(ImGuiCol_Text, bad); ImGui::TextWrapped("%s", game::problem.c_str()); ImGui::PopStyleColor(); }
			float foot = ImGui::CalcTextSize(note, nullptr, false, ImGui::GetContentRegionAvail().x).y + 2 * ImGui::GetStyle().ItemSpacing.y;
			if (ImGui::BeginTabBar("people", ImGuiTabBarFlags_FittingPolicyScroll)) {
				for (auto &p : game::people) if (ImGui::BeginTabItem(p.name.c_str())) {
					if (ImGui::BeginChild("numbers", {0, -foot})) numbers(p);
					ImGui::EndChild();
					ImGui::EndTabItem();
				}
				ImGui::EndTabBar();
			}
		}
		ImGui::PushStyleColor(ImGuiCol_Text, dim);
		ImGui::TextWrapped("%s", note);
		ImGui::PopStyleColor();
	}
	ImGui::End();
	if (newStats && !ImGui::IsMouseDown(0)) { newStats = false; game::changedStats(); }
}

static void close() {
	open = false;
	letGo = true;
	closedAt = GetTickCount64();
	game::save(true);
}

// keys opens and closes the window. After closing, the game stays without input until every key is up,
// so that Esc doesn't open one of its menus, for example.
static void keys(HWND window) {
	static bool f1 = true, esc = true;
	bool here = GetForegroundWindow() == window, a = here && down(VK_F1), b = here && down(VK_ESCAPE);
	if (a && !f1) { if (open) close(); else { open = true; letGo = false; } }
	else if (b && !esc && open) close();
	f1 = a;
	esc = b;
	if (letGo) {
		bool any = false;
		for (int k = 1; k < 255 && !any; k++) any = down(k);
		if (!any || GetTickCount64() - closedAt > 2000) letGo = false;
	}
}

void present(uintptr_t graphics) {
	auto chain = mem::get<IDXGISwapChain *>(graphics + 0x2B8);
	if (!chain) return;
	static IDXGISwapChain *known = nullptr;
	static HWND window = nullptr;
	if (chain != known) {
		DXGI_SWAP_CHAIN_DESC d;
		if (FAILED(chain->GetDesc(&d))) return;
		window = d.OutputWindow;
		known = chain;
	}
	keys(window);
	if (!open) return;
	ID3D11Device *d = nullptr;
	if (FAILED(chain->GetDevice(__uuidof(ID3D11Device), (void **)&d)) || !d) return;
	if (d != device) begin(d);
	d->Release();
	if (dead) return;
	ID3D11Texture2D *picture = nullptr;
	if (FAILED(chain->GetBuffer(0, __uuidof(ID3D11Texture2D), (void **)&picture)) || !picture) return;
	D3D11_TEXTURE2D_DESC size;
	picture->GetDesc(&size);
	ID3D11RenderTargetView *view = nullptr;
	HRESULT made = device->CreateRenderTargetView(picture, nullptr, &view);
	picture->Release();
	if (FAILED(made) || !view) return;
	float scale = size.Height / 1080.f;
	scale = scale < .6f ? .6f : scale > 4 ? 4 : scale;
	if (scale != scaled) look(scale);
	ImGui_ImplDX11_NewFrame();
	input(window, (float)size.Width, (float)size.Height);
	ImGui::NewFrame();
	menu::window((float)size.Width, (float)size.Height);
	ImGui::Render();
	ID3D11RenderTargetView *before[8] = {};
	ID3D11DepthStencilView *depth = nullptr;
	context->OMGetRenderTargets(8, before, &depth);
	context->OMSetRenderTargets(1, &view, nullptr);
	ImGui_ImplDX11_RenderDrawData(ImGui::GetDrawData());
	context->OMSetRenderTargets(8, before, depth);
	for (auto b : before) if (b) b->Release();
	if (depth) depth->Release();
	view->Release();
}
}
