package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

const (
	sessionBackupDirName = "backup"
	closedBackupDirName  = "closed"
)

// sessionBackupDir returns the directory holding unsaved session buffers.
func (a *App) sessionBackupDir() string {
	return filepath.Join(a.configDir, sessionBackupDirName)
}

// closedBackupDir returns the directory holding persistent backups of dirty
// tabs that were closed without saving. They are restored on the next start.
func (a *App) closedBackupDir() string {
	return filepath.Join(a.configDir, closedBackupDirName)
}

// closedBackupPath returns the path of a closed-tab backup file by name.
func (a *App) closedBackupPath(name string) string {
	return filepath.Join(a.closedBackupDir(), filepath.Base(name))
}

// nextClosedBackupName picks a fresh backup file name in the closed directory.
func (a *App) nextClosedBackupName() string {
	for i := 0; ; i++ {
		name := fmt.Sprintf("closed-%d.bak", i)
		if _, err := os.Stat(a.closedBackupPath(name)); os.IsNotExist(err) {
			return name
		}
	}
}

// sessionBackupPath returns the path of a backup file by its session name.
func (a *App) sessionBackupPath(name string) string {
	return filepath.Join(a.sessionBackupDir(), filepath.Base(name))
}

// removeSessionBackupDir deletes all session backup files.
func (a *App) removeSessionBackupDir() {
	_ = os.RemoveAll(a.sessionBackupDir())
}

// sessionEntryForDoc builds a clean session entry (without a backup) for d.
func sessionEntryForDoc(d *Document, active bool) SessionEntry {
	return SessionEntry{
		Path:          d.Path,
		Title:         d.displayName(),
		Encoding:      d.Encoding,
		SavedEncoding: d.SavedEncoding,
		Language:      languageName(d.Buf.Language()),
		AutoLang:      d.AutoLang,
		Active:        active,
	}
}

// currentSession builds the clean session metadata for every open document.
// Files and Active duplicate the path information for older readers.
func (a *App) currentSession() Session {
	var sess Session
	active := a.active.Peek()
	for _, d := range a.docs.Peek() {
		e := sessionEntryForDoc(d, d == active)
		a.fillSessionEntryView(d, &e)
		sess.Entries = append(sess.Entries, e)
		if d.Path != "" {
			sess.Files = append(sess.Files, d.Path)
		}
	}
	if active != nil && active.Path != "" {
		sess.Active = active.Path
	}
	sess.Closed = slices.Clone(a.closedBackups)
	return sess
}

// saveSessionNow writes the clean session (no unsaved buffers). It is used
// by tests and direct callers; closing the app uses saveSessionOnClose so
// dirty tabs are backed up first.
func (a *App) saveSessionNow() {
	if a.restoringSession {
		return
	}
	a.removeSessionBackupDir()
	if err := saveSession(a.configDir, a.currentSession()); err != nil {
		a.reportError("Save session", err)
	}
}

// saveSessionIfEnabled writes the clean session as tabs come and go when
// Remember open tabs is on. While a session is being restored it does
// nothing, so partially restored tabs cannot overwrite the session file.
func (a *App) saveSessionIfEnabled() {
	if a.restoringSession || !a.cfg.RememberOpenTabs {
		return
	}
	a.removeSessionBackupDir()
	_ = saveSession(a.configDir, a.currentSession())
}

