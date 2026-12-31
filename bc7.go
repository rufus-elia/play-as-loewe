package main

import (
	"encoding/binary"
	"math/bits"
)

// The pictures in these games are packed as BC7: every square of 4 by 4 pixels is 16 bytes. The app has to
// open one of them to cut Shizuna's faces for the menus out of it. This reads all kinds of such squares, and
// writes the simplest one, which is good enough for small faces.

// Which part of a square each pixel belongs to, if it has two or three parts with colors of their own.
// A letter is the same as a number, and the first pixel of that part, which has one bit less.
var bc7Parts = [2]string{
	"" +
		"a01100110011001b a00100010001000b a11101110111011b a00100110011011b a00000010001001b a01101110111111b a00100110111111b a00000010011011b " +
		"a00000000001001b a01101111111111b a00000010111111b a00000000001011b a00101111111111b a00000001111111b a00011111111111b a00000000000111b " +
		"a00010001110111b a1b1000100000000 a0000000b0001110 a1b1001100010000 a0b1000100000000 a0001000b1001110 a0000000b0001100 a11100110011000b " +
		"a0b1000100010000 a0001000b0001100 a1b0011001100110 a0b1011001101100 a0010111b1101000 a0001111b1110000 a1b1000110001110 a0b1100110011100 " +
		"a10101010101010b a00011110000111b a10110b001011010 a0110011b1001100 a0b1110000111100 a1010101b0101010 a11010010110100b a10110101010010b " +
		"a1b1001111001110 a0010011b1001000 a0b1001001001100 a0b1101111011100 a1b0100110010110 a01111001100001b a11001101001100b a00001b001100000 " +
		"a10011b001000000 a0b0011100100000 a00000b001110010 a0000100b1100100 a11011001001001b a01101101100100b a1b0001110011100 a0b1100111000110 " +
		"a11011001100100b a11000110011100b a11111101000000b a00110001110011b a00011110011001b a0b1001111110000 a0b0001011101110 a10001000111011b ",
	"" +
		"a01b00110221222c a00b0011c2112221 a0002001c211221b a22c00220011011b a0000000b122112c a01b00110022002c a02c00221111111b a0110011c211221b " +
		"a0000000b111222c a0001111b111222c a00011b12222222c a01200b20012001c a11201b20112011c a1220b220122012c a01b01121122122c a01b2001c2002220 " +
		"a00b00110112112c a11b0011c0012200 a0001122b122112c a02c00220022111b a11b01110222022c a00b0001c2212221 a00000b10122012c a0001100c2b02210 " +
		"a12c0b2200110000 a0120012b122222c a11012c1b2210110 a00001b012c11221 a0221102b102002c a1100b102002222c a011012201c2001b a0002000c211222b " +
		"a0000002b122122c a22c00220012001b a01b00120022022c a1200b2001c00120 a00011b122c20000 a1201201c0b20120 a1202012bc010120 a011220011c2001b " +
		"a01111c22200001b a10b01012222222c a0000000c121212b a0221b220022112c a02c00110022001b a22012c10220122b a10122c22222010b a0002121c121212b " +
		"a10b01010101222c a22c01110222011b a0021b120002111c a0002b122112211c a2220b110111022c a0021112b112000c a1100b100110222c a000000021b2211c " +
		"a1100b102222222c a022001100b1002c a0221122b122002c a000000000002b1c a00c00010002000b a22212220222b22c a10b22222222222c a11b2011c2012220 ",
}

// bc7Modes are the kinds of squares: parts, bits for the choice of parts, for the rotation, for swapping the two
// kinds of steps, for a color, for alpha, extra bits (1 for each color, 2 for both of a part), and bits for a step.
var bc7Modes = [8]struct{ parts, choice, turn, swap, color, alpha, extra, step, step2 int }{
	{3, 4, 0, 0, 4, 0, 1, 3, 0}, {2, 6, 0, 0, 6, 0, 2, 3, 0}, {3, 6, 0, 0, 5, 0, 0, 2, 0}, {2, 6, 0, 0, 7, 0, 1, 2, 0},
	{1, 0, 2, 1, 5, 6, 0, 2, 3}, {1, 0, 2, 0, 7, 8, 0, 2, 2}, {1, 0, 0, 0, 7, 7, 1, 4, 0}, {2, 6, 0, 0, 5, 5, 1, 2, 0},
}

