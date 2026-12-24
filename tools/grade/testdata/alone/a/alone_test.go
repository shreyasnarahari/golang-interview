package alone

import (
	"os"
	"testing"
	"time"
)

func TestAlone(t *testing.T) {
	dir := os.Getenv("GRADE_TEST_DIR")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("%s is not alone: %v", name, err)
	}
	time.Sleep(100 * time.Millisecond)
	if err := os.Remove(dir); err != nil {
		t.Error(err)
	}
}
