// Package parallel has a helper that everybody in the company uses.
package parallel

import "context"

// Map calls f for each element of in, in parallel, and returns the results. After the first
// error, it returns that error. It stops early when ctx ends.
func Map[A, B any](ctx context.Context, in []A, f func(context.Context, A) (B, error)) ([]B, error) {
	results := make(chan B)
	errs := make(chan error)
	for _, a := range in {
		go func() {
			b, err := f(ctx, a)
			if err != nil {
				errs <- err
				return
			}
			results <- b
		}()
	}
	var out []B
	for len(out) < len(in) {
		select {
		case b := <-results:
			out = append(out, b)
		case err := <-errs:
			return nil, err
		case <-ctx.Done():
			return out, nil
		}
	}
	return out, nil
}
