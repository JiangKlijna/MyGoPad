package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// secondLaunch is one command line forwarded by a later launch while the
// first instance is still starting up.
type secondLaunch struct {
	args       []string
	workingDir string
}

// launchFiles resolves the file arguments of a command line. Relative paths
// are resolved against workingDir when it is set (the working directory
// forwarded by a second instance), otherwise against the current process's
// working directory. Flags and folders are ignored.
func launchFiles(args []string, workingDir string) []string {
	var files []string
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		p := arg
		if !filepath.IsAbs(p) && workingDir != "" {
			p = filepath.Join(workingDir, p)
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		// Folders are not opened as documents. The file tree follows the
		// folder of the active file, so a folder argument is ignored.
		if st, err := os.Stat(abs); err == nil && st.IsDir() {
			continue
		}
		files = append(files, abs)
	}
	return files
}

// handleSecondInstance is the MyGo OnSecondInstance callback: a later launch
// hands its command line to the already-running instance, which focuses its
// window and opens the forwarded files in new tabs without touching the tabs
// it already has. Calls arriving before startup finishes are queued until the
// window exists.
func (a *App) handleSecondInstance(args []string, workingDir string) {
	if !a.startupDone {
		a.pendingSecond = append(a.pendingSecond, secondLaunch{
			args:       slices.Clone(args),
			workingDir: workingDir,
		})
		return
	}
	a.openSecondInstance(args, workingDir)
}

// flushPendingSecondLaunch opens command lines that arrived while MyGoPad was
// still starting. Call once after the main window and initial documents exist.
func (a *App) flushPendingSecondLaunch() {
	if len(a.pendingSecond) == 0 {
		return
	}
	pending := a.pendingSecond
	a.pendingSecond = nil
	for _, p := range pending {
		a.openSecondInstance(p.args, p.workingDir)
	}
}

// openSecondInstance brings the existing window to the front and opens any
// files passed by the later launch, keeping all currently open tabs.
func (a *App) openSecondInstance(args []string, workingDir string) {
	if a.win != nil {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Show()
		a.win.Focus()
	}
	for _, p := range launchFiles(args, workingDir) {
		if _, err := a.openPath(p); err != nil {
			a.reportError("Open "+filepath.Base(p), err)
		}
	}
}
