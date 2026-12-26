# Play as Loewe, Richard and Walter

A Windows app that lets three enemies join your party in the Steam version of *Trails in the Sky 1st Chapter*: Loewe (Lieutenant Lorence, without his mask), Colonel Richard, as he is in the final battle, and Walter from *2nd Chapter*, if you own that game too. It is a single `.exe` with nothing to install.

**This is a test version.** Loewe and Richard join and fight in the real game. Walter is new and has only been tested outside of it. Keep a save without them.

## What you get

- They join Estelle's party at her level, gain EXP like everyone else, and fight under your control. Take any of them.
- All their crafts from the start:
  - **Loewe:** Smashing Sword, Zero Storm, Anti-Sept Zero, Body-Split and the S-Craft Demon Flames. With Body-Split he makes a double that has his stats and fights on its own until one of the two falls. He can only have one.
  - **Richard:** Luminous Ring, Luminous Ogre, Luminous Divider and the S-Craft Afterglow Smasher. He is a bit faster than Loewe and weaker with arts.
  - **Walter:** Infinity Combo, Laser Bullet, Sonic Shot, Zero Impact and the S-Craft Ultimate Blow. He fights with his fists. He only exists in *Trails in the Sky 2nd Chapter*, so you need that game on the same PC.
- If you own *Trails in the Sky 2nd Chapter*, you can switch Loewe to how he is there: his coat, new moves for Smashing Sword, Body-Split and Zero Storm, the new craft Regulus Raid and a second S-Craft, Dead Emperor Sword.
- Their S-Crafts work as S-Breaks too.
- You can give each of them bonus stats: HP, STR, DEF, ATS, ADF, SPD, ACC, CRT, EVA and AEV.
- You can change the numbers of their basic attacks and crafts with sliders: power, CP cost, recovery time, stun, and the chance, length and strength of their effects.
- Each has a weapon of his own with the stats of Joshua's best weapon, the Dual Plovers. Only he can use it.
- Their orbments are one line, and every slot takes any quartz.
- They cast arts, use items, and wear the armor, boots and accessories anyone can wear.
- Their names and crafts are in the language you play in.

## Use it

1. Close the game.
2. Run `PlayAsLoewe.exe`, switch on who should come along and choose **Add to game**.
3. Start the game, load a save and change maps. They join.
4. Save in a new slot, so you always have one without them.

You can switch each of them on or off later. That takes effect the next time you change maps. If someone was already with you when you update the app, he gets what is new then too.

To change a basic attack, a craft or the bonus stats, click it in the list, move the sliders and choose **Apply to game**. **Back to original** undoes the changes of a craft, and **Remove bonuses** takes the bonus stats away. The app keeps your numbers when you update it or add them again. Bonus stats count in every save, from the next time you change maps. Your saves are not edited.

For the Loewe of the 2nd Chapter, choose **2nd Chapter version** above his crafts. The app finds that game through Steam, reads it and never changes it. You can switch back at any time, in the same save. He then forgets the two new crafts.

They only stay while there is room. When four others can fight, a guest helps out, or the story gives you a special party, they step out and come back later at Estelle's level. If there isn't room for everyone, Loewe goes first, then Richard, then Walter.

## Remove them

Loading a save with one of them in the party without this mod in the game can crash it. The app knows which saves those are and offers to let them leave first:

1. Choose **Remove from game**, then **Let them leave first**. This switches all of them off.
2. Load each save the app lists, change maps and save over it. They step out, and their gear and quartz go back to your inventory. Their own weapons go with them.
3. Come back to the app and choose **Remove from game** again.

If you ever get stuck, add them again and the saves work again.

## Good to know

