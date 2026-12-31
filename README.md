# Play as Loewe and others

A Windows app that lets nine more people join your party in the Steam version of *Trails in the Sky 1st Chapter*: Loewe (Lieutenant Lorence, without his mask), Colonel Richard, as he is in the final battle, Walter, Luciola, Mueller, Renne and Bleublanc as they are in *2nd Chapter*, and Shizuna and Yun Ka-fai from *Trails beyond the Horizon*, if you own those games too. It is a single `.exe` with nothing to install.

**This is a test version.** Loewe and Richard join and fight in the real game. The others are newer and have been played less, and Yun is brand new. The Party List works there too. The menu for F1 is new and has only been tested outside of it. Keep a save without them.

## What you get

- They join Estelle's party at her level, gain EXP like everyone else, and fight under your control. Take any of them.
- All their crafts from the start:
  - **Loewe:** Smashing Sword, Zero Storm, Anti-Sept Zero, Body-Split and the S-Craft Demon Flames. With Body-Split he makes a double that has his stats and fights on its own until one of the two falls. He can only have one.
  - **Richard:** Luminous Ring, Luminous Ogre, Luminous Divider and the S-Craft Afterglow Smasher. He is a bit faster than Loewe and weaker with arts.
  - **Walter:** Infinity Combo, Laser Bullet, Sonic Shot, Zero Impact and the S-Craft Ultimate Blow. He fights with his fists.
  - **Luciola:** Shadow Replication, Firestorm, Tempest Dance, Dreaming Bell Toll and the S-Craft Hellfire. She has the best ATS. With Shadow Replication she makes a copy of herself, which works like Loewe's double.
  - **Mueller:** Hound Gale, Blade Dancer, Mirage Edge, Ragna Bind and the S-Craft Righteous Witness. He takes the most, and the first two raise his own stats too. He has his own attacks on the field and all his lines from the 2nd Chapter, where he can be in the party.
  - **Renne:** Blood Circle, Calamity Throw and the S-Craft Rennede. She is quick, good with arts, and has the least HP. These are all the crafts she has there. The 1st Chapter doesn't know Misfortune, so Calamity Throw lowers SPD instead.
  - **Bleublanc:** Magic Knife, Shadow Cast, Wild Card, Abracadabra, Magic-A-Pom, Akashic Rain and the S-Craft Death Magic. He hits less hard than the others, and is there to hold enemies up: most of his crafts delay, freeze, petrify, blind or silence them. Shadow Cast makes a copy of him, which works like Loewe's double. The 1st Chapter doesn't know Bloat and Pommify, so Abracadabra lowers SPD and MOV instead, and Magic-A-Pom seals crafts and arts. Demonappear is missing, because the demon is a monster that only the 2nd Chapter has.
  - **Shizuna:** Duality, Raging Blizzard, Ninety-Nine Gales, Oni-Kagura, Spirit Unification and the S-Craft Zeroth Gleam. She hits the hardest and is the fastest, but can't take much. **Spirit Unification** replaces all her other crafts with stronger ones for four turns: Deep Duality, Deep Raging Blizzard, Hundred-Demon Gales, Shiki-Kagura and the S-Craft Nilmoon Gleam, which is also her S-Break then. When it is over, she can use it again. She has her own attacks on the field and her own portraits.
  - **Yun:** Kunai, Three Wise Monkeys, Scattered Clouds and the S-Craft Black Tachi: Flamebinder, which is also his S-Break. Nobody hits as surely or is as hard to hit, but he can't take much. In his game he only fights against the party, so his attacks on the field are cut out of what he does in a fight.
