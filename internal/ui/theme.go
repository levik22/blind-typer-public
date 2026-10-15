package ui

import (
	"image/color"
)

// HexColor creates a color.RGBA from hex string like "#161618" or "161618".
func HexColor(hex string) color.RGBA {
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) != 6 {
		return color.RGBA{0, 0, 0, 255}
	}
	var r, g, b uint8
	for i, c := range hex {
		var val uint8
		switch {
		case c >= '0' && c <= '9':
			val = uint8(c - '0')
		case c >= 'a' && c <= 'f':
			val = uint8(c - 'a' + 10)
		case c >= 'A' && c <= 'F':
			val = uint8(c - 'A' + 10)
		}
		if i%2 == 0 {
			switch i / 2 {
			case 0:
				r = val << 4
			case 1:
				g = val << 4
			case 2:
				b = val << 4
			}
		} else {
			switch i / 2 {
			case 0:
				r |= val
			case 1:
				g |= val
			case 2:
				b |= val
			}
		}
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// RGBAWithAlpha returns color.RGBA with custom alpha.
func RGBAWithAlpha(c color.RGBA, a uint8) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: a}
}

// InterpolateColor blends between c1 and c2 by factor t in [0, 1].
func InterpolateColor(c1, c2 color.RGBA, t float32) color.RGBA {
	if t <= 0 {
		return c1
	}
	if t >= 1 {
		return c2
	}
	inv := 1.0 - t
	return color.RGBA{
		R: uint8(float32(c1.R)*inv + float32(c2.R)*t),
		G: uint8(float32(c1.G)*inv + float32(c2.G)*t),
		B: uint8(float32(c1.B)*inv + float32(c2.B)*t),
		A: uint8(float32(c1.A)*inv + float32(c2.A)*t),
	}
}

// Theme color definitions for Apple macOS native dark palette.
var (
	// macOS Window & Surface Materials
	ColorBg         = HexColor("#161618") // macOS Dark Slate Window Background
	ColorSurface    = HexColor("#222226") // Elevated card / panel material
	ColorSurfaceSub = HexColor("#1A1A1D") // Grouped inset background
	ColorSurfaceAct = HexColor("#2F2F36") // Active control / hover
	ColorBorder     = HexColor("#34343A") // 1px subtle hairline border
	ColorBorderSub  = HexColor("#26262B") // Ultra subtle separator

	// macOS Window Traffic Lights
	ColorTrafficClose    = HexColor("#FF5F56") // Red traffic light
	ColorTrafficMinimize = HexColor("#FFBD2E") // Yellow traffic light
	ColorTrafficZoom     = HexColor("#27C93F") // Green traffic light
	ColorTrafficBorder   = HexColor("#000000") // Border ring around lights

	// macOS Typography Hierarchy
	ColorTextLight   = HexColor("#FFFFFF") // Primary text (pure crisp white)
	ColorTextMuted   = HexColor("#8E8E93") // SF Gray secondary label
	ColorTextDim     = HexColor("#48484A") // Untyped pending text / tertiary
	ColorTextCorrect = HexColor("#30D158") // Successfully typed rune (Apple System Green)
	ColorTextError   = HexColor("#FF453A") // Wrong rune (Apple System Red)
	ColorTextWarn    = HexColor("#FF9F0A") // Warning / target indicator (Apple System Orange)

	// Apple System Accents
	ColorCaret       = HexColor("#0A84FF") // Apple System Blue Caret
	ColorAccent      = HexColor("#0A84FF") // Apple System Blue
	ColorAccentGreen = HexColor("#30D158") // Apple System Green
	ColorHighlight   = HexColor("#64D2FF") // Apple Cyan

	// Apple Magic Keyboard styling
	ColorKeyBg      = HexColor("#242428") // Magic Keyboard keycap surface
	ColorKeyBorder  = HexColor("#333338") // Keycap perimeter hairline
	ColorKeyText    = HexColor("#E5E5EA") // SF Mono key symbol
	ColorKeyFocus   = HexColor("#0A84FF") // Active target key highlight (Apple Blue)
	ColorKeyPressed = HexColor("#3A3A42") // Pressed keycap state

	// Finger Zone indicators (Apple Pastel System Colors)
	FingerZoneColors = []color.RGBA{
		HexColor("#FF375F"), // Zone 0: Left Pinky (Apple System Pink)
		HexColor("#FF9F0A"), // Zone 1: Left Ring (Apple System Orange)
		HexColor("#FFD60A"), // Zone 2: Left Middle (Apple System Yellow)
		HexColor("#30D158"), // Zone 3: Left Index (Apple System Green)
		HexColor("#8E8E93"), // Zone 4: Thumbs (Apple System Gray)
		HexColor("#40C8E0"), // Zone 5: Right Index (Apple System Cyan)
		HexColor("#0A84FF"), // Zone 6: Right Middle (Apple System Blue)
		HexColor("#5E5CE6"), // Zone 7: Right Ring (Apple System Indigo)
		HexColor("#BF5AF2"), // Zone 8: Right Pinky (Apple System Purple)
	}

	FingerZoneNames = []string{
		"Left Pinky",
		"Left Ring",
		"Left Middle",
		"Left Index",
		"Thumbs (Space)",
		"Right Index",
		"Right Middle",
		"Right Ring",
		"Right Pinky",
	}
)
