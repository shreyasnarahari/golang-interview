package durable

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"time"

	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
)

// A log is a sequence of frames, and a snapshot is one too:
//
//	size     uint32  of the payload
//	checksum uint32  of everything else in the frame (CRC-32C)
//	seq      uint64  number of the frame, without gaps
//	durable  uint64  every frame up to this number was synced before this one was written
//	payload  [size]byte
//
// The checksum shows that a frame is damaged. It cannot show why. A frame that was never
// finished is normal after a crash, and a frame that has rotted is not. The two differ in
// what comes after them: if a later frame says that this one was durable once, it was
// finished.
const headerSize = 24

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

type frame struct {
	seq, durable uint64
	payload      []byte
}

// appendFrame appends the encoded frame to b.
func appendFrame(b []byte, f frame) []byte {
	start := len(b)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(f.payload)))
	b = append(b, 0, 0, 0, 0)
	b = binary.LittleEndian.AppendUint64(b, f.seq)
	b = binary.LittleEndian.AppendUint64(b, f.durable)
	b = append(b, f.payload...)
	binary.LittleEndian.PutUint32(b[start+4:], checksum(b[start:]))
	return b
}

func checksum(b []byte) uint32 {
	sum := crc32.Update(0, castagnoli, b[:4])
	return crc32.Update(sum, castagnoli, b[8:])
}

// errDamaged says that there is no valid frame, although there are bytes.
var errDamaged = errors.New("damaged frame")

// readFrame reads the next frame. It returns io.EOF only at the end of a frame.
func readFrame(r io.Reader) (frame, error) {
	var b bytes.Buffer // grows with what is there, and not with what the header says
	if n, err := io.CopyN(&b, r, headerSize); err != nil {
		if n > 0 && errors.Is(err, io.EOF) {
			err = errDamaged
		}
		return frame{}, err
	}
	size := int64(binary.LittleEndian.Uint32(b.Bytes()))
	if _, err := io.CopyN(&b, r, size); errors.Is(err, io.EOF) {
		return frame{}, errDamaged
	} else if err != nil {
		return frame{}, err
	}
	f, ok := decodeFrame(b.Bytes())
	if !ok {
		return frame{}, errDamaged
	}
	return f, nil
}

// decodeFrame decodes a frame that takes all of b.
func decodeFrame(b []byte) (frame, bool) {
	if checksum(b) != binary.LittleEndian.Uint32(b[4:]) {
		return frame{}, false
	}
	return frame{binary.LittleEndian.Uint64(b[8:]), binary.LittleEndian.Uint64(b[16:]), b[headerSize:]}, true
}

// provesDurable reports whether b has a frame somewhere which says that frame seq was
// durable once.
func provesDurable(b []byte, seq uint64) bool {
	for ; len(b) >= headerSize; b = b[1:] {
		size := uint64(binary.LittleEndian.Uint32(b))
		if s, d := binary.LittleEndian.Uint64(b[8:]), binary.LittleEndian.Uint64(b[16:]); s <= seq || d < seq || d >= s {
			continue // cheap, and true nearly everywhere
		}
		if size > uint64(len(b)-headerSize) {
			continue
		}
		if _, ok := decodeFrame(b[:headerSize+size]); ok {
			return true
		}
	}
	return false
}

// A payload is a record: a change, or a mark.
const (
	opSet      = 'S'
	opSetUntil = 'U' // with a deadline
	opDelete   = 'D'
	opEnd      = 'E' // the end of a snapshot, or of a log that was closed
)

type record struct {
	op   byte
	key  string
	item core.Item
}

func setRecord(key string, it core.Item) record {
	if it.Expires.IsZero() {
		return record{opSet, key, it}
	}
	return record{opSetUntil, key, it}
}

func (r record) encode() []byte {
	b := []byte{r.op}
	if r.op == opSetUntil { // UnixNano would overflow in the year 2262
		b = binary.LittleEndian.AppendUint64(b, uint64(r.item.Expires.Unix()))
		b = binary.LittleEndian.AppendUint32(b, uint32(r.item.Expires.Nanosecond()))
	}
	b = binary.AppendUvarint(b, uint64(len(r.key)))
	b = append(b, r.key...)
	return append(b, r.item.Value...)
}

