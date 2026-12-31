package main

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"math"
	"slices"
	"strings"
)

// Models and animations are .mdl files:
//
//	"MDL ", u32 version, u32 size of all blocks except kind 4, then blocks of u32 kind, u32 size
//	and data, and -1 at the end
//	kind 0 materials, 1 meshes, 2 bones, 3 movement, 4 the shape itself, which comes last
//
// The 1st Chapter only knows version 4. Version 5, which is in the 2nd Chapter, has one more number
// per bone, and a new kind of movement (16) that shows and hides parts. Without both it is version 4.
// Some animations in Trails beyond the Horizon are of version 2, which looks the same to the 1st Chapter.

// reader takes values from the front of a block. After the first problem everything it returns is empty.
type reader struct {
	b   []byte
	at  int
	bad bool
}

func (r *reader) bytes(n int) []byte {
	if r.bad || n < 0 || r.at+n > len(r.b) {
		r.bad = true
		return nil
	}
	r.at += n
	return r.b[r.at-n : r.at]
}

func (r *reader) u32() uint32 {
	if b := r.bytes(4); b != nil {
		return le.Uint32(b)
	}
	return 0
}

// count reads how many things follow, each at least one byte.
func (r *reader) count() int {
	n := int(r.u32())
	if n > len(r.b)-r.at {
		r.bad = true
		return 0
	}
	return n
}

func (r *reader) text() string {
	if n := r.bytes(1); n != nil {
		return string(r.bytes(int(n[0])))
	}
	return ""
}

// keySize is the size of one moment of a movement, by its kind.
var keySize = map[uint32]int{9: 36, 10: 40, 11: 36, 12: 28, 13: 32, 16: 28}

// oldModel turns a model or animation of the 2nd Chapter into one for the 1st. shaders has the names
// of the ones the 1st Chapter comes with, for models that are drawn.
func oldModel(b []byte, shaders map[string]bool) ([]byte, error) {
	if len(b) < 12 || string(b[:4]) != "MDL " {
		return nil, errFormat
	}
	version := le.Uint32(b[4:])
	if version != 2 && version != 4 && version != 5 {
		return nil, errFormat
	}
	out := bytes.Clone(b[:12])
	le.PutUint32(out[4:], 4)
	all := reader{b: b, at: 12}
	first, oldFirst := 0, 0 // the size of everything before the shape
	for {
		kind := all.u32()
		if all.bad {
			return nil, errFormat
		}
		if kind == 0xFFFFFFFF {
			if all.at != len(b) || oldFirst != int(le.Uint32(b[8:])) {
				return nil, errFormat
			}
			le.PutUint32(out[8:], uint32(first))
			return le.AppendUint32(out, kind), nil
		}
		part := all.bytes(int(all.u32()))
		if all.bad {
			return nil, errFormat
		}
		if kind != 4 {
			oldFirst += 8 + len(part)
		}
		var err error
		switch {
		case kind == 0 && shaders != nil:
			part, err = oldMaterials(part, movingMaterials(b), shaders)
		case kind == 2 && version == 5:
			part, err = oldBones(part)
		case kind == 3 && version == 5:
			part, err = oldMovement(part)
		}
		if err != nil {
			return nil, err
		}
		if kind != 4 {
			first += 8 + len(part)
		}
		out = le.AppendUint32(le.AppendUint32(out, kind), uint32(len(part)))
		out = append(out, part...)
	}
}

func oldBones(b []byte) ([]byte, error) {
	r := reader{b: b}
	n := r.count()
	out := bytes.Clone(b[:min(4, len(b))])
	for range n {
		start := r.at
		r.text()
		r.bytes(8 + 68) // what it is, and where
		if r.bad {
			return nil, errFormat
		}
		out = append(out, b[start:r.at]...)
		r.u32() // the new number
		start = r.at
		r.bytes(4 * r.count())
		if r.bad {
			return nil, errFormat
		}
		out = append(out, b[start:r.at]...)
	}
	if r.bad || r.at != len(b) {
		return nil, errFormat
	}
	return out, nil
}