// buildCloseSession builds the session written when the app closes. When
// both Restore files from last session and Auto-save on close (session
// backup) are enabled, every dirty or non-empty untitled tab is written to
// the backup directory and referenced from its SessionEntry. Other tabs are
// stored as clean entries reopened from disk.
func (a *App) buildCloseSession() (Session, error) {
	backupEnabled := a.cfg.RestoreSession && a.cfg.SessionBackup
	backupDir := a.sessionBackupDir()
	if err := os.RemoveAll(backupDir); err != nil {
		return Session{}, fmt.Errorf("clean session backup directory: %w", err)
	}
	if backupEnabled {
		if err := os.MkdirAll(backupDir, 0o700); err != nil {
			return Session{}, fmt.Errorf("create session backup directory: %w", err)
		}
	}
	var sess Session
	active := a.active.Peek()
	backupIndex := 0
	var firstErr error
	noteErr := func(err error) {
		if firstErr == nil {
			firstErr = err
		}
	}
	for _, d := range a.docs.Peek() {
		e := sessionEntryForDoc(d, d == active)
		a.fillSessionEntryView(d, &e)
		e.History = a.captureDocumentHistory(d)
		needsBackup := d.isDirty() || (d.Path == "" && d.Buf.Len() > 0)
		if needsBackup && backupEnabled {
			name := fmt.Sprintf("%d.bak", backupIndex)
			backupIndex++
			enc, err := a.writeBackupDocument(filepath.Join(backupDir, name), d)
			if err != nil {
				noteErr(fmt.Errorf("backup %s: %w", d.displayName(), err))
			} else {
				e.Backup = name
				e.Encoding = enc
				if !d.ModTime.IsZero() {
					e.OrigModUnix = d.ModTime.UnixNano()
				}
			}
		}
		sess.Entries = append(sess.Entries, e)
		if d.Path != "" {
			sess.Files = append(sess.Files, d.Path)
		}
	}
	if active != nil && active.Path != "" {
		sess.Active = active.Path
	}
	sess.Closed = slices.Clone(a.closedBackups)
	return sess, firstErr
}

// writeClosedBackup persists the unsaved buffer and metadata of d into the
// closed-backup directory before its tab is closed. Longer-lived than the
// open-session backup: closed dirty tabs are restored on the next start.
func (a *App) writeClosedBackup(d *Document) error {
	if d == nil || !d.isDirty() {
		return nil
	}
	if err := os.MkdirAll(a.closedBackupDir(), 0o700); err != nil {
		return fmt.Errorf("create closed backup directory: %w", err)
	}
	// Keep only the newest closed backup for the same on-disk path.
	if d.Path != "" {
		kept := a.closedBackups[:0]
		for _, old := range a.closedBackups {
			if old.Path != "" && pathsEqual(old.Path, d.Path) {
				if old.Backup != "" {
					_ = os.Remove(a.closedBackupPath(old.Backup))
				}
				continue
			}
			kept = append(kept, old)
		}
		a.closedBackups = kept
	}
	e := sessionEntryForDoc(d, false)
	a.fillSessionEntryView(d, &e)
	e.History = a.captureDocumentHistory(d)
	name := a.nextClosedBackupName()
	enc, err := a.writeBackupDocument(a.closedBackupPath(name), d)
	if err != nil {
		return fmt.Errorf("backup %s: %w", d.displayName(), err)
	}
	e.Backup = name
	e.Encoding = enc
	if !d.ModTime.IsZero() {
		e.OrigModUnix = d.ModTime.UnixNano()
	}
	a.closedBackups = append(a.closedBackups, e)
	return nil
}

