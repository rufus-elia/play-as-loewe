package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"
	"github.com/pion/opus"
	"github.com/pion/opus/pkg/oggreader"
)

// Shizuna comes from Trails beyond the Horizon, a newer game on nearly the same engine. This file reads
// the player's own copy of it and makes it look like the archives of the 2nd Chapter, so that sequel.go
// can treat both in the same way:
//
//	archives   .p3a in place of .pac, with every file packed
//	effects    text (JSON) in place of the packed kind the 1st Chapter reads. The settings are the same
//	voices     Opus in place of WAV
//	languages  Japanese and English. The other languages get the English texts
//
// Models, animations and pictures are the same kind of files.

const horizonFolder = "The Legend of Heroes Trails beyond the Horizon"

var (
	errNoHorizon      = errors.New("Trails beyond the Horizon was not found on this PC")
	errUnknownHorizon = errors.New("this version of Trails beyond the Horizon is different from the one this app was made for")
)

// inHorizon says which game a problem is in, like inSequel.
func inHorizon(err error) error {
	if err == nil || errors.Is(err, errUnknownHorizon) || errors.Is(err, fs.ErrPermission) || isLocked(err) {
		return err
	}
	return fmt.Errorf("%w (%v)", errUnknownHorizon, err)
}

// horizonFiles are its archives that the app needs.
var horizonFiles = []string{"asset_common_model", "asset_common_model_info", "asset_image", "vfx", "script", "script_eng", "voice", "voice_eng"}

// horizonDirOf returns the folder with its archives, if this is one.
func horizonDirOf(p string) string {
	if p == "" {
		return ""
	}
	for _, n := range horizonFiles {
		if !exists(filepath.Join(p, n+".p3a")) {
			return ""
		}
	}
	return p
}

// horizon is an open copy of the game.
type horizon struct {
	files map[string]packed
	done  []func()
}

// packed is one file in a .p3a:
//
//	"PH3ARCV\0", u32, u32, u64 number of files, ..., at 40 u32 more header, u32 size of an entry
//	entries: name (256 bytes), u64 how it is packed, u64 packed size, u64 size, u64 where, ...
//	"P3ADICT\0", u64 size, a dictionary for the files of kind 3
type packed struct {
	f              io.ReaderAt
	kind, in, size uint64
	at             int64
	dict           *[]byte
}

func openHorizon(dir string) (*horizon, error) {
	h := &horizon{files: map[string]packed{}}
	for _, n := range horizonFiles {
		f, err := os.Open(filepath.Join(dir, n+".p3a"))
		if err != nil {
			h.close()
			return nil, err
		}
		h.done = append(h.done, func() { f.Close() })
		if err := h.add(f); err != nil {
			h.close()
			return nil, err
		}
	}
	return h, nil
}

func (h *horizon) close() {
	for _, d := range h.done {
		d()
	}
}

func (h *horizon) add(f io.ReaderAt) error {
	head := make([]byte, 48)
	if _, err := f.ReadAt(head, 0); err != nil || string(head[:8]) != "PH3ARCV\x00" {
		return errUnknownHorizon
	}
	n, more, each := le.Uint64(head[16:]), le.Uint32(head[40:]), le.Uint32(head[44:])
	if n > 1<<20 || more > 1<<16 || each < 288 || each > 1<<12 {
		return errUnknownHorizon
	}
	list := make([]byte, n*uint64(each))
	if _, err := f.ReadAt(list, 32+int64(more)); err != nil {
		return errUnknownHorizon
	}
	var dict []byte
	end := 32 + int64(more) + int64(len(list))
	if _, err := f.ReadAt(head[:16], end); err == nil && string(head[:7]) == "P3ADICT" {
		size := le.Uint64(head[8:])
		if size > 1<<24 {
			return errUnknownHorizon
		}
		dict = make([]byte, size)
		if _, err := f.ReadAt(dict, end+16); err != nil {
			return errUnknownHorizon
		}
	}
	for i := range n {
		e := list[i*uint64(each):][:each]
		name := cstr(e[:256], 0)
		if name == "" {
			return errUnknownHorizon
		}
		h.files[name] = packed{f, le.Uint64(e[256:]), le.Uint64(e[264:]), le.Uint64(e[272:]), int64(le.Uint64(e[280:])), &dict}
	}
	return nil
}

