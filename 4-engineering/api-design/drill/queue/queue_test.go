package queue_test

import (
	"reflect"
	"slices"
	"sync"
	"testing"

	"golang-interview/4-engineering/api-design/drill/queue"
)

func TestOnlyWhatClientsNeed(t *testing.T) {
	typ := reflect.TypeFor[*queue.Queue[int]]()
	var methods, fields []string
	for m := range typ.Methods() {
		methods = append(methods, m.Name)
	}
	for f := range typ.Elem().Fields() {
		if f.IsExported() || f.Anonymous {
			fields = append(fields, f.Name)
		}
	}
	if want := []string{"Len", "Pop", "Push", "Snapshot"}; !slices.Equal(methods, want) {
		t.Errorf("the exported methods are %v; want only %v", methods, want)
	}
	if len(fields) > 0 {
		t.Errorf("clients can reach the fields %v", fields)
	}
}

func TestQueue(t *testing.T) {
	var q queue.Queue[int]
	if _, ok := q.Pop(); ok || len(q.Snapshot()) != 0 {
		t.Error("an empty queue has something in it")
	}
	next, first := 0, 0
	for round := range 50 {
		for range round%7 + 1 {
			q.Push(next)
			next++
		}
		var want []int
		for i := first; i < next; i++ {
			want = append(want, i)
		}
		if got := q.Snapshot(); !slices.Equal(got, want) || q.Len() != len(want) {
			t.Fatalf("Snapshot = %v, Len = %d; want %v", got, q.Len(), want)
		}
		for range round % 5 {
			if v, ok := q.Pop(); ok != (first < next) || ok && v != first {
				t.Fatalf("Pop = %d, %t; want %d", v, ok, first)
			}
			first = min(first+1, next)
		}
	}
}

func TestSnapshotBelongsToTheCaller(t *testing.T) {
	var q queue.Queue[string]
	q.Push("a")
	q.Push("b")
	s := q.Snapshot()
	s[0] = "changed"
	_ = append(s[:1], "changed too")
	s = q.Snapshot()
	q.Pop()
	q.Push("c")
	if !slices.Equal(s, []string{"a", "b"}) {
		t.Errorf("a snapshot has become %v; want a, b", s)
	}
	if got := q.Snapshot(); !slices.Equal(got, []string{"b", "c"}) {
		t.Errorf("the queue has %v; want b, c: a client has changed it through a snapshot", got)
	}
}

func TestConcurrentUse(t *testing.T) {
	var q queue.Queue[int]
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			for i := range 100 {
				q.Push(i)
				q.Snapshot()
				q.Pop()
			}
		})
	}
	wg.Wait()
	if q.Len() != 0 {
		t.Errorf("Len = %d; want 0", q.Len())
	}
}

// One goroutine only looks, as monitoring does. Nothing but the lock in Snapshot orders it with
// the others, so the race detector notices if there is none, whoever runs first.
func TestSnapshotWhileOthersPush(t *testing.T) {
	var q queue.Queue[int]
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 50 {
			for i, v := range q.Snapshot() {
				if v != i {
					t.Errorf("element %d of a snapshot is %d", i, v)
					return
				}
			}
		}
	})
	wg.Go(func() {
		for i := range 200 {
			q.Push(i)
		}
	})
	wg.Wait()
}
