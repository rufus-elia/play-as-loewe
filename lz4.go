package main

// unLZ4 unpacks a file in the LZ4 frame format, which the 2nd Chapter uses for its pictures. Files
// that aren't packed come back as they are. It leaves out the checksums, because the app checks what
// it gets, and refuses what the format allows but the game doesn't use.
func unLZ4(b []byte) ([]byte, error) {
	if len(b) < 7 || le.Uint32(b) != 0x184D2204 {
		return b, nil
	}
	flags := b[4]
	if flags>>6 != 1 || flags&1 != 0 { // version 1, no dictionary
		return nil, errFormat
	}
	at, size := 6, uint64(0)
	if flags&8 != 0 {
		if len(b) < 15 {
			return nil, errFormat
		}
		size, at = le.Uint64(b[at:]), at+8
	}
	at++ // the checksum of the header
	if size > maxFile {
		return nil, errFormat
	}
	out := make([]byte, 0, size)
	for {
		if at+4 > len(b) {
			return nil, errFormat
		}
		n := int(le.Uint32(b[at:]))
		at += 4
		if n == 0 {
			break
		}
		plain := n>>31 != 0
		n &= 1<<31 - 1
		if at+n > len(b) {
			return nil, errFormat
		}
		if plain {
			out = append(out, b[at:at+n]...)
		} else {
			start := 0
			if flags&32 != 0 { // each block stands on its own
				start = len(out)
			}
			var ok bool
			if out, ok = unBlock(out, b[at:at+n], start); !ok {
				return nil, errFormat
			}
		}
		at += n
		if flags&16 != 0 {
			at += 4
		}
		if len(out) > maxFile {
			return nil, errFormat
		}
	}
	if flags&8 != 0 && uint64(len(out)) != size {
		return nil, errFormat
	}
	return out, nil
}

// unBlock adds one unpacked block to out. Copies can't reach back before start.
func unBlock(out, b []byte, start int) ([]byte, bool) {
	long := func(n int) (int, bool) { // a length of 15 goes on in the next bytes
		for n >= 15 {
			if len(b) == 0 {
				return 0, false
			}
			c := b[0]
			b = b[1:]
			n += int(c)
			if c != 255 {
				break
			}
		}
		return n, n <= maxFile
	}
	for {
		if len(b) == 0 {
			return nil, false
		}
		token := b[0]
		b = b[1:]
		n, ok := long(int(token >> 4))
		if !ok || n > len(b) {
			return nil, false
		}
		out = append(out, b[:n]...)
		if b = b[n:]; len(b) == 0 {
			return out, true // the last part has nothing to copy
		}
		if len(b) < 2 {
			return nil, false
		}
		back := int(le.Uint16(b))
		b = b[2:]
		if n, ok = long(int(token & 15)); !ok || back == 0 || back > len(out)-start || len(out)+n > maxFile {
			return nil, false
		}
		for range n + 4 {
			out = append(out, out[len(out)-back])
		}
	}
}
