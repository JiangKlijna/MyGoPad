package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/fileicons"
	"github.com/jiangklijna/MyGoPad/internal/lucideicons"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

// runEditedPlugin runs the plugin currently loaded in the plugin manager.
func (a *App) runEditedPlugin() {
	p, ok := a.pluginByID(a.pluginEditID)
	if !ok {
		a.pluginMsg.Set("Save the plugin before running it")
		return
	}
	a.runPlugin(p)
}

var pluginSwatchStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
	s.Width(24), s.Height(24), s.Padding(0), s.Radius(6), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Cursor(s.CursorPointer),
	s.Checked(s.BorderWidth(2), s.BorderColor(s.Palette.Text)),
	s.FocusVisible(s.BorderWidth(2), s.BorderColor(s.Palette.Focus)))

var pluginIconButtonStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
	s.Width(32), s.Height(32), s.Padding(0), s.Radius(6), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Checked(s.Background(s.Palette.Selection), s.BorderColor(s.Palette.Accent)),
	s.FocusVisible(s.BorderWidth(2), s.BorderColor(s.Palette.Focus)))

// pluginManagerDialog renders the Plugins manager in a spacious left/right
// layout: the plugin list on the left and the selected plugin's fields, a
// visual icon grid and a large script editor on the right.
func (a *App) pluginManagerDialog() {
	ui.Dialog(a.pluginOpen, func(panel ui.Element) {
		panel.Label("Plugins")
		panel.Style(s.Width(1060), s.Height(740), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icCustomCmd, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Plugins").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Text("JavaScript (ES5) via Otto").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.Button("").Label("Close Plugins").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.pluginOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Scripts use the MyGoPad object: getText()/setText() work on the selection or the whole document; insertText(), getDocumentText()/setDocumentText(), runCommand(command, input), httpGet(url), getOS(), alert(). Implement Execute() and return true on success.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))

		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(16)).Children(func() {
			// Left sidebar: configured plugins and add/open actions.
			ui.Column().Style(s.Width(270), s.NoShrink(true), s.Height(s.Fill), s.Gap(8)).Children(func() {
				ui.Text("YOUR PLUGINS").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
				ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
					ui.Show(func() bool { return len(a.pluginList.Get()) == 0 }, func() {
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
							ui.Text("No plugins yet").Style(s.TextColor(s.Palette.TextMuted))
							ui.Text("Use New Plugin to add one").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
					})
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(s.Gap(2), s.Padding(4), s.Width(s.Fill)).Children(func() {
							ui.For(a.pluginList, func(p plugins.Plugin) string { return p.ID }, func(p plugins.Plugin) {
								label := "Plugin: " + p.Name
								ui.Row().Label(label).Role(ui.RoleButton).Focusable().
									Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(7, 8), s.Width(s.Fill),
										s.Radius(5), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
									OnClick(func() { a.editPlugin(p) }).Children(func() {
									pluginIconElement(p.Icon, p.SVG, 16, pluginTint(p.Color))
									ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
										ui.Text(p.Name).Style(s.FontSize(12), s.FontWeight(s.Medium), s.SingleLine(true), s.NoWrap(true))
										detail := p.Description
										if detail == "" {
											detail = "JavaScript plugin"
										}
										ui.Text("JavaScript · "+detail).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
									})
									if p.Shortcut != "" {
										ui.Text(parseBinding(p.Shortcut).String()).Style(s.FontSize(10.5), s.TextColor(s.Palette.Accent), s.NoShrink(true))
									}
								})
							})
						})
					})
				})
				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
					ui.Button("New Plugin").OnClick(func() {
						a.pluginEditID = ""
						a.pluginName.Set("")
						a.pluginDescription.Set("")
						a.pluginIcon.Set("command")
						a.pluginSvg.Set("")
						a.pluginPresetQuery.Set("")
						a.pluginVSCodeQuery.Set("")
						a.pluginColor.Set("")
						a.pluginShortcut.Set(ui.KeyShortcut{})
						a.pluginScript.Set("")
						a.pluginMsg.Set("")
					})
					ui.Button("Open Folder").OnClick(a.openPluginsFolder)
				})
				ui.Text("One folder per plugin:\nplugin.json + plugin.js").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			})

			// Right panel: editor fields, visual icon picker and script.
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0), s.Gap(10)).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(12), s.Width(s.Fill), s.Align(s.End)).Children(func() {
					ui.Column().Style(s.Gap(4), s.Width(220), s.NoShrink(true)).Children(func() {
						ui.Text("Name (short button label)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.TextInput(a.pluginName).Placeholder("e.g. JSON").Label("Plugin name").Style(s.Width(s.Fill))
					})
					ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text("Description (tooltip, can be longer)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.TextInput(a.pluginDescription).Placeholder("Describe what the plugin does and when to use it").Label("Plugin description").Style(s.Width(s.Fill))
					})
				})

				// Visual icon picker: current icon and color, then three
				// picker modes (preset Lucide icons, VS Code-style file icons,
				// or the plugin's own SVG markup).
				ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
						ui.Text("Icon").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.Dynamic(func() {
							iconKey := a.pluginIcon.Get()
							svg := a.pluginSvg.Get()
							color := a.pluginColor.Get()
							pluginIconElement(iconKey, svg, 20, pluginTint(color))
						})
						ui.Text(func() string { return pluginIconLabelFor(a.pluginIcon.Get()) }).
							Style(s.FontSize(12), s.FontWeight(s.Medium))
						ui.Box().Style(s.Grow(1))
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "preset" }, func() {
							ui.Text("Button color").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							for _, ch := range pluginColorChoices {
								ch := ch
								swatchStyle := s.Dynamic(func() s.Attr {
									if ch.Hex == "" {
										return s.Background(s.Palette.Accent)
									}
									if c, ok := parseHexColor(ch.Hex); ok {
										return s.Background(c)
									}
									return s.Background(s.Palette.Surface)
								})
								ui.Button("").Label("Plugin color "+ch.Label).Tooltip(ch.Label).Style(pluginSwatchStyle, swatchStyle).
									Checked(func() bool { return strings.EqualFold(strings.TrimSpace(a.pluginColor.Get()), ch.Hex) }).
									OnClick(func() { a.pluginColor.Set(ch.Hex) })
							}
							ui.TextInput(a.pluginColor).Placeholder("#2563eb").Label("Plugin color hex").Style(s.Width(92))
						}, func() {
							ui.Text("Uses the icon's own colors").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
					})
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Width(s.Fill)).Children(func() {
						ui.Button("Preset Icons").
							Checked(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "preset" }).
							OnClick(func() {
								if pluginIconMode(a.pluginIcon.Peek()) != "preset" {
									a.pluginIcon.Set("lucide:command")
								}
							})
						ui.Button("VS Code Icons").
							Checked(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "vscode" }).
							OnClick(func() {
								if pluginIconMode(a.pluginIcon.Peek()) != "vscode" {
									a.pluginIcon.Set("vscode:default_file")
								}
							})
						ui.Button("Custom SVG").
							Checked(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "custom" }).
							OnClick(func() {
								if pluginIconMode(a.pluginIcon.Peek()) != "custom" {
									a.pluginIcon.Set("custom")
								}
							})
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "preset" }, func() {
							ui.TextInput(a.pluginPresetQuery).Placeholder("Search preset icons…").
								Label("Search preset icons").Style(s.Width(170))
							ui.Text(func() string {
								q := strings.TrimSpace(a.pluginPresetQuery.Get())
								if q == "" {
									return fmt.Sprintf("All %d icons", lucideicons.Count())
								}
								return fmt.Sprintf("%d matches", len(filterLucideIcons(q)))
							}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
						})
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "vscode" }, func() {
							ui.TextInput(a.pluginVSCodeQuery).Placeholder("Search VS Code icons…").
								Label("Search VS Code icons").Style(s.Width(170))
							ui.Text(func() string {
								q := strings.TrimSpace(a.pluginVSCodeQuery.Get())
								if q == "" {
									return fmt.Sprintf("All %d icons", fileicons.Count())
								}
								return fmt.Sprintf("%d matches", len(filterVSCodeIcons(q)))
							}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
						})
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "custom" }, func() {
							ui.Text("SVG markup is saved in plugin.json (32×32 viewBox works best)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
						})
					})
					ui.Box().Style(s.Height(152), s.Width(s.Fill), s.Background(s.Palette.Background), s.Radius(6),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "preset" }, func() {
							ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
								ui.Column().Style(s.Gap(5), s.Padding(7), s.Width(s.Fill)).Children(func() {
									ui.Dynamic(func() {
										list := filterLucideIcons(a.pluginPresetQuery.Get())
										if len(list) == 0 {
											ui.Text("No preset icons match your search").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
											return
										}
										const perRow = 14
										for i := 0; i < len(list); i += perRow {
											row := list[i:min(i+perRow, len(list))]
											ui.Row().Style(s.Direction(s.Horizontal), s.Gap(5)).Children(func() {
												for _, c := range row {
													c := c
													key := "lucide:" + c.ID
													ui.Button("").Label("Plugin icon " + c.Label).Tooltip(c.Label).
														Style(pluginIconButtonStyle).
														Checked(func() bool {
															return pluginIconMode(a.pluginIcon.Get()) == "preset" &&
																presetIconID(a.pluginIcon.Get()) == c.ID
														}).
														OnClick(func() { a.pluginIcon.Set(key) }).
														Children(func() { iconEl(lucideicons.Lookup(c.ID), 17) })
												}
											})
										}
									})
								})
							})
						})
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "vscode" }, func() {
							ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
								ui.Column().Style(s.Gap(5), s.Padding(7), s.Width(s.Fill)).Children(func() {
									ui.Dynamic(func() {
										list := filterVSCodeIcons(a.pluginVSCodeQuery.Get())
										if len(list) == 0 {
											ui.Text("No VS Code icons match your search").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
											return
										}
										const perRow = 14
										for i := 0; i < len(list); i += perRow {
											row := list[i:min(i+perRow, len(list))]
											ui.Row().Style(s.Direction(s.Horizontal), s.Gap(5)).Children(func() {
												for _, c := range row {
													c := c
													key := "vscode:" + c.ID
													ui.Button("").Label("Plugin vscode icon " + c.Label).Tooltip(c.Label).
														Style(pluginIconButtonStyle).
														Checked(func() bool { return a.pluginIcon.Get() == key }).
														OnClick(func() { a.pluginIcon.Set(key) }).
														Children(func() { coloredIconEl(fileicons.Lookup(c.ID), 18) })
												}
											})
										}
									})
								})
							})
						})
						ui.Show(func() bool { return pluginIconMode(a.pluginIcon.Get()) == "custom" }, func() {
							ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(8), s.MinHeight(0)).Children(func() {
								ui.TextArea(a.pluginSvg).
									Placeholder(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><circle cx="16" cy="16" r="12" fill="#2563eb"/></svg>`).
									Label("Plugin SVG").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(110))
							})
						})
					})
				})

				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(14), s.Width(s.Fill), s.Align(s.End)).Children(func() {
					ui.Column().Style(s.Gap(4), s.Width(260), s.NoShrink(true)).Children(func() {
						ui.Text("Shortcut (optional)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.ShortcutRecorder(a.pluginShortcut).Label("Plugin shortcut").Placeholder("None").
							Validate(func(k ui.KeyShortcut) error {
								if k.IsZero() {
									return nil
								}
								owner := ""
								if a.pluginEditID != "" {
									owner = "plugin:" + a.pluginEditID
								}
								return a.validateShortcut(k, owner)
							})
					})
					ui.Text("Run commands with MyGoPad.runCommand(command, input); use getText()/setText() or insertText() to change the document.").
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35), s.Grow(1))
				})

				ui.Column().Style(s.Gap(4), s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Text("JavaScript").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					ui.TextArea(a.pluginScript).Placeholder("function Execute() {\n    var text = MyGoPad.getText();\n    MyGoPad.setText(text.toUpperCase());\n    return true;\n}").
						Label("Plugin script").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(140))
				})

				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
					ui.PrimaryButton("Save Plugin").OnClick(func() { a.savePlugin() })
					ui.Button("Run").OnClick(a.runEditedPlugin)
					ui.Button("Delete Plugin").OnClick(func() { a.deletePlugin() })
					ui.Box().Style(s.Grow(1))
					ui.Text(a.pluginMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			})
		})
	})
}
