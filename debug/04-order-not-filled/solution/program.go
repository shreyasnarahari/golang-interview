// Package orderbook is the repaired version.
package orderbook

import "slices"

// Side says whether an order buys or sells.
type Side int

// The two sides.
const (
	Buy Side = iota
	Sell
)

// Order is a wish to trade up to Amount at Price or better.
type Order struct {
	ID     int
	Side   Side
	Price  int // in cents
	Amount int
}

// Trade is an exchange between two orders.
type Trade struct {
	BuyID, SellID int
	Price, Amount int
}

// Book holds the orders that wait for a partner. It is not safe for concurrent use.
type Book struct {
	buys  []Order // highest price first, then oldest first
	sells []Order // lowest price first, then oldest first
}

// Place matches an order against the book and returns the trades.
func (b *Book) Place(o Order) []Trade {
	var trades []Trade
	if o.Side == Buy {
		for o.Amount > 0 && len(b.sells) > 0 && b.sells[0].Price <= o.Price {
			best := &b.sells[0]
			n := min(o.Amount, best.Amount)
			trades = append(trades, Trade{o.ID, best.ID, best.Price, n})
			o.Amount -= n
			if best.Amount -= n; best.Amount == 0 {
				b.sells = b.sells[1:]
			}
		}
		if o.Amount > 0 {
			b.buys = insert(b.buys, o, func(waiting Order) bool { return waiting.Price >= o.Price })
		}
		return trades
	}
	for o.Amount > 0 && len(b.buys) > 0 && b.buys[0].Price >= o.Price {
		best := &b.buys[0]
		n := min(o.Amount, best.Amount)
		trades = append(trades, Trade{best.ID, o.ID, best.Price, n})
		o.Amount -= n
		if best.Amount -= n; best.Amount == 0 {
			b.buys = b.buys[1:]
		}
	}
	if o.Amount > 0 {
		b.sells = insert(b.sells, o, func(waiting Order) bool { return waiting.Price <= o.Price })
	}
	return trades
}

// insert puts o behind all orders for which first is true. They are at the start,
// because the list is sorted.
func insert(list []Order, o Order, first func(Order) bool) []Order {
	i, _ := slices.BinarySearchFunc(list, true, func(waiting Order, _ bool) int {
		if first(waiting) {
			return -1
		}
		return 1
	})
	return slices.Insert(list, i, o)
}
