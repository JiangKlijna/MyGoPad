package app

import (
	"testing"
	"time"
)

func TestInactiveWindowRequestsGC(t *testing.T) {
	oldDelay := gcInactiveDelay
	gcInactiveDelay = 5 * time.Millisecond
	defer func() { gcInactiveDelay = oldDelay }()

	a := newTestApp(t)
	// Use the real timer path so overlapping blur/minimize/hide events
	// collapse into one collection.
	a.gc = nil
	before := a.gcRuns.Load()
	a.requestInactiveGC()
	a.requestInactiveGC()
	deadline := time.Now().Add(2 * time.Second)
	for a.gcRuns.Load() == before && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if a.gcRuns.Load() != before+1 {
		t.Fatalf("background GC runs = %d, want %d", a.gcRuns.Load(), before+1)
	}
	// Wait past the delay: no trailing second run.
	time.Sleep(15 * time.Millisecond)
	if a.gcRuns.Load() != before+1 {
		t.Errorf("background GC ran more than once: runs=%d", a.gcRuns.Load())
	}
}

func TestInactiveWindowUsesInjectedGC(t *testing.T) {
	a := newTestApp(t)
	runs := 0
	a.gc = func() { runs++ }
	a.requestInactiveGC()
	if runs != 1 || a.gcRuns.Load() != 1 {
		t.Errorf("injected GC runs=%d counter=%d, want 1/1", runs, a.gcRuns.Load())
	}
}
