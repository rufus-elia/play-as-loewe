package main

import (
	"bytes"
	"math"
)

// The menus need three pictures of a face in one file, and one more for the turn order. The 2nd Chapter has them
// for the people from there. Trails beyond the Horizon has the same picture of the whole person and the same one
// for when someone talks, but its faces for the menus have other shapes. So the app cuts them out of the
// first, on the player's own PC.

// portraitArt says where the face is in the picture of the whole person. Someone who is only fought against has no
// such picture there, but a small one of the head, talks, and then all of them come from that.
type portraitArt struct {
	whole, talks string  // the pictures there
	icon         string  // what the pictures are called here
	x, y, r      float64 // a circle around the face
}

// art is a picture with colors from 0 to 1 that are already multiplied by alpha.
type art struct {
	w, h int
	px   [][4]float32
}

// openArt reads a picture packed as BC7, without smaller versions of itself behind it.
func openArt(b []byte) (*art, error) {
	const head = 148
	if len(b) < head || string(b[:4]) != "DDS " || string(b[84:88]) != "DX10" || le.Uint32(b[128:]) != 98 {
		return nil, errFormat
	}
	h, w := int(le.Uint32(b[12:])), int(le.Uint32(b[16:]))
	if w%4 != 0 || h%4 != 0 || w > 4096 || h > 4096 || len(b) < head+w*h {
		return nil, errFormat
	}
	a := &art{w, h, make([][4]float32, w*h)}
	for y := 0; y < h; y += 4 {
		for x := 0; x < w; x += 4 {
			for i, p := range unBC7(b[head+4*(y/4*w)+4*x:][:16]) {
				k := float32(p[3]) / 255
				a.px[(y+i/4)*w+x+i%4] = [4]float32{float32(p[0]) / 255 * k, float32(p[1]) / 255 * k, float32(p[2]) / 255 * k, k}
			}
		}
	}
	return a, nil
}

// at returns the color in the middle of four pixels.
func (a *art) at(x, y float64) (out [4]float64) {
	x, y = x-.5, y-.5
	i, j := int(math.Floor(x)), int(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	for k, w := range [4]float64{(1 - u) * (1 - v), u * (1 - v), (1 - u) * v, u * v} {
		if m, n := i+k&1, j+k>>1; m >= 0 && n >= 0 && m < a.w && n < a.h {
			for c, s := range a.px[n*a.w+m] {
				out[c] += w * float64(s)
			}
		}
	}
	return out
}

// draw puts a on top of what is there, k times as large, with its point (x, y) at (cx, cy), as far as
// inside says yes.
func (to *art) draw(a *art, k, x, y, cx, cy float64, inside func(x, y float64) bool) {
	to.paint(func(u, v float64) [4]float64 { return a.at(x+(u-cx)/k, y+(v-cy)/k) }, inside)
}

func (to *art) paint(color func(x, y float64) [4]float64, inside func(x, y float64) bool) {
	const n = 6 // looks at so many points in each direction for a pixel
	for j := range to.h {
		for i := range to.w {
			var sum [4]float64
			for s := range n * n {
				u, v := float64(i)+(float64(s%n)+.5)/n, float64(j)+(float64(s/n)+.5)/n
				if !inside(u, v) {
					continue
				}
				for c, w := range color(u, v) {
					sum[c] += w / (n * n)
				}
			}
			p := &to.px[j*to.w+i]
			for c := range p {
				p[c] = float32(sum[c]) + p[c]*float32(1-sum[3])
			}
		}
	}
}

// dds packs it like the pictures of the game.
func (a *art) dds() []byte {
	b := bytes.Clone([]byte("DDS "))
	for _, v := range []uint32{124, 0xA1007, uint32(a.h), uint32(a.w), uint32(a.w * a.h), 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		32, 4, 0x30315844, 0, 0, 0, 0, 0, 0x1000, 0, 0, 0, 0, 98, 3, 0, 1, 0} {
		b = le.AppendUint32(b, v)
	}
	for y := 0; y < a.h; y += 4 {
		for x := 0; x < a.w; x += 4 {
			var px [16][4]uint8
			for i := range px {
				p := a.px[(y+i/4)*a.w+x+i%4]
				if p[3] < .5/255 {
					continue
				}
				for c := range 3 {
					px[i][c] = uint8(min(255, p[c]/p[3]*255+.5))
				}
				px[i][3] = uint8(min(255, p[3]*255+.5))
			}
			b = append(b, toBC7(solid(px))...)
		}
	}
	return b
}

// solid gives pixels that can't be seen the color of the others, so that they don't spoil it.
func solid(px [16][4]uint8) [16][4]uint8 {
	var sum [3]int
	n := 0
	for _, p := range px {
		if p[3] > 0 {
			n++
			for c := range sum {
				sum[c] += int(p[c])
			}
		}
	}
	for i := range px {
		if n > 0 && px[i][3] == 0 {
			px[i] = [4]uint8{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), 0}
		}
	}
	return px
}

