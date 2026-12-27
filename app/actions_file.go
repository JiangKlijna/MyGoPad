package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// openFilesDialog shows the native open dialog and opens the chosen files.
func (a *App) openFilesDialog() {
	opts := mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  "Open Files",
		Filters: []mygo.FileFilter{
			{Name: "All Files", Extensions: []string{"*"}},
			{Name: "Text Files", Extensions: []string{"txt", "md", "log", "json", "xml", "yaml", "yml", "ini", "csv"}},
			{Name: "Source Code", Extensions: []string{"go", "c", "h", "cpp", "hpp", "cs", "java", "js", "ts", "tsx", "py", "rs", "html", "css", "sql", "sh", "bat", "ps1"}},
		},
		Multiple: true,
	}
	if dir := a.cfg.LastFolder; dir != "" && fileExists(dir) {
		opts.DefaultPath = dir
	}
	a.runAsync(func() {
		paths, err := a.pickFiles(opts)
		if err != nil {
			a.uiDo(func() { a.reportError("Open", err) })
			return
		}
		a.uiDo(func() {
			for _, p := range paths {
				if d, err := a.openPath(p); err != nil {
					a.reportError("Open "+filepath.Base(p), err)
				} else if d != nil {
					a.addRecent(d.Path)
				}
			}
		})
	})
}

// saveActive saves the active document, asking for a path when it has none.
func (a *App) saveActive() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	if d.Path == "" {
		a.saveActiveAs()
		return
	}
	if err := a.saveDocument(d, ""); err != nil {
		a.reportError("Save "+d.displayName(), err)
		return
	}
	a.toast("Saved " + d.displayName())
}

// saveActiveAs shows the native save dialog and writes the active document
// to the chosen path.
func (a *App) saveActiveAs() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	opts := mygo.SaveDialogOptions{Parent: a.win, Title: "Save As"}
	if d.Path != "" {
		opts.DefaultPath = d.Path
	} else {
		opts.DefaultPath = d.displayName() + ".txt"
	}
	a.runAsync(func() {
		path, err := a.pickSave(opts)
		if err != nil {
			a.uiDo(func() { a.reportError("Save As", err) })
			return
		}
		if path == "" {
			return
		}
		a.uiDo(func() {
			if err := a.saveDocument(d, path); err != nil {
				a.reportError("Save As", err)
				return
			}
			a.toast("Saved " + filepath.Base(path))
		})
	})
}

// saveAllInteractive saves every document that has a path.
func (a *App) saveAllInteractive() {
	if err := a.saveAll(); err != nil {
		a.reportError("Save All", err)
		return
	}
	a.toast("Saved all files")
}

// reloadActive reloads the active document from disk, asking first when it
// has unsaved changes.
func (a *App) reloadActive() {
	d := a.active.Peek()
	if d == nil || d.Path == "" {
		return
	}
	if !d.isDirty() {
		if err := a.reloadDocument(d); err != nil {
			a.reportError("Reload "+d.displayName(), err)
		} else {
			a.toast("Reloaded " + d.displayName())
		}
		return
	}
	opts := mygo.MessageOptions{
		Parent:        a.win,
		Type:          mygo.MessageWarning,
		Title:         "Reload",
		Message:       fmt.Sprintf("Discard the changes to %q and reload it from disk?", d.displayName()),
		Buttons:       []string{"Cancel", "Reload"},
		DefaultButton: 1,
		CancelButton:  0,
	}
	a.runAsync(func() {
		res, err := a.pickMessage(opts)
		if err != nil || res.Button != 1 {
			return
		}
		a.uiDo(func() {
			if err := a.reloadDocument(d); err != nil {
				a.reportError("Reload "+d.displayName(), err)
			} else {
				a.toast("Reloaded " + d.displayName())
			}
		})
	})
}

