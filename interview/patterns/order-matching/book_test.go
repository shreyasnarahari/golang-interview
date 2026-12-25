package book

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

func submit(t *testing.T, b *Book, o Order, want ...Trade) {
	t.Helper()
	got, ok := b.Submit(o)
	if !ok || !slices.Equal(got, want) {
		t.Errorf("Submit(%+v) = %+v, %t; want %+v", o, got, ok, want)
	}
}

func TestPriceThenTime(t *testing.T) {
	b := New()
	submit(t, b, Order{"s1", Sell, 101, 10})
	submit(t, b, Order{"s2", Sell, 100, 10})
	submit(t, b, Order{"s3", Sell, 100, 10})
	submit(t, b, Order{"b1", Buy, 99, 5})
	if p, _ := b.Best(Sell); p != 100 {
		t.Errorf("the best seller wants %d; want 100", p)
	}
	submit(t, b, Order{"b2", Buy, 105, 13}, Trade{"b2", "s2", 100, 10}, Trade{"b2", "s3", 100, 3})
	submit(t, b, Order{"s4", Sell, 100, 1}) // s3 keeps its place in front of it
	submit(t, b, Order{"b3", Buy, 100, 9}, Trade{"b3", "s3", 100, 7}, Trade{"b3", "s4", 100, 1})
	if p, _ := b.Best(Buy); p != 100 {
		t.Errorf("the best buyer offers %d; want 100, the rest of b3", p)
	}
	submit(t, b, Order{"s5", Sell, 1, 100}, Trade{"b3", "s5", 100, 1}, Trade{"b1", "s5", 99, 5})
	if rest, ok := b.Cancel("s5"); rest != 94 || !ok {
		t.Errorf("Cancel(s5) = %d, %t; want 94", rest, ok)
	}
	if _, ok := b.Cancel("s5"); ok {
		t.Error("an order was cancelled twice")
	}
	if _, ok := b.Cancel("s2"); ok {
		t.Error("an order that is filled was cancelled")
	}
	if _, ok := b.Best(Buy); ok || b.Len() != 1 {
		t.Errorf("there is a buyer, or Len = %d; want none, and 1", b.Len())
	}
}

func TestRefused(t *testing.T) {
	b := New()
	submit(t, b, Order{"a", Buy, 10, 1})
	for _, o := range []Order{{"a", Sell, 10, 1}, {"b", Buy, 0, 1}, {"b", Buy, -1, 1}, {"b", Buy, 1, 0}, {"b", Sell, 1, -5}} {
		if trades, ok := b.Submit(o); ok || len(trades) > 0 {
			t.Errorf("Submit(%+v) was accepted: %v", o, trades)
		}
	}
	if b.Len() != 1 {
		t.Errorf("Len = %d after refused orders; want 1", b.Len())
	}
}

// simple does the same with a list that is sorted again each time.
type simple []Order

func (s *simple) submit(o Order) (trades []Trade) {
	for o.Quantity > 0 {
		best := -1
		for i, r := range *s {
			fits := r.Side != o.Side && (o.Side == Buy && r.Price <= o.Price || o.Side == Sell && r.Price >= o.Price)
			if fits && (best < 0 || o.Side == Buy && r.Price < (*s)[best].Price || o.Side == Sell && r.Price > (*s)[best].Price) {
				best = i // the first one with this price is the oldest
			}
		}
		if best < 0 {
			*s = append(*s, o)
			break
		}
		r := &(*s)[best]
		n := min(o.Quantity, r.Quantity)
		trade := Trade{o.ID, r.ID, r.Price, n}
		if o.Side == Sell {
			trade.Buyer, trade.Seller = r.ID, o.ID
		}
		trades = append(trades, trade)
		o.Quantity -= n
		if r.Quantity -= n; r.Quantity == 0 {
			*s = slices.Delete(*s, best, best+1)
		}
	}
	return trades
}

func TestAgainstASimpleBook(t *testing.T) {
	for seed := range uint64(20) {
		rng := rand.New(rand.NewPCG(seed, 0))
		b, s := New(), new(simple)
		for i := range 1500 {
			if rng.IntN(4) == 0 && len(*s) > 0 {
				j := rng.IntN(len(*s))
				o := (*s)[j]
				*s = slices.Delete(*s, j, j+1)
				if rest, ok := b.Cancel(o.ID); !ok || rest != o.Quantity {
					t.Fatalf("seed %d, step %d: Cancel(%s) = %d, %t; want %d", seed, i, o.ID, rest, ok, o.Quantity)
				}
			} else {
				o := Order{strconv.Itoa(i), Side(rng.IntN(2)), 95 + rng.Int64N(10), 1 + rng.Int64N(20)}
				want := s.submit(o)
				if got, ok := b.Submit(o); !ok || !slices.Equal(got, want) {
					t.Fatalf("seed %d, step %d: Submit(%+v) = %v; want %v", seed, i, o, got, want)
				}
			}
			best := func(side Side) (int64, bool) {
				var prices []int64
				for _, o := range *s {
					if o.Side == side {
						prices = append(prices, o.Price)
					}
				}
				if len(prices) == 0 {
					return 0, false
				}
				if side == Buy {
					return slices.Max(prices), true
				}
				return slices.Min(prices), true
			}
			for _, side := range []Side{Buy, Sell} {
				want, there := best(side)
				if got, ok := b.Best(side); ok != there || got != want {
					t.Fatalf("seed %d, step %d: Best(%d) = %d, %t; want %d, %t", seed, i, side, got, ok, want, there)
				}
			}
			if b.Len() != len(*s) {
				t.Fatalf("seed %d, step %d: Len = %d; want %d", seed, i, b.Len(), len(*s))
			}
		}
	}
}

// Most orders on an exchange are cancelled. They must cost neither time nor memory later.
func TestManyCancellations(t *testing.T) {
	b := New()
	for i := range 20_000 { // a deep book
		b.Submit(Order{fmt.Sprint("deep", i), Buy, 1 + int64(i%5000), 1})
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	begin := time.Now()
	for i := range 300_000 {
		id := strconv.Itoa(i)
		b.Submit(Order{id, Buy, 1 + int64(i%5000), 1})
		if _, ok := b.Cancel(id); !ok {
			t.Fatal("an order is not in the book")
		}
	}
	if took := time.Since(begin); took > 10*time.Second {
		t.Errorf("300,000 orders and cancellations took %v; that is not O(log n)", took)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	if grown := int(after.HeapAlloc) - int(before.HeapAlloc); grown > 5<<20 {
		t.Errorf("after 300,000 cancelled orders, the book has grown by %d KiB", grown>>10)
	}
	if b.Len() != 20_000 {
		t.Errorf("Len = %d; want 20000", b.Len())
	}
	_ = cmp.Compare[int]
}