var bc7Steps = map[int][]int{2: {0, 21, 43, 64}, 3: {0, 9, 18, 27, 37, 46, 55, 64}, 4: {0, 4, 9, 13, 17, 21, 26, 30, 34, 38, 43, 47, 51, 55, 60, 64}}

// unBC7 reads one square: 16 pixels of red, green, blue and alpha.
func unBC7(b []byte) (out [16][4]uint8) {
	low, high, at := binary.LittleEndian.Uint64(b), binary.LittleEndian.Uint64(b[8:]), 0
	take := func(n int) int {
		v := uint64(0)
		switch {
		case at >= 64:
			v = high >> (at - 64)
		case at+n <= 64:
			v = low >> at
		default:
			v = low>>at | high<<(64-at)
		}
		at += n
		return int(v & (1<<n - 1))
	}
	kind := bits.TrailingZeros8(b[0])
	if kind > 7 {
		return
	}
	at = kind + 1
	m := bc7Modes[kind]
	choice, turn, swap := take(m.choice), take(m.turn), take(m.swap)
	var ends [6][4]int
	for c := range 4 {
		n := m.color
		if c == 3 {
			n = m.alpha
		}
		for e := range 2 * m.parts {
			ends[e][c] = take(n)
		}
	}
	extra := [6]int{}
	switch m.extra {
	case 1:
		for e := range 2 * m.parts {
			extra[e] = take(1)
		}
	case 2:
		for p := range m.parts {
			extra[2*p] = take(1)
			extra[2*p+1] = extra[2*p]
		}
	}
	for e := range 2 * m.parts {
		for c := range 4 {
			n := m.color
			if c == 3 {
				n = m.alpha
			}
			if n == 0 {
				ends[e][c] = 255
				continue
			}
			v := ends[e][c]
			if m.extra > 0 {
				v, n = v<<1|extra[e], n+1
			}
			v <<= 8 - n
			ends[e][c] = v | v>>n
		}
	}
	var part [16]int
	var first [16]bool
	first[0] = true
	if m.parts > 1 {
		for i := range 16 {
			v := bc7Parts[m.parts-2][17*choice+i]
			if v >= 'a' {
				part[i], first[i] = int(v-'a'), true
			} else {
				part[i] = int(v - '0')
			}
		}
	}
	var steps, steps2 [16]int
	for i := range 16 {
		n := m.step
		if first[i] {
			n--
		}
		steps[i] = bc7Steps[m.step][take(n)]
	}
	steps2 = steps
	if m.step2 > 0 {
		for i := range 16 {
			n := m.step2
			if i == 0 {
				n--
			}
			steps2[i] = bc7Steps[m.step2][take(n)]
		}
	}
	if swap == 1 {
		steps, steps2 = steps2, steps
	}
	for i := range 16 {
		a, b := ends[2*part[i]], ends[2*part[i]+1]
		for c := range 4 {
			s := steps[i]
			if c == 3 {
				s = steps2[i]
			}
			out[i][c] = uint8((a[c]*(64-s) + b[c]*s + 32) >> 6)
		}
		if turn > 0 {
			out[i][3], out[i][turn-1] = out[i][turn-1], out[i][3]
		}
	}
	return out
}

