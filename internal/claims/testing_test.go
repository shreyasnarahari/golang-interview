package claims

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// goTest runs go test on a package that consists of the test file src.
func goTest(t *testing.T, src string, args ...string) (output string, err error) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module claim\n\ngo 1.27\n", "claim_test.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// 4-engineering/testing/NOTES.md: defer runs before a test's parallel subtests,
// t.Cleanup runs after them, and t.Context is cancelled in between.
func TestCleanupRunsAfterParallelSubtestsAndDeferBefore(t *testing.T) {
	var events []string
	var cancelledEarly, cancelledLate bool
	t.Run("parent", func(t *testing.T) {
		ctx := t.Context()
		t.Cleanup(func() {
			events = append(events, "cleanup")
			cancelledLate = ctx.Err() != nil
		})
		defer func() { events = append(events, "defer") }()
		t.Run("child", func(t *testing.T) {
			t.Parallel()
			events = append(events, "subtest")
			cancelledEarly = ctx.Err() != nil
		})
	})
	if got := strings.Join(events, " "); got != "defer subtest cleanup" {
		t.Errorf("order: %s", got)
	}
	if cancelledEarly || !cancelledLate {
		t.Errorf("context cancelled during the subtest: %v; in the cleanup: %v", cancelledEarly, cancelledLate)
	}
}

// 4-engineering/testing/NOTES.md and EXPLAIN.md: waiting for a mutex is not
// durable blocking, so the clock of the bubble stops and the test hangs. Waiting
// for a channel is, and an hour passes at once.
func TestMutexStopsTheClockOfABubble(t *testing.T) {
	src := func(lock, unlock string) string {
		return `package claim

import ("sync"; "testing"; "testing/synctest"; "time")

func TestClaim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		sem := make(chan bool, 1)
		_, _ = &mu, sem
		` + lock + `
		go func() { time.Sleep(time.Hour); ` + unlock + ` }()
		` + lock + `
	})
}
`
	}
	if out, err := goTest(t, src("sem <- true", "<-sem"), "-timeout=20s"); err != nil {
		t.Errorf("channel: %v\n%s", err, out)
	}
	if out, err := goTest(t, src("mu.Lock()", "mu.Unlock()"), "-timeout=2s"); err == nil || !strings.Contains(out, "test timed out after 2s") {
		t.Errorf("mutex: %v; want a timeout\n%s", err, out)
	}
}

// 4-engineering/testing/NOTES.md: a goroutine that is blocked for ever when the
// bubble ends fails the test.
func TestBubbleReportsLeaks(t *testing.T) {
	out, err := goTest(t, `package claim

import ("testing"; "testing/synctest")

func TestClaim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { go func() { <-make(chan int) }() })
}
`)
	if err == nil || !strings.Contains(out, "deadlock: main bubble goroutine has exited but blocked goroutines remain") {
		t.Errorf("%v\n%s", err, out)
	}
}

// 4-engineering/testing/NOTES.md: time passing in a bubble does not order memory.
func TestSleepInABubbleDoesNotOrderMemory(t *testing.T) {
	src := func(read string) string {
		return `package claim

import ("testing"; "testing/synctest"; "time")

func TestClaim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		time.AfterFunc(time.Hour, func() { n++ })
		` + read + `
		time.Sleep(2 * time.Hour)
		synctest.Wait()
		_ = n
	})
}
`
	}
	if out, err := goTest(t, src(""), "-race"); err != nil {
		t.Errorf("a read after synctest.Wait: %v\n%s", err, out)
	}
	if out, err := goTest(t, src("_ = n + 1; println(n)"), "-race"); err == nil || !strings.Contains(out, "DATA RACE") {
		t.Errorf("a read before the timer's write: %v; want a race report\n%s", err, out)
	}
}

// 4-engineering/testing/NOTES.md: the process exits with the result of m.Run, even
// if TestMain ignores it. Seeds of a fuzz target run without -fuzz.
func TestMainAndFuzzSeeds(t *testing.T) {
	out, err := goTest(t, `package claim

import "testing"

func TestMain(m *testing.M) { m.Run() }

func FuzzClaim(f *testing.F) {
	f.Add("seed")
	f.Fuzz(func(t *testing.T, s string) { t.Errorf("ran with %q", s) })
}
`)
	if err == nil || !strings.Contains(out, `ran with "seed"`) {
		t.Errorf("%v; want a failure\n%s", err, out)
	}
}
