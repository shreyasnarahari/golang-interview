package exercises

import (
	"context"
	"errors"
	"time"
)

// FetchDataWithTimeout simulates a network fetch that takes latency. It returns
// "success data" once that time has passed. If ctx ends first, it returns "" and
// ctx.Err() at that moment, without waiting for the rest.
func FetchDataWithTimeout(ctx context.Context, latency time.Duration) (string, error) {
	select {
	case <-time.After(latency):
		return "success data", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

type contextKey string

const userIDKey contextKey = "user_id"

// WithUserContext returns a copy of ctx that carries userID. The key must not
// collide with a key from any other package, even one with the same text.
func WithUserContext(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// GetUserFromContext returns the user ID stored by WithUserContext, or an error
// if there is none.
func GetUserFromContext(ctx context.Context) (string, error) {
	val := ctx.Value(userIDKey)
	if str, ok := val.(string); ok {
		return str, nil
	}
	return "", errors.New("user ID not found in context")
}