// loadAsEncoding reopens d from disk decoded with enc, replacing its text and
// clearing its undo history. It is the "Load as" encoding command.
func (a *App) loadAsEncoding(d *Document, enc string) error {
	if d == nil || d.Path == "" {
		return fmt.Errorf("the document has no file on disk")
	}
	info, err := os.Stat(d.Path)
	if err != nil {
		return err
	}
	text, _, preview, err := loadFileText(d.Path, info.Size(), enc, enc)
	if err != nil {
		return err
	}
	d.Buf.Reset(text)
	d.setDiffBaseText(text)
	d.Encoding = enc
	d.SavedEncoding = enc
	if d.AutoLang {
		lang := languageForFile(d.Path, text)
		d.Buf.SetLanguage(lang)
		d.setSavedLanguage(lang)
	}
	d.ModTime = info.ModTime()
	d.Size = info.Size()
	wasPreview := d.Preview
	d.Preview = preview
	if preview {
		d.ReadOnly = true
		d.ReadOnlySig.Set(true)
		d.St.ReadOnly = true
		d.Title.Set(filepath.Base(d.Path) + " (preview)")
	} else if wasPreview {
		d.ReadOnly = info.Mode().Perm()&0o222 == 0
		d.ReadOnlySig.Set(d.ReadOnly)
		d.St.ReadOnly = d.ReadOnly
		d.Title.Set(filepath.Base(d.Path))
	}
	d.Buf.MarkSaved()
	d.Bookmarks = nil
	d.forceEOL = ""
	d.refreshMeta()
	a.applyEditorOptions(d)
	a.refreshGutter(d)
	return nil
}

// loadAsEncodingActive asks about unsaved changes and reloads the active
// document with the chosen encoding.
func (a *App) loadAsEncodingActive(enc string) {
	d := a.active.Peek()
	if d == nil || d.Path == "" {
		a.toast("Save the file before loading it with another encoding")
		return
	}
	apply := func() {
		if err := a.loadAsEncoding(d, enc); err != nil {
			a.reportError("Load as "+enc, err)
		} else {
			a.toast("Loaded as " + enc)
		}
	}
	if !d.isDirty() {
		apply()
		return
	}
	a.runAsync(func() {
		res, err := a.pickMessage(mygo.MessageOptions{
			Parent:        a.win,
			Type:          mygo.MessageWarning,
			Title:         "Load as " + enc,
			Message:       fmt.Sprintf("Discard the changes to %q and reload it as %s?", d.displayName(), enc),
			Buttons:       []string{"Cancel", "Reload"},
			DefaultButton: 1,
			CancelButton:  0,
		})
		if err != nil || res.Button != 1 {
			return
		}
		a.uiDo(apply)
	})
}

// convertEncodingActive converts the active document to enc.
func (a *App) convertEncodingActive(enc string) {
	d := a.active.Peek()
	if d == nil {
		return
	}
	if err := a.setDocumentEncoding(d, enc); err != nil {
		a.reportError("Convert to "+enc, err)
		return
	}
	a.toast(d.displayName() + " is now " + enc)
}

// setEOLActive changes the active document's line endings.
func (a *App) setEOLActive(ending string) {
	d := a.active.Peek()
	if d == nil {
		return
	}
	a.setEOL(d, ending)
}

// setLanguageActive sets the active document's syntax language by name.
func (a *App) setLanguageActive(name string) {
	d := a.active.Peek()
	if d == nil {
		return
	}
	lang := languageByToken(name)
	d.Buf.SetLanguage(lang)
	d.setSavedLanguage(lang)
	d.AutoLang = false
	d.compVer, d.compItems = 0, nil
	d.refreshMeta()
	a.applyEditorOptions(d)
}

// nextLanguageActive cycles the active document's language through every
// available language.
func (a *App) nextLanguageActive() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	names := languageNames()
	cur := languageName(d.Buf.Language())
	i := 0
	for j, n := range names {
		if n == cur {
			i = (j + 1) % len(names)
			break
		}
	}
	a.setLanguageActive(names[i])
}

// toggleReadOnlyActive flips the active document's write protection.
func (a *App) toggleReadOnlyActive() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	if d.Preview {
		a.toast("This tab is a read-only preview of a large file")
		return
	}
	a.setReadOnly(d, !d.ReadOnly)
}

