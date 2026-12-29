package app

import (
	"fmt"
	"slices"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/fileicons"
)

var (
	tabBarStyle = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(38), s.Align(s.Stretch), s.NoShrink(true),
		s.Background(s.Palette.Background), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	tabListStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(1), s.Height(38), s.Padding(2, 4),
		s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0))
	tabBaseStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7), s.Height(34), s.Padding(0, 10),
		s.Radius(5, 5, 0, 0), s.NoShrink(true), s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.FontWeight(s.Medium)))
	tabCloseStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Width(20), s.Height(20),
		s.Padding(0), s.BorderWidth(0), s.Radius(4), s.Background(s.Palette.Surface),
		s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)))
	tabNewStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Width(30), s.Height(30),
		s.Padding(0), s.Margin(4), s.BorderWidth(0), s.Radius(5), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	tabListBtnStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Width(30), s.Height(30),
		s.Padding(0), s.Margin(4), s.BorderWidth(0), s.Radius(5), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Disabled(s.Opacity(0.4)))
	statusBarStyle = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(26), s.Align(s.Center), s.Gap(10),
		s.Padding(0, 10), s.NoShrink(true), s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	gotoBarStyle = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(34), s.Align(s.Center), s.Gap(8),
		s.Padding(0, 10), s.NoShrink(true), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	statusTextStyle = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
	statusBtnStyle  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Height(20), s.Padding(1, 6),
		s.BorderWidth(0), s.Radius(4), s.FontSize(11), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
)

// view is the window's native UI view. It runs once; all changing content
// is bound to the app's signals.
func (a *App) view() {
	// Apply the selected theme's palette to this window. Named themes set
	// the MyGo ui.Theme directly; "system" follows the desktop with the
	// app's improved light/dark palettes. All chrome styles use style.Palette
	// tokens, so they restyle automatically when the theme changes.
	ctx := ui.Current()
	ui.Effect(func() {
		applyUITheme(ctx, a.themeSig.Get())
	})
	// Window shortcuts re-register whenever plugins or key bindings
	// change: keyVersion is bumped by notifyBindingChange.
	ui.Dynamic(func() {
		a.keyVersion.Get()
		a.registerAppShortcuts()
	})
	ui.Watch(a.toastSeq.Get, func(n, prev int) {
		if n > 0 && n != prev {
			ui.Current().Toast(a.toastText.Peek())
		}
	})
	// Reclaim closed large documents after the frame that dropped their old
	// editor tree has been presented, and return the pages to the OS.
	ui.AfterFrame(func() { a.flushPendingGC() })

	if a.win != nil {
		ui.Effect(func() {
			d := a.active.Get()
			if d == nil {
				a.win.SetTitle("MyGoPad")
				a.win.SetDocumentEdited(false)
				return
			}
			dirty := d.Dirty.Get()
			a.win.SetTitle(d.displayName() + " - MyGoPad")
			a.win.SetDocumentEdited(dirty)
		})
	}

	// Persist width changes made by dragging the file-tree divider.
	ui.Watch(a.treeSplitWidth.Get, func(w, _ float32) {
		a.setTreePaneWidth(w)
	})

	// Keep the tab strip's chosen index in step with the active document.
	ui.Watch(func() int {
		list := a.docs.Get()
		d := a.active.Get()
		for i, x := range list {
			if x == d {
				return i
			}
		}
		return -1
	}, func(idx, _ int) {
		if idx >= 0 && a.tabIndex.Peek() != idx {
			a.tabIndex.Set(idx)
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Overflow(s.Clip)).Children(func() {
		a.ribbon()
		ui.Split(a.treeSplitWidth, a.fileTreePane, func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
				a.tabBar()
				ui.Show(a.gotoLineOpen, a.gotoLineBar)
				ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Show(func() bool { return a.active.Get() != nil }, a.editorArea, a.welcomeView)
				})
				a.statusBar()
			})
		}).Collapsed(func() bool { return !a.treeOpen.Get() }).
			Limits(ui.SplitLimits{FirstMin: 160, FirstMax: 600, SecondMin: 400}).
			Reset(260).Label("File tree width").
			Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		a.overlays()
	})
}

