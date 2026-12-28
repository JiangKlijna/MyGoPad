package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ribbon toolbar sizes. Small is the original compact 4-row ribbon; Default is
// roomier (and the default setting); Large is the most comfortable size.
const (
	ribbonSizeSmall   = "small"
	ribbonSizeDefault = "default"
	ribbonSizeLarge   = "large"
)

// ribbonSizeOptions returns the ribbon size choices in menu order.
func ribbonSizeOptions() []string {
	return []string{ribbonSizeSmall, ribbonSizeDefault, ribbonSizeLarge}
}

// ribbonSizeLabel returns the display name of a ribbon size.
func ribbonSizeLabel(size string) string {
	switch size {
	case ribbonSizeSmall:
		return "Small"
	case ribbonSizeLarge:
		return "Large"
	default:
		return "Default"
	}
}

// normalizeRibbonSize maps unknown ribbon size strings to "default".
func normalizeRibbonSize(size string) string {
	switch size {
	case ribbonSizeSmall, ribbonSizeDefault, ribbonSizeLarge:
		return size
	default:
		return ribbonSizeDefault
	}
}

// ribbonMetrics are the dimensions of one ribbon toolbar size. Every ribbon
// widget builds its styles from these values, so changing the size rebuilds
// the ribbon (top bar, tabs, command buttons, group titles and dividers) in
// step without affecting the rest of the window.
type ribbonMetrics struct {
	topHeight   float32
	topPadY     float32
	topPadX     float32
	topGap      float32
	tabHeight   float32
	tabPadY     float32
	tabPadX     float32
	tabFont     float32
	tabRadius   float32
	qatSize     float32
	qatIcon     float32
	paletteH    float32
	palettePadY float32
	palettePadX float32
	paletteGap  float32
	paletteFont float32
	topIcon     float32
	bodyHeight  float32
	chipHeight  float32
	chipFont    float32
	chipIcon    float32
	chipPadX    float32
	chipGap     float32
	chipRadius  float32
	colGap      float32 // vertical gap between chips in a column
	colInnerGap float32 // horizontal gap between chip columns in a group
	groupPadY   float32
	groupPadX   float32
	groupFont   float32
	dividerH    float32
}

// ribbonMetricsCatalog holds the three presets. Small matches the original
// compact ribbon; Default enlarges buttons, icons, text and row height while
// tightening horizontal padding so the Main ribbon still fits 1360px; Large
// is larger still.
var ribbonMetricsCatalog = map[string]ribbonMetrics{
	ribbonSizeSmall: {
		topHeight: 36, topPadY: 4, topPadX: 8, topGap: 3,
		tabHeight: 26, tabPadY: 3, tabPadX: 11, tabFont: 11, tabRadius: 4,
		qatSize: 24, qatIcon: 14,
		paletteH: 26, palettePadY: 3, palettePadX: 8, paletteGap: 5, paletteFont: 11, topIcon: 13,
		bodyHeight: 115,
		chipHeight: 22, chipFont: 11, chipIcon: 13, chipPadX: 6, chipGap: 4, chipRadius: 5,
		colGap: 1, colInnerGap: 4, groupPadY: 4, groupPadX: 8, groupFont: 10.5, dividerH: 82,
	},
	ribbonSizeDefault: {
		topHeight: 42, topPadY: 5, topPadX: 10, topGap: 4,
		tabHeight: 30, tabPadY: 4, tabPadX: 13, tabFont: 12, tabRadius: 5,
		qatSize: 28, qatIcon: 16,
		paletteH: 30, palettePadY: 4, palettePadX: 10, paletteGap: 6, paletteFont: 12, topIcon: 15,
		bodyHeight: 144,
		chipHeight: 27, chipFont: 12, chipIcon: 16, chipPadX: 4, chipGap: 3, chipRadius: 6,
		colGap: 2, colInnerGap: 2, groupPadY: 6, groupPadX: 6, groupFont: 11.5, dividerH: 106,
	},
	ribbonSizeLarge: {
		topHeight: 48, topPadY: 6, topPadX: 12, topGap: 4,
		tabHeight: 34, tabPadY: 5, tabPadX: 15, tabFont: 13.5, tabRadius: 6,
		qatSize: 32, qatIcon: 18,
		paletteH: 34, palettePadY: 5, palettePadX: 11, paletteGap: 6, paletteFont: 13.5, topIcon: 17,
		bodyHeight: 172,
		chipHeight: 32, chipFont: 12.5, chipIcon: 17, chipPadX: 3, chipGap: 2, chipRadius: 7,
		colGap: 3, colInnerGap: 1, groupPadY: 7, groupPadX: 4, groupFont: 12, dividerH: 129,
	},
}