func (h *horizon) read(name string) ([]byte, error) {
	p, ok := h.files[name]
	if !ok || p.in > maxFile || p.size > maxFile {
		return nil, errUnknownHorizon
	}
	b := make([]byte, p.in)
	if _, err := p.f.ReadAt(b, p.at); err != nil {
		return nil, errUnknownHorizon
	}
	switch p.kind {
	case 0:
	case 1:
		out, ok := unBlock(make([]byte, 0, p.size), b, 0)
		if !ok {
			return nil, errUnknownHorizon
		}
		b = out
	case 2, 3:
		opts := []zstd.DOption{zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxFile)}
		if p.kind == 3 {
			opts = append(opts, zstd.WithDecoderDicts(*p.dict))
		}
		d, err := zstd.NewReader(nil, opts...)
		if err != nil {
			return nil, errUnknownHorizon
		}
		defer d.Close()
		if b, err = d.DecodeAll(b, make([]byte, 0, p.size)); err != nil {
			return nil, errUnknownHorizon
		}
	default:
		return nil, errUnknownHorizon
	}
	if uint64(len(b)) != p.size {
		return nil, errUnknownHorizon
	}
	return b, nil
}

// as returns its files as if they were in an archive of the 2nd Chapter, by the name without ".pac".
func (h *horizon) as(archiveName string) *archive {
	a := &archive{close: func() {}, files: map[string][2]uint64{}}
	theirs := func(name string) string { return name }
	change := func(b []byte) ([]byte, error) { return b, nil }
	from, folder, ending := "", archiveName+"/", ""
	base, lang, _ := strings.Cut(archiveName, "_")
	switch {
	case archiveName == "asset_common_model":
		from, folder = "asset/common/model/", "asset/common/model/"
	case archiveName == "asset_common_model_info":
		from, folder, change = "asset/common/model_info/", "asset/common/model_info/", packJSON
	case archiveName == "image":
		from, folder = "asset/dx11/image/", "asset/dx11/image/"
	case archiveName == "vfx":
		from, change = "vfx/", packJSON
	case base == "voice":
		from, folder, ending, change = "voice/opus/", archiveName+"/wav/", ".opus", opusToWAV
		if lang != "" {
			from = "voice_eng/opus/"
		}
	default: // scripts and tables
		from = base + "/"
		if lang != "" {
			from = base + "_eng/"
		}
	}
	theirs = func(name string) string {
		n, ok := strings.CutPrefix(name, folder)
		if !ok {
			return ""
		}
		if ending != "" {
			n = strings.TrimSuffix(n, ".wav") + ending
		}
		return from + n
	}
	for n, p := range h.files {
		if rest, ok := strings.CutPrefix(n, from); ok {
			if ending != "" {
				rest = strings.TrimSuffix(rest, ending) + ".wav"
			}
			a.files[folder+rest] = [2]uint64{p.size, 0}
		}
	}
	a.load = func(name string) ([]byte, error) {
		b, err := h.read(theirs(name))
		if err != nil {
			return nil, err
		}
		return change(b)
	}
	return a
}

