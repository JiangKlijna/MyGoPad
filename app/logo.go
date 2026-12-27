package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/branding"
)

// Compatibility layer over internal/branding for the app UI and tests.

var logoPrimarySVG = branding.PrimarySVG
var logoWordmarkSVG = branding.WordmarkSVG
var icLogo = branding.Icon

func logoEl(size float32) ui.Element { return branding.Element(size) }
func logoPNG(size int) []byte        { return branding.PNG(size) }