// ribbonMetricsFor returns the metrics preset for size, falling back to the
// default size for unknown values.
func ribbonMetricsFor(size string) ribbonMetrics {
	if m, ok := ribbonMetricsCatalog[normalizeRibbonSize(size)]; ok {
		return m
	}
	return ribbonMetricsCatalog[ribbonSizeDefault]
}

// ribbonMetrics returns the metrics of the currently selected ribbon size.
func (a *App) ribbonMetrics() ribbonMetrics {
	return ribbonMetricsFor(a.ribbonSizeSig.Peek())
}

// qatStyle is the 24px icon-button style used by dialog close buttons and
// other compact chrome outside the ribbon (the ribbon scales its own top-bar
// buttons with ribQAT).
var qatStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Width(24), s.Height(24),
	s.Padding(0), s.Radius(4), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
	s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
	s.Disabled(s.Opacity(0.35)),
	s.FocusVisible(s.BorderWidth(1), s.BorderColor(s.Palette.Focus)))

// ribbonTopStyle styles the ribbon's top strip (Edit/View tabs, Commands and
// Settings).
func (a *App) ribbonTopStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(m.topHeight), s.Align(s.Center),
		s.Padding(m.topPadY, m.topPadX), s.Gap(m.topGap), s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
}

// ribbonBodyStyle styles the command area below the tabs.
func (a *App) ribbonBodyStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(m.bodyHeight), s.Align(s.Stretch),
		s.Overflow(s.ScrollX), s.Background(s.Palette.Surface))
}

// ribbonChipStyle is the style of a ribbon command button at the current size.
func (a *App) ribbonChipStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(m.chipGap),
		s.Height(m.chipHeight), s.Padding(0, m.chipPadX), s.Radius(m.chipRadius), s.BorderWidth(0),
		s.FontSize(m.chipFont), s.NoShrink(true), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		// Checked chips use a soft accent tint with the normal text color:
		// accent-on-tint had low contrast in several dark themes. The tinted
		// pill plus medium weight still reads clearly as selected.
		s.Checked(s.Background(s.Palette.Selection), s.TextColor(s.Palette.Text), s.FontWeight(s.Medium)),
		s.Disabled(s.Opacity(0.4)),
		s.FocusVisible(s.BorderWidth(1), s.BorderColor(s.Palette.Focus)))
}

func (a *App) ribbonChipTextStyle() s.Attr {
	return s.Of(s.FontSize(a.ribbonMetrics().chipFont), s.SingleLine(true), s.MaxLines(1), s.NoWrap(true))
}

func (a *App) ribbonChipColStyle() s.Attr {
	return s.Of(s.Direction(s.Vertical), s.Gap(a.ribbonMetrics().colGap), s.Align(s.Start), s.NoShrink(true))
}

func (a *App) ribbonGroupColStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(0), s.Padding(m.groupPadY, m.groupPadX), s.NoShrink(true))
}

func (a *App) ribbonGroupLabelStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.FontSize(m.groupFont), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.AlignSelf(s.Center))
}

func (a *App) ribbonDividerStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Width(1), s.Height(m.dividerH), s.Background(s.Palette.Border), s.AlignSelf(s.Center), s.NoShrink(true))
}

func (a *App) ribbonTabStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Padding(m.tabPadY, m.tabPadX), s.Height(m.tabHeight),
		s.Radius(m.tabRadius), s.BorderWidth(0), s.FontSize(m.tabFont), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Checked(s.Background(s.Palette.Selection), s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold)),
		s.FocusVisible(s.BorderWidth(1), s.BorderColor(s.Palette.Focus)))
}

func (a *App) ribbonPaletteButtonStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.paletteGap), s.Height(m.paletteH), s.Padding(m.palettePadY, m.palettePadX),
		s.Radius(m.chipRadius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
		s.TextColor(s.Palette.TextMuted), s.FontSize(m.paletteFont),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
}

func (a *App) ribbonQATStyle() s.Attr {
	m := a.ribbonMetrics()
	return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Width(m.qatSize), s.Height(m.qatSize),
		s.Padding(0), s.Radius(m.chipRadius), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Disabled(s.Opacity(0.35)),
		s.FocusVisible(s.BorderWidth(1), s.BorderColor(s.Palette.Focus)))
}

