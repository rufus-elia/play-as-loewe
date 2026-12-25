# Play as Loewe and Richard

A Windows app that lets two enemies join your party in the Steam version of *Trails in the Sky 1st Chapter*: Loewe (Lieutenant Lorence, without his mask) and Colonel Richard, as he is in the final battle. It is a single `.exe` with nothing to install.

**This is a test version.** Loewe joins and fights in the real game, Richard is new, and not everything has been tried out yet. Keep a save without them.

## What you get

- They join Estelle's party at her level, gain EXP like everyone else, and fight under your control. Take one of them or both.
- All their crafts from the start:
  - **Loewe:** Smashing Sword, Zero Storm, Anti-Sept Zero, Body-Split and the S-Craft Demon Flames. With Body-Split he makes a double that has his stats and fights on its own until one of the two falls. He can only have one.
  - **Richard:** Luminous Ring, Luminous Ogre, Luminous Divider and the S-Craft Afterglow Smasher. He is a bit faster than Loewe and weaker with arts.
- Their S-Crafts work as S-Breaks too.
- You can change the numbers of their basic attacks and crafts with sliders: power, CP cost, recovery time, stun, and the chance, length and strength of their effects.
- Each has a sword of his own with the stats of Joshua's best weapon, the Dual Plovers. Only he can use it.
- Their orbments are one line, and every slot takes any quartz.
- They cast arts, use items, and wear the armor, boots and accessories anyone can wear.
- Their names and crafts are in the language you play in.

## Use it

1. Close the game.
2. Run `PlayAsLoewe.exe`, switch on who should come along and choose **Add to game**.
3. Start the game, load a save and change maps. They join.
4. Save in a new slot, so you always have one without them.

You can switch each of them on or off later. That takes effect the next time you change maps. If someone was already with you when you update the app, he gets what is new then too.

To change a basic attack or a craft, click it in the list, move the sliders and choose **Apply to game**. **Back to original** undoes the changes of a craft. The app keeps your numbers when you update it or add them again.

They only stay while there is room. When four others can fight, a guest helps out, or the story gives you a special party, they step out and come back later at Estelle's level. If there is only room for one, Loewe goes first.

## Remove them

Loading a save with one of them in the party without this mod in the game can crash it. The app knows which saves those are and offers to let them leave first:

1. Choose **Remove from game**, then **Let them leave first**. This switches both of them off.
2. Load each save the app lists, change maps and save over it. They step out, and their gear and quartz go back to your inventory. Their own swords go with them.
3. Come back to the app and choose **Remove from game** again.

If you ever get stuck, add them again and the saves work again.

## Good to know

- No file of the game is changed. The app adds one file, `pac\steam\asset_common_font_en.pac`, and removing it from the game deletes that. It also never writes to your saves.
- The added file holds copies of a few tables and scripts, made from your own game files, and six drawings. After a game update, or after changing skills or quartz in [Sky Skill Editor](https://github.com/rufus-elia/sky-skill-editor), open this app and choose **Update**. Until then the game uses the older ones. Their crafts are not in Sky Skill Editor, only here.
- The game has no portraits of them, so the menus show a drawing of a sword instead.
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

The scripts in `scripts/` come as source (`.ing`) and compiled (`.dat`). To change one, compile it with [Ingert](https://github.com/Aureole-Suite/Ingert): `ingert scripts/party.ing -o scripts/party.dat`. For `chr0118p.ing` and `chr0108p.ing` it warns about `AniBtlWait`, which is in the game's script. The ones in `testdata/` stand in for scripts of the game in the tests.

## How it works

- **One extra archive.** When the game starts, it opens 43 archives by name and searches them in a fixed order. A few of those names don't exist in any copy of the game, and `asset_common_font_en.pac` is one of them. Files in it are used instead of the ones in `table_*.pac` and `script_*.pac`. `mod.go` builds it, in every language you have.
- **People** (`people.go`). Everything that is only Loewe's or only Richard's: IDs, stats, crafts, swords and texts.
- **Tables** (`table.go`). Each gets a place in the save, a row of stats, a row for the menus, and an orbment with a cover. Loewe already has an ID (117). Richard has one too (108), but story scenes use it in hundreds of places, so he joins as 158. `crafts.go` adds their crafts (117xx and 108xx), their swords (items 950 and 951) and the slots of their orbments. `values.go` puts your numbers into the crafts, and picks the letter that fits the power, because the game stores that too. New rows go at the end, so nothing else moves.
- **Scripts** (`script.go`). Their moves come from their boss fights. The actions a party member needs on top of that, such as using items or field attacks, are in `scripts/chr0118p.ing` and `scripts/chr0108p.ing`, modeled on the scripts of the other party members. The app links them to your copies of the boss scripts. `scripts/party.ing` runs at the end of every map load, in a place the game leaves empty, and lets them join, step out or go home.
- **Body-Split.** `scripts/ai_chr0118p_e01.ing` tells Loewe's double what to do. The game can copy a party member like that, but never does it itself. `AniBtlShadowPlace` in `scripts/chr0118p.ing` puts the double next to him, because the craft's own scene only finds a spot in the arena of his boss fight. The double has its own rows of stats and in the list of characters, or it would have no picture in the turn order.
- **The story's Loewe.** One scene near the end uses his ID, and he wears other clothes there. The app gives that scene a copy of his original row (157).
- **Pictures** (`pictures/`). The menus crash if a party member has no picture. The app brings its own drawings. The `.svg` files are the originals, and the `.dds.zst` files are the same in the format of the game (BC7 with a DX10 header, packed with zstd).
- **Saves** (`save.go`). The app only reads them, to find the ones they are in.
- `main.go` serves the interface on a random localhost port, protected by a token that changes on every run, and opens it in an Edge or Chrome app window. `ui/` is plain HTML, CSS and JavaScript.

To work on it without opening a window, set `PLAYASLOEWE_NOOPEN=1` and open the address it prints. Set `PLAYASLOEWE_GAME` and `PLAYASLOEWE_SAVES` to use copies of the game and savedata folders. With the first one set, `go test` also builds from those game files.

## License

The code is under the [MIT License](LICENSE). The [compress](https://github.com/klauspost/compress) library, Go itself and the Alegreya fonts have their own licenses, in [ui/licenses.txt](ui/licenses.txt).

This is an unofficial fan tool, not affiliated with Nihon Falcom or the game's publishers. It contains no game files.