// packJSON turns text into the kind of JSON the 1st Chapter reads:
//
//	"JSON", u32 0, u64 where the outermost value is
//	names: u32 hash, text, 0
//	values: u8 kind, u32 where its name is, and the value: 2 text, 3 f64, 6 one byte for yes or no,
//	4 object and 5 list with u32 how many and u32 where each is. The values in a list have no name, and 16
//	is added to the kind. The ones in an object are in the order of the hashes, or the game doesn't find them.
func packJSON(b []byte) ([]byte, error) {
	if bytes.HasPrefix(b, []byte("JSON")) {
		return b, nil
	}
	var all any
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\ufeff")), &all); err != nil {
		return nil, errUnknownHorizon
	}
	out := make([]byte, 16)
	copy(out, "JSON")
	names := map[string]uint32{}
	name := func(n string) {
		if _, there := names[n]; !there {
			names[n] = uint32(len(out))
			out = append(append(le.AppendUint32(out, nameHash(n)), n...), 0)
		}
	}
	sorted := func(o map[string]any) []string {
		keys := make([]string, 0, len(o))
		for k := range o {
			keys = append(keys, k)
		}
		slices.SortFunc(keys, func(a, b string) int { return int(int64(nameHash(a)) - int64(nameHash(b))) })
		return keys
	}
	var collect func(v any)
	collect = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for _, k := range sorted(v) {
				name(k)
				collect(v[k])
			}
		case []any:
			for _, x := range v {
				collect(x)
			}
		}
	}
	name("")
	collect(all)
	var write func(n string, named bool, v any) uint32
	write = func(n string, named bool, v any) uint32 {
		var inside []uint32
		kind := byte(0)
		switch v := v.(type) {
		case map[string]any:
			kind = 4
			for _, k := range sorted(v) {
				inside = append(inside, write(k, true, v[k]))
			}
		case []any:
			kind = 5
			for _, x := range v {
				inside = append(inside, write("", false, x))
			}
		case string:
			kind = 2
		case float64:
			kind = 3
		case bool:
			kind = 6
		}
		at := uint32(len(out))
		if named {
			out = le.AppendUint32(append(out, kind), names[n])
		} else {
			out = append(out, kind|16)
		}
		switch v := v.(type) {
		case string:
			out = append(append(out, v...), 0)
		case float64:
			out = le.AppendUint64(out, math.Float64bits(v))
		case bool:
			if v {
				out = append(out, 1)
			} else {
				out = append(out, 0)
			}
		case map[string]any, []any:
			out = le.AppendUint32(out, uint32(len(inside)))
			for _, i := range inside {
				out = le.AppendUint32(out, i)
			}
		}
		return at
	}
	root := write("", true, all)
	le.PutUint64(out[8:], uint64(root))
	return out, nil
}

// inJSON is a value in packed JSON: where it is, and if it has a name.
type inJSON struct {
	b     []byte
	at    int
	named bool
}

// kind returns what it is, its name, and where its value starts, or kind 0 if it can't be read.
func (v inJSON) kind() (byte, string, int) {
	at := v.at + 1
	if v.named {
		at += 4
	}
	if v.at < 0 || at+8 > len(v.b) {
		return 0, "", 0
	}
	name := ""
	if v.named {
		name = cstr(v.b, uint64(le.Uint32(v.b[v.at+1:]))+4)
	}
	return v.b[v.at] & 15, name, at
}

// inside returns the values in an object or a list.
func (v inJSON) inside() []inJSON {
	kind, _, at := v.kind()
	if kind != 4 && kind != 5 {
		return nil
	}
	n := int(le.Uint32(v.b[at:]))
	if n > (len(v.b)-at-4)/4 {
		return nil
	}
	out := make([]inJSON, n)
	for i := range out {
		out[i] = inJSON{v.b, int(le.Uint32(v.b[at+4+4*i:])), kind == 4}
	}
	return out
}

// get returns the value with this name in an object.
func (v inJSON) get(name string) inJSON {
	for _, x := range v.inside() {
		if _, n, _ := x.kind(); n == name {
			return x
		}
	}
	return inJSON{v.b, -1, false}
}

func (v inJSON) text() string {
	if kind, _, at := v.kind(); kind == 2 {
		return cstr(v.b, uint64(at))
	}
	return ""
}

// thinnest is how small a mark on the ground gets at least, in meters.
const thinnest = 0.001

// solidMarks keeps the marks that an effect puts on the ground from having no size at all, not even for one
// frame. The game divides by it. What isn't a number then spreads over the picture as a black box. The effects
// of the 1st Chapter never do that, but those of the other games do.
func solidMarks(b []byte) ([]byte, error) {
	if len(b) < 16 || !bytes.HasPrefix(b, []byte("JSON")) {
		return nil, errFormat
	}
	b = bytes.Clone(b)
	root := inJSON{b, int(le.Uint64(b[8:])), true}
	for _, part := range root.get("VFX").get("Emitter").inside() {
		modules := part.get("Module").inside()
		if !slices.ContainsFunc(modules, func(m inJSON) bool { return strings.HasPrefix(m.get("type").text(), "Decal") }) {
			continue
		}
		for _, m := range modules {
			if m.get("type").text() != "Animation" {
				continue
			}
			keys := m.get("scale").get("Keys").inside()
			for axis := range 3 {
				var places []int
				sign := 1.0
				for _, k := range keys {
					size := k.get("value").inside()
					if len(size) != 3 {
						return nil, errFormat
					}
					kind, _, at := size[axis].kind()
					if kind != 3 {
						return nil, errFormat
					}
					places = append(places, at)
					if math.Float64frombits(le.Uint64(b[at:])) < 0 {
						sign = -1
					}
				}
				if axis == 1 { // the height. It is the same up and down, so it doesn't have to go through nothing
					sign = 1
				}
				for _, at := range places {
					v := math.Float64frombits(le.Uint64(b[at:]))
					if axis == 1 {
						v = math.Abs(v)
					}
					if math.Abs(v) < thinnest {
						v = thinnest * sign
					}
					le.PutUint64(b[at:], math.Float64bits(v))
				}
			}
		}
	}
	return b, nil
}