// buildTabContextMenu fills the right-click menu for a tab: open the file in
// the system file manager, close that tab, close tabs on either side, close
// the others, or close all tabs.
func (a *App) buildTabContextMenu(m *ui.Menu, d *Document) {
	list := a.docs.Peek()
	idx := a.docIndex(d)
	m.Item("Open in File Explorer").Disabled(d == nil || d.Path == "").OnClick(func() { a.revealInExplorer(d) })
	m.Item("Copy Full Path").Disabled(d == nil || d.Path == "").OnClick(func() { a.copyPath(d) })
	m.Item("Copy File Name").Disabled(d == nil).OnClick(func() { a.copyName(d) })
	m.Separator()
	m.Item("Close").Disabled(idx < 0).OnClick(func() { a.requestCloseDocument(d) })
	m.Item("Close Others").Disabled(idx < 0 || len(list) <= 1).OnClick(func() { a.closeTabsOtherThan(d) })
	m.Item("Close Tabs to the Left").Disabled(idx <= 0).OnClick(func() { a.closeTabsLeftOf(d) })
	m.Item("Close Tabs to the Right").Disabled(idx < 0 || idx >= len(list)-1).OnClick(func() { a.closeTabsRightOf(d) })
	m.Separator()
	m.Item("Close All").Disabled(len(list) == 0).OnClick(func() { a.requestCloseAllThen(nil) })
}

// tabBar renders the document tabs with close buttons, drag reordering, a
// right-click tab menu and a new-tab button.
func (a *App) tabBar() {
	ui.Row().Style(tabBarStyle).ContextMenu(func(m *ui.Menu) {
		a.buildTabContextMenu(m, a.active.Peek())
	}).Children(func() {
		// Tab List is the leftmost control of the file tab bar.
		ui.Button("").Label("Tab List").Tooltip("Tab List (all open tabs)").Style(tabListBtnStyle).
			OnClick(a.openTabList).Disabled(a.noDoc).Children(func() { tintedIconEl(icList, 15) })
		tabs := ui.TabsBase(a.tabIndex)
		tabs.List.Style(tabListStyle).ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 3, ThumbWidth: 3})
		// The list's blank area to the right of the tabs creates a new tab on
		// double-click, like the New Tab button. Tabs and their close buttons
		// are innermost press targets, so this handler only runs on empty
		// tab-bar space.
		tabs.List.Focusable().OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease && ev.Button == 0 && ev.Clicks == 2 {
				a.newUntitled()
			}
		})
		tabs.Reorder(func(from, to int) { a.moveDocument(from, to) })
		tabs.OnClose(func(i int) {
			if list := a.docs.Peek(); i >= 0 && i < len(list) {
				a.requestCloseDocument(list[i])
			}
		})
		tabs.List.OnChange(func() {
			a.selectDocumentIndex(a.tabIndex.Peek())
		})
		tabs.List.Children(func() {
			ui.For(a.docs, func(d *Document) int { return d.ID }, func(d *Document) {
				tabs.Tab().Label(func() string {
					t := "Tab: " + d.Title.Get()
					if d.Dirty.Get() {
						return t + " •"
					}
					return t
				}).Style(tabBaseStyle, s.Dynamic(func() s.Attr {
					if a.tabColorOn.Get() && d.Path != "" {
						return s.Of(s.BorderWidth(0, 0, 2, 0), s.BorderColor(tabColorFor(d.Path)))
					}
					return s.BorderWidth(0)
				})).ContextMenu(func(m *ui.Menu) {
					a.buildTabContextMenu(m, d)
				}).Children(func() {
					ui.Dynamic(func() {
						title := d.Title.Get()
						coloredIconEl(fileicons.ForPath(d.Path), 15).Label("Tab file icon " + title)
					})
					ui.Text(d.Title).Style(s.FontSize(12), s.SingleLine(true), s.MaxLines(1), s.NoWrap(true))
					ui.Show(d.Dirty, func() {
						ui.Text("●").Style(s.FontSize(8), s.TextColor(s.Palette.Accent), s.NoShrink(true))
					})
					tabs.CloseButton().Label("Close " + d.Title.Peek()).Tooltip("Close tab").Style(tabCloseStyle).Children(func() {
						iconEl(icClose, 12)
					})
				})
			})
		})
		ui.Button("").Label("New Tab").Tooltip("New tab (Ctrl+N)").Style(tabNewStyle).
			OnClick(func() { a.newUntitled() }).Children(func() { iconEl(icPlus, 15) })
	})
}

