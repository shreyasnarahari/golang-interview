package countries

import (
	"testing"
	"time"
)

// The test does not wait for an unlucky moment. It asks for the country in the middle
// of the load, when the original has published a table that is still empty.
func TestNobodySeesAHalfLoadedTable(t *testing.T) {
	loading, asked := make(chan struct{}), make(chan struct{})
	table := New(func(add func(code, name string)) {
		add("DE", "Germany")
		close(loading)
		<-asked
		add("NL", "Netherlands")
	})
	go table.Name("DE")
	<-loading
	result := make(chan bool, 1)
	go func() {
		_, ok := table.Name("NL")
		result <- ok
	}()
	select {
	case ok := <-result: // it did not wait for the end of the load
		if !ok {
			t.Error("NL is unknown while the table is loading")
		}
		close(asked)
	case <-time.After(50 * time.Millisecond): // it waits, as it should
		close(asked)
		if !<-result {
			t.Error("NL is unknown")
		}
	}
}