// clearPart takes a setting to nothing in the parts of an effect with this name: a number is 0, and a color
// can't be seen. Taking the parts out would change the numbers by which the others call each other.
func clearPart(b []byte, l layer) ([]byte, error) {
	if len(b) < 16 || !bytes.HasPrefix(b, []byte("JSON")) {
		return nil, errFormat
	}
	b = bytes.Clone(b)
	found := false
	zero := func(v inJSON) bool {
		kind, _, at := v.kind()
		if kind == 3 {
			le.PutUint64(b[at:], 0)
			found = true
		}
		return kind == 3
	}
	root := inJSON{b, int(le.Uint64(b[8:])), true}
	for _, part := range root.get("VFX").get("Emitter").inside() {
		if part.get("name").text() != l.part {
			continue
		}
		for _, m := range part.get("Module").inside() {
			setting := m.get(l.setting)
			if zero(setting) {
				continue
			}
			for _, key := range setting.get("Keys").inside() {
				if rgba := key.get("value").inside(); len(rgba) != 4 || !zero(rgba[3]) {
					return nil, errFormat
				}
			}
		}
	}
	if !found {
		return nil, errFormat
	}
	return b, nil
}

// opusToWAV turns a voice line into the kind of file the 1st Chapter plays: 16 bits, 48,000 a second.
func opusToWAV(b []byte) ([]byte, error) {
	r, head, err := oggreader.NewWith(bytes.NewReader(b))
	if err != nil || head.Channels < 1 || head.Channels > 2 {
		return nil, errUnknownHorizon
	}
	channels := int(head.Channels)
	d, err := opus.NewDecoderWithOutput(48000, channels)
	if err != nil {
		return nil, errUnknownHorizon
	}
	var sound []byte
	part := make([]int16, 5760*channels)
	long := uint64(0)
	for {
		p, page, err := r.ParseNextPacket()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, errUnknownHorizon
		}
		if bytes.HasPrefix(p, []byte("OpusTags")) || len(p) == 0 {
			continue
		}
		n, err := d.DecodeToInt16(p, part)
		if err != nil {
			return nil, errUnknownHorizon
		}
		for _, v := range part[:n*channels] {
			sound = binary.LittleEndian.AppendUint16(sound, uint16(v))
		}
		long = page.GranulePosition
	}
	if long < uint64(len(sound)/2/channels) { // the last page says how long the line really is
		sound = sound[:int(long)*2*channels]
	}
	if skip := int(head.PreSkip) * 2 * channels; skip < len(sound) { // what the coder needs to get going
		sound = sound[skip:]
	}
	if len(sound) == 0 {
		return nil, errUnknownHorizon
	}
	w := append([]byte("RIFF"), 0, 0, 0, 0)
	w = append(w, "WAVEfmt "...)
	for _, v := range []any{uint32(16), uint16(1), uint16(channels), uint32(48000), uint32(96000 * channels), uint16(2 * channels), uint16(16)} {
		w, _ = binary.Append(w, le, v)
	}
	w = le.AppendUint32(append(w, "data"...), uint32(len(sound)))
	w = append(w, sound...)
	le.PutUint32(w[4:], uint32(len(w)-8))
	return w, nil
}

// craftTable returns the names of crafts from the table of crafts, by number.
func craftTable(from *archive, dir string) (map[string]string, error) {
	b, err := from.read(dir + "t_skill.tbl")
	if err != nil {
		return nil, inHorizon(err)
	}
	t, err := openTable(b)
	if err != nil {
		return nil, inHorizon(err)
	}
	rows, err := t.rows("SkillParam", 176)
	if err != nil {
		return nil, inHorizon(err)
	}
	names := map[string]string{}
	for _, r := range rows {
		if le.Uint16(r[2:]) == shizunaThere {
			names[strconv.Itoa(int(le.Uint16(r)))] = t.at(r, 152)
		}
	}
	return names, nil
}

const shizunaThere = 12 // her ID in that game