func oldMovement(b []byte) ([]byte, error) {
	r := reader{b: b}
	n, kept := r.count(), uint32(0)
	out := make([]byte, 4, len(b))
	for range n {
		start := r.at
		r.text()
		r.text()
		kind := r.u32()
		r.bytes(8)
		size, ok := keySize[kind]
		if !ok {
			return nil, errFormat
		}
		r.bytes(size * r.count())
		if r.bad {
			return nil, errFormat
		}
		if kind != 16 {
			out = append(out, b[start:r.at]...)
			kept++
		}
	}
	if r.bytes(8); r.bad || r.at != len(b) { // when it starts and ends
		return nil, errFormat
	}
	le.PutUint32(out, kept)
	return append(out, b[len(b)-8:]...), nil
}

// material is how a part of a model is drawn. The switches choose the shader: the game comes with one
// for each combination that its own models use, and has nothing to draw others with.
type material struct {
	name, shader, kind string

	pictures []string
	picture  [][]byte // the 20 bytes with each

	values   []value
	switches []option

	rest []byte
}

type value struct {
	name string
	kind uint32
	b    []byte
}

type option struct {
	name string
	v    int32
}

var valueSize = map[uint32]int{0: 4, 1: 4, 2: 8, 3: 12, 4: 4, 5: 8, 6: 12, 7: 16}

func readMaterials(b []byte) ([]material, error) {
	r := reader{b: b}
	var out []material
	for range r.count() {
		m := material{name: r.text(), shader: r.text(), kind: r.text()}
		for range r.count() {
			m.pictures = append(m.pictures, r.text())
			m.picture = append(m.picture, r.bytes(20))
		}
		for range r.count() {
			v := value{name: r.text(), kind: r.u32()}
			size, ok := valueSize[v.kind]
			if !ok {
				return nil, errFormat
			}
			v.b = r.bytes(size)
			m.values = append(m.values, v)
		}
		for range r.count() {
			m.switches = append(m.switches, option{r.text(), int32(r.u32())})
		}
		start := r.at
		r.bytes(r.count())
		r.bytes(r.count())
		r.bytes(20)
		if r.bad {
			return nil, errFormat
		}
		m.rest = b[start:r.at]
		out = append(out, m)
	}
	if r.bad || r.at != len(b) {
		return nil, errFormat
	}
	return out, nil
}

func writeMaterials(all []material) []byte {
	text := func(b []byte, s string) []byte { return append(append(b, byte(len(s))), s...) }
	b := le.AppendUint32(nil, uint32(len(all)))
	for _, m := range all {
		b = text(text(text(b, m.name), m.shader), m.kind)
		b = le.AppendUint32(b, uint32(len(m.pictures)))
		for i, p := range m.pictures {
			b = append(text(b, p), m.picture[i]...)
		}
		b = le.AppendUint32(b, uint32(len(m.values)))
		for _, v := range m.values {
			b = append(le.AppendUint32(text(b, v.name), v.kind), v.b...)
		}
		b = le.AppendUint32(b, uint32(len(m.switches)))
		for _, s := range m.switches {
			b = le.AppendUint32(text(b, s.name), uint32(s.v))
		}
		b = append(b, m.rest...)
	}
	return b
}

// shaderNames lists the shaders in an archive, without their folder and ending.
func shaderNames(a *archive) map[string]bool {
	out := map[string]bool{}
	for n := range a.files {
		n = n[strings.LastIndexByte(n, '/')+1:]
		out[strings.TrimSuffix(n, ".fxo")] = true
	}
	return out
}

// The game draws an effect's model as it is, see-through, and into shadows, each with a shader for the
// corners and one for the surface.
var passes = []string{"COMPILE_VS", "COMPILE_PS", "COMPILE_VSBUILD_TRANSPARENT", "COMPILE_PSBUILD_TRANSPARENT",
	"COMPILE_VSBUILD_SHADOW", "COMPILE_PSBUILD_SHADOW"}

// The same without shadows, for a model with bones that move it.
var movingPasses = []string{"COMPILE_VSBUILD_SKIN", "COMPILE_PS", "COMPILE_VSBUILD_SKINBUILD_TRANSPARENT", "COMPILE_PSBUILD_TRANSPARENT"}

