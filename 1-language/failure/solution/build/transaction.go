// Package transaction is the reference solution.
package transaction

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// Step is one part of the work.
type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error
}

// Transaction is a list of steps.
type Transaction struct {
	Steps       []Step
	OnUndoError func(step string, err error)
}

// Run runs the steps.
func (t *Transaction) Run(ctx context.Context) (err error) {
	done := 0 // how many steps have finished
	defer func() {
		// Also reached during a panic, which goes on afterwards. There is no recover, so
		// neither its value nor its stack can get lost.
		if done < len(t.Steps) {
			err = errors.Join(err, t.undo(context.WithoutCancel(ctx), t.Steps[:done]))
		}
	}()
	for _, step := range t.Steps {
		if ctx.Err() != nil {
			return fmt.Errorf("before %s: %w", step.Name, context.Cause(ctx))
		}
		if err := step.Do(ctx); err != nil {
			return fmt.Errorf("%s: %w", step.Name, err)
		}
		done++
	}
	return nil
}

// undo takes back all steps, the last one first, and returns every error.
func (t *Transaction) undo(ctx context.Context, steps []Step) error {
	var errs []error
	for _, step := range slices.Backward(steps) {
		if step.Undo == nil {
			continue
		}
		if err := safely(ctx, step.Undo); err != nil {
			err = fmt.Errorf("undo %s: %w", step.Name, err)
			errs = append(errs, err)
			if t.OnUndoError != nil {
				t.OnUndoError(step.Name, err)
			}
		}
	}
	return errors.Join(errs...)
}

// safely turns a panic into an error, so that the other steps can still be undone.
func safely(ctx context.Context, undo func(context.Context) error) (err error) {
	defer func() {
		switch v := recover().(type) {
		case nil:
		case error:
			err = fmt.Errorf("panic: %w", v)
		default:
			err = fmt.Errorf("panic: %v", v)
		}
	}()
	return undo(ctx)
}
