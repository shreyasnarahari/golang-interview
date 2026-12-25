package history

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func op(call, ret int64, o Op) Op {
	o.Key, o.Call, o.Return = "k", call, ret
	return o
}

func set(v string) Op { return Op{Kind: Set, New: v} }
func get(v string) Op { return Op{Kind: Get, Value: v, OK: true} }
func absent() Op      { return Op{Kind: Get} }
func del(ok bool) Op  { return Op{Kind: Delete, OK: ok} }
func cas(old, new string, ok bool) Op {
	return Op{Kind: CompareAndSwap, Old: old, New: new, OK: ok}
}

func unknown(o Op) Op {
	o.Unknown = true
	return o
}

// Each history was written down by hand, together with the reason.
func TestCheck(t *testing.T) {
	for name, tt := range map[string]struct {
		ops []Op
		ok  bool
	}{
		"empty":                    {nil, true},
		"one after the other":      {[]Op{op(1, 2, set("a")), op(3, 4, get("a")), op(5, 6, del(true)), op(7, 8, absent())}, true},
		"stale read":               {[]Op{op(1, 2, set("a")), op(3, 4, set("b")), op(5, 6, get("a"))}, false},
		"read before the write":    {[]Op{op(1, 2, get("a")), op(3, 4, set("a"))}, false},
		"overlap, old value":       {[]Op{op(1, 2, set("a")), op(3, 6, set("b")), op(4, 5, get("a"))}, true},
		"overlap, new value":       {[]Op{op(1, 2, set("a")), op(3, 6, set("b")), op(4, 5, get("b"))}, true},
		"new, then old":            {[]Op{op(1, 2, set("a")), op(3, 10, set("b")), op(4, 5, get("b")), op(6, 7, get("a"))}, false},
		"value out of nowhere":     {[]Op{op(1, 2, set("a")), op(3, 4, get("x"))}, false},
		"lost update":              {[]Op{op(1, 2, set("0")), op(3, 6, cas("0", "1", true)), op(4, 5, cas("0", "1", true)), op(7, 8, get("1"))}, false},
		"one of two swaps":         {[]Op{op(1, 2, set("0")), op(3, 6, cas("0", "1", true)), op(4, 5, cas("0", "2", false)), op(7, 8, get("1"))}, true},
		"swap failed for no cause": {[]Op{op(1, 2, set("0")), op(3, 4, cas("0", "1", false))}, false},
		"deleted twice":            {[]Op{op(1, 2, set("a")), op(3, 6, del(true)), op(4, 5, del(true))}, false},
		"back from the dead":       {[]Op{op(1, 2, set("a")), op(3, 4, del(true)), op(5, 6, get("a"))}, false},

		"unknown, happened":       {[]Op{op(1, 0, unknown(set("a"))), op(3, 4, get("a"))}, true},
		"unknown, never happened": {[]Op{op(1, 0, unknown(set("a"))), op(3, 4, absent())}, true},
		"unknown, happened late":  {[]Op{op(1, 0, unknown(set("a"))), op(3, 4, absent()), op(5, 6, get("a"))}, true},
		"unknown, then undone":    {[]Op{op(1, 0, unknown(set("a"))), op(3, 4, get("a")), op(5, 6, absent())}, false},
		"unknown, too early":      {[]Op{op(1, 2, get("a")), op(3, 0, unknown(set("a")))}, false},
	} {
		if err := Check(tt.ops); (err == nil) != tt.ok {
			t.Errorf("%s: Check = %v; want ok = %t", name, err, tt.ok)
		}
	}
}

func TestKeysAreIndependent(t *testing.T) {
	a, b := op(1, 2, set("1")), op(3, 4, get("1"))
	b.Key = "other"
	err := Check([]Op{a, b})
	if e, ok := err.(*Error); !ok || e.Key != "other" || !strings.Contains(err.Error(), `Get(other) = "1", true`) {
		t.Errorf("Check = %v; want an error for the key other", err)
	}
}

// register is a correct store that can be told to give one wrong answer.
type register struct{ s state }

func (r *register) do(o *Op) {
	var ok bool
	switch o.Kind {
	case Get:
		o.Value, o.OK = r.s.value, r.s.present
	case Delete:
		o.OK = r.s.present
	case CompareAndSwap:
		o.OK = r.s.present && r.s.value == o.Old
	}
	if r.s, ok = r.s.step(*o); !ok {
		panic("impossible")
	}
}

// Random histories are linearizable by construction: each operation happens at a known
// moment, and its call and return are moved away from it. Then one read is falsified.
func TestRandomHistories(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	caught := 0
	const rounds = 300
	for round := range rounds {
		var reg register
		var ops []Op
		for i := range 60 {
			v := fmt.Sprint(i)
			o := []Op{set(v), absent(), absent(), del(false), cas(fmt.Sprint(rng.IntN(i+1)), v, false)}[rng.IntN(5)]
			reg.do(&o)
			at := int64(100 * i)
			ops = append(ops, op(at-rng.Int64N(400)-1, at+rng.Int64N(400)+1, o))
		}
		rng.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] })
		if err := Check(ops); err != nil {
			t.Fatalf("round %d: a correct history was rejected: %v", round, err)
		}
		// No operation ever writes this value.
		if i := slices.IndexFunc(ops, func(o Op) bool { return o.Kind == Get }); i >= 0 {
			ops[i].Value, ops[i].OK = "never written", true
			if Check(ops) != nil {
				caught++
			}
		}
	}
	if caught < rounds {
		t.Errorf("%d of %d falsified histories were rejected", caught, rounds)
	}
}

func TestRecorder(t *testing.T) {
	var r Recorder
	r.Do(Op{Kind: Set, Key: "k", New: "a"}, func(*Op) {})
	r.Do(Op{Kind: Get, Key: "k"}, func(o *Op) { o.Value, o.OK = "a", true })
	ops := r.Ops()
	if len(ops) != 2 || ops[0].Return >= ops[1].Call || ops[0].Call >= ops[0].Return {
		t.Fatalf("Ops = %v; want two operations, one after the other", ops)
	}
	if err := Check(ops); err != nil {
		t.Error(err)
	}
}
