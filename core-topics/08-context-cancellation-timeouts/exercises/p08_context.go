package exercises

import (
	"context"
	"time"
)

// FetchDataWithTimeout simulates a network fetch that takes latency. It returns
// "success data" once that time has passed. If ctx ends first, it returns "" and
// ctx.Err() at that moment, without waiting for the rest.
func FetchDataWithTimeout(ctx context.Context, latency time.Duration) (string, error) {
	panic("TODO: implement FetchDataWithTimeout")
}

type contextKey string

const userIDKey contextKey = "user_id"

// WithUserContext returns a copy of ctx that carries userID. The key must not
// collide with a key from any other package, even one with the same text.
func WithUserContext(ctx context.Context, userID string) context.Context {
	panic("TODO: implement WithUserContext")
}

// GetUserFromContext returns the user ID stored by WithUserContext, or an error
// if there is none.
func GetUserFromContext(ctx context.Context) (string, error) {
	panic("TODO: implement GetUserFromContext")
}
