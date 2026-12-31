package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
)

// The app only reads saves, to tell which of them have one of its people in the party. The game does
// not know them as party members without this mod, so such a save needs it.
//
// A save's user.dat is one zstd frame that unpacks to a fixed size (a file of exactly that size
// counts as unpacked already):
//
//	0x000000  u32 version, u32 always 2, u32 checksum of everything after it
//	0x00000C  the flags of the story, one bit each
//	0x04144C  4 parties of 392 bytes: u32 leader, u32 limit, 64 x u16 character ID, 64 x u32 flags
//	0x1022F0  100 character records of 664 bytes: u32 character ID, quartz at 556, gear at 604
const (
	payloadSize = 0x1F4008
	flagsAt     = 0xC
	asideAt     = 31200 // plus the ID: a flag that party.ing sets while a story member sits out
	partiesAt   = 0x4144C
	partySize   = 0x188
	recordsAt   = 0x1022F0
	recordSize  = 0x298
	quartzAt    = 556 // 6 x u32
	gearAt      = 604 // 10 x u32
)

var (
	errNotSave = errors.New("this save is damaged, or it comes from a version of the game this app doesn't know")
	slotName   = regexp.MustCompile(`^save\d{3}$`)
)

func unpack(b []byte) ([]byte, error) {
	p := b
	if len(b) != payloadSize {
		d, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(64<<20))
		if err != nil {
			return nil, err
		}
		defer d.Close()
		if p, err = d.DecodeAll(b, make([]byte, 0, payloadSize)); err != nil {
			return nil, errNotSave
		}
	}
	// The checksum is a CRC32 that starts from the number of bytes covered.
	if len(p) != payloadSize || le.Uint32(p[4:]) != 2 || le.Uint32(p[8:]) != ^crc32.Update(^uint32(len(p)-12), crc32.IEEETable, p[12:]) {
		return nil, errNotSave
	}
	return p, nil
}

// inParty reports whether he is in any of the four parties of a save.
func (who *person) inParty(p []byte) bool {
	for n := 0; n < 4; n++ {
		ids := p[partiesAt+n*partySize+8:]
		for i := 0; i < 64; i++ {
			if uint64(le.Uint16(ids[2*i:])) == who.id {
				return true
			}
		}
	}
	return false
}

// hasGear reports whether his record in a save holds gear or quartz of the player. His own sword
// doesn't count. The game knows nothing about it without this mod, and ignores it.
func (who *person) hasGear(p []byte) bool {
	r := p[recordsAt+int(who.slot)*recordSize:][:recordSize]
	if uint64(le.Uint32(r)) != who.id {
		return false
	}
	for i := 0; i < 6; i++ {
		if le.Uint32(r[quartzAt+4*i:]) != 0 {
			return true
		}
	}
	for i := 0; i < 10; i++ {
		if g := le.Uint32(r[gearAt+4*i:]); g != 0 && g != who.sword {
			return true
		}
	}
	return false
}

// someoneSitsOut reports whether the player set one of the game's own members aside. Without this mod
// that person can't fight until the story brings them back.
func someoneSitsOut(p []byte) bool {
	for id := 1; id < 8; id++ {
		if p[flagsAt+(asideAt+id)/8]>>((asideAt+id)%8)&1 != 0 {
			return true
		}
	}
	return false
}

type saveInfo struct {
	Slot  string   `json:"slot"`
	Title string   `json:"title"`
	Place string   `json:"place"`
	Time  string   `json:"time"`  // local time as the game shows it, 2006-01-02T15:04:05
	Stamp string   `json:"stamp"` // changes whenever the file does
	Party []string `json:"party"` // who is in the party
	Gear  []string `json:"gear"`  // who isn't, but still has some of the player's gear
	Aside bool     `json:"aside"` // a story member sits out
}

func tidy(s string) string { return strings.Join(strings.Fields(s), " ") }

func readInfo(dir string, i saveInfo, t time.Time) saveInfo {
	var d struct {
		Time            struct{ Year, Month, Day, Hour, Minute, Second int }
		Title, Subtitle string
	}
	if b, err := os.ReadFile(filepath.Join(dir, "detail.json")); err == nil && json.Unmarshal(bytes.TrimPrefix(b, []byte("\ufeff")), &d) == nil {
		if d.Time.Year > 0 {
			t = time.Date(d.Time.Year, time.Month(d.Time.Month), d.Time.Day, d.Time.Hour, d.Time.Minute, d.Time.Second, 0, time.Local)
		}
		i.Title, i.Place = tidy(d.Title), tidy(d.Subtitle)
	}
	i.Time = t.Format("2006-01-02T15:04:05")
	return i
}

// found is what the app knows about one version of a save file.
type found struct {
	stamp string
	info  *saveInfo // nil if nobody is in it
}

// savesWithPeople returns the saves someone is in, newest first, and how many could not be read.
func (a *app) savesWithPeople(dir string) (list []saveInfo, unread int, err error) {
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, err
	}
	if a.saves == nil {
		a.saves = map[string]found{}
	}
	for _, e := range es {
		file := filepath.Join(dir, e.Name(), "user.dat")
		st, err := os.Stat(file)
		if !slotName.MatchString(e.Name()) || err != nil {
			continue
		}
		stamp := fmt.Sprintf("%x-%x", st.ModTime().UnixNano(), st.Size())
		f := a.saves[file]
		if f.stamp != stamp {
			b, err := os.ReadFile(file)
			if err == nil {
				b, err = unpack(b)
			}
			if err != nil {
				unread++
				continue
			}
			f = found{stamp: stamp}
			i := saveInfo{Slot: e.Name(), Stamp: stamp, Party: []string{}, Gear: []string{}, Aside: someoneSitsOut(b)}
			for _, p := range people {
				if p.inParty(b) {
					i.Party = append(i.Party, p.key)
				} else if p.hasGear(b) {
					i.Gear = append(i.Gear, p.key)
				}
			}
			if len(i.Party)+len(i.Gear) > 0 || i.Aside {
				i = readInfo(filepath.Dir(file), i, st.ModTime())
				f.info = &i
			}
			a.saves[file] = f
		}
		if f.info != nil {
			list = append(list, *f.info)
		}
	}
	sort.SliceStable(list, func(x, y int) bool { return list[x].Time > list[y].Time })
	return list, unread, nil
}
