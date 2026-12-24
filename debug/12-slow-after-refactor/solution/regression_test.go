package report

import (
	"io"
	"testing"
	"time"
)

func TestAnEventNeedsLittleMemory(t *testing.T) {
	events := make([]Event, 100)
	for i := range events {
		events[i] = Event{time.Unix(0, 0), "api", "served", map[string]string{"zone": "eu", "method": "GET"}}
	}
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			_ = Write(io.Discard, events)
		}
	})
	if perEvent := result.AllocedBytesPerOp() / int64(len(events)); perEvent > 1000 {
		t.Errorf("%d bytes for each event; want at most 1000", perEvent)
	}
}