// toBC7 writes one square with a line of 16 steps between two colors, the kind with the number 6.
func toBC7(px [16][4]uint8) []byte {
	// The line goes through the middle of the colors, the way they spread the most.
	var mid [4]float64
	for _, p := range px {
		for c, v := range p {
			mid[c] += float64(v) / 16
		}
	}
	var spread [4][4]float64
	for _, p := range px {
		for c := range 4 {
			for d := range 4 {
				spread[c][d] += (float64(p[c]) - mid[c]) * (float64(p[d]) - mid[d])
			}
		}
	}
	way := [4]float64{1, 1, 1, 1}
	for range 12 {
		var n [4]float64
		most := 0.0
		for c := range 4 {
			for d := range 4 {
				n[c] += spread[c][d] * way[d]
			}
			most = max(most, n[c], -n[c])
		}
		if most == 0 {
			break
		}
		for c := range 4 {
			way[c] = n[c] / most
		}
	}
	least, most, long := 0.0, 0.0, 0.0
	for _, w := range way {
		long += w * w
	}
	for _, p := range px {
		t := 0.0
		for c := range 4 {
			t += (float64(p[c]) - mid[c]) * way[c] / long
		}
		least, most = min(least, t), max(most, t)
	}
	var from, to [4]float64
	for c := range 4 {
		from[c], to[c] = mid[c]+least*way[c], mid[c]+most*way[c]
	}
	var best []byte
	var fits [16]int
	wrong := -1
	for range 3 {
		for extras := range 4 {
			if b, off, steps := lineBC7(px, from, to, extras&1, extras>>1); wrong < 0 || off < wrong {
				best, wrong, fits = b, off, steps
			}
		}
		from, to = fitBC7(px, fits, from, to) // move the ends to where they fit these steps best
	}
	return best
}

// lineBC7 packs a square with these two colors at the ends. Each has 7 bits and one more for all of it.
func lineBC7(px [16][4]uint8, from, to [4]float64, extra, extra2 int) ([]byte, int, [16]int) {
	short := func(v float64, extra int) int { return min(127, max(0, int((v-float64(extra))/2+.5))) }
	var a, b [4]int
	for c := range 4 {
		a[c], b[c] = short(from[c], extra), short(to[c], extra2)
	}
	var steps [16]int
	off := 0
	for i, p := range px {
		least := -1
		for s, w := range bc7Steps[4] {
			d := 0
			for c := range 4 {
				v := ((a[c]<<1|extra)*(64-w)+(b[c]<<1|extra2)*w+32)>>6 - int(p[c])
				d += v * v
			}
			if least < 0 || d < least {
				least, steps[i] = d, s
			}
		}
		off += least
	}
	packed := steps
	if packed[0] > 7 { // the first one has only three bits
		a, b, extra, extra2 = b, a, extra2, extra
		for i := range packed {
			packed[i] = 15 - packed[i]
		}
	}
	var low, high uint64
	at := 0
	put := func(v, n int) {
		if at < 64 {
			low |= uint64(v) << at
			if at+n > 64 {
				high |= uint64(v) >> (64 - at)
			}
		} else {
			high |= uint64(v) << (at - 64)
		}
		at += n
	}
	put(1<<6, 7)
	for c := range 4 {
		put(a[c], 7)
		put(b[c], 7)
	}
	put(extra, 1)
	put(extra2, 1)
	put(packed[0], 3)
	for _, s := range packed[1:] {
		put(s, 4)
	}
	return le.AppendUint64(le.AppendUint64(nil, low), high), off, steps
}

func fitBC7(px [16][4]uint8, steps [16]int, from, to [4]float64) ([4]float64, [4]float64) {
	aa, ab, bb := 0.0, 0.0, 0.0
	var ac, bc [4]float64
	for i, p := range px {
		w := float64(bc7Steps[4][steps[i]]) / 64
		aa, ab, bb = aa+(1-w)*(1-w), ab+(1-w)*w, bb+w*w
		for c, v := range p {
			ac[c], bc[c] = ac[c]+(1-w)*float64(v), bc[c]+w*float64(v)
		}
	}
	det := aa*bb - ab*ab
	if det < 1e-6 {
		return from, to
	}
	for c := range 4 {
		from[c], to[c] = min(255, max(0, (ac[c]*bb-bc[c]*ab)/det)), min(255, max(0, (bc[c]*aa-ac[c]*ab)/det))
	}
	return from, to
}
