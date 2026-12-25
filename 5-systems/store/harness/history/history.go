// Package history records what concurrent clients of a key-value store saw, and checks
// whether it can be explained: is there an order in which the operations could have
// happened one after the other, each at some moment between its call and its return?
// If there is one for every key, the history is linearizable.
//
// The search is the one by Wing and Gong, with the memory that Lowe added: a set of
// operations that has led to a certain state once does not need to be tried again.
package history

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// Kind is what an operation does.
type Kind int

const (
	Get Kind = iota
	Set
	Delete
	CompareAndSwap
)

// Op is one operation of one client.
type Op struct {
	Kind Kind
	Key  string
	Old  string // argument of CompareAndSwap
	New  string // argument of Set and CompareAndSwap

	Value string // result of Get
	OK    bool   // Get: found. Delete: there was something. CompareAndSwap: swapped.

	// Unknown says that the client got no answer. The operation may have happened at
	// any time after its call, or never.
	Unknown bool

	Call, Return int64 // logical times; see Recorder
}

func (op Op) String() string {
	var s string
	switch op.Kind {
	case Get:
		s = fmt.Sprintf("Get(%s) = %q, %t", op.Key, op.Value, op.OK)
	case Set:
		s = fmt.Sprintf("Set(%s, %q)", op.Key, op.New)
	case Delete:
		s = fmt.Sprintf("Delete(%s) = %t", op.Key, op.OK)
	case CompareAndSwap:
		s = fmt.Sprintf("CompareAndSwap(%s, %q, %q) = %t", op.Key, op.Old, op.New, op.OK)
	}
	if op.Unknown {
		return fmt.Sprintf("[%d, ?] %s without an answer", op.Call, s)
	}
	return fmt.Sprintf("[%d, %d] %s", op.Call, op.Return, s)
}

// Recorder collects operations. Its zero value is ready to use.
//
// Its clock is a counter that every client increases. That gives exact orders, but it
// also synchronizes the clients, so the race detector finds less while one is in use.
// Look for data races in a test without a Recorder.
type Recorder struct {
	clock atomic.Int64
	mu    sync.Mutex
	ops   []Op
}

// Do records op. The function performs it and fills in its results.
func (r *Recorder) Do(op Op, perform func(op *Op)) {
	op.Call = r.clock.Add(1)
	perform(&op)
	op.Return = r.clock.Add(1)
	r.mu.Lock()
	r.ops = append(r.ops, op)
	r.mu.Unlock()
}

// Ops returns everything that was recorded so far.
func (r *Recorder) Ops() []Op {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.ops)
}

// Error is a history without an explanation.
type Error struct {
	Key string
	Ops []Op // all operations on that key, by the time of their call
}

func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "the history of key %q is not linearizable:", e.Key)
	for _, op := range e.Ops {
		fmt.Fprintf(&b, "\n\t%v", op)
	}
	return b.String()
}

// Check returns an *Error if the history of some key is not linearizable. Every key is
// absent at the beginning. Keys are independent, so each one is searched by itself.
//
// The time grows with the number of operations that overlap. Prefer many short histories
// with a few clients over a long one with many.
func Check(ops []Op) error {
	keys := make(map[string][]Op)
	for _, op := range ops {
		if op.Kind == Get && op.Unknown {
			continue // changed nothing and saw nothing
		}
		keys[op.Key] = append(keys[op.Key], op)
	}
	for key, ops := range keys {
		slices.SortFunc(ops, func(a, b Op) int { return cmp.Compare(a.Call, b.Call) })
		if !explain(ops) {
			return &Error{Key: key, Ops: ops}
		}
	}
	return nil
}

// state is what a key can be: absent, or present with a value.
type state struct {
	present bool
	value   string
}

// step returns the state after op, and whether op can have its results in state s.
func (s state) step(op Op) (state, bool) {
	switch op.Kind {
	case Get:
		return s, op.OK == s.present && (!s.present || op.Value == s.value)
	case Set:
		return state{true, op.New}, true
	case Delete:
		return state{}, op.Unknown || op.OK == s.present
	case CompareAndSwap:
		swaps := s.present && s.value == op.Old
		if !op.Unknown && op.OK != swaps {
			return s, false
		}
		if swaps {
			return state{true, op.New}, true
		}
		return s, true
	}
	panic("history: unknown kind of operation")
}

// event is the call or the return of an operation, in a list by time.
type event struct {
	op         int
	ret        *event // of a call, unless there was no answer; nil for a return
	call       bool
	time       int64
	prev, next *event
}

func (e *event) unlink() {
	e.prev.next = e.next
	if e.next != nil {
		e.next.prev = e.prev
	}
}

func (e *event) relink() {
	e.prev.next = e
	if e.next != nil {
		e.next.prev = e
	}
}

// timeline returns the head of a list with the calls and returns of all ops.
func timeline(ops []Op) *event {
	var events []*event
	for i, op := range ops {
		call := &event{op: i, call: true, time: op.Call}
		events = append(events, call)
		if !op.Unknown {
			call.ret = &event{op: i, time: op.Return}
			events = append(events, call.ret)
		}
	}
	slices.SortFunc(events, func(a, b *event) int { return cmp.Compare(a.time, b.time) })
	head := new(event)
	last := head
	for _, e := range events {
		last.next, e.prev = e, last
		last = e
	}
	return head
}

// explain looks for an order of the operations on one key.
func explain(ops []Op) bool {
	head := timeline(ops)
	missing := 0 // operations with an answer that have no place in the order yet
	for _, op := range ops {
		if !op.Unknown {
			missing++
		}
	}
	type choice struct {
		event  *event
		before state
	}
	var order []choice
	var now state
	placed := make([]uint64, (len(ops)+63)/64)
	seen := make(map[string]bool)

	e := head.next
	for missing > 0 {
		if e != nil && e.call {
			// This operation has begun, and none that is still missing ended before it
			// did. So it can be the next one, if its results fit.
			if after, ok := now.step(ops[e.op]); ok {
				placed[e.op/64] |= 1 << (e.op % 64)
				if id := identity(placed, after); !seen[id] {
					seen[id] = true
					order = append(order, choice{e, now})
					now = after
					e.unlink()
					if e.ret != nil {
						e.ret.unlink()
						missing--
					}
					e = head.next
					continue
				}
				placed[e.op/64] &^= 1 << (e.op % 64)
			}
			e = e.next
			continue
		}
		// An operation has returned and has no place, or there is nothing left to try:
		// the last choice was wrong.
		if len(order) == 0 {
			return false
		}
		last := order[len(order)-1]
		order = order[:len(order)-1]
		e, now = last.event, last.before
		placed[e.op/64] &^= 1 << (e.op % 64)
		if e.ret != nil {
			e.ret.relink()
			missing++
		}
		e.relink()
		e = e.next
	}
	return true
}

func identity(placed []uint64, s state) string {
	b := make([]byte, 0, 8*len(placed)+1+len(s.value))
	for _, word := range placed {
		b = binary.LittleEndian.AppendUint64(b, word)
	}
	if s.present {
		b = append(b, 1)
	}
	return string(append(b, s.value...))
}
