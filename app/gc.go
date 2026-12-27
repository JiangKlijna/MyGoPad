package app

import (
	"runtime/debug"
	"time"
)

// gcAfterCloseDelay gives the window event loop time to finish presenting the
// frame that dropped a closed tab's editor tree before collecting. The
// previous frame still references the document during AfterFrame itself, so
// collecting right there would find it alive and free nothing.
var gcAfterCloseDelay = 20 * time.Millisecond

// triggerGC runs a garbage collection pass and returns the freed heap pages
// to the operating system. runtime.GC alone only frees objects for Go's heap;
// debug.FreeOSMemory also runs the scavenger so a closed large log's memory
// actually drops in the process working set.
func (a *App) triggerGC() {
	if a.gc != nil {
		a.gc()
		a.gcRuns.Add(1)
		return
	}
	debug.FreeOSMemory()
	a.gcRuns.Add(1)
}

// requestCloseGC schedules collection after the next UI frame. Closing a tab
// removes the document from the model immediately, but the previous frame's
// editor tree still references it until the window presents the new frame, so
// collecting synchronously in closeDocumentTab would find the closed buffer
// still reachable and free nothing.
func (a *App) requestCloseGC() {
	if a.gc != nil {
		a.gc()
		return
	}
	a.gcPending.Store(true)
}

// flushPendingGC runs a collection requested by closing a tab, once the frame
// that removed the old editor has been presented. The view calls it from an
// AfterFrame hook on every frame; when nothing is pending it is one atomic
// read.
func (a *App) flushPendingGC() {
	if !a.gcPending.Swap(false) {
		return
	}
	if a.gc != nil {
		a.triggerGC()
		return
	}
	time.AfterFunc(gcAfterCloseDelay, a.triggerGC)
}

// runGC is the Tools ribbon GC button: it runs a collection, releases unused
// memory to the OS and confirms it with a toast.
func (a *App) runGC() {
	a.triggerGC()
	a.toast("Garbage collection completed (memory released)")
}
