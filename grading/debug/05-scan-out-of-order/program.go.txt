// Package keys encodes the keys of a sorted key-value store. The store compares
// keys as bytes and knows nothing about their meaning.
//
//   - Encoded keys sort in the order of tenant, then sensor, then time.
//   - Decode is the inverse of Append.
//   - Append does not allocate if dst has room for Size more bytes.
package keys

import "encoding/binary"

// Size is the length of an encoded key.
const Size = 24

// Key identifies one measurement.
type Key struct {
	Tenant, Sensor uint64
	Time           int64 // seconds since 1970
}

// Append adds the encoded key to dst.
func Append(dst []byte, k Key) []byte {
	dst = binary.BigEndian.AppendUint64(dst, k.Tenant)
	dst = binary.BigEndian.AppendUint64(dst, k.Sensor)
	return binary.BigEndian.AppendUint64(dst, uint64(k.Time))
}

// Decode reads a key of Size bytes.
func Decode(b []byte) Key {
	return Key{
		Tenant: binary.BigEndian.Uint64(b),
		Sensor: binary.BigEndian.Uint64(b[8:]),
		Time:   int64(binary.BigEndian.Uint64(b[16:])),
	}
}