// canDraw says if the game has every shader for a combination of switches. It finds them by a checksum
// of the switches in the order of their names.
func canDraw(shader string, switches []option, passes []string, shaders map[string]bool) bool {
	var key strings.Builder
	for _, s := range switches {
		key.WriteString(s.name)
		if s.v != -1 {
			fmt.Fprintf(&key, " %d", s.v)
		}
	}
	for _, p := range passes {
		k := p + key.String()
		// The game's checksum starts with the length, and doesn't flip the bits at the end.
		sum := ^crc32.Update(^uint32(len(k)), crc32.IEEETable, []byte(k))
		if !shaders[fmt.Sprintf("%s#%08x", shader, sum)] {
			return false
		}
	}
	return true
}

// What to change in the switches until the game can draw the material. Up to METAL, none of it changes
// the colours or the pictures: DISSOLVE isn't used by these effects. OUTLINE is a thin dark line,
// RAYMARCH_SHADOW and CHRLIGHT are finer light, and METAL is a stronger shine.
//
// The others are for S-Crafts. The rocks in Walter's lose the second picture that covers them in places.
// What had holes cut by its picture (ALPHATEST) becomes see-through there instead. The ones after that
// are for models whose shape is all an effect uses, so it only matters that the game can load them.
//
// The last one is for the giant of fire in Luciola's. It moves, which takes other shaders. It loses the
// outline and the colours that go over its pictures, and keeps the flames that run over it, their
// shine and the relief. The flames are grey, so they get a picture of this app in the right colour,
// and chr5122p.ing gives the giant itself some of the colour back.
var simpler = [][]option{
	{},
	{{"-SWITCH_DISSOLVE", 0}, {"-SWITCH_OUTLINE", 0}, {"-SWITCH_RAYMARCH_SHADOW", 0}, {"-SWITCH_CHRLIGHT", 0}, {"SWITCH_SHADOWRECEIVE", -1}, {"SPECULARMODE", 0}},
	{{"-SWITCH_DISSOLVE", 0}, {"-SWITCH_OUTLINE", 0}, {"-SWITCH_RAYMARCH_SHADOW", 0}, {"-SWITCH_CHRLIGHT", 0}, {"SWITCH_SHADOWRECEIVE", -1}, {"SPECULARMODE", 1}},
	{{"-SWITCH_DISSOLVE", 0}, {"-SWITCH_OUTLINE", 0}, {"-SWITCH_RAYMARCH_SHADOW", 0}, {"-SWITCH_CHRLIGHT", 0}, {"-SWITCH_METAL", 0}, {"SWITCH_SHADOWRECEIVE", -1}, {"SPECULARMODE", 1}},
	{{"-SWITCH_DIFFUSEMAP1", 0}, {"-SWITCH_DIFFUSEMAPCOLOR1", 0}, {"-SWITCH_HEIGHTMAPBLEND", 0}},
	{{"-SWITCH_ALPHATEST", 0}},
	{{"TEX1BLENDMODE", 0}},
	{{"-SWITCH_DIFFUSEMAP1", 0}, {"TEX1BLENDMODE", 0}},
	{{"-SWITCH_DIFFUSEMAPCOLOR1", 0}, {"-SWITCH_VERTEXCOLOR1", 0}, {"TEX1BLENDMODE", 0}},
	{{"-SWITCH_DIFFUSEMAP1", 0}, {"-SWITCH_DIFFUSEMAPCOLOR1", 0}, {"-SWITCH_NOLIGHT", 0}, {"-SWITCH_SHADOWRECEIVE", 0}, {"TEX1BLENDMODE", 0}},
	{{"-SWITCH_CHRLIGHT", 0}, {"-SWITCH_DIFFUSEMAP2", 0}, {"-SWITCH_DIFFUSEMAPCOLOR0", 0}, {"-SWITCH_DIFFUSEMAPCOLOR1", 0}, {"-SWITCH_DIFFUSEMAPCOLOR2", 0},
		{"-SWITCH_DUDVENABLE0", 0}, {"-SWITCH_DUDVENABLE1", 0}, {"-SWITCH_DUDVMAP", 0}, {"-SWITCH_EDGEBIAS_TEX0_ALPHA", 0}, {"-SWITCH_OUTLINE", 0}, {"TEX2BLENDMODE", 0}},
}

// The scythe of Renne only needs another kind of shine, and the glass of Bleublanc's mask has to take the shadows
// of others. Things people hold have a part of their own for shadows.
var simplerCloth = [][]option{
	{},
	{{"SPECULARMODE", 1}},
	{{"SWITCH_SHADOWRECEIVE", -1}},
}

