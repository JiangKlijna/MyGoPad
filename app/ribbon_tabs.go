package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

// ribbonView renders the View tab in the same compact icon-and-label grid as
// Edit.
func (a *App) ribbonView() {
	ui.Row().Style(a.ribbonBodyStyle()).Label("Tool ribbon").Children(func() {
		a.ribbonGroupColumn("Show", func() {
			// Default-on toggles sit in the top rows; default-off toggles
			// (Word Wrap, Read-only) sit in the bottom row.
			a.ribbonChipCol(func() {
				a.ribbonChip("File Tree", icTree, a.toggleFileTree).
					Checked(func() bool { return a.treeOpen.Get() })
				a.ribbonChip("Whitespace", icPilcrow, a.cycleWhitespace).Disabled(a.noDoc).
					Checked(func() bool {
						mode := a.whitespaceMode.Get()
						return mode != "" && mode != "none"
					})
				a.ribbonChip("Autocomplete", icSnippet, a.toggleAutoComplete).
					Checked(func() bool { return a.autoCompleteOn.Get() })
				a.ribbonChip("Word Wrap", icWrap, a.toggleWordWrap).Disabled(a.noDoc).
					Checked(func() bool { return a.wordWrapOn.Get() })
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Line Numbers", icHash, a.toggleLineNumbers).Disabled(a.noDoc).
					Checked(func() bool { return a.lineNumbersOn.Get() })
				a.ribbonChip("Auto Braces", icCode, a.toggleAutoBraces).
					Checked(func() bool { return a.autoBracesOn.Get() })
				a.ribbonChip("Load Session", icOpen, a.toggleRestoreSession).
					Checked(func() bool { return a.restoreSessionOn.Get() })
				a.ribbonChip("Read-only", icLock, a.toggleReadOnlyActive).Disabled(a.noDoc).
					Checked(func() bool {
						d := a.active.Get()
						return d != nil && d.ReadOnlySig.Get()
					})
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Zoom", func() {
			a.ribbonChipCol(func() {
				a.ribbonChip("Zoom In", icZoomIn, a.zoomIn).Disabled(a.noDoc)
				a.ribbonChip("Zoom Out", icZoomOut, a.zoomOut).Disabled(a.noDoc)
				a.ribbonChip("Zoom 100%", icZoomReset, a.zoomReset).Disabled(a.noDoc)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Print", func() {
			a.ribbonChipCol(func() {
				a.ribbonChip("Print", icPrint, a.printActive).Disabled(a.noDoc)
				a.ribbonChip("Print Now", icPrint, a.printNow).Disabled(a.noDoc)
				a.ribbonChip("Print Preview", icPrint, a.openPrintPreview).Disabled(a.noDoc)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Appearance", func() {
			// Light and Dark stay one click away in the ribbon; all other
			// themes (System, VS Code, Eclipse, IntelliJ, Solarized) live in
			// the Theme Gallery, Settings and the command palette instead of
			// cluttering the toolbar.
			a.ribbonChipCol(func() {
				a.ribbonChip("Light", icSun, func() { a.setThemeVariant(themeVariantLight) }).
					Tooltip("Switch the current theme to its Light variant").
					Checked(func() bool { return a.themeSig.Get().Variant == themeVariantLight })
				a.ribbonChip("Dark", icMoon, func() { a.setThemeVariant(themeVariantDark) }).
					Tooltip("Switch the current theme to its Dark variant").
					Checked(func() bool { return a.themeSig.Get().Variant == themeVariantDark })
				a.ribbonChip("Themes", icPalette, func() { a.themeGalleryOpen.Set(true) }).
					Tooltip("Choose a theme (Theme Gallery)")
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Ribbon", func() {
			a.ribbonChipCol(func() {
				for _, size := range ribbonSizeOptions() {
					size := size
					a.ribbonChip(ribbonSizeLabel(size), icRibbon, func() { a.setRibbonSize(size) }).
						Tooltip(ribbonSizeLabel(size) + " ribbon toolbar size").
						Checked(func() bool { return a.ribbonSizeSig.Get() == size })
				}
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Tools", func() {
			a.ribbonChipCol(func() {
				a.ribbonChip("Full Screen", icMonitor, a.toggleFullScreen).
					Checked(func() bool { return a.fullScreenOn.Get() })
				a.ribbonChip("Console", icTerminal, a.openConsoleActive)
				a.ribbonChip("Explorer", icFolderOp, a.exploreActiveDir)
				a.ribbonChip("Spelling", icSpell, a.toggleSpellCheck).
					Checked(func() bool { return a.spellOn.Get() })
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Snippets", icSnippet, a.openSnippetManager)
				a.ribbonChip("Style Colors", icPalette, a.openStyleConfigurator)
				a.ribbonChip("Shortcuts", icKeyboard, a.openShortcutEditor)
				a.ribbonChip("Plugin Manager", icCustomCmd, a.openPluginManager).
					Tooltip("Configure plugins (JavaScript, icon, color, shortcut)")
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("GC", icTrash, a.runGC).Tooltip("Run garbage collection and release unused memory")
				a.ribbonChip("Settings", icSettings, func() { a.settingsOpen.Set(true) })
				a.ribbonChip("About", icInfo, func() { a.aboutOpen.Set(true) })
			})
		})
		// Windows-only integration controls get their own group instead of
		// crowding the Tools columns.
		if a.shellMenuSupported != nil && a.shellMenuSupported() {
			a.ribDivider()
			a.ribbonGroupColumn("Windows", func() {
				a.ribbonChipCol(func() {
					a.ribbonChip("Register", icShield, a.openAssociationDialog).
						Tooltip("Register MyGoPad in Explorer and choose default file types").
						Disabled(func() bool { return a.assocBusy.Get() })
					a.ribbonChip("Unregister", icTrash, a.unregisterIntegration).
						Tooltip("Remove MyGoPad Explorer menu and default file associations").
						Disabled(func() bool { return a.assocBusy.Get() })
				})
			})
		}
		// The last group on the Tool ribbon contains only the configured
		// plugin buttons; its configuration entry lives in Tools.
		list := a.pluginList.Peek()
		if len(list) > 0 {
			a.ribDivider()
			a.ribbonGroupColumn("Plugins", func() {
				for i := 0; i < len(list); i += 4 {
					end := min(i+4, len(list))
					chunk := list[i:end]
					a.ribbonChipCol(func() {
						for _, p := range chunk {
							p := p
							a.ribbonPluginChip(p)
						}
					})
				}
			})
		}
	})
}

// ribbonPluginChip is a ribbon button for one configured plugin, tinted with
// the plugin's chosen color and icon.
func (a *App) ribbonPluginChip(p plugins.Plugin) ui.Element {
	m := a.ribbonMetrics()
	tip := p.Description
	if tip == "" {
		tip = p.Name
	}
	return ui.Button("").Label(p.Name).Tooltip(tip).Style(a.ribbonChipStyle()).
		OnClick(func() { a.runPlugin(p) }).Children(func() {
		pluginIconElement(p.Icon, p.SVG, m.chipIcon, pluginTint(p.Color))
		ui.Text(p.Name).Style(a.ribbonChipTextStyle())
	})
}