func decodeRecord(b []byte) (record, error) {
	bad := fmt.Errorf("%w: a record without a meaning", ErrCorrupt)
	if len(b) == 0 {
		return record{}, bad
	}
	r := record{op: b[0]}
	b = b[1:]
	if r.op == opSetUntil {
		if len(b) < 12 {
			return record{}, bad
		}
		r.item.Expires = time.Unix(int64(binary.LittleEndian.Uint64(b)), int64(binary.LittleEndian.Uint32(b[8:])))
		b = b[12:]
	}
	size, n := binary.Uvarint(b)
	if n <= 0 || size > uint64(len(b)-n) {
		return record{}, bad
	}
	r.key, r.item.Value = string(b[n:n+int(size)]), string(b[n+int(size):])
	switch r.op {
	case opSet, opSetUntil, opDelete, opEnd:
		return r, nil
	}
	return record{}, bad
}

// apply changes mem. A deadline that is over still has to replace the older value.
func (r record) apply(mem *core.Store) {
	switch r.op {
	case opSet, opSetUntil:
		mem.Set(r.key, r.item)
	case opDelete:
		mem.Delete(r.key)
	}
}

// log is a file to which frames are appended. Only the committer uses it.
type log struct {
	file vfs.File
	size int64 // of the frames that were written completely
	buf  []byte

	first, next uint64 // numbers of the first frame in the file, and of the next one
	durable     uint64 // number of the last frame that was synced
}

// append writes one frame for each record, all at once, but does not sync them. After an
// error, the log is as before, or broken is true.
func (l *log) append(records []record) (broken bool, err error) {
	l.buf = l.buf[:0]
	for i, r := range records {
		l.buf = appendFrame(l.buf, frame{l.next + uint64(i), l.durable, r.encode()})
	}
	if _, err := l.file.Write(l.buf); err != nil {
		// A part of the frames may be there, and the next one must not come after it.
		return l.file.Truncate(l.size) != nil, err
	}
	l.size += int64(len(l.buf))
	l.next += uint64(len(records))
	if cap(l.buf) > 1<<20 {
		l.buf = nil // a large value was here once
	}
	return false, nil
}

func (l *log) sync() error {
	if err := l.file.Sync(); err != nil {
		return err
	}
	l.durable = l.next - 1
	return nil
}

// replay calls apply for every record in a log that begins with frame first. It returns the
// number of the next frame, and the size of the valid part.
//
// If last is true, the file may end with frames that were never finished. Otherwise, all of
// it has to be valid.
func replay(fsys vfs.FS, name string, first uint64, last bool, apply func(record)) (next uint64, size int64, err error) {
	file, err := fsys.Open(name)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = file.Close() }()
	r := bufio.NewReaderSize(file, 1<<16)
	for next = first; ; next++ {
		f, err := readFrame(r)
		if errors.Is(err, io.EOF) {
			return next, size, nil
		}
		if errors.Is(err, errDamaged) || err == nil && f.seq != next {
			if !last {
				return 0, 0, fmt.Errorf("%w: %s, frame %d at byte %d", ErrCorrupt, name, next, size)
			}
			return next, size, checkTail(fsys, name, next, size)
		}
		if err != nil {
			return 0, 0, err
		}
		rec, err := decodeRecord(f.payload)
		if err != nil {
			return 0, 0, fmt.Errorf("%s, frame %d: %w", name, next, err)
		}
		apply(rec)
		size += headerSize + int64(len(f.payload))
	}
}

// checkTail returns an error unless frame seq, which should be at the offset, was in
// progress when the store ended.
func checkTail(fsys vfs.FS, name string, seq uint64, offset int64) error {
	file, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	if _, err := io.CopyN(io.Discard, file, offset); err != nil {
		return err
	}
	tail, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	if provesDurable(tail, seq) {
		return fmt.Errorf("%w: %s, frame %d at byte %d", ErrCorrupt, name, seq, offset)
	}
	return nil
}