func newArt(w, h int) *art { return &art{w, h, make([][4]float32, w*h)} }

// round is a circle of this size, open at the top so that the hair can stand out of it.
func round(cx, cy, r, high float64) func(x, y float64) bool {
	return func(x, y float64) bool {
		x, y = x-cx, y-cy
		return x*x+y*y <= r*r || y <= 0 && x*x/((r+5)*(r+5))+y*y/(high*high) <= 1
	}
}

// faces makes the picture with three of them. The parts are where the menus of the 1st Chapter look for them:
// next to the HP, in shops, which has a ring around it, and a strip for lists.
func (p *portraitArt) faces(whole *art) *art {
	a := newArt(256, 256)
	ring := func(color [4]float64, r float64) {
		a.paint(func(x, y float64) [4]float64 { return color }, func(x, y float64) bool { return math.Hypot(x-69, y-71) <= r })
	}
	ring([4]float64{196. / 255, 190. / 255, 170. / 255, 1}, 50)
	ring([4]float64{88. / 255, 98. / 255, 104. / 255, 1}, 47)
	a.draw(whole, 47/p.r, p.x, p.y, 69, 71, round(69, 71, 47, 60))
	a.draw(whole, 37/p.r, p.x, p.y+p.r*.3, 184, 53, func(x, y float64) bool { return x >= 145 && x < 223 && y >= 34 && y < 72 })
	for y := 102; y < 256; y++ { // nothing else may be in this part
		clear(a.px[y*256+110:][:146])
	}
	a.draw(whole, 58/p.r, p.x, p.y, 178, 193, round(178, 193, 58, 87))
	return a
}

// turn makes the one for the turn order: a face from close up, in the left part.
func (p *portraitArt) turn(whole *art) *art {
	a := newArt(256, 128)
	a.draw(whole, 96/p.r, p.x-p.r*.04, p.y+p.r*.06, 100, 64, func(x, y float64) bool { return x >= 4 && x < 196 })
	return a
}

// add puts all of them into the mod.
func (p *portraitArt) add(files map[string][]byte, from *archive) error {
	const folder = "asset/dx11/image/"
	talks, err := from.read(folder + p.talks + ".dds")
	if err != nil {
		return err
	}
	a, err := openArt(talks)
	if err != nil || a.w != 256 || a.h != 256 {
		return errFormat
	}
	if p.whole != "" {
		whole, err := from.read(folder + p.whole + ".dds")
		if err != nil {
			return err
		}
		if a, err = openArt(whole); err != nil || a.w != 2048 || a.h != 2048 {
			return errFormat
		}
		files[folder+"st_"+p.icon+".dds"] = whole
	}
	for name, b := range map[string][]byte{"avf": talks, "fc_": p.faces(a).dds(), "at_": p.turn(a).dds()} {
		files[folder+name+p.icon+".dds"] = b
	}
	return nil
}