- Walter, Luciola, Renne and Bleublanc only exist in *Trails in the Sky 2nd Chapter*, and Mueller can only fight there, so you need that game on the same PC for them. For Shizuna and Yun you need *Trails beyond the Horizon* on the same PC, the Steam version.
- If you own *Trails in the Sky 2nd Chapter*, you can switch Loewe to how he is there: his coat, new moves for Smashing Sword, Body-Split and Zero Storm, the new craft Regulus Raid and a second S-Craft, Dead Emperor Sword.
- Their S-Crafts work as S-Breaks too.
- They have the support abilities Joshua has: Protect, Finishing Blow, Lightning Speed, First Aid, Safeguard, Cruel Blow and Lightning Speed EX. They start about as far as he is by then, and get the rest with points from fights, like everyone else.
- They have an Overdrive, with a full gauge, like everyone else. Its bonuses are those of the party member who is most like them: Estelle's for Loewe, Joshua's for Richard, Agate's for Walter, Olivier's for Luciola, Zin's for Mueller, Scherazard's for Renne, Kloe's for Bleublanc, Joshua's for Shizuna too and Estelle's for Yun too.
- You can give each of them bonus stats: HP, STR, DEF, ATS, ADF, SPD, ACC, CRT, EVA and AEV.
- You can change the numbers of their basic attacks and crafts with sliders: power, CP cost, recovery time, stun, and the chance, length and strength of their effects. That includes what a craft does to its user, like the STR and DEF that Hound Gale gives Mueller. A chance can be higher than 100%, which helps against enemies that resist: the game multiplies the two.
- Each has a weapon with the stats of Joshua's best weapon, the Dual Plovers. Nobody else can use it.
- Their orbments are one line, and every slot takes any quartz.
- They cast arts, use items, and wear the armor, boots and accessories anyone can wear.
- A menu over the game, opened with **F1**: change the party, their stats and their skills while you play.
- An item called Party List does the same for the party, without that menu.
- Their names and crafts are in the language you play in.

## Use it

1. Close the game.
2. Run `PlayAsLoewe.exe`, switch on who should come along and choose **Add to game**.
3. Start the game, load a save and change maps. They join.
4. Save in a new slot, so you always have one without them.

### The menu in the game

Press **F1** while you play. F1 or Esc closes it again.

- **Party:** tick who should be with you and choose **Change party**. The screen fades and they are there. If four are ticked already, untick someone first. That can be Joshua or anyone else of the game's own party too. "Away" is someone the story keeps out of the fight right now. This works while you can walk around, not in fights, in story scenes or with your weapon drawn.
- **Stats and skills:** pick a person, open a skill and move the sliders, or click a number and type. New numbers count at once, also in a fight. Bonus stats count as soon as you can walk around. Everything is kept for the next time, and the app shows the same numbers.
- The game doesn't get your mouse, keys or controller while the menu is open, but it isn't paused.

The menu needs a second file that runs inside the game, `XINPUT1_4.dll` next to `sora_1st.exe`. It only works with the versions 1.06.3 and 1.08 of the game. In any other it stays off, and everything else still works. If your antivirus or another mod has a problem with it, switch it off in **Settings**. Mods that bring a file with the same name don't work together with it. The app never replaces theirs.

### The Party List

You can also change who is with you without that menu. Open your bag, go to the valuables and use the **Party List**. Close the menu, and a list of everyone you switched on in the app appears. Pick who should be in the party, including the game's own members, and choose **Done**. The game remembers it in your save. The list doesn't open in story scenes, and says so when nobody has room.

You can also switch each of them on or off in the app later. That takes effect the next time you change maps. If someone was already with you when you update the app, they get what is new then too.

To change a basic attack, a craft or the bonus stats, open the person in the list, click it, move the sliders and choose **Apply to game**. **Back to original** undoes the changes of a craft, and **Remove bonuses** takes the bonus stats away. The app keeps your numbers when you update it or add them again. Bonus stats count in every save, from the next time you change maps. Your saves are not edited.

For the Loewe of the 2nd Chapter, open him in the list and choose **2nd Chapter version**. The app finds that game through Steam, reads it and never changes it. You can switch back at any time, in the same save. He then forgets the two new crafts.

