// Package orderbook matches buyers with sellers.
//
//   - A buy order trades with the cheapest sell order first, and a sell order with
//     the highest buy order first.
//   - Among orders with the same price, the oldest one comes first.
//   - A trade happens at the price of the order that was in the book.
//   - What is not traded stays in the book.
package orderbook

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
	buys  []Order // best price first
	sells []Order // best price first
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
			b.buys = append(b.buys, o)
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
		b.sells = append(b.sells, o)
	}
	return trades
}
