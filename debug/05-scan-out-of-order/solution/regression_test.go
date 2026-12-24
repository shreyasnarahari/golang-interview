package keys

import (
	"bytes"
	"math"
	"testing"
)

func TestTimesSortAcrossZero(t *testing.T) {
	var last []byte
	for _, time := range []int64{math.MinInt64, -2, -1, 0, 1, math.MaxInt64} {
		b := Append(nil, Key{1, 7, time})
		if last != nil && bytes.Compare(last, b) >= 0 {
			t.Errorf("the key for time %d does not sort after the one before it", time)
		}
		if got := Decode(b).Time; got != time {
			t.Errorf("decoded %d; want %d", got, time)
		}
		last = b
	}
}