// zoomIn enlarges the active document's font.
func (a *App) zoomIn() {
	if d := a.active.Peek(); d != nil {
		a.setZoom(d, d.Zoom+10)
	}
}

// zoomOut shrinks the active document's font.
func (a *App) zoomOut() {
	if d := a.active.Peek(); d != nil {
		a.setZoom(d, d.Zoom-10)
	}
}

// zoomReset returns the active document's font to 100%.
func (a *App) zoomReset() {
	if d := a.active.Peek(); d != nil {
		a.setZoom(d, 100)
	}
}

// copyText puts text on the clipboard, records it in the clipboard history
// and confirms it briefly.
func (a *App) copyText(text string) {
	if text == "" {
		return
	}
	a.setClipboard(text)
	a.toast("Copied to clipboard")
}

// copyPath copies the active document's full path.
func (a *App) copyPath(d *Document) {
	if d != nil && d.Path != "" {
		a.copyText(d.Path)
	}
}

// copyName copies the active document's file name.
func (a *App) copyName(d *Document) {
	if d != nil {
		a.copyText(d.displayName())
	}
}

// copyDir copies the active document's folder.
func (a *App) copyDir(d *Document) {
	if d != nil && d.Path != "" {
		a.copyText(filepath.Dir(d.Path))
	}
}

// revealInExplorer selects the active document in the system file manager.
func (a *App) revealInExplorer(d *Document) {
	if d == nil || d.Path == "" {
		return
	}
	if err := a.revealPath(d.Path); err != nil {
		a.reportError("Reveal", err)
	}
}

// exploreActiveDir opens the active document's folder in the file manager.
func (a *App) exploreActiveDir() {
	d := a.active.Peek()
	dir := ""
	if d != nil && d.Path != "" {
		dir = filepath.Dir(d.Path)
	}
	if dir == "" {
		dir = a.effectiveRootDir()
	}
	if dir == "" {
		return
	}
	if err := a.openPathExternal(dir); err != nil {
		a.reportError("Open Containing Folder", err)
	}
}

// openConsoleActive opens a terminal in the active document's folder.
func (a *App) openConsoleActive() {
	d := a.active.Peek()
	dir := ""
	if d != nil && d.Path != "" {
		dir = filepath.Dir(d.Path)
	}
	if dir == "" {
		dir = a.effectiveRootDir()
	}
	if dir == "" {
		return
	}
	if err := a.launchConsole(dir); err != nil {
		a.reportError("Open Console", err)
	}
}

// openExternalURL opens a URL in the default browser.
func (a *App) openExternalURL(url string) {
	if err := a.openURL(url); err != nil {
		a.reportError("Open URL", err)
	}
}

// openSelection opens the selected text as a URL or file path.
func (a *App) openSelection() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	text := strings.TrimSpace(d.St.SelectedText())
	if text == "" {
		return
	}
	lower := strings.ToLower(text)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") {
		a.openExternalURL(text)
		return
	}
	p := text
	if !filepath.IsAbs(p) && d.Path != "" {
		p = filepath.Join(filepath.Dir(d.Path), p)
	}
	p = strings.Trim(p, "\"")
	if _, err := a.openPath(p); err != nil {
		a.reportError("Open Selection", err)
	}
}

// quitApp asks the application to quit. Closing the application itself never
// prompts: the window's close handler backs up unsaved buffers and restores
// them on the next start. Closing an individual tab inside the app goes
// through requestCloseDocument, which asks Save / Don't Save / Cancel.
func (a *App) quitApp() {
	if a.win != nil {
		mygo.App.Quit()
		return
	}
	a.requestCloseAppThen(nil)
}

// filepathExt returns the extension of path including its dot, or "".
func filepathExt(path string) string {
	base := filepath.Base(path)
	i := strings.LastIndexByte(base, '.')
	if i <= 0 {
		return ""
	}
	return base[i:]
}

// fileExists reports whether path exists.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
