package transaction

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// journal makes steps that write down what happens to them.
type journal struct{ log []string }

func (j *journal) step(name string, do, undo error) Step {
	return Step{
		Name: name,
		Do:   func(context.Context) error { j.log = append(j.log, name); return do },
		Undo: func(context.Context) error { j.log = append(j.log, "undo "+name); return undo },
	}
}

func (j *journal) want(t *testing.T, log ...string) {
	t.Helper()
	if !slices.Equal(j.log, log) {
		t.Errorf("what happened: %q; want %q", j.log, log)
	}
}

func Test1And2Order(t *testing.T) {
	failure := errors.New("no room")
	var j journal
	tx := Transaction{Steps: []Step{j.step("flight", nil, nil), j.step("car", nil, nil)}}
	if err := tx.Run(t.Context()); err != nil {
		t.Errorf("Run = %v; want nil", err)
	}
	j.want(t, "flight", "car")

	j = journal{}
	tx.Steps = []Step{j.step("flight", nil, nil), j.step("car", nil, nil), j.step("hotel", failure, nil), j.step("mail", nil, nil)}
	err := tx.Run(t.Context())
	if !errors.Is(err, failure) || !strings.Contains(err.Error(), "hotel") {
		t.Errorf("Run = %v; want the failure of hotel", err)
	}
	j.want(t, "flight", "car", "hotel", "undo car", "undo flight")

	j = journal{}
	tx.Steps = []Step{j.step("a", nil, nil), {Name: "mail", Do: func(context.Context) error { return nil }}, j.step("b", failure, nil)}
	if err := tx.Run(t.Context()); !errors.Is(err, failure) {
		t.Errorf("Run = %v; want %v", err, failure)
	}
	j.want(t, "a", "b", "undo a")

	if err := new(Transaction).Run(t.Context()); err != nil {
		t.Errorf("no steps: %v; want nil", err)
	}
}

type undoError struct{ code int }

func (e *undoError) Error() string { return "refund refused" }

func Test3And4EveryFailureIsReported(t *testing.T) {
	failure := errors.New("no room")
	var j journal
	var reported []string
	tx := Transaction{
		Steps: []Step{
			j.step("flight", nil, errors.New("airline is closed")),
			j.step("train", nil, nil),
			j.step("car", nil, &undoError{7}),
			j.step("boat", nil, nil),
			j.step("hotel", failure, nil),
		},
		OnUndoError: func(step string, err error) {
			if err == nil {
				t.Errorf("OnUndoError(%q, nil)", step)
			}
			reported = append(reported, step)
		},
	}
	broken := errors.New("cable is cut")
	tx.Steps[1].Undo = func(context.Context) error { panic(broken) }
	tx.Steps[3].Undo = func(context.Context) error { panic("engine on fire") }

	err := tx.Run(t.Context())
	j.want(t, "flight", "train", "car", "boat", "hotel", "undo car", "undo flight")
	if !errors.Is(err, failure) || !errors.Is(err, broken) {
		t.Errorf("Run = %v; want it to match the failure and the panic with an error", err)
	}
	if e, ok := errors.AsType[*undoError](err); !ok || e.code != 7 {
		t.Errorf("the error of an Undo cannot be found in %v", err)
	}
	for _, part := range []string{"hotel", "no room", "car", "refund refused", "flight", "airline is closed", "boat", "engine on fire", "train"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("the message lacks %q:\n%v", part, err)
		}
	}
	if want := []string{"boat", "car", "train", "flight"}; !slices.Equal(reported, want) {
		t.Errorf("OnUndoError was called for %q; want %q", reported, want)
	}
}

type key struct{}

func Test5And6Cancellation(t *testing.T) {
	gone := errors.New("customer hung up")
	ctx, cancel := context.WithCancelCause(context.WithValue(t.Context(), key{}, "trip-9"))
	var j journal
	tx := Transaction{Steps: []Step{j.step("flight", nil, nil), j.step("car", nil, nil), j.step("hotel", nil, nil)}}
	tx.Steps[1].Do = func(context.Context) error { cancel(gone); return nil }
	tx.Steps[1].Undo = func(ctx context.Context) error {
		if ctx.Err() != nil || ctx.Value(key{}) != "trip-9" {
			t.Errorf("the context of Undo has the error %v and the value %v; want nil and trip-9", ctx.Err(), ctx.Value(key{}))
		}
		return nil
	}
	if err := tx.Run(ctx); !errors.Is(err, gone) {
		t.Errorf("Run = %v; want the cause %v", err, gone)
	}
	j.want(t, "flight", "undo flight")

	// If the last step is finished, everything is finished.
	ctx, cancel = context.WithCancelCause(t.Context())
	tx.Steps = tx.Steps[:2]
	tx.Steps[1].Do = func(context.Context) error { cancel(gone); return nil }
	j = journal{}
	if err := tx.Run(ctx); err != nil {
		t.Errorf("cancelled during the last step: %v; want nil", err)
	}
	j.want(t, "flight")
}

func Test7PanicGoesOn(t *testing.T) {
	type bug struct{ line int }
	original := &bug{42}
	late := errors.New("too late")
	var j journal
	var reported []error
	tx := Transaction{
		Steps:       []Step{j.step("flight", nil, nil), j.step("car", nil, late), j.step("hotel", nil, nil)},
		OnUndoError: func(_ string, err error) { reported = append(reported, err) },
	}
	tx.Steps[2].Do = func(context.Context) error { panic(original) }
	defer func() {
		if v := recover(); v != original {
			t.Errorf("recovered %v; want the original value", v)
		}
		j.want(t, "flight", "car", "undo car", "undo flight")
		if len(reported) != 1 || !errors.Is(reported[0], late) {
			t.Errorf("OnUndoError got %v; want one error", reported)
		}
	}()
	err := tx.Run(t.Context())
	t.Errorf("Run returned %v; want a panic", err)
}