// gotoLineBar is the non-modal Go to Line panel: it never blocks the editor,
// jumps as the user types (without Enter), and stays open for repeated jumps
// while text editing continues.
func (a *App) gotoLineBar() {
	var input *ui.TextInputElement
	ui.Row().Style(gotoBarStyle).OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape {
			a.gotoLineOpen.Set(false)
			return true
		}
		return false
	}).Children(func() {
		iconEl(icGoto, 14).Style(s.TextColor(s.Palette.Accent))
		ui.Text("Go to Line").Style(s.FontSize(11.5), s.FontWeight(s.Medium))
		input = ui.TextInput(a.gotoLineText)
		input.Placeholder("Line or line:column").
			OnChange(a.applyGotoLineLive).OnSubmit(a.applyGotoLineLive)
		input.Label("Line number").AutoFocus().Style(s.Width(170))
		ui.Text("Jumps as you type; keep editing or change the number anytime.").
			Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
		ui.Box().Style(s.Grow(1))
		ui.Button("").Label("Close Go to Line").Tooltip("Close").Style(qatStyle).
			OnClick(func() { a.gotoLineOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
	})
	ui.Effect(func() {
		a.gotoLineFocus.Get()
		if input != nil {
			input.Focus()
		}
	})
}

// editorArea shows the active document's editor, remade when another tab is
// chosen while keeping the document's editor state.
func (a *App) editorArea() {
	ui.Dynamic(func() {
		d := a.active.Get()
		if d == nil {
			return
		}
		ui.Untrack(func() struct{} {
			ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background)).Children(func() {
				ev := editor.View(d.St).Label("Editor").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
					ContextMenu(func(m *ui.Menu) { a.buildEditorContextMenu(m, d) })
				ev.Focus()
				ui.Show(a.minimapOn, func() {
					editor.Minimap(d.St).Style(s.Width(86), s.Height(s.Fill), s.NoShrink(true))
				})
			})
			return struct{}{}
		})
		ui.AfterFrame(func() { a.applyPendingScroll(d) })
	})
}

// buildEditorContextMenu replaces the editor's large default context menu
// with a minimal editing menu: Cut, Copy, Paste, Select All and, when the
// caret is on a misspelled word, spelling suggestions. File actions live on
// the file tab and file-tree right-click menus.
func (a *App) buildEditorContextMenu(m *ui.Menu, d *Document) {
	if d == nil || d.St == nil {
		return
	}
	readOnly := d.St.ReadOnly
	run := func(cmd editor.Command) func() {
		return func() { d.St.Run(cmd) }
	}
	m.Item("Cut").Shortcut(ui.Cmd, ui.KeyX).Disabled(readOnly).OnClick(run(editor.Cut))
	m.Item("Copy").Shortcut(ui.Cmd, ui.KeyC).OnClick(run(editor.Copy))
	m.Item("Paste").Shortcut(ui.Cmd, ui.KeyV).Disabled(readOnly).OnClick(run(editor.Paste))
	m.Separator()
	m.Item("Select All").Shortcut(ui.Cmd, ui.KeyA).OnClick(run(editor.SelectAll))
	if issue, bad := a.spellingIssueAt(d, d.St.Cursor()); bad {
		m.Separator()
		m.Submenu("Spelling: "+issue.Word, func(sm *ui.Menu) { a.spellingMenu(sm, d, issue) })
	}
}

