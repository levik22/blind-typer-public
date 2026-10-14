package ui

import (
	"image/color"
)

// HexColor creates a color.RGBA from hex string like "#0F172A" or "0F172A".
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

// Theme color definitions for dark blue-graphite palette.
var (
	// Background and surface
	ColorBg         = HexColor("#0F172A") // Deep slate/blue background
	ColorSurface    = HexColor("#1E293B") // Surface / Cards
	ColorSurfaceSub = HexColor("#162032") // Secondary surface
	ColorSurfaceAct = HexColor("#334155") // Active surface / hover
	ColorBorder     = HexColor("#334155") // Subtle border
	ColorBorderSub  = HexColor("#233147") // Very subtle border

	// Text colors
	ColorTextLight   = HexColor("#F8FAFC") // Bright text / Headings
	ColorTextMuted   = HexColor("#64748B") // Secondary text / Labels
	ColorTextDim     = HexColor("#475569") // Untyped pending text
	ColorTextCorrect = HexColor("#38BDF8") // Successfully typed rune (Sky 400)
	ColorTextError   = HexColor("#F43F5E") // Wrong rune (Rose 500)
	ColorTextWarn    = HexColor("#FBBF24") // Warning / target indicator

	// Accents
	ColorCaret       = HexColor("#60A5FA") // Glowing caret cursor (Blue 400)
	ColorAccent      = HexColor("#38BDF8") // Sky accent
	ColorAccentGreen = HexColor("#34D399") // Emerald progress / completed
	ColorHighlight   = HexColor("#22D3EE") // High score / Flash

	// Keyboard keys
	ColorKeyBg        = HexColor("#1E293B")
	ColorKeyBorder    = HexColor("#334155")
	ColorKeyText      = HexColor("#94A3B8")
	ColorKeyFocus     = HexColor("#38BDF8") // Key for next required character
	ColorKeyPressed   = HexColor("#60A5FA") // Active pressed key

	// Finger Zone indicators (Left pinky -> Thumbs -> Right pinky)
	FingerZoneColors = []color.RGBA{
		HexColor("#F43F5E"), // Zone 0: Left Pinky (Rose)
		HexColor("#FB923C"), // Zone 1: Left Ring (Orange)
		HexColor("#FACC15"), // Zone 2: Left Middle (Yellow)
		HexColor("#4ADE80"), // Zone 3: Left Index (Green)
		HexColor("#94A3B8"), // Zone 4: Thumbs (Slate)
		HexColor("#2DD4BF"), // Zone 5: Right Index (Teal)
		HexColor("#38BDF8"), // Zone 6: Right Middle (Sky)
		HexColor("#818CF8"), // Zone 7: Right Ring (Indigo)
		HexColor("#C084FC"), // Zone 8: Right Pinky (Purple)
	}
)
