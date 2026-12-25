// Package book matches orders.
package book

// Side is what an order wants.
type Side int

const (
	Buy Side = iota
	Sell
)

// Order is a wish to trade up to Quantity shares, at Price or better. Prices are in cents,
// because money is never a float64.
type Order struct {
	ID       string
	Side     Side
	Price    int64
	Quantity int64
}

// Trade is a deal between two orders. The price is that of the order that was in the book.
type Trade struct {
	Buyer, Seller string // the IDs of the orders
	Price         int64
	Quantity      int64
}

// Book has the orders that wait. It belongs to one goroutine: an exchange needs one order of
// events, and gets it from there.
//
//  1. A new order trades with the best orders of the other side, as long as the prices fit.
//     The best is the lowest price for a buyer, the highest for a seller, and at the same price
//     the oldest order.
//  2. What is left waits in the book. An order that was filled in part keeps its place.
//  3. After Submit, the highest price of a buyer in the book is below the lowest of a seller.
//  4. Submit takes O(log n) for each trade and for placing the rest, Cancel no more than that,
//     and what was cancelled does not pile up.
type Book struct{}

// New returns an empty Book.
func New() *Book {
	panic("TODO: implement New")
}

// Submit adds an order, and returns the trades in the order in which they happen. An order
// whose ID is in the book, or whose price or quantity is not positive, is refused: ok is
// false, and nothing changes.
func (b *Book) Submit(o Order) (trades []Trade, ok bool) {
	panic("TODO: implement Submit")
}

// Cancel removes an order, and returns how many shares it still wanted. It returns false if
// there is no such order in the book.
func (b *Book) Cancel(id string) (rest int64, ok bool) {
	panic("TODO: implement Cancel")
}

// Best returns the best price of one side.
func (b *Book) Best(side Side) (price int64, ok bool) {
	panic("TODO: implement Best")
}

// Len returns the number of orders in the book.
func (b *Book) Len() int {
	panic("TODO: implement Len")
}