// writeBackupDocument writes d to path for a session/closed backup and returns
// the encoding actually used. UTF-8 streams directly from the buffer; other
// encodings keep the existing fallback to UTF-8 when a character cannot be
// represented.
func (a *App) writeBackupDocument(path string, d *Document) (string, error) {
	if d.Encoding == EncUTF8 || d.Encoding == EncUTF8BOM {
		return d.Encoding, writeBufferFile(path, d.Buf, d.Encoding, 0o600)
	}
	text, err := d.rawText()
	if err != nil {
		return "", err
	}
	enc := d.Encoding
	data, encErr := encodeWithEncoding(text, enc)
	if encErr != nil {
		// Preserve the text even if the current encoding cannot represent it;
		// restore it as UTF-8 instead.
		enc = EncUTF8
		data = []byte(text)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return enc, nil
}

// saveSessionOnClose backs up unsaved buffers and writes session.json when
// the app closes.
func (a *App) saveSessionOnClose() {
	sess, err := a.buildCloseSession()
	if err != nil {
		a.reportError("Save session backup", err)
	}
	if err := saveSession(a.configDir, sess); err != nil {
		a.reportError("Save session", err)
	}
}

// languageForSessionEntry resolves the language recorded in a session entry,
// or recomputes it from the file name and text when the tab used automatic
// language detection.
func languageForSessionEntry(e SessionEntry, path, text string) *editor.Language {
	if e.Language != "" && e.Language != "Plain Text" {
		if l := languageByToken(e.Language); l != nil {
			return l
		}
	}
	if e.AutoLang {
		return languageForFile(path, text)
	}
	return nil
}

// restoreSession reopens the tabs saved by the last run or by the previous
// close. Entries with a Backup are restored dirty relative to the original
// file on disk; backup files are removed once restored. Files and Active
// from old session.json files without Entries are still supported.
func (a *App) restoreSession() {
	sess := loadSession(a.configDir)
	wasRestoring := a.restoringSession
	a.restoringSession = true

	var activeDoc *Document
	restoredAny := false
	hadBackup := false
	failedBackup := false
	var deleteBackups []string
	var failedClosed []SessionEntry

	noteActive := func(d *Document, e SessionEntry) {
		if d != nil && e.Active {
			activeDoc = d
		}
	}
	if len(sess.Entries) > 0 {
		for _, e := range sess.Entries {
			if e.Backup != "" {
				hadBackup = true
			}
			d, del, failed := a.restoreSessionEntry(e, a.sessionBackupDir())
			if d != nil {
				restoredAny = true
				noteActive(d, e)
			}
			if del != "" {
				deleteBackups = append(deleteBackups, del)
			}
			if failed {
				failedBackup = true
			}
		}
	} else {
		for _, p := range sess.Files {
			d, err := a.openPath(p)
			if err != nil {
				continue
			}
			restoredAny = true
			if sess.Active != "" && pathsEqual(p, sess.Active) {
				activeDoc = d
			}
		}
		if activeDoc == nil && sess.Active != "" {
			activeDoc = a.findDocByPath(sess.Active)
		}
	}
	// Dirty tabs closed without saving are restored from their persistent
	// closed-backup directory as modified tabs.
	for _, e := range sess.Closed {
		if e.Backup != "" {
			hadBackup = true
		}
		d, del, failed := a.restoreSessionEntry(e, a.closedBackupDir())
		if d != nil {
			restoredAny = true
			noteActive(d, e)
		}
		if del != "" {
			deleteBackups = append(deleteBackups, del)
		}
		if failed {
			failedBackup = true
			if e.Backup != "" {
				failedClosed = append(failedClosed, e)
			}
		}
	}

	if activeDoc != nil {
		a.activateDocument(activeDoc)
	}
	a.restoringSession = wasRestoring

	// Delete backups and normalise session.json only when every backup could
	// be read; if one failed, leave the previous session and backups intact
	// so it can be retried on the next load.
	if !failedBackup {
		for _, path := range deleteBackups {
			_ = os.Remove(path)
		}
		if len(sess.Entries) > 0 || len(deleteBackups) > 0 {
			_ = os.Remove(a.sessionBackupDir())
		}
		if len(sess.Closed) > 0 {
			_ = os.Remove(a.closedBackupDir())
		}
		a.closedBackups = nil
		if restoredAny && (a.cfg.RememberOpenTabs || hadBackup) {
			_ = saveSession(a.configDir, a.currentSession())
		}
	} else if len(failedClosed) > 0 {
		a.closedBackups = append(a.closedBackups, failedClosed...)
	}
}

// restoreSessionEntry reopens one saved tab from backupDir. It returns the
// document, the backup file path that may be deleted (restored or superseded
// by a newer original file), and whether reading a backup failed (the backup
// is then kept for a later attempt).
func (a *App) restoreSessionEntry(e SessionEntry, backupDir string) (*Document, string, bool) {
	if e.Backup == "" {
		if e.Path != "" {
			if existing := a.findDocByPath(e.Path); existing != nil {
				return existing, "", false
			}
			d, err := a.loadSessionPathDocument(e, true)
			if err != nil {
				return nil, "", false
			}
			a.applySessionViewState(d, e)
			a.addDocument(d, false)
			a.addRecent(d.Path)
			return d, "", false
		}
		// Clean untitled tab saved on close.
		enc := sessionEntryEncoding(e, a.cfg.DefaultEncoding)
		lang := languageForSessionEntry(e, "", "")
		d := a.newDocument("", "", enc, lang, e.AutoLang)
		d.Encoding = enc
		d.SavedEncoding = enc
		if e.Title != "" {
			d.Title.Set(e.Title)
		}
		a.finishSessionDocument(d, e, "", "", lang, false)
		a.applySessionViewState(d, e)
		a.addDocument(d, false)
		return d, "", false
	}

	backupFile := filepath.Base(e.Backup)
	backupPath := filepath.Join(backupDir, backupFile)
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return nil, "", true
	}
	enc := e.Encoding
	if enc == "" || !slices.Contains(EncodingNames, enc) {
		enc = detectEncoding(data, a.cfg.DefaultEncoding)
	}
	backupText, err := decodeFileText(data, enc)
	if err != nil {
		return nil, "", true
	}
	if enc == EncUTF8 || enc == EncUTF8BOM {
		if !utf8.ValidString(backupText) {
			backupText = strings.ToValidUTF8(backupText, "\uFFFD")
		}
	}

	// Establish the original saved baseline from disk. If the original file
	// was modified after our backup was written, the disk file wins (BowPad
	// compares file times the same way).
	savedText := ""
	var origInfo os.FileInfo
	newerOriginal := false
	if e.Path != "" {
		if info, statErr := os.Stat(e.Path); statErr == nil && !info.IsDir() {
			origInfo = info
			if e.OrigModUnix > 0 && info.ModTime().UnixNano() > e.OrigModUnix {
				newerOriginal = true
			} else if origData, readErr := os.ReadFile(e.Path); readErr == nil {
				savedEnc := e.SavedEncoding
				if savedEnc == "" || !slices.Contains(EncodingNames, savedEnc) {
					savedEnc = detectEncoding(origData, a.cfg.DefaultEncoding)
				}
				if st, decErr := decodeFileText(origData, savedEnc); decErr == nil {
					savedText = st
				}
			}
		}
	}
	if newerOriginal {
		if existing := a.findDocByPath(e.Path); existing != nil {
			return existing, backupPath, false
		}
		d, err := a.loadSessionPathDocument(e, false)
		if err != nil {
			// Keep the backup if the original cannot be opened after all.
			return nil, "", true
		}
		a.applySessionViewState(d, e)
		a.addDocument(d, false)
		a.addRecent(d.Path)
		return d, backupPath, false
	}

	// A backup for a path that is already open (Load Last Session invoked
	// while the tab exists) restores the existing tab.
	if e.Path != "" {
		if existing := a.findDocByPath(e.Path); existing != nil {
			return existing, backupPath, false
		}
	}

	lang := languageForSessionEntry(e, e.Path, backupText)
	baselineRaw := ""
	if e.Path != "" {
		baselineRaw = savedText
	}
	d := a.newDocument(e.Path, baselineRaw, enc, lang, e.AutoLang)
	d.Encoding = enc
	d.SavedEncoding = e.SavedEncoding
	if e.Path != "" {
		d.Untitled = false
		d.Title.Set(filepath.Base(e.Path))
		if origInfo != nil {
			d.ModTime = origInfo.ModTime()
			d.Size = origInfo.Size()
		}
	} else {
		d.Untitled = true
		if e.Title != "" {
			d.Title.Set(e.Title)
		}
	}
	a.finishSessionDocument(d, e, backupText, baselineRaw, lang, true)
	a.applySessionViewState(d, e)
	a.addDocument(d, false)
	if d.Path != "" {
		a.addRecent(d.Path)
	}
	return d, backupPath, false
}

