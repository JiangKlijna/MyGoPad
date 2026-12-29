package app

import (
	"context"
	"image"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

// App is MyGoPad's model: open documents, settings, dialogs and the commands
// that change them. The native UI view reads its signals.
type App struct {
	win            *mygo.Window
	configDir      string
	cfg            Settings
	nextDocID      int
	docs           *ui.Signal[[]*Document]
	active         *ui.Signal[*Document]
	recentSig      *ui.Signal[[]string]
	themeSig       *ui.Signal[themeSelection]
	ribbonSizeSig  *ui.Signal[string]
	treeOpen       *ui.Signal[bool]
	treeWidth      *ui.Signal[float64]
	treeSplitWidth *ui.Signal[float32] // draggable file-tree pane width
	treePinned     string              // manual tree root while it still contains the active file
	minimapOn      *ui.Signal[bool]
	tabColorOn     *ui.Signal[bool]
	rootDir        *ui.Signal[string]

	// Reactive toggle states for ribbon checked buttons.
	wordWrapOn       *ui.Signal[bool]
	lineNumbersOn    *ui.Signal[bool]
	autoBracesOn     *ui.Signal[bool]
	autoCompleteOn   *ui.Signal[bool]
	restoreSessionOn *ui.Signal[bool]
	whitespaceMode   *ui.Signal[string]
	fullScreenOn     *ui.Signal[bool]
	treeRoots        *ui.Signal[[]*treeNode]
	treeSel          *ui.Signal[string]
	treeExp          *ui.Set[string]
	treeTrunc        bool
	tabIndex         *ui.Signal[int]
	ribbonTab        *ui.Signal[int]  // 0 Main (file/edit merged), 1 Tool
	ribbonCollapsed  *ui.Signal[bool] // true while the ribbon body is hidden
	palette          *command.State
	palOpen          *ui.Signal[bool]
	langOpen         *ui.Signal[bool]
	langFilter       *ui.Signal[string]
	closedBackups    []SessionEntry // unsaved buffers of closed dirty tabs, restored next start
	gc               func()         // garbage collector, replaceable in tests
	gcPending        atomic.Bool    // a closed tab asked for collection after the next frame
	gcInactive       atomic.Bool    // a background/unfocused window asked for collection
	gcRuns           atomic.Uint64  // collections started (including test hook)

	settingsOpen     *ui.Signal[bool]
	themeGalleryOpen *ui.Signal[bool]
	gotoLineOpen     *ui.Signal[bool]
	gotoLineText     *ui.Signal[string]
	gotoLineFocus    *ui.Signal[int]
	summaryOpen      *ui.Signal[bool]
	aboutOpen        *ui.Signal[bool]
	symbolsOpen      *ui.Signal[bool]
	symbolsSig       *ui.Signal[[]symbolItem]
	tabListOpen      *ui.Signal[bool]
	tabListItems     *ui.Signal[[]tabListItem]
	sortOpen         *ui.Signal[bool]
	sortDesc         *ui.Signal[bool]
	sortCase         *ui.Signal[bool]
	sortNumeric      *ui.Signal[bool]

	findFilesOpen *ui.Signal[bool]
	ffQuery       *ui.Signal[string]
	ffReplace     *ui.Signal[string]
	ffFolder      *ui.Signal[string]
	ffCase        *ui.Signal[bool]
	ffWord        *ui.Signal[bool]
	ffRegex       *ui.Signal[bool]
	ffSubfolders  *ui.Signal[bool]
	ffResults     *ui.Signal[[]searchResult]
	ffSummary     *ui.Signal[string]
	ffSearching   *ui.Signal[bool]

	// Find File dialog (search file names in a folder).
	findFileOpen       *ui.Signal[bool]
	findFileQuery      *ui.Signal[string]
	findFileFolder     *ui.Signal[string]
	findFileSubfolders *ui.Signal[bool]
	findFileResults    *ui.Signal[[]string]
	findFileSummary    *ui.Signal[string]

	fileOpOpen  *ui.Signal[bool]
	fileOpKind  *ui.Signal[string]
	fileOpPath  *ui.Signal[string]
	fileOpName  *ui.Signal[string]
	fileOpTitle *ui.Signal[string]
	fileOpError *ui.Signal[string]

	// Regex Capture dialog.
	regexOpen       *ui.Signal[bool]
	regexPattern    *ui.Signal[string]
	regexFormat     *ui.Signal[string]
	regexResult     *ui.Signal[string]
	regexInfo       *ui.Signal[string]
	regexCase       *ui.Signal[bool]
	regexDotAll     *ui.Signal[bool]
	regexAddNewline *ui.Signal[bool]

	// Snippet / completion manager.
	snippetsOpen *ui.Signal[bool]
	snippetLabel *ui.Signal[string]
	snippetLang  *ui.Signal[string]
	snippetBody  *ui.Signal[string]
	snippetMsg   *ui.Signal[string]
	snippets     []userSnippet
	snippetList  *ui.Signal[[]userSnippet]

	// Style Configurator.
	styleOpen *ui.Signal[bool]
	styleMsg  *ui.Signal[string]

	// Spell checking.
	spellOn *ui.Signal[bool]
	spell   *SpellChecker

	// Custom highlight marks 1-4: strings highlighted wherever they occur.
	customMarks *ui.Signal[[4]string]

	// Clipboard history (BowPad's Paste History / Show clipboard history).
	clipboardHistory     []string
	clipboardHistorySig  *ui.Signal[[]string]
	clipboardHistoryOpen *ui.Signal[bool]
	clipboardHistoryOff  func()

	// Random File command state: files already shown per folder.
	randomShown map[string]map[string]bool
	randInt     func(n int) int

	// Print preview.
	printPreviewOpen *ui.Signal[bool]
	printPreviewText *ui.Signal[string]
	previewPage      *ui.Signal[int]
	previewImages    *ui.Signal[[]image.Image]
	previewPaper     *ui.Signal[string]

	// Plugins and shortcuts.
	plugins           []plugins.Plugin
	pluginList        *ui.Signal[[]plugins.Plugin]
	pluginOpen        *ui.Signal[bool]
	pluginName        *ui.Signal[string]
	pluginDescription *ui.Signal[string]
	pluginIcon        *ui.Signal[string]
	pluginSvg         *ui.Signal[string]
	pluginPresetQuery *ui.Signal[string]
	pluginVSCodeQuery *ui.Signal[string]
	pluginColor       *ui.Signal[string]
	pluginScript      *ui.Signal[string]
	pluginShortcut    *ui.Signal[ui.KeyShortcut]
	pluginMsg         *ui.Signal[string]
	pluginEditID      string
	runPluginCommand  func(command, input, dir string) (plugins.CommandResult, error)
	runPluginHTTP     func(url string) (plugins.HTTPResult, error)
	shortcutOpen      *ui.Signal[bool]
	shortcutPick      *ui.Signal[string]
	shortcutValue     *ui.Signal[ui.KeyShortcut]
	shortcutMsg       *ui.Signal[string]
	keyVersion        *ui.Signal[int]

	// Injectable platform services, replaced in tests.
	applyNativeTheme func(themeSelection)
	pickFiles        func(mygo.OpenDialogOptions) ([]string, error)
	pickSave         func(mygo.SaveDialogOptions) (string, error)
	pickMessage      func(mygo.MessageOptions) (mygo.MessageResult, error)
	openURL          func(string) error
	revealPath       func(string) error
	openPathExternal func(string) error
	launchConsole    func(string) error
	printPath        func(string) error
	// nativePrint shows the platform's print dialog and draws job's pages;
	// nativePrintDefault prints to the default printer without a dialog.
	// Both are nil on platforms without native printing.
	nativePrint        func(owner uintptr, job printJob) (bool, error)
	nativePrintDefault func(owner uintptr, job printJob) (bool, error)
	// nativePageSetup shows the platform page setup dialog with physical
	// margins in thousandths of an inch; printerInfo describes the default
	// printer's paper; renderPrintPreview draws pages to preview images.
	nativePageSetup    func(owner uintptr, current pageMargins) (pageMargins, bool, error)
	printerInfo        func() (printerPaper, error)
	renderPrintPreview func(job printJob, paper printerPaper, margins pageMargins) []image.Image
	runShell           func(command, dir string) error
	writeClipboard     func(string)
	readClipboard      func() string
	trashFile          func(path string) error
	showProperties     func(path string) error
	filePropsSupported func() bool

	// Explorer context menu and file-association integration (Windows);
	// injectable in tests.
	shellMenuSupported   func() bool
	shellMenuRegister    func(exePath string) error
	shellMenuUnregister  func() error
	shellAssocRegister   func(exePath string, exts []string) error
	shellAssocUnregister func(exts []string) error

	// Register/Unregister integration dialog (Windows).
	assocOpen   *ui.Signal[bool]
	assocMsg    *ui.Signal[string]
	assocBusy   *ui.Signal[bool]
	assocChecks map[string]*ui.Signal[bool]

	toastSeq       *ui.Signal[int]
	toastText      *ui.Signal[string]
	lastError      string
	startupWarning string

	closingApproved  bool
	pendingQuit      bool
	restoringSession bool

	// Single-instance handoff: command lines from later launches are queued
	// until startup finishes, then opened in this window.
	startupDone     bool
	pendingSecond   []secondLaunch
	launchQueueStop chan struct{}

	watchMu     sync.Mutex
	watches     map[int]watchEntry
	watchSeq    int
	watchCtx    context.Context
	watchCancel context.CancelFunc
}

// watchEntry identifies one running file watcher for a document, so a
// canceled watcher never removes its replacement's entry.
type watchEntry struct {
	gen    int
	cancel context.CancelFunc
}

// newApp builds the model for a configuration directory. It loads settings
// and session metadata but does not open any window or file.
func newApp(configDir string) *App {
	cfg := loadSettings(configDir)
	a := &App{
		configDir:        configDir,
		cfg:              cfg,
		nextDocID:        1,
		toastSeq:         ui.NewSignal(0),
		toastText:        ui.NewSignal(""),
		docs:             ui.NewSignalFunc([]*Document(nil), nil),
		active:           ui.NewSignal[*Document](nil),
		recentSig:        ui.NewSignalFunc(slices.Clone(cfg.Recent), slices.Equal),
		themeSig:         ui.NewSignal(themeSelectionFor(cfg)),
		ribbonSizeSig:    ui.NewSignal(normalizeRibbonSize(cfg.RibbonSize)),
		treeOpen:         ui.NewSignal(cfg.FileTreeOpen),
		treeWidth:        ui.NewSignal(cfg.FileTreeWidth),
		treeSplitWidth:   ui.NewSignal(float32(cfg.FileTreeWidth)),
		minimapOn:        ui.NewSignal(cfg.Minimap),
		tabColorOn:       ui.NewSignal(cfg.TabColorByPath),
		wordWrapOn:       ui.NewSignal(cfg.WordWrap),
		lineNumbersOn:    ui.NewSignal(cfg.LineNumbers),
		autoBracesOn:     ui.NewSignal(cfg.AutoBraces),
		autoCompleteOn:   ui.NewSignal(cfg.AutoComplete),
		restoreSessionOn: ui.NewSignal(cfg.RestoreSession),
		whitespaceMode:   ui.NewSignal(cfg.ShowWhitespace),
		fullScreenOn:     ui.NewSignal(false),
		rootDir:          ui.NewSignal(""),
		treeRoots:        ui.NewSignalFunc([]*treeNode(nil), nil),
		treeSel:          ui.NewSignal(""),
		treeExp:          ui.NewSet[string](),
		tabIndex:         ui.NewSignal(0),
		ribbonTab:        ui.NewSignal(0),
		ribbonCollapsed:  ui.NewSignal(false),
		langOpen:         ui.NewSignal(false),
		langFilter:       ui.NewSignal(""),

		settingsOpen:     ui.NewSignal(false),
		themeGalleryOpen: ui.NewSignal(false),
		gotoLineOpen:     ui.NewSignal(false),
		gotoLineText:     ui.NewSignal(""),
		gotoLineFocus:    ui.NewSignal(0),
		summaryOpen:      ui.NewSignal(false),
		aboutOpen:        ui.NewSignal(false),
		symbolsOpen:      ui.NewSignal(false),
		symbolsSig:       ui.NewSignalFunc([]symbolItem(nil), nil),
		tabListOpen:      ui.NewSignal(false),
		tabListItems:     ui.NewSignalFunc([]tabListItem(nil), nil),
		sortOpen:         ui.NewSignal(false),
		sortDesc:         ui.NewSignal(false),
		sortCase:         ui.NewSignal(false),
		sortNumeric:      ui.NewSignal(false),

		findFilesOpen: ui.NewSignal(false),
		ffQuery:       ui.NewSignal(""),
		ffReplace:     ui.NewSignal(""),
		ffFolder:      ui.NewSignal(""),
		ffCase:        ui.NewSignal(false),
		ffWord:        ui.NewSignal(false),
		ffRegex:       ui.NewSignal(false),
		ffSubfolders:  ui.NewSignal(true),
		ffResults:     ui.NewSignalFunc([]searchResult(nil), nil),
		ffSummary:     ui.NewSignal(""),
		ffSearching:   ui.NewSignal(false),

		findFileOpen:       ui.NewSignal(false),
		findFileQuery:      ui.NewSignal(""),
		findFileFolder:     ui.NewSignal(""),
		findFileSubfolders: ui.NewSignal(true),
		findFileResults:    ui.NewSignalFunc([]string(nil), nil),
		findFileSummary:    ui.NewSignal(""),

		fileOpOpen:  ui.NewSignal(false),
		fileOpKind:  ui.NewSignal(""),
		fileOpPath:  ui.NewSignal(""),
		fileOpName:  ui.NewSignal(""),
		fileOpTitle: ui.NewSignal(""),
		fileOpError: ui.NewSignal(""),

		regexOpen:       ui.NewSignal(false),
		regexPattern:    ui.NewSignal(""),
		regexFormat:     ui.NewSignal("$&"),
		regexResult:     ui.NewSignal(""),
		regexInfo:       ui.NewSignal(""),
		regexCase:       ui.NewSignal(false),
		regexDotAll:     ui.NewSignal(false),
		regexAddNewline: ui.NewSignal(false),

		snippetsOpen: ui.NewSignal(false),
		snippetLabel: ui.NewSignal(""),
		snippetLang:  ui.NewSignal("All Languages"),
		snippetBody:  ui.NewSignal(""),
		snippetMsg:   ui.NewSignal(""),
		snippetList:  ui.NewSignalFunc([]userSnippet(nil), nil),

		styleOpen: ui.NewSignal(false),
		styleMsg:  ui.NewSignal(""),

		spellOn:              ui.NewSignal(cfg.SpellCheck),
		customMarks:          ui.NewSignal([4]string{}),
		clipboardHistorySig:  ui.NewSignalFunc([]string(nil), nil),
		clipboardHistoryOpen: ui.NewSignal(false),

		printPreviewOpen: ui.NewSignal(false),
		printPreviewText: ui.NewSignal(""),
		previewPage:      ui.NewSignal(0),
		previewImages:    ui.NewSignalFunc([]image.Image(nil), nil),
		previewPaper:     ui.NewSignal(""),

		pluginList:        ui.NewSignalFunc([]plugins.Plugin(nil), nil),
		pluginOpen:        ui.NewSignal(false),
		pluginName:        ui.NewSignal(""),
		pluginDescription: ui.NewSignal(""),
		pluginIcon:        ui.NewSignal("command"),
		pluginSvg:         ui.NewSignal(""),
		pluginPresetQuery: ui.NewSignal(""),
		pluginVSCodeQuery: ui.NewSignal(""),
		pluginColor:       ui.NewSignal(""),
		pluginScript:      ui.NewSignal(""),
		pluginShortcut:    ui.NewSignal(ui.KeyShortcut{}),
		pluginMsg:         ui.NewSignal(""),
		runPluginCommand:  plugins.RunShellCommand,
		runPluginHTTP:     plugins.HTTPGet,
		shortcutOpen:      ui.NewSignal(false),
		shortcutPick:      ui.NewSignal(""),
		shortcutValue:     ui.NewSignal(ui.KeyShortcut{}),
		shortcutMsg:       ui.NewSignal(""),
		keyVersion:        ui.NewSignal(0),

		applyNativeTheme:   func(themeSelection) {},
		openURL:            func(string) error { return nil },
		revealPath:         func(string) error { return nil },
		openPathExternal:   func(string) error { return nil },
		launchConsole:      func(string) error { return nil },
		printPath:          func(string) error { return nil },
		nativePrintDefault: platformNativeDefaultPrinter(),
		nativePageSetup:    platformNativePageSetup,
		printerInfo:        platformDefaultPrinterInfo,
		renderPrintPreview: platformRenderPrintPreviewHighDPI,
		runShell:           func(string, string) error { return nil },
		writeClipboard:     func(string) {},
		readClipboard:      func() string { return "" },
		trashFile:          platformTrashFile,
		showProperties:     platformShowFileProperties,
		filePropsSupported: platformFilePropertiesSupported,

		shellMenuSupported:   platformShellMenuSupported,
		shellMenuRegister:    registerExplorerContextMenu,
		shellMenuUnregister:  unregisterExplorerContextMenu,
		shellAssocRegister:   registerFileAssociations,
		shellAssocUnregister: unregisterFileAssociations,
	}
	a.assocOpen = ui.NewSignal(false)
	a.assocMsg = ui.NewSignal("")
	a.assocBusy = ui.NewSignal(false)
	a.initAssociationChecks()
	a.watchCtx, a.watchCancel = context.WithCancel(context.Background())
	a.watches = map[int]watchEntry{}
	a.randomShown = map[string]map[string]bool{}
	a.randInt = rand.IntN
	a.palette = command.NewState()
	a.palette.Label = "Command Palette"
	a.palette.Placeholder = "Type a command…"
	a.palette.EmptyText = "No matching commands"
	a.palOpen = a.palette.Open
	// Platform pickers default to MyGo's native dialogs. They are called from
	// goroutines because the native dialogs block.
	a.pickFiles = func(o mygo.OpenDialogOptions) ([]string, error) { return mygo.Dialog.Open(o) }
	a.pickSave = func(o mygo.SaveDialogOptions) (string, error) { return mygo.Dialog.Save(o) }
	a.pickMessage = func(o mygo.MessageOptions) (mygo.MessageResult, error) { return mygo.Dialog.Message(o) }
	a.spell = newSpellCheckerForLanguage(configDir, cfg.SpellLanguage)
	a.snippets = loadUserSnippets(configDir)
	a.snippetList.Set(slices.Clone(a.snippets))
	if list, err := plugins.Ensure(configDir); err != nil {
		a.startupWarning = "Plugins: " + err.Error()
	} else {
		a.plugins = list
	}
	a.migrateCustomCommands()
	a.pluginList.Set(slices.Clone(a.plugins))
	return a
}

// toast shows a short message in the window. The view watches toastSeq and
// calls c.Toast on the main thread, so toast may be called from any goroutine.
func (a *App) toast(msg string) {
	a.toastText.Set(msg)
	a.toastSeq.Update(func(n int) int { return n + 1 })
}

// reportError remembers the error and shows it as a toast.
func (a *App) reportError(title string, err error) {
	if err == nil {
		return
	}
	a.lastError = title + ": " + err.Error()
	a.toast(a.lastError)
}

// runAsync runs fn in a goroutine when a window's event loop is running, so
// blocking native dialogs and filesystem walks do not stall the UI. Without
// a window (headless tests) it runs fn directly, making tests deterministic.
func (a *App) runAsync(fn func()) {
	if a.win == nil {
		fn()
		return
	}
	go fn()
}

// uiDo runs fn on the main thread: through the window when there is one, and
// directly in headless tests.
func (a *App) uiDo(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}

// applyThemeSelection stores and applies a theme family + appearance
// selection, persists it, updates native window chrome and refreshes all
// editors. The window palette itself is applied by the view's effect watching
// themeSig. Selecting a family keeps the current appearance mode; selecting
// Light or Dark switches the current family's variant.
func (a *App) applyThemeSelection(sel themeSelection) {
	sel = normalizeThemeSelection(sel.Family, sel.Variant)
	a.cfg.Theme = sel.Family
	a.cfg.ThemeVariant = sel.Variant
	a.themeSig.Set(sel)
	a.applyNativeTheme(sel)
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// setThemeFamily chooses a theme family (MyGoPad, VS Code, Eclipse, IntelliJ
// IDEA, Solarized) and keeps the current Light/Dark/Follow System appearance.
func (a *App) setThemeFamily(family string) {
	cur := a.themeSig.Peek()
	a.applyThemeSelection(themeSelection{Family: family, Variant: cur.Variant})
}

// setThemeVariant switches the current theme family's appearance between
// Light, Dark and Follow System.
func (a *App) setThemeVariant(variant string) {
	cur := a.themeSig.Peek()
	a.applyThemeSelection(themeSelection{Family: cur.Family, Variant: variant})
}

// setThemeSelection chooses a theme family and appearance at once (used by
// the Light/Dark preview cards in Theme Gallery).
func (a *App) setThemeSelection(family, variant string) {
	a.applyThemeSelection(themeSelection{Family: family, Variant: variant})
}

// setRibbonSize changes the ribbon toolbar size (small, default or large),
// persists it and lets the view rebuild the ribbon with that size's metrics.
func (a *App) setRibbonSize(size string) {
	size = normalizeRibbonSize(size)
	a.cfg.RibbonSize = size
	a.ribbonSizeSig.Set(size)
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleLightDarkTheme switches the current theme family between its Light
// and Dark variants; Ctrl+Alt+D and the Toggle command use it.
func (a *App) toggleLightDarkTheme() {
	if a.themeSig.Peek().Variant == themeVariantDark {
		a.setThemeVariant(themeVariantLight)
		return
	}
	a.setThemeVariant(themeVariantDark)
}

// setSettings applies normalized settings, saves them and refreshes every
// open document.
func (a *App) setSettings(s Settings) {
	s = normalizeSettings(s)
	s.Recent = slices.Clone(a.cfg.Recent)
	prevSpellLanguage := a.cfg.SpellLanguage
	a.cfg = s
	if a.spell == nil || prevSpellLanguage != s.SpellLanguage {
		old := a.spell
		a.spell = newSpellCheckerForLanguage(a.configDir, s.SpellLanguage)
		if old != nil {
			old.Close()
		}
	}
	themeSel := normalizeThemeSelection(s.Theme, s.ThemeVariant)
	a.cfg.Theme, a.cfg.ThemeVariant = themeSel.Family, themeSel.Variant
	a.themeSig.Set(themeSel)
	a.applyNativeTheme(themeSel)
	a.ribbonSizeSig.Set(s.RibbonSize)
	a.treeOpen.Set(s.FileTreeOpen)
	a.treeWidth.Set(s.FileTreeWidth)
	a.treeSplitWidth.Set(float32(s.FileTreeWidth))
	a.minimapOn.Set(s.Minimap)
	a.tabColorOn.Set(s.TabColorByPath)
	a.wordWrapOn.Set(s.WordWrap)
	a.lineNumbersOn.Set(s.LineNumbers)
	a.autoBracesOn.Set(s.AutoBraces)
	a.autoCompleteOn.Set(s.AutoComplete)
	a.restoreSessionOn.Set(s.RestoreSession)
	a.whitespaceMode.Set(s.ShowWhitespace)
	a.spellOn.Set(s.SpellCheck)
	a.recentSig.Set(slices.Clone(s.Recent))
	a.applyAllOptions()
	a.notifyBindingChange()
	_ = saveSettings(a.configDir, a.cfg)
}

// setTreePaneWidth stores the width dragged on the file-tree splitter.
func (a *App) setTreePaneWidth(w float32) {
	v := int(w + 0.5)
	if v < 160 {
		v = 160
	} else if v > 600 {
		v = 600
	}
	f := float64(v)
	if f == a.cfg.FileTreeWidth {
		return
	}
	a.cfg.FileTreeWidth = f
	a.treeWidth.Set(f)
	_ = saveSettings(a.configDir, a.cfg)
}

// setFileTreeOpen shows or hides the file tree pane and remembers it.
func (a *App) setFileTreeOpen(open bool) {
	a.cfg.FileTreeOpen = open
	a.treeOpen.Set(open)
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleFileTree flips the file tree.
func (a *App) toggleFileTree() {
	a.setFileTreeOpen(!a.cfg.FileTreeOpen)
}

// activeDoc returns the document shown in the editor, or nil.
func (a *App) activeDoc() *Document {
	return a.active.Peek()
}

// docList returns the open documents in tab order.
func (a *App) docList() []*Document {
	return a.docs.Peek()
}

// findDocByPath finds an open document by path, ignoring case on Windows.
func (a *App) findDocByPath(path string) *Document {
	for _, d := range a.docs.Peek() {
		if pathsEqual(d.Path, path) {
			return d
		}
	}
	return nil
}

func pathsEqual(a, b string) bool {
	return a != "" && b != "" && (a == b || (len(a) == len(b) && equalFold(a, b)))
}

func equalFold(a, b string) bool {
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func (a *App) addRecent(path string) {
	a.cfg.Recent = addRecent(a.cfg.Recent, path)
	a.recentSig.Set(slices.Clone(a.cfg.Recent))
	_ = saveSettings(a.configDir, a.cfg)
}
