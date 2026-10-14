package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

// Helper for clamping
func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// Distance from point to rounded rectangle
func distRoundedRect(x, y, rx, ry, rw, rh, radius float64) float64 {
	cx := clamp(x, rx+radius, rx+rw-radius)
	cy := clamp(y, ry+radius, ry+rh-radius)
	dx := x - cx
	dy := y - cy
	return math.Sqrt(dx*dx+dy*dy) - radius
}

func main() {
	const S = 1024
	img := image.NewRGBA(image.Rect(0, 0, S, S))

	// Clear with transparent
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Transparent}, image.Point{}, draw.Src)

	// Squircle parameters (macOS standard: ~824x824 centered, corner radius ~185)
	const boxX = 100.0
	const boxY = 100.0
	const boxW = 824.0
	const boxH = 824.0
	const radius = 185.0

	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			fx := float64(x) + 0.5
			fy := float64(y) + 0.5

			// 1. Drop shadow
			dShadow := distRoundedRect(fx, fy-24.0, boxX, boxY, boxW, boxH, radius)
			var shadowAlpha float64
			if dShadow <= 0 {
				shadowAlpha = 0.45
			} else if dShadow < 40.0 {
				shadowAlpha = 0.45 * (1.0 - dShadow/40.0)
			}

			// 2. Main Squircle Body
			dMain := distRoundedRect(fx, fy, boxX, boxY, boxW, boxH, radius)
			if dMain <= 0.0 {
				// Gradient inside squircle from top (#1E293B) to bottom (#090D16)
				t := (fy - boxY) / boxH
				r := 0x1E*(1.0-t) + 0x09*t
				g := 0x29*(1.0-t) + 0x0D*t
				b := 0x3B*(1.0-t) + 0x16*t

				// Subtle rim highlight near top edge
				if fy < boxY+80.0 && dMain > -6.0 {
					r += 40
					g += 60
					b += 80
				}

				img.SetRGBA(x, y, color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
			} else if dMain < 1.5 {
				// Anti-aliased boundary
				aa := 1.0 - (dMain / 1.5)
				t := (fy - boxY) / boxH
				r := 0x1E*(1.0-t) + 0x09*t
				g := 0x29*(1.0-t) + 0x0D*t
				b := 0x3B*(1.0-t) + 0x16*t
				img.SetRGBA(x, y, color.RGBA{R: uint8(r * aa), G: uint8(g * aa), B: uint8(b * aa), A: uint8(255 * aa)})
			} else if shadowAlpha > 0 {
				// Soft shadow outside squircle
				img.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: uint8(shadowAlpha * 255)})
			}
		}
	}

	// Draw 3x3 sleek mechanical keyboard keys with a glowing accent Spacebar at bottom
	drawKey := func(kx, ky, kw, kh, kr float64, isAccent bool) {
		for y := int(ky - 10); y < int(ky+kh+20); y++ {
			for x := int(kx - 10); x < int(kx+kw+10); x++ {
				if x < 0 || x >= S || y < 0 || y >= S {
					continue
				}
				fx := float64(x) + 0.5
				fy := float64(y) + 0.5

				// Key drop shadow
				dShadow := distRoundedRect(fx, fy-8, kx, ky, kw, kh, kr)
				if dShadow <= 0 {
					orig := img.RGBAAt(x, y)
					// darken background for shadow
					img.SetRGBA(x, y, color.RGBA{
						R: uint8(float64(orig.R) * 0.7),
						G: uint8(float64(orig.G) * 0.7),
						B: uint8(float64(orig.B) * 0.7),
						A: 255,
					})
				}

				// Key body
				dKey := distRoundedRect(fx, fy, kx, ky, kw, kh, kr)
				if dKey <= 0 {
					if isAccent {
						// Glowing cyan key (#38BDF8 -> #0284C7)
						t := (fy - ky) / kh
						r := 0x38*(1.0-t) + 0x02*t
						g := 0xBD*(1.0-t) + 0x84*t
						b := 0xF8*(1.0-t) + 0xC7*t
						img.SetRGBA(x, y, color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
					} else {
						// Dark slate elevated keycap (#334155 -> #1E293B)
						t := (fy - ky) / kh
						r := 0x33*(1.0-t) + 0x1E*t
						g := 0x41*(1.0-t) + 0x29*t
						b := 0x55*(1.0-t) + 0x3B*t
						img.SetRGBA(x, y, color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
					}
				} else if dKey < 1.2 {
					// AA
					aa := 1.0 - (dKey / 1.2)
					orig := img.RGBAAt(x, y)
					var target color.RGBA
					if isAccent {
						target = color.RGBA{0x38, 0xBD, 0xF8, 255}
					} else {
						target = color.RGBA{0x33, 0x41, 0x55, 255}
					}
					inv := 1.0 - aa
					img.SetRGBA(x, y, color.RGBA{
						R: uint8(float64(target.R)*aa + float64(orig.R)*inv),
						G: uint8(float64(target.G)*aa + float64(orig.G)*inv),
						B: uint8(float64(target.B)*aa + float64(orig.B)*inv),
						A: 255,
					})
				}
			}
		}
	}

	// Keyboard layout on icon:
	// Row 1 (3 keys)
	const keySize = 130.0
	const gap = 24.0
	startX := (S - (3*keySize + 2*gap)) / 2
	startY := 280.0

	// Draw row 1: Q, W, E
	for c := 0; c < 3; c++ {
		kx := startX + float64(c)*(keySize+gap)
		drawKey(kx, startY, keySize, keySize, 28, false)
	}

	// Row 2: A, S, D (Middle key 'S' has the tactile homing bar/dot!)
	for c := 0; c < 3; c++ {
		kx := startX + float64(c)*(keySize+gap)
		ky := startY + keySize + gap
		drawKey(kx, ky, keySize, keySize, 28, c == 1) // center key 'S' is cyan accent!
	}

	// Row 3: Spacebar (Wide glowing bar representing touch typing speed!)
	spaceW := 3*keySize + 2*gap
	spaceH := 78.0
	spaceY := startY + 2*(keySize+gap) + 12
	drawKey(startX, spaceY, spaceW, spaceH, 24, false)

	// Glowing cursor bar / caret on spacebar or center key
	// Draw tactile dot on center key
	cx := startX + 1.0*(keySize+gap) + keySize/2.0
	cy := startY + keySize + gap + keySize/2.0
	for y := int(cy - 20); y <= int(cy+20); y++ {
		for x := int(cx - 20); x <= int(cx+20); x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= 12.0 {
				img.SetRGBA(x, y, color.RGBA{0xFF, 0xFF, 0xFF, 255})
			}
		}
	}

	// Glowing pulse line across spacebar
	for x := int(startX + 80); x < int(startX+spaceW-80); x++ {
		for y := int(spaceY + spaceH/2 - 3); y <= int(spaceY+spaceH/2+3); y++ {
			img.SetRGBA(x, y, color.RGBA{0x60, 0xA5, 0xFA, 230})
		}
	}

	out, err := os.Create("icon_1024.png")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	if err := png.Encode(out, img); err != nil {
		panic(err)
	}
}
