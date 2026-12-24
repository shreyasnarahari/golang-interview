// Command show places three orders.
package main

import (
	"fmt"

	orderbook "golang-interview/debug/04-order-not-filled"
)

func main() {
	var book orderbook.Book
	for _, o := range []orderbook.Order{
		{ID: 1, Side: orderbook.Sell, Price: 31_000_00, Amount: 1},
		{ID: 2, Side: orderbook.Sell, Price: 30_000_00, Amount: 1},
		{ID: 3, Side: orderbook.Buy, Price: 30_500_00, Amount: 1},
	} {
		side := [...]string{"buy", "sell"}[o.Side]
		fmt.Printf("order %d: %-4s %d at %d.%02d -> trades: %v\n", o.ID, side, o.Amount, o.Price/100, o.Price%100, book.Place(o))
	}
}
