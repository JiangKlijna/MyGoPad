package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLaunchFilesResolvesRelativeToWorkingDir(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "second.txt")
	writeTestFile(t, file, "second\n")
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got := launchFiles([]string{"second.txt", file, "-flag", sub, ""}, dir)
	want := []string{file, file}
	if !slices.Equal(got, want) {
		t.Errorf("launchFiles = %v, want %v", got, want)
	}
}

func TestSecondInstanceKeepsOpenTabsAndAddsFiles(t *testing.T) {
	a := newTestApp(t)
	a.startupDone = true
	dir := t.TempDir()
	firstPath := filepath.Join(dir, "first.txt")
	secondPath := filepath.Join(dir, "second.txt")
	thirdPath := filepath.Join(dir, "third.txt")
	writeTestFile(t, firstPath, "first\n")
	writeTestFile(t, secondPath, "second\n")
	writeTestFile(t, thirdPath, "third\n")

	first, err := a.openPath(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	// A later launch opens its file in the existing window without
	// replacing the tabs already open.
	a.handleSecondInstance([]string{"second.txt"}, dir)
	foundSecond := false
	var second *Document
	for _, d := range a.docs.Peek() {
		if d.Path == secondPath {
			foundSecond = true
			second = d
		}
	}
	if len(a.docs.Peek()) != 2 || !foundSecond || second == nil || a.active.Peek() != second {
		t.Fatalf("after second instance: docs=%d second=%v active=%v", len(a.docs.Peek()), foundSecond, a.active.Peek())
	}
	if a.docIndex(first) < 0 {
		t.Error("original tab was lost when second instance opened a file")
	}
	// Launching again with no files just focuses the existing window: no
	// extra tab is created.
	a.handleSecondInstance(nil, dir)
	if len(a.docs.Peek()) != 2 {
		t.Errorf("second instance without files changed tabs: docs=%d", len(a.docs.Peek()))
	}
	// Another file is appended as a third tab and activated.
	a.handleSecondInstance([]string{thirdPath}, dir)
	if len(a.docs.Peek()) != 3 || a.active.Peek().Path != thirdPath {
		t.Errorf("after third launch: docs=%d active=%q", len(a.docs.Peek()), a.active.Peek().Path)
	}
}

func TestLaunchQueueRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := queueInstanceLaunch(dir, []string{"a.txt", "-x"}, "/work"); err != nil {
		t.Fatal(err)
	}
	if err := queueInstanceLaunch(dir, []string{"b.txt"}, "/other"); err != nil {
		t.Fatal(err)
	}
	msgs := readQueuedLaunches(dir)
	if len(msgs) != 2 {
		t.Fatalf("queued launches = %d, want 2", len(msgs))
	}
	seen := map[string]string{}
	for _, m := range msgs {
		seen[m.Args[0]] = m.WorkingDir
	}
	if seen["a.txt"] != "/work" || seen["b.txt"] != "/other" {
		t.Errorf("queued messages = %+v", msgs)
	}
	if again := readQueuedLaunches(dir); len(again) != 0 {
		t.Errorf("queue not emptied: %+v", again)
	}
}

func TestStartupRestoresSessionAndAppendsFiles(t *testing.T) {
	first := newTestApp(t)
	dir := t.TempDir()
	one := filepath.Join(dir, "one.txt")
	two := filepath.Join(dir, "two.txt")
	three := filepath.Join(dir, "three.txt")
	writeTestFile(t, one, "one\n")
	writeTestFile(t, two, "two\n")
	writeTestFile(t, three, "three\n")
	if _, err := first.openPath(one); err != nil {
		t.Fatal(err)
	}
	if _, err := first.openPath(two); err != nil {
		t.Fatal(err)
	}
	first.saveSessionOnClose()

	// Simulate closing the app with two tabs and opening it again by passing
	// another file: the restored two tabs stay and the new file is appended.
	second := newTestAppAt(t, first.configDir)
	second.initDocs([]string{three})
	docs := second.docs.Peek()
	if len(docs) != 3 {
		t.Fatalf("startup with a file after closing two tabs = %d docs, want 3", len(docs))
	}
	paths := []string{docs[0].Path, docs[1].Path, docs[2].Path}
	for i, want := range []string{one, two, three} {
		if !pathsEqual(paths[i], want) {
			t.Errorf("doc %d path = %q, want %q", i, paths[i], want)
		}
	}
	if second.active.Peek() == nil || !pathsEqual(second.active.Peek().Path, three) {
		t.Errorf("active document = %+v, want newly opened three.txt", second.active.Peek())
	}

	// Passing a file that is already restored focuses its tab instead of
	// opening a duplicate (the previous run saved three tabs).
	third := newTestAppAt(t, first.configDir)
	third.initDocs([]string{one})
	if got := len(third.docs.Peek()); got != 3 {
		t.Errorf("startup with an already-restored file = %d docs, want 3 (no duplicate)", got)
	}
	if third.active.Peek() == nil || !pathsEqual(third.active.Peek().Path, one) {
		t.Errorf("already-open file was not focused: %+v", third.active.Peek())
	}
}

func TestSecondInstanceBeforeStartupIsQueued(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "late.txt")
	writeTestFile(t, path, "late\n")
	if a.startupDone {
		t.Fatal("newTestApp should start before startupDone")
	}
	// A launch arriving while the first instance is still starting queues the
	// file and does not touch the document list yet.
	a.handleSecondInstance([]string{"late.txt"}, dir)
	if len(a.docs.Peek()) != 0 || len(a.pendingSecond) != 1 {
		t.Fatalf("pre-startup launch: docs=%d pending=%d", len(a.docs.Peek()), len(a.pendingSecond))
	}
	a.initDocs(nil) // creates the initial untitled document
	a.startupDone = true
	a.flushPendingSecondLaunch()
	if len(a.docs.Peek()) != 2 {
		t.Fatalf("after startup flush: docs=%d, want untitled + late file", len(a.docs.Peek()))
	}
	if a.active.Peek() == nil || a.active.Peek().Path != path {
		t.Errorf("late file was not activated: %+v", a.active.Peek())
	}
	if len(a.pendingSecond) != 0 {
		t.Errorf("pending queue not cleared: %d", len(a.pendingSecond))
	}
}