// ribbonChip makes a compact ribbon button with an icon and label, tooltip
// and accessible label. Use Checked for toggle commands.
func (a *App) ribbonChip(label string, ic *ui.SVG, fn func()) ui.Element {
	m := a.ribbonMetrics()
	return ui.Button("").Label(label).Tooltip(label).Style(a.ribbonChipStyle()).OnClick(fn).Children(func() {
		if ic != nil {
			tintedIconEl(ic, m.chipIcon)
		}
		ui.Text(label).Style(a.ribbonChipTextStyle())
	})
}

// ribbonChipMenu makes a ribbon menu button with an icon and down indicator.
func (a *App) ribbonChipMenu(label string, ic *ui.SVG, build func(m *ui.Menu)) ui.Element {
	m := a.ribbonMetrics()
	return ui.Button("").Label(label).Tooltip(label).Style(a.ribbonChipStyle()).Children(func() {
		if ic != nil {
			tintedIconEl(ic, m.chipIcon)
		}
		ui.Text(label).Style(a.ribbonChipTextStyle())
		ui.Text("▾").Style(s.FontSize(max(7, m.chipFont-3)), s.TextColor(s.Palette.TextMuted))
	}).Menu(build)
}

// ribbonChipCol stacks compact controls in a column.
func (a *App) ribbonChipCol(fn func()) {
	ui.Column().Style(a.ribbonChipColStyle()).Children(fn)
}

// ribbonGroupColumn puts controls at the top of the group and pins its label
// to the bottom edge of the ribbon, so labels line up even for short groups.
func (a *App) ribbonGroupColumn(label string, fn func()) {
	m := a.ribbonMetrics()
	ui.Column().Style(a.ribbonGroupColStyle()).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(m.colInnerGap)).Children(fn)
		ui.Box().Style(s.Grow(1))
		ui.Text(label).Style(a.ribbonGroupLabelStyle())
	})
}

// ribDivider draws a vertical separator between groups.
func (a *App) ribDivider() {
	ui.Box().Style(a.ribbonDividerStyle())
}

// ribQAT makes a compact icon-only button in the ribbon top bar.
func (a *App) ribQAT(label string, ic *ui.SVG, fn func()) ui.Element {
	m := a.ribbonMetrics()
	return ui.Button("").Label(label).Tooltip(label).Style(a.ribbonQATStyle()).OnClick(fn).Children(func() {
		tintedIconEl(ic, m.qatIcon)
	})
}

// ribbonTabButton makes one of the Main / Tool ribbon tabs. Clicking the
// already selected tab collapses or expands the ribbon body; choosing the
// other tab switches to it and expands the body.
func (a *App) ribbonTabButton(index int, label string) ui.Element {
	return ui.Button(label).Label("Ribbon tab: " + label).Style(a.ribbonTabStyle()).
		Tooltip("Click again to hide or show the ribbon").
		Checked(func() bool { return !a.ribbonCollapsed.Get() && a.ribbonTab.Get() == index }).
		OnClick(func() {
			if a.ribbonTab.Peek() == index {
				a.ribbonCollapsed.Set(!a.ribbonCollapsed.Peek())
				return
			}
			a.ribbonTab.Set(index)
			a.ribbonCollapsed.Set(false)
		})
}

// --- Enable-state helpers for ribbon controls. ---------------------------

func (a *App) noDoc() bool { return a.active.Get() == nil }

func (a *App) activeReadOnly() bool {
	d := a.active.Get()
	return d == nil || d.ReadOnlySig.Get()
}

func (a *App) cannotUndo() bool {
	d := a.active.Get()
	if d == nil {
		return true
	}
	d.St.Version()
	return !d.Buf.CanUndo()
}

func (a *App) cannotRedo() bool {
	d := a.active.Get()
	if d == nil {
		return true
	}
	d.St.Version()
	return !d.Buf.CanRedo()
}

func (a *App) noSelection() bool {
	d := a.active.Get()
	if d == nil {
		return true
	}
	d.St.Selections()
	return d.St.SelectedText() == ""
}

func (a *App) noPath() bool {
	d := a.active.Get()
	return d == nil || d.Path == ""
}

func (a *App) noBookmarks() bool {
	d := a.active.Get()
	if d == nil {
		return true
	}
	d.St.Version()
	return len(d.Bookmarks) == 0
}
