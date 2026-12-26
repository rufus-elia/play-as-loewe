package main

import "bytes"

// table is one of the game's .tbl files: "#TBL", u32 number of blocks, then an 80-byte header
// per block with its name, a checksum of the name, where its rows start, their size and their
// number. Rows point to texts by their position in the file, so nothing in it may move.
// New rows and texts go at the end.
type table struct{ b []byte }

func openTable(b []byte) (*table, error) {
	if len(b) < 8 || string(b[:4]) != "#TBL" || 8+80*int(le.Uint32(b[4:])) > len(b) {
		return nil, errFormat
	}
	return &table{bytes.Clone(b)}, nil
}

// block returns the header of a block, and checks that its rows have the size this app expects.
func (t *table) block(name string, size int) ([]byte, error) {
	for i := 0; i < int(le.Uint32(t.b[4:])); i++ {
		h := t.b[8+80*i:][:80]
		if cstr(h[:64], 0) != name {
			continue
		}
		at, n := int(le.Uint32(h[68:])), int(le.Uint32(h[76:]))
		if int(le.Uint32(h[72:])) != size || at+size*n > len(t.b) {
			return nil, errFormat
		}
		return h, nil
	}
	return nil, errFormat
}

// rows returns the rows of a block. They share memory with the table until the next add or text.
func (t *table) rows(name string, size int) ([][]byte, error) {
	h, err := t.block(name, size)
	if err != nil {
		return nil, err
	}
	at, out := int(le.Uint32(h[68:])), make([][]byte, le.Uint32(h[76:]))
	for i := range out {
		out[i] = t.b[at+i*size:][:size:size]
	}
	return out, nil
}

func (t *table) at(row []byte, field int) string { return cstr(t.b, le.Uint64(row[field:])) }

// text adds a text and returns its position.
func (t *table) text(s string) uint64 {
	o := uint64(len(t.b))
	t.b = append(append(t.b, s...), 0)
	return o
}

// data adds a list of numbers and returns its position.
func (t *table) data(b []byte) uint64 {
	for len(t.b)%4 != 0 {
		t.b = append(t.b, 0)
	}
	o := uint64(len(t.b))
	t.b = append(t.b, b...)
	return o
}

// add moves a block to the end of the table and puts more rows after it.
func (t *table) add(name string, size int, more ...[]byte) error {
	h, err := t.block(name, size)
	if err != nil {
		return err
	}
	at, n := int(le.Uint32(h[68:])), int(le.Uint32(h[76:]))
	old := bytes.Clone(t.b[at:][:n*size])
	for len(t.b)%16 != 0 {
		t.b = append(t.b, 0)
	}
	start := len(t.b)
	t.b = append(t.b, old...)
	for _, r := range more {
		if len(r) != size {
			return errFormat
		}
		t.b = append(t.b, r...)
	}
	h, _ = t.block(name, size) // the table may have moved in memory
	le.PutUint32(h[68:], uint32(start))
	le.PutUint32(h[76:], uint32(n+len(more)))
	return nil
}