// loadSessionPathDocument opens a clean session entry from disk and rebuilds
// its undo history when includeHistory is set and the file still matches the
// history's final state.
func (a *App) loadSessionPathDocument(e SessionEntry, includeHistory bool) (*Document, error) {
	forced := e.Encoding
	if forced == "" || !slices.Contains(EncodingNames, forced) {
		forced = ""
	}
	d, err := a.loadDocument(e.Path, forced, a.cfg.DefaultEncoding)
	if err != nil {
		return nil, err
	}
	enc := e.Encoding
	if enc == "" || !slices.Contains(EncodingNames, enc) {
		enc = d.Encoding
	}
	d.Encoding = enc
	savedEnc := e.SavedEncoding
	if savedEnc == "" || !slices.Contains(EncodingNames, savedEnc) {
		savedEnc = enc
	}
	d.SavedEncoding = savedEnc
	d.AutoLang = e.AutoLang
	// Large files skip rebuilding undo history and copying the whole text
	// out just to reset the diff base; the buffer already has that text.
	if d.Buf.Len() > maxSessionHistoryBytes {
		first := ""
		if d.Buf.LineCount() > 0 {
			first = d.Buf.Line(0)
		}
		lang := languageForSessionEntry(e, d.Path, first)
		d.Buf.SetLanguage(lang)
		d.setSavedLanguage(lang)
		d.forceEOL = ""
		d.SavedEncoding = d.Encoding
		d.refreshMeta()
		a.applyEditorOptions(d)
		return d, nil
	}
	baselineRaw := rawTextOfBuffer(d.Buf)
	lang := languageForSessionEntry(e, d.Path, baselineRaw)
	d.Buf.SetLanguage(lang)
	d.setSavedLanguage(lang)
	if includeHistory && e.History != nil {
		a.applySessionHistory(d, baselineRaw, baselineRaw, e.History)
	}
	// applySessionHistory rewires the document when it succeeds; finish the
	// metadata and editor options after it.
	a.finishLoadedSessionDocument(d, baselineRaw, lang)
	return d, nil
}