// Parts of effects that bones move, such as the wings of the bats in a craft of Renne. The colour that goes
// over their picture is nearly black, so they get a black picture. The way of the giant of fire comes first.
// The last one is for something in Bleublanc's S-Craft. It loses the two pictures of light that run over it.
var simplerMoving = [][]option{
	{},
	simpler[len(simpler)-1],
	{{"-SWITCH_DIFFUSEMAPCOLOR0", 0}, {"-SWITCH_SHADOWRECEIVE", 0}},
	{{"-SWITCH_DIFFUSEMAP1", 0}, {"-SWITCH_DIFFUSEMAP2", 0}, {"-SWITCH_VERTEXCOLOR1", 0}, {"-SWITCH_RAYMARCH_SHADOW", 0}, {"TEX1BLENDMODE", 0}, {"TEX2BLENDMODE", 0}},
	// The next two are for the dragon in Yun's S-Craft. Its scales lose the shade that moves over them.
	{{"-SWITCH_DIFFUSEMAP1", 0}, {"-SWITCH_DIFFUSEMAPCOLOR1", 0}, {"-SWITCH_DUDVENABLE1", 0}, {"-SWITCH_DUDVMAP", 0}, {"TEX1BLENDMODE", 0}},
	// Its black flames have two pictures that cut moving holes into them, and keep one, see oneCut.
	{{"-SWITCH_DIFFUSEMAP2", 0}, {"-SWITCH_DIFFUSEMAPCOLOR0", 0}, {"-SWITCH_DOUBLESIDE", 0}, {"-SWITCH_DUDVENABLE0", 0}, {"-SWITCH_DUDVENABLE1", 0},
		{"-SWITCH_DUDVMAP", 0}, {"-SWITCH_SHADOWRECEIVE", 0}, {"-SWITCH_TOONMAP", 0}, {"SPECULARMODE", 0}, {"TEX2BLENDMODE", 0}},
}

// Shizuna's eyes glow in Spirit Unification. The 1st Chapter can't make that kind glow, but they keep their color.
var simplerEye = [][]option{
	{},
	{{"-SWITCH_GLOW", 0}},
}

const blackened = 2 // which of these makes white pictures black

const oneCutLeft = 5 // and which leaves only one picture that cuts holes

const cutOut = 5 // from this one on, the material becomes see-through, which takes fewer shaders

// recoloured are pictures that such a material can't give a colour to, and what replaces them there.
var recoloured = map[string]string{"efvi_z301": "ef_luciola_fire"}

// The same for faces and eyes. The 2nd Chapter lights them in its own way, and the 1st can't. Without
// the switch for that, they are drawn like all the faces in the 1st Chapter.
var simplerFace = [][]option{
	{},
	{{"-SWITCH_FACE_LIGHT_ADJUST", 0}},
	{{"-SWITCH_FACE_LIGHT_ADJUST", 0}, {"-SWITCH_EDGEBIAS_TEX0_ALPHA", 0}},
}

// Values that the materials of the 1st Chapter don't have. The one for faces goes with its switch, and
// the others are all off in these models.
var newValues = []string{"Switch_Water_Ripple_Source", "noOutputMrt_g", "Switch_Specular_Mask_By_Color0_B", "Switch_Face_Light_Adjust",
	"Switch_MultiPass_Tgt", "Switch_MultiPass_Src", "multiPassID_g", "multiPassAppearRatio_g", "multiPassAppearNoiseFreq_g"}

