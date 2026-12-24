package orderbook

import "testing"

func TestABetterPriceOvertakes(t *testing.T) {
	var sells, buys Book
	sells.Place(Order{ID: 1, Side: Sell, Price: 310, Amount: 1})
	sells.Place(Order{ID: 2, Side: Sell, Price: 300, Amount: 1})
	if got := sells.Place(Order{ID: 3, Side: Buy, Price: 305, Amount: 1}); len(got) != 1 || got[0].SellID != 2 {
		t.Errorf("trades = %v; want one with the cheaper order 2", got)
	}
	buys.Place(Order{ID: 1, Side: Buy, Price: 290, Amount: 1})
	buys.Place(Order{ID: 2, Side: Buy, Price: 300, Amount: 1})
	if got := buys.Place(Order{ID: 3, Side: Sell, Price: 295, Amount: 1}); len(got) != 1 || got[0].BuyID != 2 {
		t.Errorf("trades = %v; want one with the higher order 2", got)
	}
}
