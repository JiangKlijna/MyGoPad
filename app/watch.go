package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// startWatch begins watching d's file for changes made by other programs. It
// does nothing for untitled documents or before a window exists (headless
// tests).
func (a *App) startWatch(d *Document) {
	if a.win == nil || d.Path == "" {
		return
	}
	a.stopWatch(d)
	ctx, cancel := context.WithCancel(a.watchCtx)
	a.watchMu.Lock()
	a.watchSeq++
	gen := a.watchSeq
	a.watches[d.ID] = watchEntry{gen: gen, cancel: cancel}
	a.watchMu.Unlock()
	dir, base, docID := filepath.Dir(d.Path), filepath.Base(d.Path), d.ID
	go func() {
		defer func() {
			a.watchMu.Lock()
			if e, ok := a.watches[docID]; ok && e.gen == gen {
				delete(a.watches, docID)
			}
			a.watchMu.Unlock()
		}()
		w, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{})
		if err != nil {
			return
		}
		defer w.Close()
		for {
			events, err := w.Next(ctx)
			if err != nil {
				return
			}
			hit := false
			for _, e := range events {
				p := strings.ReplaceAll(e.Path, "\\", "/")
				if p == "." || p == "" || p == base || strings.HasSuffix(p, "/"+base) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
			a.uiDo(func() {
				if cur := a.documentByID(docID); cur != nil {
					a.handleDiskChange(cur)
				}
			})
		}
	}()
}

// stopWatch cancels the watcher of d, if one is running.
func (a *App) stopWatch(d *Document) {
	if d == nil {
		return
	}
	a.watchMu.Lock()
	e, ok := a.watches[d.ID]
	if ok {
		delete(a.watches, d.ID)
	}
	a.watchMu.Unlock()
	if ok {
		e.cancel()
	}
}

// documentByID finds an open document by its ID.
func (a *App) documentByID(id int) *Document {
	for _, d := range a.docs.Peek() {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// handleDiskChange reacts to a change of d's file on disk. Clean documents
// reload automatically; documents with unsaved edits are left alone and the
// user is told to reload.
func (a *App) handleDiskChange(d *Document) {
	if d == nil || d.Path == "" || a.documentByID(d.ID) == nil {
		return
	}
	info, err := os.Stat(d.Path)
	if err != nil {
		a.toast(d.displayName() + " was removed from disk")
		return
	}
	if info.ModTime().Equal(d.ModTime) && info.Size() == d.Size {
		return // our own save, or a touch that changed nothing
	}
	if !d.isDirty() {
		if err := a.reloadDocument(d); err != nil {
			a.reportError("Reload "+d.displayName(), err)
			return
		}
		a.toast(fmt.Sprintf("Reloaded %s (changed on disk)", d.displayName()))
		return
	}
	if !d.externWarned {
		d.externWarned = true
		a.toast(d.displayName() + " changed on disk — use Reload (F5) to refresh")
	}
}