// oldMaterials changes the materials until the 1st Chapter can draw them. moving has those that a part with
// bones uses.
func oldMaterials(b []byte, moving map[int]bool, shaders map[string]bool) ([]byte, error) {
	all, err := readMaterials(b)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(writeMaterials(all), b) {
		return nil, errFormat
	}
	for i := range all {
		all[i].values = slices.DeleteFunc(all[i].values, func(v value) bool { return slices.Contains(newValues, v.name) })
	}
next:
	for i := range all {
		m, ways := &all[i], simpler
		face := slices.ContainsFunc(m.switches, func(o option) bool { return o.name == "SWITCH_FACE_LIGHT_ADJUST" })
		first := 0 // how many ways of its own come before the others
		switch {
		case face:
			ways = simplerFace
		case m.shader == "monster" && moving[i]:
			ways, first = append(slices.Clone(simplerMoving), simpler...), len(simplerMoving)
		case m.shader == "chr_cloth" && !moving[i]:
			ways, first = append(slices.Clone(simplerCloth), simpler[1:]...), len(simplerCloth)-1
		case m.shader == "chr_eye":
			ways, first = append(slices.Clone(simplerEye), simpler[1:]...), len(simplerEye)-1
		}
		for way, change := range ways {
			i := way
			bones, black := m.shader == "monster" && i < first, m.shader == "monster" && first > 0 && i == blackened
			i = max(0, i-first)
			need, moves := passes, bones || !face && i == len(simpler)-1
			switch {
			case moves:
				need = movingPasses
			case i == 0 || i >= cutOut || face:
				need = passes[:4] // flat shapes don't throw shadows in either game, and people have a part of their own for theirs
			}
			s := slices.Clone(m.switches)
			for _, c := range change {
				name, off := strings.CutPrefix(c.name, "-")
				s = slices.DeleteFunc(s, func(o option) bool { return o.name == name })
				if !off {
					s = append(s, option{name, c.v})
				}
			}
			slices.SortFunc(s, func(a, b option) int { return strings.Compare(a.name, b.name) })
			if canDraw(m.shader, s, need, shaders) {
				m.set(s)
				if moves {
					if bones && way == oneCutLeft {
						m.oneCut()
					}
					for k, p := range m.pictures {
						if recoloured[p] != "" {
							m.pictures[k] = recoloured[p]
						}
						if black && p == "chr_white" {
							m.pictures[k] = "chr_black"
						}
					}
				} else if i >= cutOut {
					m.seeThrough()
				}
				continue next
			}
		}
		return nil, fmt.Errorf("no shader for %s", m.name)
	}
	return writeMaterials(all), nil
}

// set changes the switches, and the values that say the same.
func (m *material) set(s []option) {
	on := func(all []option, name string) bool {
		return slices.ContainsFunc(all, func(o option) bool { return strings.EqualFold(o.name, name) })
	}
	for i, v := range m.values {
		if v.kind != 0 || !strings.HasPrefix(v.name, "Switch_") || on(m.switches, v.name) == on(s, v.name) {
			continue
		}
		m.values[i].b = make([]byte, 4)
		if on(s, v.name) {
			m.values[i].b[0] = 1
		}
	}
	m.switches = s
}

// oneCut is for flames with two pictures that cut holes into them, of which the 1st Chapter only draws the
// first. The second one cuts most of them, so it takes the place of the first, with its movement. What gave
// the flames their colour is gone too, so they shine as much less.
func (m *material) oneCut() {
	at := func(name string) int { return slices.IndexFunc(m.values, func(v value) bool { return v.name == name }) }
	first, second := -1, -1
	for i, p := range m.picture {
		switch le.Uint32(p) { // what it is for
		case 1:
			first = i
		case 2:
			second = i
		}
	}
	to, from, shine, colour := at("uvScroll1_g"), at("uvScroll2_g"), at("emissive_g"), at("diffuseMapColor0_g")
	if first < 0 || second < 0 || to < 0 || from < 0 || shine < 0 || colour < 0 || len(m.values[shine].b) != 4 || len(m.values[colour].b) != 12 {
		return
	}
	m.pictures[first], m.pictures[second] = m.pictures[second], m.pictures[first]
	m.values[to].b = m.values[from].b
	number := func(b []byte) float32 { return math.Float32frombits(le.Uint32(b)) }
	m.values[shine].b = le.AppendUint32(nil, math.Float32bits(number(m.values[shine].b)*number(m.values[colour].b)))
}

// seeThrough lets what is behind the material shine through where its picture is see-through. It
// doesn't throw a shadow then.
func (m *material) seeThrough() {
	const (
		blend, how  = 20, 12 // from the end of what follows the switches
		shadow, cut = 1, 8
	)
	m.rest = bytes.Clone(m.rest)
	if b := m.rest[len(m.rest)-blend:]; le.Uint32(b) == 0 { // 2 adds its light to what is behind
		le.PutUint32(b, 1)
	}
	b := m.rest[len(m.rest)-how:]
	le.PutUint32(b, le.Uint32(b)&^(shadow|cut))
}

