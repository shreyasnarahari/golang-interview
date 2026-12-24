// Package transaction runs steps that cannot be undone by a database, such as calls of
// several services, and takes back the finished ones if a later one fails.
//
//  1. The steps run in their order, until one fails.
//  2. After a failure, the finished steps are undone in reverse order. The one that failed
//     is not, and neither are those that never began. A step without an Undo is skipped.
//  3. Every Undo gets its chance, also if another one fails or panics.
//  4. The error matches the failure and every failure of an Undo, with errors.Is and
//     errors.AsType, and its message has the names of those steps.
//  5. If ctx ends between two steps, the next one does not begin. That counts as a failure,
//     which matches the cause of ctx.
//  6. Undo works after ctx has ended: its context has the values of ctx and not its
//     cancellation.
//  7. If a Do panics, the finished steps are undone, and then the panic goes on with the
//     original value. Errors of an Undo go to OnUndoError in this case too.
package transaction

import "context"

// Step is one part of the work. Do is required.
type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error
}

// Transaction is a list of steps.
type Transaction struct {
	Steps []Step
	// OnUndoError is called for each Undo that fails, if it is not nil. Somebody has to
	// repair by hand what could not be undone.
	OnUndoError func(step string, err error)
}

// Run runs the steps.
func (t *Transaction) Run(ctx context.Context) error {
	panic("TODO: implement Run")
}
