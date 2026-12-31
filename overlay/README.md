# The menu over the game

`xinput1_4.dll` is loaded by the game, draws a window with [Dear ImGui](https://github.com/ocornut/imgui) when you press F1, and changes the party and the numbers of the people from this app. The app has it inside and puts it next to `sora_1st.exe`.

**Building.** `./build.sh`, with git, Python and `pip install ziglang==0.17.1`. It gets Dear ImGui 1.93.1. `fonts.py` makes the two fonts from the ones of the window. Then build the app again, because it has the DLL inside.

**Getting in** (`hooks.cpp`). The game needs two functions of `XINPUT1_4.dll` for controllers and looks for it in its own folder first. This one passes everything on to the one of Windows. It checks that the program is a version it knows, by its date, its size and a checksum of the code it relies on. In anything else it does nothing more. Then it changes seven pointers in the memory of the game: six to functions of Windows (messages, keys, mouse) and one to the function that shows a finished frame. No code is changed.

**Changing the game** (`game.cpp`).
- All reading and writing of memory goes through `ReadProcessMemory` and `WriteProcessMemory`, so a wrong address fails and doesn't crash.
- The app writes `overlay.txt` with every number, its limits and its place in the tables. A number is only changed if the row is there and holds what the app put into it. The game reads its tables where they are, so a change counts at once.
- What the player changes goes to `overlay-changes.txt`. The menu puts it back in at every start, and the app takes it over when the game is closed.
- The party is changed by the game's own scripts: `OverlayParty` in `scripts/party.ing`. The menu only starts it, with the function the game uses for treasure chests, on the game's main thread between two frames, and only if `free` says that the player can walk around and no other event runs. **Starting one while another runs would end that one**, and the player could be stuck.

**If something goes wrong** in the menu, `guard` catches it, writes it to `overlay.log`, and the menu stays off until the next start. The game goes on.

**A new version of the game** needs one more entry in `versions` in `game.cpp`, and its name, date and size in `menuGames` in `overlay.go`. It works with 1.06.3 and 1.08. Check that the places inside the game's objects, such as those in `free`, are still the same.