// movingMaterials lists the materials of the parts of a model that have bones, by their number. Every part has
// a name, its size, how many pieces it is made of, for each its material and two more numbers, and its bones.
func movingMaterials(b []byte) map[int]bool {
	out := map[int]bool{}
	all := reader{b: b, at: 12}
	for {
		kind := all.u32()
		if all.bad || kind == 0xFFFFFFFF {
			return out
		}
		r := reader{b: all.bytes(int(all.u32()))}
		if kind != 1 {
			continue
		}
		for range r.count() {
			r.text()
			part := reader{b: r.bytes(int(r.u32()))}
			var used []int
			for range part.count() {
				used = append(used, int(part.u32()))
				part.bytes(8)
			}
			if part.u32() > 0 && !part.bad {
				for _, m := range used {
					out[m] = true
				}
			}
			r.bytes(int(r.u32()))
		}
		return out
	}
}

// modelPictures lists the pictures that a model is painted with.
func modelPictures(b []byte) []string {
	var out []string
	r := reader{b: b, at: 12}
	for !r.bad && r.at < len(b)-4 {
		kind := r.u32()
		if part := r.bytes(int(r.u32())); kind == 0 {
			all, _ := readMaterials(part)
			for _, m := range all {
				out = append(out, m.pictures...)
			}
		}
	}
	return out
}

// renamePictures gives the pictures that a model uses other names.
func renamePictures(b []byte, renamed func(string) string) []byte {
	out, first := slices.Clone(b[:12]), 0 // the size of everything before the shape
	r := reader{b: b, at: 12}
	for !r.bad && r.at < len(b)-4 {
		kind := r.u32()
		part := r.bytes(int(r.u32()))
		if kind == 0 {
			if all, err := readMaterials(part); err == nil {
				for _, m := range all {
					for i, n := range m.pictures {
						m.pictures[i] = renamed(n)
					}
				}
				part = writeMaterials(all)
			}
		}
		if kind != 4 {
			first += 8 + len(part)
		}
		out = le.AppendUint32(le.AppendUint32(out, kind), uint32(len(part)))
		out = append(out, part...)
	}
	le.PutUint32(out[8:], uint32(first))
	return append(out, b[r.at:]...)
}

// oldFaces makes the picture that has the three faces for the menus. In the 2nd Chapter it is twice as wide,
// with a wider strip in a corner of its own, and the 1st looks for the small one of the followers next to
// the first face. Such pictures are made of squares of 4 by 4 pixels, so whole squares can move. If there
// is a frame, only the face in the round frame comes from b, and the rest from that drawing.
func oldFaces(b []byte, frame string) ([]byte, error) {
	const (
		head = 148 // up to the pixels
		size = 16  // of a square
		wide = 64  // squares in a row, here
	)
	if len(b) != head+2*wide*wide*size || le.Uint32(b[12:]) != 4*wide || le.Uint32(b[16:]) != 2*4*wide || le.Uint32(b[128:]) != 98 {
		return nil, errUnknownSequel
	}
	var out []byte
	parts := [][6]int{{112, 104, 112, 104, 144, 152}} // from x, y to x, y, and how much
	if frame != "" {
		out = picture(frame)
		if len(out) != head+wide*wide*size {
			return nil, errFormat
		}
	} else {
		out = bytes.Clone(b[:head+wide*wide*size])
		le.PutUint32(out[16:], 4*wide)
		le.PutUint32(out[20:], wide*wide*size)
		empty := make([]byte, size)
		empty[0] = 1 << 6 // the kind of square that has one colour and a see-through value, all 0
		for i := head; i < len(out); i += size {
			copy(out[i:], empty)
		}
		parts = append(parts, [6]int{0, 0, 0, 0, 136, 132}, [6]int{8, 208, 144, 32, 84, 44})
	}
	for _, p := range parts {
		for y := 0; y < p[5]; y += 4 {
			from, to := (p[1]+y)/4*2*wide+p[0]/4, (p[3]+y)/4*wide+p[2]/4
			copy(out[head+to*size:][:p[4]/4*size], b[head+from*size:])
		}
	}
	return out, nil
}
