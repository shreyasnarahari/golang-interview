// Package sortkey is the answer.
package sortkey

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// ErrInvalid says that a key was not made by Encode.
var ErrInvalid = errors.New("sortkey: invalid key")

// The first byte of each value. They make the order of the types.
const (
	tagNil byte = iota + 1
	tagFalse
	tagTrue
	tagInt
	tagFloat
	tagString
)

const signBit = 1 << 63

// Encode encodes a list of values.
func Encode(values ...any) []byte {
	var key []byte
	for _, v := range values {
		switch v := v.(type) {
		case nil:
			key = append(key, tagNil)
		case bool:
			if v {
				key = append(key, tagTrue)
			} else {
				key = append(key, tagFalse)
			}
		case int64:
			// Big-endian sorts numbers without a sign. With the sign bit turned over, the
			// negative ones come first.
			key = append(key, tagInt)
			key = binary.BigEndian.AppendUint64(key, uint64(v)^signBit)
		case float64:
			if math.IsNaN(v) {
				panic("sortkey: NaN has no place in an order")
			}
			key = append(key, tagFloat)
			key = binary.BigEndian.AppendUint64(key, orderFloat(v))
		case string:
			// The end is 0 1, and a 0 inside is written as 0 255. So "a" comes before "a\x00",
			// and no string is the beginning of another one.
			key = append(key, tagString)
			for i := range len(v) {
				if key = append(key, v[i]); v[i] == 0 {
					key = append(key, 0xff)
				}
			}
			key = append(key, 0, 1)
		default:
			panic(fmt.Sprintf("sortkey: cannot encode a %T", v))
		}
	}
	return key
}

// orderFloat uses that positive floats sort like their bits. For negative ones, the larger the
// bits are, the smaller is the number, so all bits are turned over.
func orderFloat(v float64) uint64 {
	bits := math.Float64bits(v + 0) // makes 0 from -0
	if bits&signBit != 0 {
		return ^bits
	}
	return bits | signBit
}

// Decode returns the values in a key.
func Decode(key []byte) ([]any, error) {
	var values []any
	for len(key) > 0 {
		tag := key[0]
		key = key[1:]
		switch tag {
		case tagNil:
			values = append(values, nil)
		case tagFalse, tagTrue:
			values = append(values, tag == tagTrue)
		case tagInt, tagFloat:
			if len(key) < 8 {
				return nil, ErrInvalid
			}
			u := binary.BigEndian.Uint64(key)
			key = key[8:]
			if tag == tagInt {
				values = append(values, int64(u^signBit))
				continue
			}
			bits := u ^ signBit
			if u&signBit == 0 {
				bits = ^u
			}
			v := math.Float64frombits(bits)
			if math.IsNaN(v) || orderFloat(v) != u { // the second one is -0
				return nil, ErrInvalid
			}
			values = append(values, v)
		case tagString:
			s, rest, ok := decodeString(key)
			if !ok {
				return nil, ErrInvalid
			}
			values, key = append(values, s), rest
		default:
			return nil, ErrInvalid
		}
	}
	return values, nil
}

func decodeString(key []byte) (s string, rest []byte, ok bool) {
	var b []byte
	for i := 0; i < len(key); i++ {
		if key[i] != 0 {
			b = append(b, key[i])
			continue
		}
		if i++; i == len(key) {
			break
		}
		switch key[i] {
		case 1:
			return string(b), key[i+1:], true
		case 0xff:
			b = append(b, 0)
		default:
			return "", nil, false
		}
	}
	return "", nil, false
}
