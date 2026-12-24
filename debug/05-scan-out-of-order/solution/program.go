// Package keys is the repaired version.
package keys

import "encoding/binary"

// Size is the length of an encoded key.
const Size = 24

// Key identifies one measurement.
type Key struct {
	Tenant, Sensor uint64
	Time           int64 // seconds since 1970
}

// signBit moves the range of int64 to that of uint64 without changing the order:
// the smallest int64 becomes 0, and 0 lands in the middle.
const signBit = 1 << 63

// Append adds the encoded key to dst.
func Append(dst []byte, k Key) []byte {
	dst = binary.BigEndian.AppendUint64(dst, k.Tenant)
	dst = binary.BigEndian.AppendUint64(dst, k.Sensor)
	return binary.BigEndian.AppendUint64(dst, uint64(k.Time)^signBit)
}

// Decode reads a key of Size bytes.
func Decode(b []byte) Key {
	return Key{
		Tenant: binary.BigEndian.Uint64(b),
		Sensor: binary.BigEndian.Uint64(b[8:]),
		Time:   int64(binary.BigEndian.Uint64(b[16:]) ^ signBit),
	}
}