// tabColorFor derives a stable, pleasant color from a file path, as BowPad
// colors open tabs according to their path.
func tabColorFor(path string) s.Color {
	var h uint32 = 2166136261
	for i := 0; i < len(path); i++ {
		h ^= uint32(path[i])
		h *= 16777619
	}
	hue := float64(h%360) / 360.0
	return hslColor(hue, 0.55, 0.50)
}

// hslColor converts hue (0..1), saturation and lightness to an s.Color.
func hslColor(h, sat, light float64) s.Color {
	hue2rgb := func(p, q, t float64) float64 {
		if t < 0 {
			t += 1
		}
		if t > 1 {
			t -= 1
		}
		switch {
		case t < 1.0/6.0:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3.0:
			return p + (q-p)*(2.0/3.0-t)*6
		}
		return p
	}
	var r, g, b float64
	if sat == 0 {
		r, g, b = light, light, light
	} else {
		q := light * (1 + sat)
		if light >= 0.5 {
			q = light + sat - light*sat
		}
		p := 2*light - q
		r = hue2rgb(p, q, h+1.0/3.0)
		g = hue2rgb(p, q, h)
		b = hue2rgb(p, q, h-1.0/3.0)
	}
	return s.RGB(uint8(r*255+0.5), uint8(g*255+0.5), uint8(b*255+0.5))
}

// statusBar renders the line/column, selection, size, encoding, line ending,
// language, zoom and read-only indicators.
func (a *App) statusBar() {
	ui.Row().Style(statusBarStyle).Children(func() {
		// Document Summary sits at the far left of the status bar.
		ui.Button("").Label("Summary").Tooltip("Document summary").Style(statusBtnStyle).Disabled(a.noDoc).
			OnClick(func() { a.summaryOpen.Set(true) }).Children(func() {
			tintedIconEl(icList, 12)
			ui.Text("Summary").Style(s.FontSize(11))
		})
		ui.Text(func() string {
			d := a.active.Get()
			if d == nil {
				return "No document"
			}
			pos := d.St.CursorPos()
			out := fmt.Sprintf("Ln %d, Col %d", pos.Line+1, pos.Col+1)
			if sel := d.St.SelectedText(); sel != "" {
				out += fmt.Sprintf("  (%d selected)", utf8.RuneCountInString(sel))
			}
			return out
		}).Style(statusTextStyle)
		ui.Show(func() bool {
			d := a.active.Get()
			return d != nil && d.ReadOnlySig.Get()
		}, func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3)).Children(func() {
				iconEl(icLock, 11).Style(s.TextColor(s.Palette.Warning))
				ui.Text("READ-ONLY").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Warning))
			})
		})
		ui.Text(func() string {
			d := a.active.Get()
			if d == nil {
				return ""
			}
			return d.LinesSig.Get() + "  ·  " + d.SizeSig.Get()
		}).Style(statusTextStyle)
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string {
			d := a.active.Get()
			if d == nil {
				return ""
			}
			return d.EOLSig.Get()
		}).Style(statusTextStyle).Tooltip("Line endings")

		// Encoding menu.
		ui.Button("").Label("Document encoding").Tooltip("Load as or convert to another encoding").Style(statusBtnStyle).
			Children(func() {
				ui.Text(func() string {
					d := a.active.Get()
					if d == nil {
						return ""
					}
					return d.EncodingSig.Get()
				}).Style(s.FontSize(11))
				ui.Text("▾").Style(s.FontSize(9))
			}).Menu(func(m *ui.Menu) {
			m.Submenu("Load as", func(sm *ui.Menu) { a.buildEncodingMenu(sm, true) })
			if a.noPath() {
				m.Item("Load as (save the file first)").Disabled(true)
			}
			m.Submenu("Convert to", func(sm *ui.Menu) { a.buildEncodingMenu(sm, false) })
		})

		// Line endings menu.
		ui.Button("").Label("Line endings").Tooltip("Change line endings").Style(statusBtnStyle).Children(func() {
			iconEl(icEOL, 12)
			ui.Text(func() string {
				d := a.active.Get()
				if d == nil {
					return ""
				}
				return d.EOLSig.Get()
			}).Style(s.FontSize(11))
			ui.Text("▾").Style(s.FontSize(9))
		}).Menu(a.buildEOLMenu)

		// Language menu.
		ui.Button("").Label("Syntax language").Tooltip("Choose the syntax highlighting language").Style(statusBtnStyle).Children(func() {
			iconEl(icCode, 12)
			ui.Text(func() string {
				d := a.active.Get()
				if d == nil {
					return ""
				}
				return d.LanguageSig.Get()
			}).Style(s.FontSize(11))
			ui.Text("▾").Style(s.FontSize(9))
		}).OnClick(a.openLanguageDialog)
		ui.Text(func() string {
			d := a.active.Get()
			if d == nil {
				return ""
			}
			return fmt.Sprintf("%d%%", d.ZoomSig.Get())
		}).Style(statusTextStyle).Tooltip("Zoom")
	})
}

