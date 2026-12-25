// Package offers asks all shops for the price of a product at the same time, and returns the
// offers, the cheapest one first. A shop that does not answer within two seconds is left out.
package offers

import (
	"context"
	"sort"
	"sync"
	"time"
)

type Offer struct {
	Shop  string
	Cents int
}

type Shop interface {
	Name() string
	Price(ctx context.Context, product string) (int, error)
}

func Find(ctx context.Context, shops []Shop, product string) ([]Offer, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var offers []Offer
	var lastErr error
	var wg sync.WaitGroup
	for _, shop := range shops {
		wg.Go(func() {
			cents, err := shop.Price(ctx, product)
			if err != nil {
				lastErr = err
				return
			}
			offers = append(offers, Offer{shop.Name(), cents})
		})
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	sort.Slice(offers, func(i, j int) bool { return offers[i].Cents <= offers[j].Cents })
	return offers, lastErr
}
