// Package book is the answer.
package book

import "container/heap"

// Side is what an order wants.
type Side int

const (
	Buy Side = iota
	Sell
)

// Order is a wish to trade up to Quantity shares, at Price or better.
type Order struct {
	ID       string
	Side     Side
	Price    int64
	Quantity int64
}

// Trade is a deal between two orders.
type Trade struct {
	Buyer, Seller string // the IDs of the orders
	Price         int64
	Quantity      int64
}

// resting is an order in the book.
type resting struct {
	Order
	number uint64 // the time of its arrival, without two at the same moment
	index  int    // its place in the heap, so that Cancel finds it
}

// queue is a heap with the best order of one side at the top.
type queue []*resting

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.Price != b.Price {
		return (a.Price > b.Price) == (a.Side == Buy)
	}
	return a.number < b.number
}
func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}
func (q *queue) Push(x any) {
	r := x.(*resting)
	r.index = len(*q)
	*q = append(*q, r)
}
func (q *queue) Pop() any {
	last := len(*q) - 1
	r := (*q)[last]
	(*q)[last] = nil
	*q = (*q)[:last]
	return r
}

// Book has the orders that wait.
type Book struct {
	sides  [2]queue
	orders map[string]*resting
	next   uint64
}

// New returns an empty Book.
func New() *Book { return &Book{orders: make(map[string]*resting)} }

// Submit adds an order, and returns the trades in the order in which they happen.
func (b *Book) Submit(o Order) (trades []Trade, ok bool) {
	if _, there := b.orders[o.ID]; there || o.Price <= 0 || o.Quantity <= 0 {
		return nil, false
	}
	others := &b.sides[1-o.Side]
	for o.Quantity > 0 && len(*others) > 0 {
		best := (*others)[0]
		if o.Side == Buy && best.Price > o.Price || o.Side == Sell && best.Price < o.Price {
			break
		}
		n := min(o.Quantity, best.Quantity)
		trade := Trade{Buyer: o.ID, Seller: best.ID, Price: best.Price, Quantity: n}
		if o.Side == Sell {
			trade.Buyer, trade.Seller = best.ID, o.ID
		}
		trades = append(trades, trade)
		o.Quantity -= n
		if best.Quantity -= n; best.Quantity == 0 { // otherwise it keeps its place
			heap.Pop(others)
			delete(b.orders, best.ID)
		}
	}
	if o.Quantity > 0 {
		b.next++
		r := &resting{Order: o, number: b.next}
		heap.Push(&b.sides[o.Side], r)
		b.orders[o.ID] = r
	}
	return trades, true
}

// Cancel removes an order, and returns how many shares it still wanted.
func (b *Book) Cancel(id string) (rest int64, ok bool) {
	r, ok := b.orders[id]
	if !ok {
		return 0, false
	}
	heap.Remove(&b.sides[r.Side], r.index)
	delete(b.orders, id)
	return r.Quantity, true
}

// Best returns the best price of one side.
func (b *Book) Best(side Side) (price int64, ok bool) {
	if q := b.sides[side]; len(q) > 0 {
		return q[0].Price, true
	}
	return 0, false
}

// Len returns the number of orders in the book.
func (b *Book) Len() int { return len(b.orders) }
