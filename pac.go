package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"sort"
)

var le = binary.LittleEndian

var errFormat = errors.New("the game's files are not in a format this app knows. A newer game version can cause this")

// nameHash is how the game's archives and scripts look up names.
func nameHash(s string) uint32 { return ^crc32.ChecksumIEEE([]byte(s)) }

// cstr reads the zero-terminated text at o.
func cstr(b []byte, o uint64) string {
	if o >= uint64(len(b)) {
		return ""
	}
	e := bytes.IndexByte(b[o:], 0)
	if e < 0 {
		return ""
	}
	return string(b[o : o+uint64(e)])
}

// archive is one of the game's .pac files:
//
//	"FPAC", u32 number of files, u32 size of the header, u32 1
//	per file, in the order of the hashes: u64 hash, u64 where its name is, u64 size, u64 where its data is
//	names, data
type archive struct {
	f     io.ReaderAt
	close func()
	files map[string][2]uint64 // size and position by name
}

const maxFile = 256 << 20

func openArchive(path string) (*archive, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	a, err := readArchive(f, func() { f.Close() })
	if err != nil {
		f.Close()
		return nil, err
	}
	return a, nil
}

func readArchive(f io.ReaderAt, close func()) (*archive, error) {
	a := &archive{f: f, close: close, files: map[string][2]uint64{}}
	if err := a.readHeader(); err != nil {
		return nil, err
	}
	return a, nil
}

func (a *archive) readHeader() error {
	start := make([]byte, 16)
	if _, err := a.f.ReadAt(start, 0); err != nil || string(start[:4]) != "FPAC" || le.Uint32(start[12:]) != 1 {
		return errFormat
	}
	n, size := int(le.Uint32(start[4:])), int64(le.Uint32(start[8:]))
	if n > 100000 || size < 16+32*int64(n) || size > maxFile {
		return errFormat
	}
	h := make([]byte, size)
	if _, err := a.f.ReadAt(h, 0); err != nil {
		return errFormat
	}
	for i := 0; i < n; i++ {
		e := h[16+32*i:]
		name := cstr(h, le.Uint64(e[8:]))
		if name == "" || le.Uint64(e) != uint64(nameHash(name)) {
			return errFormat
		}
		a.files[name] = [2]uint64{le.Uint64(e[16:]), le.Uint64(e[24:])}
	}
	return nil
}

func (a *archive) read(name string) ([]byte, error) {
	at, ok := a.files[name]
	if !ok || at[0] > maxFile {
		return nil, errFormat
	}
	b := make([]byte, at[0])
	if _, err := a.f.ReadAt(b, int64(at[1])); err != nil {
		return nil, errFormat
	}
	return b, nil
}

func (a *archive) script(name string) (*script, error) {
	b, err := a.read(name)
	if err != nil {
		return nil, err
	}
	return openScript(b)
}

// packArchive lays files out the way the game's own archives do.
func packArchive(files map[string][]byte) []byte {
	names := make([]string, 0, len(files))
	size := 16
	for n := range files {
		names = append(names, n)
		size += 32 + len(n) + 1
	}
	head := make([]byte, 16, size)
	copy(head, "FPAC")
	le.PutUint32(head[4:], uint32(len(names)))
	le.PutUint32(head[8:], uint32(size))
	le.PutUint32(head[12:], 1)

	sort.Strings(names)
	var text, data []byte
	entry := map[string][]byte{}
	for _, n := range names {
		e := make([]byte, 32)
		le.PutUint64(e, uint64(nameHash(n)))
		le.PutUint64(e[8:], uint64(16+32*len(names)+len(text)))
		le.PutUint64(e[16:], uint64(len(files[n])))
		le.PutUint64(e[24:], uint64(size+len(data)))
		entry[n] = e
		text = append(append(text, n...), 0)
		data = append(data, files[n]...)
	}
	sort.Slice(names, func(i, j int) bool { return nameHash(names[i]) < nameHash(names[j]) })
	for _, n := range names {
		head = append(head, entry[n]...)
	}
	return append(append(head, text...), data...)
}
