// MyGoPad is a fast text editor with a BowPad-style ribbon interface, built
// entirely with MyGo's native UI (no webview, no HTML or JavaScript).
package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/packaging"
)

func Main() {
	if handled, err := packaging.RunCLI(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, "package:", err)
			os.Exit(1)
		}
		return
	}
	// One MyGoPad per user: a later launch hands its files and working
	// directory to the running window and exits instead of opening a second
	// window with a fresh tab list. This lightweight lock/inbox avoids
	// MyGo's net-based single-instance transport, which costs ~0.5 MiB.
	configDir := configDirectory()
	acquired, lockErr := acquireSingleInstanceLock(configDir)
	if lockErr != nil {
		log.Printf("mygopad: single instance lock: %v", lockErr)
	}
	if !acquired {
		wd, _ := os.Getwd()
		if err := queueInstanceLaunch(configDir, os.Args[1:], wd); err != nil {
			log.Printf("mygopad: forward launch to running instance: %v", err)
		}
		allowForegroundFromSecondInstance()
		return
	}
	a := newApp(configDir)
	a.applyNativeTheme = func(sel themeSelection) {
		src := mygo.ThemeSystem
		if dark, fixed := nativeThemeIsDark(sel); fixed {
			if dark {
				src = mygo.ThemeDark
			} else {
				src = mygo.ThemeLight
			}
		}
		mygo.Theme.SetSource(src)
		if a.win != nil {
			a.win.SetWindowButtonsTheme(src)
		}
	}
	a.writeClipboard = func(text string) {
		if c := ui.Current(); c != nil {
			c.WriteClipboard(text)
		}
	}
	a.readClipboard = func() string {
		return mygo.Clipboard.ReadText()
	}
	// Mirror BowPad's WM_CLIPBOARDUPDATE history: every clipboard text change,
	// from MyGoPad or another app, is recorded on the main thread.
	a.clipboardHistoryOff = mygo.Clipboard.OnChanged(func() {
		a.captureClipboard(mygo.Clipboard.ReadText())
	})

	// Platform services.
	a.openURL = func(url string) error { return mygo.Shell.OpenExternal(url) }
	a.revealPath = func(path string) error { return mygo.Shell.RevealItem(path) }
	a.openPathExternal = func(path string) error { return mygo.Shell.OpenPath(path) }
	a.launchConsole = platformLaunchConsole
	a.printPath = platformPrintFile
	a.nativePrint = platformNativePrinter()
	a.nativePrintDefault = platformNativeDefaultPrinter()
	a.runShell = platformRunShell

	mygo.App.WhenReady(func() {
		a.initDocs(os.Args[1:])
		a.applyNativeTheme(themeSelectionFor(a.cfg))
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "MyGoPad",
			Width:     1360,
			Height:    860,
			MinWidth:  760,
			MinHeight: 480,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.attachWindow()
		a.maybeFirstRunRegistration()
		if w := a.startupWarning; w != "" {
			a.startupWarning = ""
			a.win.Update(func() { a.toast(w) })
		}
		a.startupDone = true
		a.flushPendingSecondLaunch()
		a.applyQueuedLaunches()
		a.watchLaunchQueue()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// attachWindow wires the main window's close confirmation and file-drop
// handling.
func (a *App) attachWindow() {
	w := a.win
	_ = w.SetIcon(logoPNG(256))
	// With a window available, an untitled start shows the last folder or the
	// working directory in the left file tree by default.
	if a.rootDir.Peek() == "" {
		a.syncTreeRoot()
	}
	a.fullScreenOn.Set(w.IsFullScreen())
	w.OnEnterFullScreen(func() { a.fullScreenOn.Set(true) })
	w.OnLeaveFullScreen(func() { a.fullScreenOn.Set(false) })
	// Give memory back when MyGoPad goes to the background, is minimized or
	// merely loses focus to another application.
	w.OnBlur(a.requestInactiveGC)
	w.OnHide(a.requestInactiveGC)
	w.OnMinimize(a.requestInactiveGC)
	for _, d := range a.docs.Peek() {
		a.startWatch(d)
	}
	w.OnClosed(func() {
		if a.watchCancel != nil {
			a.watchCancel()
		}
		if a.launchQueueStop != nil {
			close(a.launchQueueStop)
			a.launchQueueStop = nil
		}
		if a.clipboardHistoryOff != nil {
			a.clipboardHistoryOff()
			a.clipboardHistoryOff = nil
		}
	})
	w.OnClose(func(e *mygo.CloseEvent) {
		if a.closingApproved {
			return
		}
		// Closing never prompts to save: dirty buffers are backed up so the
		// next start restores them as modified tabs.
		a.saveSessionOnClose()
		a.closingApproved = true
	})
	w.OnFileDrop(func(e *mygo.FileDropEvent) {
		for _, p := range e.Paths {
			info, err := os.Stat(p)
			if err != nil {
				a.reportError("Open "+filepath.Base(p), err)
				continue
			}
			if info.IsDir() {
				a.toast("Drop a file to open it; the file tree follows the file's folder")
				continue
			}
			if _, err := a.openPath(p); err != nil {
				a.reportError("Open "+filepath.Base(p), err)
			}
		}
	})
}

// hasDirtyDocs reports whether any open document has unsaved changes.
func (a *App) hasDirtyDocs() bool {
	for _, d := range a.docs.Peek() {
		if d.isDirty() {
			return true
		}
	}
	return false
}

// platformLaunchConsole opens a terminal in dir.
func platformLaunchConsole(dir string) error {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/c", "start", "", "cmd", "/K", "cd", "/d", dir)
		return cmd.Start()
	case "darwin":
		return exec.Command("open", "-a", "Terminal", dir).Start()
	default:
		for _, term := range []string{"x-terminal-emulator", "gnome-terminal", "konsole", "xfce4-terminal"} {
			if p, err := exec.LookPath(term); err == nil {
				cmd := exec.Command(p)
				cmd.Dir = dir
				return cmd.Start()
			}
		}
		return fmt.Errorf("no terminal emulator found")
	}
}

// platformRunShell runs a shell command line in dir (the active file's
// folder, or the process's working directory when dir is empty). It is used
// by plugins and by a user-configured print command.
func platformRunShell(command, dir string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	if dir != "" {
		cmd.Dir = dir
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", command, err)
	}
	return nil
}

// platformPrintFile sends a file to the system printer.
func platformPrintFile(path string) error {
	switch runtime.GOOS {
	case "windows":
		// notepad.exe /p prints a text file to the default printer without
		// showing Notepad.
		if p, err := exec.LookPath("notepad.exe"); err == nil {
			return exec.Command(p, "/p", path).Start()
		}
		return exec.Command("notepad.exe", "/p", path).Start()
	case "darwin", "linux":
		if p, err := exec.LookPath("lp"); err == nil {
			return exec.Command(p, strings.TrimSpace(path)).Start()
		}
		return fmt.Errorf("no printing command (lp) found")
	default:
		return fmt.Errorf("printing is not supported on %s", runtime.GOOS)
	}
}
