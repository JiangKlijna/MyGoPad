package branding

import (
	"bytes"
	_ "embed"
	"image/color"
	"image/png"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MyGoPad's logo: the Go gopher writing in a notebook on a black background.
// Both files live under internal/branding/assets so packagers can reuse them.

//go:embed assets/logo.svg
var PrimarySVG []byte

//go:embed assets/logo-wordmark.svg
var WordmarkSVG []byte

// Icon is the parsed primary square logo used by the app chrome.
var Icon = ui.MustParseSVG(PrimarySVG)

// Element shows the primary logo in its own colors: ui.Image draws the SVG as
// a colored picture, unlike ui.Icon which would flatten it to a single tint.
func Element(size float32) ui.Element {
	return ui.Image(Icon).Style(s.Width(size), s.Height(size), s.AlignSelf(s.Center)).Label("MyGoPad logo")
}

// PNG rasterizes the primary SVG logo to a PNG of size×size pixels for the
// native window/taskbar icon and the MSIX package logo assets.
func PNG(size int) []byte {
	img := Icon.Image(size, size, color.White)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
