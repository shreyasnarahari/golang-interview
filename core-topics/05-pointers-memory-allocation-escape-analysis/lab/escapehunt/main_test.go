package main

import (
	"os"
	"testing"
)

// The lab's functions, called through variables so that they are not inlined.
// Inlined into a caller that drops the result or passes a constant, most of them
// would not allocate at all.
var (
	callSum           = sum
	callNewCounter    = newCounter
	callReport        = report
	callFixedWindow   = fixedWindow
	callDynamicWindow = dynamicWindow
	callLocalWindow   = localWindow
	callBigBuffer     = bigBuffer
	callCounter       = counter
	callLeak          = leak
	callSend          = send
)

// TestAnswerKey checks the run-time column of the answer key in ../README.md.
func TestAnswerKey(t *testing.T) {
	stdout := os.Stdout
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = null // report prints
	t.Cleanup(func() { os.Stdout = stdout; _ = null.Close() })

	for _, tt := range []struct {
		name string
		call func()
		want float64
	}{
		{"1 sum", func() { callSum(1, 2) }, 0},
		{"2 newCounter", func() { callNewCounter() }, 1},
		{"3 report", func() { callReport() }, 0},
		{"4 fixedWindow", func() { callFixedWindow() }, 0},
		{"5 dynamicWindow(4)", func() { callDynamicWindow(4) }, 1},
		{"5 dynamicWindow(16)", func() { callDynamicWindow(16) }, 1},
		{"6 localWindow(4)", func() { callLocalWindow(4) }, 0},
		{"6 localWindow(5)", func() { callLocalWindow(5) }, 1},
		{"6 localWindow(16)", func() { callLocalWindow(16) }, 1},
		{"7 bigBuffer", func() { callBigBuffer() }, 1},
		{"8 counter", func() { callCounter() }, 2},
		{"9 leak", func() { callLeak() }, 1},
		{"10 send", func() { callSend() }, 3},
	} {
		if got := testing.AllocsPerRun(100, tt.call); got != tt.want {
			t.Errorf("%s made %v allocations; the answer key says %v", tt.name, got, tt.want)
		}
	}
}