- No file of the game is changed. The app adds one file, `pac\steam\asset_common_font_en.pac`, and removing it from the game deletes that. It also never writes to your saves.
- The added file holds copies of a few tables and scripts, made from your own game files, and twelve drawings. After a game update, or after changing skills or quartz in [Sky Skill Editor](https://github.com/rufus-elia/sky-skill-editor), open this app and choose **Update**. Until then the game uses the older ones. Their crafts are not in Sky Skill Editor, only here.
- The game has no portraits of them, so the menus show a drawing of a sword instead, or of Walter's glasses.
- The 1st Chapter can't draw everything from the 2nd the same way: the ice and the rocks look simpler, faces are lit like the others here, and nobody leaves after-images. The app was made for the 2nd Chapter as it was in December 2026. If the parts it needs are different, it says so and changes nothing.
- With Walter or the 2nd Chapter version of Loewe, the added file also holds models, animations, effects, pictures and voice lines from your copy of that game, and has 70 to 150 MB. It is for your own game only, so don't share the file.
- If you uninstall the 2nd Chapter, what is in your game keeps working. The app can't change it until you install that game again, or switch off what comes from it. If you switch Walter off, saves with him still load, and he steps out when you change maps.
- Not done yet: their support abilities, jump attacks and cooking.
- Built against game version 1.06.3. If the files it needs are different, the app says so and changes nothing.
- The app is not signed, so Windows may show an "unknown publisher" warning.
- Settings are kept in `%APPDATA%\PlayAsLoewe`.

## Build it

You need Go 1.22 or newer.

```
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui" -o PlayAsLoewe.exe .
```

GitHub Actions builds every push to `main`. Pushing a tag such as `v1.0.0` also publishes a release with the `.exe` attached.

The scripts in `scripts/` come as source (`.ing`) and compiled (`.dat`). To change one, compile it with [Ingert](https://github.com/Aureole-Suite/Ingert): `ingert scripts/party.ing -o scripts/party.dat`. For `chr0118p.ing`, `chr0108p.ing` and `chr0120p.ing` it warns about `AniBtlWait`, which is in the game's script. The ones in `testdata/` stand in for scripts of the game in the tests.

## How it works

- **One extra archive.** When the game starts, it opens 43 archives by name and searches them in a fixed order. A few of those names don't exist in any copy of the game, and `asset_common_font_en.pac` is one of them. Files in it are used instead of the ones in `table_*.pac` and `script_*.pac`. `mod.go` builds it, in every language you have.
- **People** (`people.go`). Everything that belongs to only one of them: IDs, stats, crafts, weapons and texts.
- **Tables** (`table.go`). Each gets a place in the save, a row of stats, a row for the menus, and an orbment with a cover. Loewe already has an ID (117). Richard has one too (108), but story scenes use it in hundreds of places, so he joins as 158. Walter joins as 159. `crafts.go` adds their crafts (117xx, 108xx and 120xx), their weapons (items 950 to 952) and the slots of their orbments. `values.go` puts your numbers into the crafts, and picks the letter that fits the power, because the game stores that too. New rows go at the end, so nothing else moves.
- **Scripts** (`script.go`). Their moves come from their boss fights. The actions a party member needs on top of that, such as using items or field attacks, are in `scripts/chr0118p.ing`, `scripts/chr0108p.ing` and `scripts/chr0120p.ing`, modeled on the scripts of the other party members. The app links them to your copies of the boss scripts. `scripts/party.ing` runs at the end of every map load, in a place the game leaves empty, and lets them join, step out or go home.
- **Body-Split.** `scripts/ai_chr0118p_e01.ing` tells Loewe's double what to do. The game can copy a party member like that, but never does it itself. `AniBtlShadowPlace` in `scripts/chr0118p.ing` puts the double next to him, because the craft's own scene only finds a spot in the arena of his boss fight. The double has its own rows of stats and in the list of characters, or it would have no picture in the turn order.
- **What comes from the 2nd Chapter** (`sequel.go`). Loewe's coat is in the 1st Chapter too, and so are his other animations. Of Walter, nothing is. The app reads the rest from the archives of the 2nd Chapter and changes it into what the 1st one understands:
  - `models.go`: animations and the models of effects. The 2nd Chapter has a newer version of the format, with one more number per bone. The 1st one also doesn't have every shader, so faces and a few other materials get one that it has.
  - `graft.go`: the parts of their scripts with the moves, and whatever they call. The two games number their effects differently, and these numbers change on the way. A few calls that the 1st Chapter doesn't understand go to functions in `scripts/` instead. The app only uses moves it knows, by a checksum.
  - `lz4.go`: pictures, which are packed in the 2nd Chapter.
  - Nothing that the 1st Chapter uses is replaced. `scripts/chr0118p2.ing` holds the rest that Loewe's new moves need.
  - Walter's place in the tables is always there, so that saves with him load. When he isn't switched on, he has Richard's looks and leaves at once.
- **The story's Loewe.** One scene near the end uses his ID, and he wears other clothes there. The app gives that scene a copy of his original row (157).
- **Pictures** (`pictures/`). The menus crash if a party member has no picture. The app brings its own drawings. The `.svg` files are the originals, and the `.dds.zst` files are the same in the format of the game (BC7 with a DX10 header, packed with zstd).
- **Saves** (`save.go`). The app only reads them, to find the ones they are in.
- `main.go` serves the interface on a random localhost port, protected by a token that changes on every run, and opens it in an Edge or Chrome app window. `ui/` is plain HTML, CSS and JavaScript.

To work on it without opening a window, set `PLAYASLOEWE_NOOPEN=1` and open the address it prints. Set `PLAYASLOEWE_GAME`, `PLAYASLOEWE_SEQUEL` and `PLAYASLOEWE_SAVES` to use copies of the two games and the savedata folder. With the first two set, `go test` also builds from those game files.

## License

The code is under the [MIT License](LICENSE). The [compress](https://github.com/klauspost/compress) library, Go itself and the Alegreya fonts have their own licenses, in [ui/licenses.txt](ui/licenses.txt).

This is an unofficial fan tool, not affiliated with Nihon Falcom or the game's publishers. It contains no game files.
