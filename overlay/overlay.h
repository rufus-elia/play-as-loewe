// The menu over the game. See README.md in this folder for how the parts fit together.
#pragma once
#include <windows.h>
#include <cstdint>
#include <string>
#include <vector>

void logLine(const char *fmt, ...);

// Memory of the game. Reads and writes go through Windows, so a wrong address fails and never crashes.
namespace mem {
bool read(uintptr_t at, void *to, size_t n);
bool write(uintptr_t at, const void *from, size_t n);
template <class T> T get(uintptr_t at, T none = {}) { T v; return read(at, &v, sizeof v) ? v : none; }
template <class T> bool put(uintptr_t at, T v) { return write(at, &v, sizeof v); }
}

// A place in one of the game's tables that holds a number.
struct Place {
	bool stats = false;                // a row of stats, or else of a craft
	std::string part;                  // whose stats
	uint16_t id = 0, who = 0;          // which craft
	uint8_t kind = 0;                  // and which of its rows
	int at = 0;                        // where in the row
	char type = 'u';                   // u 32 bits, f float, w 16 bits
	int base = 0;                      // what the game holds when the number is 0
	uintptr_t address = 0;             // once it is found
};

struct Slider {
	std::string key, label, format;
	int soft = 100, step = 1, min = 0, max = 100; // soft is where the slider ends, max what can be typed
	int orig = 0, was = 0, now = 0;               // was: in the added file. now: in the menu
	std::vector<Place> places, letters;           // letters: where the letter for the power is
	bool found = false;
};

struct Group { std::string id, title; std::vector<Slider> sliders; };
struct Person { std::string key, name; int id = 0; std::vector<Group> groups; };

namespace game {
extern uintptr_t base;
bool identify();                       // is this a version the overlay was made for
const char *version();                 // and which one
uintptr_t show(), showSlot();          // the function that shows a frame, and where the game keeps the pointer to it
bool load();                           // reads what the app left for the overlay
extern std::vector<Person> people;
extern std::string problem;            // why there is nothing to change
struct Rank { int power; const char *name; };
extern std::vector<Rank> ranks;        // the letters for power, from low to high, without the ones with a plus

struct Party {
	bool known = false;
	unsigned here = 0;                 // people of this mod who fight, and from bit 8 the story members 1 to 7
	unsigned choose = 0, away = 0;     // story members the player can choose, and those the story keeps out
	int places = 0, base = 0;          // base: who always fights, Estelle or else Joshua
};
Party party();                         // who is with the player, in bits by the order in scripts/party.ing
bool free();                           // the player can walk around, and nothing else is going on
void askParty(unsigned who);           // both happen before the next frame, if the player is still free
bool asking();
void changed(Slider &s);               // puts a new number into the game
void changedStats();
void tick(uintptr_t);                  // both between two frames, on the game's main thread
void requests();
void save(bool now);                   // keeps the numbers
}

namespace menu {
void present(uintptr_t graphics);      // right before the game shows a frame
bool blocks();                         // the game should not see the mouse and the keyboard
void wheel(float y);
void typed(unsigned c);
bool cursor(POINT *p);                 // where the real cursor is
extern volatile bool dead;             // something went wrong, so the menu stays off
}

namespace real { // the functions of Windows, without the overlay in between
extern SHORT (WINAPI *key)(int);
extern BOOL (WINAPI *cursor)(POINT *);
}