// finishLoadedSessionDocument resets the saved diff base and refreshes a
// document opened by loadSessionPathDocument.
func (a *App) finishLoadedSessionDocument(d *Document, baselineRaw string, lang *editor.Language) {
	d.setDiffBaseText(baselineRaw)
	d.setSavedLanguage(lang)
	d.Buf.SetLanguage(lang)
	d.forceEOL = ""
	d.SavedEncoding = d.Encoding
	d.refreshMeta()
	a.applyEditorOptions(d)
}

// finishSessionDocument sets a restored document's buffer to expectedCurrent,
// rebuilding its undo history first when possible and otherwise falling back
// to one undoable edit from baselineRaw. baselineRaw remains the saved/diff
// baseline (the original disk text for backup tabs).
func (a *App) finishSessionDocument(d *Document, e SessionEntry, expectedCurrent, baselineRaw string, lang *editor.Language, backup bool) {
	hasHistory := e.History != nil && (len(e.History.Undo) > 0 || len(e.History.Redo) > 0)
	applied := false
	if hasHistory {
		applied = a.applySessionHistory(d, expectedCurrent, baselineRaw, e.History)
	}
	if !applied && expectedCurrent != baselineRaw {
		if len(expectedCurrent) > maxDiffBaseBytes || d.Buf.Len() > maxDiffBaseBytes {
			// Large backups skip the undoable baseline->current edit: it
			// would keep both whole texts in the undo history. The tab is
			// still marked modified below through its empty SavedEncoding.
			d.Buf.Reset(expectedCurrent)
		} else {
			if rawTextOfBuffer(d.Buf) != baselineRaw {
				d.Buf.Reset(baselineRaw)
			}
			d.Buf.Transact(func() {
				d.Buf.EditWithLineEndings(editor.Edit{Start: 0, End: d.Buf.Len(), Text: expectedCurrent})
			})
		}
	}
	d.setDiffBaseText(baselineRaw)
	d.setSavedLanguage(lang)
	d.Buf.SetLanguage(lang)
	// A restored backup tab is always modified until the user saves it, even
	// when its text happens to match the original file (for example when only
	// the encoding or line-ending state was dirty at close).
	if backup && !d.isDirty() {
		d.SavedEncoding = ""
	}
	d.forceEOL = ""
	d.refreshMeta()
	a.applyEditorOptions(d)
}

// sessionEntryEncoding returns e.Encoding when valid, else fallback.
func sessionEntryEncoding(e SessionEntry, fallback string) string {
	if e.Encoding != "" && slices.Contains(EncodingNames, e.Encoding) {
		return e.Encoding
	}
	if fallback == "" {
		return EncUTF8
	}
	return fallback
}
