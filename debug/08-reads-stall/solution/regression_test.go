package configstore

import (
	"testing"
	"time"
)

// stuckDisk blocks in Write until it is released.
type stuckDisk struct{ writing, release chan struct{} }

func (d stuckDisk) Write(p []byte) (int, error) {
	select {
	case d.writing <- struct{}{}:
	default:
	}
	<-d.release
	return len(p), nil
}

func TestAStuckBackupStopsNobody(t *testing.T) {
	s := New()
	s.SetAll(map[string]string{"a": "1"})
	d := stuckDisk{make(chan struct{}, 1), make(chan struct{})}
	defer close(d.release)
	go func() { _ = s.Backup(d) }()
	<-d.writing
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.SetAll(map[string]string{"a": "2"}) // the writer comes first
		s.Get("a")
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SetAll and Get wait for the backup")
	}
}