Four can fight. When a guest helps out or the story gives you a special party, they step out and come back later at Estelle's level. If there isn't room for everyone, Loewe goes first, then Richard, Walter, Luciola, Mueller, Renne, Bleublanc, Shizuna and Yun. With Estelle alone, three of them fit in, and with Joshua too, two. Pick others with F1 or the Party List.

If the party is full, you can let story members sit out, all but Estelle (or Joshua, when she isn't there). They stay in the party as far as the story is concerned: they are in every scene, and they are back in the first four when you pick them again. You see them at the side of the main menu, as when the story itself keeps someone out. While they sit out they don't gain EXP. The game remembers your choice in the save.

## Remove them

Loading a save with one of them in the party without this mod in the game can crash it. The app knows which saves those are and offers to let them leave first:

1. Choose **Remove from game**, then **Let them leave first**. This switches all of them off.
2. Load each save the app lists, change maps and save over it. They step out, their gear and quartz go back to your inventory, and whoever sits out is back. Their own weapons and the Party List go with them.
3. Come back to the app and choose **Remove from game** again.

If you ever get stuck, add them again and the saves work again.

## Good to know

- No file of the game is changed. The app adds two files, `pac\steam\asset_common_font_en.pac` and `XINPUT1_4.dll`, and removing it from the game deletes both. It also never writes to your saves.
- The added file holds copies of a few tables and scripts, made from your own game files, and twenty drawings. After a game update, or after changing skills or quartz in [Sky Skill Editor](https://github.com/rufus-elia/sky-skill-editor), open this app and choose **Update**. Until then the game uses the older ones. Their crafts are not in Sky Skill Editor, only here.
- The game has no portraits of them, so the menus show a drawing instead: a sword, Walter's glasses, Luciola's fans, a scythe or playing cards. The 2nd Chapter has portraits of Mueller, and a small one of Renne, so those come from there. Shizuna's are the ones from her game: the app cuts her faces out of the picture of her there, on your PC. Yun has only a small one of his head there, so his faces come from that, and the big picture of him is a drawing of a sword. You can use pictures of your own: make a folder called `portraits` next to the app and put them in with the names and the format the game has for them, for example `st_c0118_c11.dds` (2048 x 2048, the whole person), `fc_c0118_c11.dds` (256 x 256, three faces) and `avfc0118_c11.dds` (256 x 256, when he talks) for Loewe. For Shizuna and Yun, `at_` (256 x 128, the turn order) works too. They are BC7 with a DX10 header and one size, like the ones in `pictures/`. Then choose **Update**.
- The 1st Chapter can't draw everything from the 2nd the same way: the ice, the rocks and the giant of fire look simpler, Luciola's bell fades in instead of coming together from small pieces, faces are lit like the others here, and nobody leaves after-images. The app was made for the 2nd Chapter as it was in December 2026. If the parts it needs are different, it says so and changes nothing. The same goes for Trails beyond the Horizon.
- Shizuna is close to how she is in her game, with a few differences: her eyes turn gold in Spirit Unification but don't glow, the bonuses it gives are STR, SPD and MOV, because the 1st Chapter doesn't have the ones from there, and it always ends when the fight does. Her voice lines are in English and Japanese. How long Spirit Unification lasts follows the turns of its STR up. A change of that in the menu for F1 counts from the next time you start this app and then the game.
- Yun is close to how he is in his game too. Flamebinder is a normal craft there, and an S-Craft here, because it has a scene as long as one. Three Wise Monkeys confuses instead of scaring, which this game doesn't have. The shade that runs over the scales of the dragon is gone.
- With Walter, Luciola, Mueller, Renne, Bleublanc or the 2nd Chapter version of Loewe, the added file also holds models, animations, effects, pictures and voice lines from your copy of that game, and has 70 to 600 MB, and with Shizuna or Yun the same from theirs. It is for your own game only, so don't share the file.
- If you uninstall the 2nd Chapter or Trails beyond the Horizon, what is in your game keeps working. The app can't change it until you install it again, or switch off what comes from it. If you switch one of them off, saves with them still load, and they step out when you change maps.
- Not done yet: jump attacks and cooking.
- Built against the game versions 1.06.3 and 1.08. If the files it needs are different, the app says so and changes nothing.
- The app is not signed, so Windows may show an "unknown publisher" warning.
- Settings are kept in `%APPDATA%\PlayAsLoewe`. If the menu has a problem, `overlay.log` there says what happened.

## Build it

You need Go 1.24 or newer.

```
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui" -o PlayAsLoewe.exe .
```

GitHub Actions builds every push to `main`. Pushing a tag such as `v1.0.0` also publishes a release with the `.exe` attached.

The scripts in `scripts/` come as source (`.ing`) and compiled (`.dat`). To change one, compile it with [Ingert](https://github.com/Aureole-Suite/Ingert): `ingert scripts/party.ing -o scripts/party.dat`. For `chr0118p.ing`, `chr0108p.ing`, `chr0120p.ing`, `chr5122p.ing`, `chr0112p.ing`, `chr5121p.ing`, `chr0123p.ing`, `chr5117p.ing` and `chr0129p.ing` it warns about `AniBtlWait`, which is in the game's script. The ones in `testdata/` stand in for scripts of the game in the tests.

## How it works

- **One extra archive.** When the game starts, it opens 43 archives by name and searches them in a fixed order. A few of those names don't exist in any copy of the game, and `asset_common_font_en.pac` is one of them. Files in it are used instead of the ones in `table_*.pac` and `script_*.pac`. `mod.go` builds it, in every language you have.
- **People** (`people.go`). Everything that belongs to only one of them: IDs, stats, crafts, weapons and texts.
- **Tables** (`table.go`). Each gets a place in the save, a row of stats, a row for the menus, and an orbment with a cover. Loewe already has an ID (117). Richard has one too (108), but story scenes use it in hundreds of places, so he joins as 158. Walter joins as 159, Luciola as 160, Mueller, who has one too (112), as 161, Renne as 162, Bleublanc as 163, Shizuna as 164 and Yun as 165. `crafts.go` adds their crafts (117xx, 108xx, 120xx, 122xx, 123xx, 124xx, 125xx, 126xx and 127xx), their weapons (items 950 to 955 and 957 to 959) and the slots of their orbments. `values.go` puts your numbers into the crafts, and picks the letter that fits the power, because the game stores that too. New rows go at the end, so nothing else moves.
- **Scripts** (`script.go`). Their moves come from their boss fights. The actions a party member needs on top of that, such as using items or field attacks, are in `scripts/chr0118p.ing`, `scripts/chr0108p.ing`, `scripts/chr0120p.ing`, `scripts/chr5122p.ing`, `scripts/chr0112p.ing`, `scripts/chr5121p.ing` and `scripts/chr0123p.ing`, modeled on the scripts of the other party members. The app links them to your copies of the boss scripts. `scripts/party.ing` runs at the end of every map load, in a place the game leaves empty, and lets them join, step out or go home. It also sets story members aside with the mark the story itself uses for that. Around each story scene (`OnEventBegin`, `OnEventEnd1`) the party is put back to how the story knows it.
- **Body-Split.** `scripts/ai_chr0118p_e01.ing` tells Loewe's double what to do. The game can copy a party member like that, but never does it itself. `AniBtlShadowPlace` in `scripts/chr0118p.ing` puts the double next to him, because the craft's own scene only finds a spot in the arena of his boss fight. The double has its own rows of stats and in the list of characters, or it would have no picture in the turn order. The copies of Luciola and Bleublanc work the same way (`ai_chr5122p_e01.ing`, `ai_chr0123p_e01.ing`). The game gives a copy the first free ID, and the picture belongs to the ID, so `MakeCopy` in their scripts keeps the ones before theirs free.
- **Spirit Unification** (`scripts/chr5117p.ing`). Shizuna's game has a command for it, and this one doesn't. So the craft makes her forget her normal crafts and learn the stronger ones, which the menu shows at once, also in the middle of a fight. Which turn it is on is in flags of the save (32100 to 32107). `scripts/fight.ing` tells her when her turn is over, when she falls and when the fight is won, by taking the place of three functions in `battle/btlsys`, which still run. It is only there if she joins.
- **What comes from the 2nd Chapter** (`sequel.go`). Loewe's coat is in the 1st Chapter too, and so are his other animations. Of Walter, Luciola, Renne and Bleublanc, nothing is. Mueller is in its story, but the animations there that seem to be his belong to someone else, so his come along under another name (`chr0161`). The app reads the rest from the archives of the 2nd Chapter and changes it into what the 1st one understands:
  - `models.go`: animations and the models of effects. The 2nd Chapter has a newer version of the format, with one more number per bone. The 1st one also doesn't have every shader, so faces and a few other materials get one that it has. Luciola's giant gets flames that the app brings along (`pictures/ef_luciola_fire.dds.zst`), because the 2nd Chapter colors gray ones when it draws them.
  - `graft.go`: the parts of their scripts with the moves, and whatever they call. The two games number their effects differently, and these numbers change on the way. A few calls that the 1st Chapter doesn't understand go to functions in `scripts/` instead. The app only uses moves it knows, by a checksum.
  - `lz4.go`: pictures, which are packed in the 2nd Chapter. The one with the faces for the menus is divided in another way there, so `oldFaces` in `models.go` moves its parts.
  - `horizon.go`: Trails beyond the Horizon, for Shizuna and Yun. It runs on nearly the same engine. This reads its archives (`.p3a`) and makes them look like those of the 2nd Chapter: effects are text there and packed here, and voice lines are Opus there and WAV here. The numbers of some commands are different too, see `graft.go`.
  - `portrait.go` and `bc7.go`: cut the faces of Shizuna and Yun for the menus out of the pictures of them in that game.
  - Nothing that the 1st Chapter uses is replaced. `scripts/chr0118p2.ing` holds the rest that Loewe's new moves need.
  - The places of these four in the tables are always there, so that saves with them load. If they aren't switched on, they have Richard's looks and leave at once.
- **The story's Loewe.** One scene near the end uses his ID, and he wears other clothes there. The app gives that scene a copy of his original row (157).
- **Pictures** (`pictures/`). The menus crash if a party member has no picture. The app brings its own drawings. The `.svg` files are the originals, and the `.dds.zst` files are the same in the format of the game (BC7 with a DX10 header, packed with zstd).
- **Saves** (`save.go`). The app only reads them, to find the ones they are in.
- **The menu over the game** (`overlay/`, `overlay.go`). A DLL that the game loads by itself. `overlay/README.md` explains it. The finished file is in the repository, so you only need [Zig](https://ziglang.org) to change it.
- `main.go` serves the interface on a random localhost port, protected by a token that changes on every run, and opens it in an Edge or Chrome app window. `ui/` is plain HTML, CSS and JavaScript.

To work on it without opening a window, set `PLAYASLOEWE_NOOPEN=1` and open the address it prints. Set `PLAYASLOEWE_GAME`, `PLAYASLOEWE_SEQUEL` and `PLAYASLOEWE_SAVES` to use copies of the two games and the savedata folder. With the first two set, `go test` also builds from those game files.

## License

The code is under the [MIT License](LICENSE). The [compress](https://github.com/klauspost/compress) library, [Dear ImGui](https://github.com/ocornut/imgui), Go itself and the Alegreya fonts have their own licenses, in [ui/licenses.txt](ui/licenses.txt).

This is an unofficial fan tool, not affiliated with Nihon Falcom or the game's publishers. It contains no game files.
