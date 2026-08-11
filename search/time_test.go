package search

import (
	"testing"
	"time"
)

func TestTimeManagerMovetime(t *testing.T) {
	tm := NewTimeManager(1*time.Second, 0, 0, 0, 0)

	if !tm.IsTimeLeft() {
		t.Fatal("expected time to be left initially")
	}

	time.Sleep(200 * time.Millisecond)
	if !tm.IsTimeLeft() {
		t.Fatal("expected time to be left after 200ms (1s limit)")
	}
}

func TestTimeManagerAllocation(t *testing.T) {
	// 5 seconds per side, 40 moves to go
	tm := NewTimeManager(0, 5*time.Second, 10*time.Second, 40, 0)

	if !tm.IsTimeLeft() {
		t.Fatal("expected time to be left initially")
	}

	// allocated time should be roughly 5s / 40 = 125ms
	if tm.allocated < 100*time.Millisecond {
		t.Fatal("allocated time seems too small")
	}
}