// welcomeView shows quick actions and recent files when no document is open.
func (a *App) welcomeView() {
	recent := ui.NewMemoFunc(func() []string {
		list := a.recentSig.Get()
		if len(list) > 6 {
			return list[:6]
		}
		return list
	}, slices.Equal)
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(48, 40)).Children(func() {
			logoEl(104)
			ui.Text("MyGoPad").Style(s.FontSize(36), s.FontWeight(s.Bold))
			ui.Text("A simple and fast text editor with a ribbon interface, drawn natively by MyGo.").
				Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
			ui.Text("Open a file and its folder appears in the tree on the left.").
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.PrimaryButton("").Label("New File").Style(s.Direction(s.Horizontal), s.Gap(6), s.Padding(8, 16)).
					OnClick(func() { a.newUntitled() }).Children(func() {
					iconEl(icNew, 16)
					ui.Text("New File").Style(s.FontWeight(s.Medium))
				})
				ui.Button("").Label("Open File…").Style(s.Direction(s.Horizontal), s.Gap(6), s.Padding(8, 16)).
					OnClick(a.openFilesDialog).Children(func() {
					iconEl(icOpen, 16)
					ui.Text("Open File…")
				})
			})
			ui.Show(func() bool { return len(recent.Get()) > 0 }, func() {
				ui.Column().Style(s.Width(560), s.MaxWidth(s.Percent(100)), s.Gap(6), s.Padding(14, 0)).Children(func() {
					ui.Text("RECENT FILES").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.LetterSpacing(0.6))
					ui.For(recent, func(p string) string { return p }, func(p string) {
						path := p
						ui.Row().Label("Open recent "+path).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(7, 10), s.Width(s.Fill),
								s.Radius(6), s.Background(s.Palette.Surface), s.Cursor(s.CursorPointer),
								s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() {
							if _, err := a.openPath(path); err != nil {
								a.reportError("Open "+baseName(path), err)
							}
						}).Children(func() {
							iconEl(icFile, 15).Style(s.TextColor(s.Palette.TextMuted))
							ui.Text(baseName(path)).Style(s.FontSize(13), s.FontWeight(s.Medium), s.NoWrap(true))
							ui.Text(path).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
						})
					})
				})
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Stretch), s.Padding(20, 8)).Children(func() {
				welcomeTip := func(ic *ui.SVG, title, body string) {
					ui.Column().Style(s.Width(190), s.Gap(5), s.Padding(14), s.Radius(10), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
						iconEl(ic, 18).Style(s.TextColor(s.Palette.Accent))
						ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold))
						ui.Text(body).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
					})
				}
				welcomeTip(icLightning, "Ribbon & Palette", "Every command lives in the ribbon or the command palette (Ctrl+Shift+P).")
				welcomeTip(icGlobe, "Find Anywhere", "Find and replace in the current file, or search a whole folder with Find in Files.")
				welcomeTip(icMoon, "Themes & Encodings", "Light/Dark plus VS Code, Eclipse, IDEA and Solarized themes; UTF-8/16/32 and ANSI encodings.")
			})
		})
	})
}
