package drill

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"
	"testing/synctest"
	"time"
)

// wait returns when ctx ends, like a database driver.
func wait(ctx context.Context) error {
	<-ctx.Done()
	return fmt.Errorf("driver: %w", ctx.Err())
}

func TestQueryNamesTheOneWhoGaveUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := Query(t.Context(), time.Second, wait); !errors.Is(err, ErrTimeout) {
			t.Errorf("own limit: %v; want ErrTimeout", err)
		}

		gone := errors.New("client went away")
		ctx, cancel := context.WithCancelCause(t.Context())
		time.AfterFunc(time.Second, func() { cancel(gone) })
		if err := Query(ctx, time.Minute, wait); !errors.Is(err, gone) || errors.Is(err, ErrTimeout) {
			t.Errorf("cancelled caller: %v; want %v", err, gone)
		}

		ctx, stop := context.WithTimeout(t.Context(), time.Second)
		defer stop()
		if err := Query(ctx, time.Minute, wait); !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrTimeout) {
			t.Errorf("deadline of the caller: %v; want DeadlineExceeded and not ErrTimeout", err)
		}
	})
}

func TestQueryKeepsOtherErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		syntax := errors.New("syntax error")
		slow := func(context.Context) error {
			time.Sleep(time.Minute) // past the limit, and the error has another reason
			return syntax
		}
		if err := Query(t.Context(), time.Second, slow); err != syntax {
			t.Errorf("error = %v; want %v", err, syntax)
		}
		if err := Query(t.Context(), time.Second, func(context.Context) error { return nil }); err != nil {
			t.Errorf("error = %v; want nil", err)
		}
	})
}

type key struct{}

func TestDetach(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		request, end := context.WithCancel(context.WithValue(t.Context(), key{}, "id-7"))
		ctx, cancel := Detach(request, time.Minute)
		defer cancel()
		end()
		if ctx.Err() != nil {
			t.Error("the detached context ended with the request")
		}
		if ctx.Value(key{}) != "id-7" {
			t.Error("the detached context has lost the values of the request")
		}
		start := time.Now()
		<-ctx.Done()
		if d := time.Since(start); d != time.Minute {
			t.Errorf("the detached context ended after %v; want 1m", d)
		}
	})
}

func TestReadContextStopsWithItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _, _ = client.Close(), server.Close() }()
		gone := errors.New("client went away")
		ctx, cancel := context.WithCancelCause(t.Context())
		time.AfterFunc(time.Second, func() { cancel(gone) })

		start := time.Now()
		buf := make([]byte, 10)
		if n, err := ReadContext(ctx, server, buf); n != 0 || !errors.Is(err, gone) {
			t.Errorf("ReadContext = %d, %v; want 0, %v", n, err, gone)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("returned after %v; want 1s", d)
		}

		go func() { _, _ = client.Write([]byte("hello")) }()
		if n, err := ReadContext(t.Context(), server, buf); string(buf[:n]) != "hello" || err != nil {
			t.Errorf("the next read = %q, %v; want hello, nil", buf[:n], err)
		}
	})
}

func TestReadContextDoesNotActLater(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _, _ = client.Close(), server.Close() }()
		buf := make([]byte, 10)
		ctx, cancel := context.WithCancel(t.Context())
		go func() { _, _ = client.Write([]byte("one")) }()
		if n, err := ReadContext(ctx, server, buf); string(buf[:n]) != "one" || err != nil {
			t.Errorf("ReadContext = %q, %v; want one, nil", buf[:n], err)
		}
		cancel() // long after the read
		synctest.Wait()
		go func() { _, _ = client.Write([]byte("two")) }()
		if n, err := server.Read(buf); string(buf[:n]) != "two" || err != nil {
			t.Errorf("a plain read = %q, %v; want two, nil: the old context still has an effect", buf[:n], err)
		}
	})
}

func TestReadContextPassesOnOtherErrors(t *testing.T) {
	client, server := net.Pipe()
	_ = client.Close()
	if _, err := ReadContext(t.Context(), server, make([]byte, 1)); err == nil || errors.Is(err, context.Canceled) {
		t.Errorf("error = %v; want the EOF of the connection", err)
	}
}
