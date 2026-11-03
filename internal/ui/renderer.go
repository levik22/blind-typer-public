package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gomono"

	"blindtyper/internal/state"
)

// ClickableRegion represents an interactive UI button.
type ClickableRegion struct {
	ID     string
	X      float32
	Y      float32
	Width  float32
	Height float32
	Action func()
}

// Precomputed 9-slice GPU textures and vertex indices for high performance
var (
	solidRoundedRectTex  *ebiten.Image
	strokeRoundedRectTex *ebiten.Image
	nineSliceIndices     []uint16
)

const (
	nineSliceSize   = 64
	nineSliceRadius = 16
)

func initNineSlice() {
	if solidRoundedRectTex != nil {
		return
	}

	// 1. Precompute static indices for 3x3 grid (18 triangles, 54 indices)
	nineSliceIndices = make([]uint16, 0, 54)
	for row := uint16(0); row < 3; row++ {
		for col := uint16(0); col < 3; col++ {
			tl := row*4 + col
			tr := row*4 + col + 1
			bl := (row+1)*4 + col
			br := (row+1)*4 + col + 1
			nineSliceIndices = append(nineSliceIndices, tl, tr, bl, tr, br, bl)
		}
	}

	// 2. Pre-render solid rounded rect texture (64x64, radius 16)
	solidRoundedRectTex = ebiten.NewImage(nineSliceSize, nineSliceSize)
	var pSolid vector.Path
	pSolid.MoveTo(nineSliceRadius, 0)
	pSolid.ArcTo(nineSliceSize, 0, nineSliceSize, nineSliceSize, nineSliceRadius)
	pSolid.ArcTo(nineSliceSize, nineSliceSize, 0, nineSliceSize, nineSliceRadius)
	pSolid.ArcTo(0, nineSliceSize, 0, 0, nineSliceRadius)
	pSolid.ArcTo(0, 0, nineSliceSize, 0, nineSliceRadius)
	pSolid.Close()

	var opSolid vector.DrawPathOptions
	opSolid.AntiAlias = true
	opSolid.ColorScale.ScaleWithColor(color.White)
	vector.FillPath(solidRoundedRectTex, &pSolid, &vector.FillOptions{}, &opSolid)

	// 3. Pre-render stroked rounded rect texture (64x64, radius 16, stroke 2)
	strokeRoundedRectTex = ebiten.NewImage(nineSliceSize, nineSliceSize)
	var pStroke vector.Path
	pStroke.MoveTo(nineSliceRadius, 0)
	pStroke.ArcTo(nineSliceSize, 0, nineSliceSize, nineSliceSize, nineSliceRadius)
	pStroke.ArcTo(nineSliceSize, nineSliceSize, 0, nineSliceSize, nineSliceRadius)
	pStroke.ArcTo(0, nineSliceSize, 0, 0, nineSliceRadius)
	pStroke.ArcTo(0, 0, nineSliceSize, 0, nineSliceRadius)
	pStroke.Close()

	var opStroke vector.DrawPathOptions
	opStroke.AntiAlias = true
	opStroke.ColorScale.ScaleWithColor(color.White)
	vector.StrokePath(strokeRoundedRectTex, &pStroke, &vector.StrokeOptions{Width: 2}, &opStroke)
}

// loadAppleOrFallbackFonts loads Apple native San Francisco fonts or falls back to GoMono.
func loadAppleOrFallbackFonts() (*text.GoTextFaceSource, *text.GoTextFaceSource, error) {
	var srcUI *text.GoTextFaceSource
	for _, path := range []string{"/System/Library/Fonts/SFNS.ttf", "/System/Library/Fonts/SFCompact.ttf", "/System/Library/Fonts/HelveticaNeue.ttc"} {
		if data, err := os.ReadFile(path); err == nil {
			if s, err := text.NewGoTextFaceSource(bytes.NewReader(data)); err == nil {
				srcUI = s
				break
			}
		}
	}

	var srcMono *text.GoTextFaceSource
	for _, path := range []string{"/System/Library/Fonts/SFNSMono.ttf", "/System/Library/Fonts/Menlo.ttc"} {
		if data, err := os.ReadFile(path); err == nil {
			if s, err := text.NewGoTextFaceSource(bytes.NewReader(data)); err == nil {
				srcMono = s
				break
			}
		}
	}

	if srcUI == nil || srcMono == nil {
		fallback, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
		if err != nil {
			return nil, nil, err
		}
		if srcUI == nil {
			srcUI = fallback
		}
		if srcMono == nil {
			srcMono = fallback
		}
	}

	return srcUI, srcMono, nil
}

type UIRenderer struct {
	FaceSourceUI   *text.GoTextFaceSource
	FaceSourceMono *text.GoTextFaceSource
	Scale          float32

	// Dynamic text faces scaled for Retina / HiDPI
	FaceTitle  *text.GoTextFace // ~18pt base (UI - San Francisco)
	FaceMain   *text.GoTextFace // ~24pt base (Typing text - SF Mono)
	FaceStats  *text.GoTextFace // ~17pt base (UI - San Francisco)
	FaceButton *text.GoTextFace // ~13pt base (UI - San Francisco)
	FaceKey    *text.GoTextFace // ~13pt base (Keys - SF Mono)
	FaceSmall  *text.GoTextFace // ~11pt base (UI - San Francisco)
	FaceHero   *text.GoTextFace // ~38pt base (Results modal)

	// Virtual Keyboard offscreen GPU cache
	cachedKeyboard        *ebiten.Image
	cachedKeyboardLang    string
	cachedKeyboardMode    string
	cachedKeyboardLetters string
	cachedKeyboardScale   float32
	cachedKeyboardW       float32

	// Clickable UI regions
	Clickables []ClickableRegion
}

func NewUIRenderer() (*UIRenderer, error) {
	srcUI, srcMono, err := loadAppleOrFallbackFonts()
	if err != nil {
		return nil, fmt.Errorf("failed to load fonts: %w", err)
	}

	ren := &UIRenderer{
		FaceSourceUI:   srcUI,
		FaceSourceMono: srcMono,
		Clickables:     make([]ClickableRegion, 0, 64),
	}
	ren.SetScale(1.0)
	return ren, nil
}

// SetScale updates the rendering scale factor for HiDPI/Retina crispness.
func (r *UIRenderer) SetScale(scale float32) {
	if scale <= 0 {
		scale = 1.0
	}
	if r.Scale == scale && r.FaceTitle != nil {
		return
	}
	r.Scale = scale
	uiSrc := r.FaceSourceUI
	monoSrc := r.FaceSourceMono

	r.FaceTitle = &text.GoTextFace{Source: uiSrc, Size: 18 * float64(scale)}
	r.FaceMain = &text.GoTextFace{Source: monoSrc, Size: 24 * float64(scale)}
	r.FaceStats = &text.GoTextFace{Source: uiSrc, Size: 17 * float64(scale)}
	r.FaceButton = &text.GoTextFace{Source: uiSrc, Size: 13 * float64(scale)}
	r.FaceKey = &text.GoTextFace{Source: monoSrc, Size: 13 * float64(scale)}
	r.FaceSmall = &text.GoTextFace{Source: uiSrc, Size: 11 * float64(scale)}
	r.FaceHero = &text.GoTextFace{Source: uiSrc, Size: 38 * float64(scale)}

	// Invalidate keyboard cache when scale changes
	r.cachedKeyboard = nil
}

// S scales a base coordinate or size by the current Retina scale factor.
func (r *UIRenderer) S(val float32) float32 {
	return val * r.Scale
}

// DrawRoundedRect renders a filled anti-aliased rounded rectangle with zero CPU bezier math.
func DrawRoundedRect(dst *ebiten.Image, x, y, w, h, radius float32, clr color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if radius <= 0 {
		vector.DrawFilledRect(dst, x, y, w, h, clr, true)
		return
	}
	initNineSlice()

	if radius > w/2 {
		radius = w / 2
	}
	if radius > h/2 {
		radius = h / 2
	}

	cr, cg, cb, ca := clr.RGBA()
	rf := float32(cr) / 65535.0
	gf := float32(cg) / 65535.0
	bf := float32(cb) / 65535.0
	af := float32(ca) / 65535.0

	xs := [4]float32{x, x + radius, x + w - radius, x + w}
	ys := [4]float32{y, y + radius, y + h - radius, y + h}
	us := [4]float32{0, nineSliceRadius, nineSliceSize - nineSliceRadius, nineSliceSize}
	vs := [4]float32{0, nineSliceRadius, nineSliceSize - nineSliceRadius, nineSliceSize}

	var vertices [16]ebiten.Vertex
	idx := 0
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			vertices[idx] = ebiten.Vertex{
				DstX:   xs[col],
				DstY:   ys[row],
				SrcX:   us[col],
				SrcY:   vs[row],
				ColorR: rf,
				ColorG: gf,
				ColorB: bf,
				ColorA: af,
			}
			idx++
		}
	}

	var op ebiten.DrawTrianglesOptions
	dst.DrawTriangles(vertices[:], nineSliceIndices, solidRoundedRectTex, &op)
}

// StrokeRoundedRect renders an anti-aliased stroked rounded rectangle with zero CPU bezier math.
func StrokeRoundedRect(dst *ebiten.Image, x, y, w, h, radius, strokeWidth float32, clr color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if radius <= 0 {
		vector.StrokeRect(dst, x, y, w, h, strokeWidth, clr, true)
		return
	}
	initNineSlice()

	if radius > w/2 {
		radius = w / 2
	}
	if radius > h/2 {
		radius = h / 2
	}

	cr, cg, cb, ca := clr.RGBA()
	rf := float32(cr) / 65535.0
	gf := float32(cg) / 65535.0
	bf := float32(cb) / 65535.0
	af := float32(ca) / 65535.0

	xs := [4]float32{x, x + radius, x + w - radius, x + w}
	ys := [4]float32{y, y + radius, y + h - radius, y + h}
	us := [4]float32{0, nineSliceRadius, nineSliceSize - nineSliceRadius, nineSliceSize}
	vs := [4]float32{0, nineSliceRadius, nineSliceSize - nineSliceRadius, nineSliceSize}

	var vertices [16]ebiten.Vertex
	idx := 0
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			vertices[idx] = ebiten.Vertex{
				DstX:   xs[col],
				DstY:   ys[row],
				SrcX:   us[col],
				SrcY:   vs[row],
				ColorR: rf,
				ColorG: gf,
				ColorB: bf,
				ColorA: af,
			}
			idx++
		}
	}

	var op ebiten.DrawTrianglesOptions
	dst.DrawTriangles(vertices[:], nineSliceIndices, strokeRoundedRectTex, &op)
}

// DrawText helper with color and coordinates.
func DrawText(dst *ebiten.Image, str string, face text.Face, x, y float32, clr color.Color) {
	if str == "" {
		return
	}
	var op text.DrawOptions
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, str, face, &op)
}

// MeasureText returns width and height for a string with given face.
func MeasureText(str string, face text.Face) (float32, float32) {
	w, h := text.Measure(str, face, 0)
	return float32(w), float32(h)
}

// RegisterClickable saves a region for hit testing.
func (r *UIRenderer) RegisterClickable(id string, x, y, w, h float32, action func()) {
	r.Clickables = append(r.Clickables, ClickableRegion{
		ID:     id,
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
		Action: action,
	})
}

// HandleClick tests if (mouseX, mouseY) clicks any registered button.
func (r *UIRenderer) HandleClick(mouseX, mouseY int) bool {
	mx, my := float32(mouseX), float32(mouseY)
	for i := len(r.Clickables) - 1; i >= 0; i-- {
		b := r.Clickables[i]
		if mx >= b.X && mx <= b.X+b.Width && my >= b.Y && my <= b.Y+b.Height {
			if b.Action != nil {
				b.Action()
				return true
			}
		}
	}
	return false
}

// Render draws the complete application interface.
func (r *UIRenderer) Render(screen *ebiten.Image, s *state.AppState, screenW, screenH int) {
	r.Clickables = r.Clickables[:0] // Reset clickable regions for new frame

	wF := float32(screenW)
	hF := float32(screenH)

	// Automatically calculate scale factor (e.g. 2.0 on 2560x1600 Retina)
	targetScale := wF / 1280.0
	if targetScale < 1.0 {
		targetScale = 1.0
	}
	r.SetScale(targetScale)

	// 1. Background (macOS native dark slate)
	vector.DrawFilledRect(screen, 0, 0, wF, hF, ColorBg, false)

	// 2. Top Bar
	r.renderTopBar(screen, s, wF)

	// 3. Trainer Progress Bars or Test SubMode Bar
	textTopY := r.S(148)
	if s.Mode == state.ModeTrainer {
		r.renderTrainerProgress(screen, s, wF, r.S(88))
	} else {
		r.renderTestSubModeBar(screen, s, wF, r.S(88))
	}

	// 4. Central Text Display with LERP Caret (no shake)
	textHeight := r.S(185)
	r.renderTextArea(screen, s, wF, textTopY, textHeight)

	// 5. Virtual Keyboard & Hand/Finger Guidance
	kbTopY := textTopY + textHeight + r.S(20)
	r.renderVirtualKeyboard(screen, s, wF, kbTopY)

	// 6. Overlays
	if s.IsCompleted {
		r.renderResultsModal(screen, s, wF, hF)
	}

	if s.IsStatsOpen {
		r.renderStatsModal(screen, s, wF, hF)
	}

	if s.UnlockBannerTimer > 0 {
		r.renderUnlockBanner(screen, s, wF)
	}
}

// renderTopBar renders header title, segmented controls, and live metrics (with live FPS).
func (r *UIRenderer) renderTopBar(dst *ebiten.Image, s *state.AppState, screenW float32) {
	barY := r.S(18)

	// App Title / Logo (Clean native title, no redundant OS traffic light buttons)
	DrawRoundedRect(dst, r.S(32), barY+r.S(6), r.S(8), r.S(24), r.S(3), ColorAccent)
	DrawText(dst, "BLIND TYPER", r.FaceTitle, r.S(48), barY+r.S(8), ColorTextLight)

	// Mode Switcher (macOS Segmented Control style)
	modeX := r.S(210)
	modeW := r.S(224)
	DrawRoundedRect(dst, modeX, barY+r.S(4), modeW, r.S(36), r.S(8), ColorSurfaceSub)
	StrokeRoundedRect(dst, modeX, barY+r.S(4), modeW, r.S(36), r.S(8), 1, ColorBorderSub)

	isTrainer := (s.Mode == state.ModeTrainer)
	trainerBg := color.RGBA{0, 0, 0, 0}
	trainerTxt := ColorTextMuted
	if isTrainer {
		trainerBg = ColorSurfaceAct
		trainerTxt = ColorTextLight
	}
	DrawRoundedRect(dst, modeX+r.S(3), barY+r.S(7), r.S(106), r.S(30), r.S(6), trainerBg)
	DrawText(dst, "Trainer", r.FaceButton, modeX+r.S(30), barY+r.S(14), trainerTxt)
	r.RegisterClickable("btn_mode_trainer", modeX+r.S(3), barY+r.S(7), r.S(106), r.S(30), func() {
		s.SwitchMode(state.ModeTrainer)
	})

	isTest := (s.Mode == state.ModeTest)
	testBg := color.RGBA{0, 0, 0, 0}
	testTxt := ColorTextMuted
	if isTest {
		testBg = ColorSurfaceAct
		testTxt = ColorTextLight
	}
	DrawRoundedRect(dst, modeX+r.S(115), barY+r.S(7), r.S(106), r.S(30), r.S(6), testBg)
	DrawText(dst, "Speed Test", r.FaceButton, modeX+r.S(126), barY+r.S(14), testTxt)
	r.RegisterClickable("btn_mode_test", modeX+r.S(115), barY+r.S(7), r.S(106), r.S(30), func() {
		s.SwitchMode(state.ModeTest)
	})

	// Language Switcher (EN | RU)
	langX := modeX + modeW + r.S(14)
	langW := r.S(120)
	DrawRoundedRect(dst, langX, barY+r.S(4), langW, r.S(36), r.S(8), ColorSurfaceSub)
	StrokeRoundedRect(dst, langX, barY+r.S(4), langW, r.S(36), r.S(8), 1, ColorBorderSub)

	isEN := (s.Language == state.LangEN)
	enBg := color.RGBA{0, 0, 0, 0}
	enTxt := ColorTextMuted
	if isEN {
		enBg = ColorSurfaceAct
		enTxt = ColorTextLight
	}
	DrawRoundedRect(dst, langX+r.S(3), barY+r.S(7), r.S(54), r.S(30), r.S(6), enBg)
	DrawText(dst, "EN", r.FaceButton, langX+r.S(20), barY+r.S(14), enTxt)
	r.RegisterClickable("btn_lang_en", langX+r.S(3), barY+r.S(7), r.S(54), r.S(30), func() {
		s.SwitchLanguage(state.LangEN)
	})

	ruBg := color.RGBA{0, 0, 0, 0}
	ruTxt := ColorTextMuted
	if !isEN {
		ruBg = ColorSurfaceAct
		ruTxt = ColorTextLight
	}
	DrawRoundedRect(dst, langX+r.S(63), barY+r.S(7), r.S(54), r.S(30), r.S(6), ruBg)
	DrawText(dst, "RU", r.FaceButton, langX+r.S(80), barY+r.S(14), ruTxt)
	r.RegisterClickable("btn_lang_ru", langX+r.S(63), barY+r.S(7), r.S(54), r.S(30), func() {
		s.SwitchLanguage(state.LangRU)
	})

	// Statistics Button [ Stats (F3) ]
	statsBtnX := langX + langW + r.S(14)
	statsBtnW := r.S(110)
	statsBtnBg := ColorSurfaceSub
	statsBtnTxt := ColorTextMuted
	if s.IsStatsOpen {
		statsBtnBg = ColorSurfaceAct
		statsBtnTxt = ColorAccent
	}
	DrawRoundedRect(dst, statsBtnX, barY+r.S(4), statsBtnW, r.S(36), r.S(8), statsBtnBg)
	StrokeRoundedRect(dst, statsBtnX, barY+r.S(4), statsBtnW, r.S(36), r.S(8), 1, ColorBorderSub)
	DrawText(dst, "Stats (F3)", r.FaceButton, statsBtnX+r.S(20), barY+r.S(14), statsBtnTxt)
	r.RegisterClickable("btn_open_stats", statsBtnX, barY+r.S(4), statsBtnW, r.S(36), func() {
		s.ToggleStats()
	})

	// Live Metrics Pill on Right (FPS, WPM, ACC)
	statsW := r.S(370)
	statsX := screenW - statsW - r.S(32)
	DrawRoundedRect(dst, statsX, barY+r.S(4), statsW, r.S(36), r.S(8), ColorSurfaceSub)
	StrokeRoundedRect(dst, statsX, barY+r.S(4), statsW, r.S(36), r.S(8), 1, ColorBorderSub)

	fpsText := fmt.Sprintf("%.0f FPS", ebiten.ActualFPS())
	wpmText := fmt.Sprintf("%.1f WPM", s.LiveWPM)
	accText := fmt.Sprintf("%.0f%% ACC", s.LiveAccuracy)
	DrawText(dst, fpsText, r.FaceButton, statsX+r.S(14), barY+r.S(14), ColorAccentGreen)
	DrawText(dst, wpmText, r.FaceButton, statsX+r.S(96), barY+r.S(14), ColorAccent)
	DrawText(dst, accText, r.FaceButton, statsX+r.S(196), barY+r.S(14), ColorTextLight)

	// Reset button
	restartX := statsX + statsW - r.S(68)
	DrawRoundedRect(dst, restartX, barY+r.S(7), r.S(58), r.S(30), r.S(6), ColorSurfaceAct)
	DrawText(dst, "Reset", r.FaceSmall, restartX+r.S(12), barY+r.S(15), ColorTextMuted)
	r.RegisterClickable("btn_reset", restartX, barY+r.S(7), r.S(58), r.S(30), func() {
		s.ResetSession()
	})
}

// renderTrainerProgress renders Keybr-like letter mastery progress row and Target WPM controls.
func (r *UIRenderer) renderTrainerProgress(dst *ebiten.Image, s *state.AppState, screenW, topY float32) {
	barW := screenW - r.S(64)
	DrawRoundedRect(dst, r.S(32), topY, barW, r.S(44), r.S(8), ColorSurfaceSub)
	StrokeRoundedRect(dst, r.S(32), topY, barW, r.S(44), r.S(8), 1, ColorBorderSub)

	// Target WPM Controls: "TARGET: [-] 35 WPM [+]"
	targetLabelX := r.S(48)
	DrawText(dst, "TARGET:", r.FaceSmall, targetLabelX, topY+r.S(15), ColorTextMuted)

	btnMinusX := targetLabelX + r.S(58)
	DrawRoundedRect(dst, btnMinusX, topY+r.S(8), r.S(26), r.S(28), r.S(6), ColorSurface)
	StrokeRoundedRect(dst, btnMinusX, topY+r.S(8), r.S(26), r.S(28), r.S(6), 1, ColorBorder)
	DrawText(dst, "-", r.FaceButton, btnMinusX+r.S(9), topY+r.S(13), ColorTextLight)
	r.RegisterClickable("btn_target_minus", btnMinusX, topY+r.S(8), r.S(26), r.S(28), func() {
		s.AdjustTargetWPM(-5)
	})

	wpmStr := fmt.Sprintf("%.0f WPM", s.Config.TargetWPM)
	DrawText(dst, wpmStr, r.FaceButton, btnMinusX+r.S(34), topY+r.S(13), ColorAccent)

	btnPlusX := btnMinusX + r.S(106)
	DrawRoundedRect(dst, btnPlusX, topY+r.S(8), r.S(26), r.S(28), r.S(6), ColorSurface)
	StrokeRoundedRect(dst, btnPlusX, topY+r.S(8), r.S(26), r.S(28), r.S(6), 1, ColorBorder)
	DrawText(dst, "+", r.FaceButton, btnPlusX+r.S(8), topY+r.S(13), ColorTextLight)
	r.RegisterClickable("btn_target_plus", btnPlusX, topY+r.S(8), r.S(26), r.S(28), func() {
		s.AdjustTargetWPM(+5)
	})

	// Vertical separator
	sepX := btnPlusX + r.S(42)
	vector.StrokeLine(dst, sepX, topY+r.S(8), sepX, topY+r.S(36), 1, ColorBorderSub, false)

	// Whole alphabet shortcut; individual letters are selected on the keyboard.
	allX := screenW - r.S(154)
	DrawRoundedRect(dst, allX, topY+r.S(8), r.S(106), r.S(28), r.S(6), ColorSurface)
	StrokeRoundedRect(dst, allX, topY+r.S(8), r.S(106), r.S(28), r.S(6), 1, ColorBorder)
	DrawText(dst, "All letters", r.FaceButton, allX+r.S(18), topY+r.S(13), ColorAccent)
	if !s.IsStatsOpen {
		r.RegisterClickable("btn_all_letters", allX, topY+r.S(8), r.S(106), r.S(28), func() {
			s.SelectAllTrainerLetters()
		})
	}

	// Letter Mastery Badges with live mini progress bars
	badgesStartX := sepX + r.S(16)
	stats := s.Trainer.GetStatsCopy()

	badgeSpacing := r.S(44)
	for i, st := range stats {
		bx := badgesStartX + float32(i)*badgeSpacing
		if bx+r.S(40) > allX-r.S(12) {
			break
		}

		// Progress ratio towards target WPM
		ratio := float32(st.CurrentWPM / s.Config.TargetWPM)
		if ratio > 1.0 {
			ratio = 1.0
		}
		if ratio < 0.0 {
			ratio = 0.0
		}

		// Color based on mastery (Green = Mastered, Orange/Yellow = Problematic/In progress, Dim = Needs samples)
		statusClr := ColorTextDim
		if len(st.Samples) >= 5 {
			if st.IsMastered(s.Config.TargetWPM) {
				statusClr = ColorAccentGreen // Mastered!
			} else {
				statusClr = ColorTextWarn // In progress / problematic
			}
		}

		// Badge background
		isFocus := (st.Rune == s.Trainer.FocusRune)
		badgeBg := ColorSurface
		if isFocus {
			badgeBg = ColorSurfaceAct
		}
		DrawRoundedRect(dst, bx, topY+r.S(6), r.S(36), r.S(32), r.S(6), badgeBg)
		if isFocus {
			StrokeRoundedRect(dst, bx, topY+r.S(6), r.S(36), r.S(32), r.S(6), 1.5, ColorAccent)
		} else {
			StrokeRoundedRect(dst, bx, topY+r.S(6), r.S(36), r.S(32), r.S(6), 1, ColorBorder)
		}

		// Letter character (uppercase display)
		charStr := strings.ToUpper(string(st.Rune))
		DrawText(dst, charStr, r.FaceButton, bx+r.S(13), topY+r.S(9), ColorTextLight)

		// Mini progress bar under letter
		barWidth := r.S(26)
		fillWidth := barWidth * ratio
		DrawRoundedRect(dst, bx+r.S(5), topY+r.S(29), barWidth, r.S(3), r.S(1.5), ColorBorder)
		if fillWidth > 1 {
			DrawRoundedRect(dst, bx+r.S(5), topY+r.S(29), fillWidth, r.S(3), r.S(1.5), statusClr)
		}
	}
}

// renderTestSubModeBar renders Speed Test sub-modes (Time, Words) and Punctuation toggle.
func (r *UIRenderer) renderTestSubModeBar(dst *ebiten.Image, s *state.AppState, screenW, topY float32) {
	barW := screenW - r.S(64)
	DrawRoundedRect(dst, r.S(32), topY, barW, r.S(44), r.S(8), ColorSurfaceSub)
	StrokeRoundedRect(dst, r.S(32), topY, barW, r.S(44), r.S(8), 1, ColorBorderSub)

	curX := r.S(48)

	// Mode type toggle: TIME vs WORDS
	isTime := (s.TestSubMode == state.SubModeTime)
	timeW := r.S(60)
	timeBg := ColorSurface
	timeTxt := ColorTextMuted
	if isTime {
		timeBg = ColorSurfaceAct
		timeTxt = ColorAccent
	}
	DrawRoundedRect(dst, curX, topY+r.S(7), timeW, r.S(30), r.S(6), timeBg)
	DrawText(dst, "Time", r.FaceButton, curX+r.S(12), topY+r.S(13), timeTxt)
	r.RegisterClickable("btn_sub_time", curX, topY+r.S(7), timeW, r.S(30), func() {
		s.SetTestSubMode(state.SubModeTime)
	})

	curX += timeW + r.S(8)
	wordW := r.S(72)
	wordBg := ColorSurface
	wordTxt := ColorTextMuted
	if !isTime {
		wordBg = ColorSurfaceAct
		wordTxt = ColorAccent
	}
	DrawRoundedRect(dst, curX, topY+r.S(7), wordW, r.S(30), r.S(6), wordBg)
	DrawText(dst, "Words", r.FaceButton, curX+r.S(14), topY+r.S(13), wordTxt)
	r.RegisterClickable("btn_sub_words", curX, topY+r.S(7), wordW, r.S(30), func() {
		s.SetTestSubMode(state.SubModeWords)
	})

	curX += wordW + r.S(16)
	vector.StrokeLine(dst, curX, topY+r.S(10), curX, topY+r.S(34), 1, ColorBorderSub, false)
	curX += r.S(16)

	if isTime {
		options := []int{15, 30, 60}
		for _, opt := range options {
			optW := r.S(54)
			isSelected := (s.TimeLimit == opt)
			bg := ColorSurface
			txtClr := ColorTextMuted
			if isSelected {
				bg = ColorSurfaceAct
				txtClr = ColorAccent
			}
			DrawRoundedRect(dst, curX, topY+r.S(7), optW, r.S(30), r.S(6), bg)
			if isSelected {
				StrokeRoundedRect(dst, curX, topY+r.S(7), optW, r.S(30), r.S(6), 1, ColorAccent)
			}
			lbl := fmt.Sprintf("%ds", opt)
			DrawText(dst, lbl, r.FaceButton, curX+r.S(14), topY+r.S(13), txtClr)

			v := opt
			r.RegisterClickable(fmt.Sprintf("time_%d", v), curX, topY+r.S(7), optW, r.S(30), func() {
				s.SetTimeLimit(v)
			})
			curX += optW + r.S(8)
		}
	} else {
		options := []int{10, 25, 50, 100}
		for _, opt := range options {
			optW := r.S(54)
			isSelected := (s.WordLimit == opt)
			bg := ColorSurface
			txtClr := ColorTextMuted
			if isSelected {
				bg = ColorSurfaceAct
				txtClr = ColorAccent
			}
			DrawRoundedRect(dst, curX, topY+r.S(7), optW, r.S(30), r.S(6), bg)
			if isSelected {
				StrokeRoundedRect(dst, curX, topY+r.S(7), optW, r.S(30), r.S(6), 1, ColorAccent)
			}
			lbl := fmt.Sprintf("%d", opt)
			DrawText(dst, lbl, r.FaceButton, curX+r.S(18), topY+r.S(13), txtClr)

			v := opt
			r.RegisterClickable(fmt.Sprintf("word_%d", v), curX, topY+r.S(7), optW, r.S(30), func() {
				s.SetWordLimit(v)
			})
			curX += optW + r.S(8)
		}
	}

	curX += r.S(12)
	vector.StrokeLine(dst, curX, topY+r.S(10), curX, topY+r.S(34), 1, ColorBorderSub, false)
	curX += r.S(16)

	// Punctuation Toggle: [ Punctuation ]
	punctW := r.S(116)
	punctBg := ColorSurface
	punctTxt := ColorTextMuted
	if s.Punctuation {
		punctBg = ColorSurfaceAct
		punctTxt = ColorAccent
	}
	DrawRoundedRect(dst, curX, topY+r.S(7), punctW, r.S(30), r.S(6), punctBg)
	if s.Punctuation {
		StrokeRoundedRect(dst, curX, topY+r.S(7), punctW, r.S(30), r.S(6), 1, ColorAccent)
	}
	DrawText(dst, "Punctuation", r.FaceButton, curX+r.S(14), topY+r.S(13), punctTxt)
	r.RegisterClickable("btn_toggle_punct", curX, topY+r.S(7), punctW, r.S(30), func() {
		s.TogglePunctuation()
	})

	// Progress indicator on the right
	if s.IsStarted && !s.IsCompleted {
		if isTime {
			remaining := float64(s.TimeLimit) - s.ElapsedSec
			if remaining < 0 {
				remaining = 0
			}
			remStr := fmt.Sprintf("Time: %.1fs", remaining)
			DrawText(dst, remStr, r.FaceButton, screenW-r.S(170), topY+r.S(13), ColorAccent)
		} else {
			wordsDone := s.CursorIndex / 5
			remStr := fmt.Sprintf("%d / %d words", wordsDone, s.WordLimit)
			DrawText(dst, remStr, r.FaceButton, screenW-r.S(170), topY+r.S(13), ColorAccent)
		}
	}
}

// renderTextArea renders scrolling multi-line typing target text with animated LERP Caret and zero shake.
func (r *UIRenderer) renderTextArea(dst *ebiten.Image, s *state.AppState, screenW, topY, height float32) {
	boxW := screenW - r.S(64)
	boxX := r.S(32)

	// Elevated text panel
	DrawRoundedRect(dst, boxX, topY, boxW, height, r.S(10), ColorSurface)
	StrokeRoundedRect(dst, boxX, topY, boxW, height, r.S(10), 1, ColorBorder)

	charW, _ := MeasureText("A", r.FaceMain)
	lineH := r.S(38)
	// Zero shake - smooth and rock-steady
	startX := boxX + r.S(36)
	startY := topY + r.S(36)
	maxLineWidth := boxW - r.S(72)

	type FormattedRune struct {
		Rune  rune
		Index int
		X     float32
		Y     float32
	}

	lines := make([][]FormattedRune, 0, 5)
	curLine := make([]FormattedRune, 0, 60)
	curX := startX
	curY := startY

	targetLen := len(s.TargetRunes)
	wordStart := 0

	for i := 0; i <= targetLen; i++ {
		isEnd := (i == targetLen)
		isSpace := (!isEnd && s.TargetRunes[i] == ' ')

		if isEnd || isSpace {
			wordRunes := s.TargetRunes[wordStart:i]
			wordW := float32(len(wordRunes)) * charW

			if curX+wordW > startX+maxLineWidth && len(curLine) > 0 {
				lines = append(lines, curLine)
				curLine = make([]FormattedRune, 0, 60)
				curX = startX
				curY += lineH
			}

			for wIdx, rSym := range wordRunes {
				curLine = append(curLine, FormattedRune{
					Rune:  rSym,
					Index: wordStart + wIdx,
					X:     curX,
					Y:     curY,
				})
				curX += charW
			}

			if isSpace {
				curLine = append(curLine, FormattedRune{
					Rune:  ' ',
					Index: i,
					X:     curX,
					Y:     curY,
				})
				curX += charW
			}
			wordStart = i + 1
		}
	}
	if len(curLine) > 0 {
		lines = append(lines, curLine)
	}

	activeLineIdx := 0
	foundCursor := false
	var targetCaretX, targetCaretY float32

	for lIdx, l := range lines {
		for _, fr := range l {
			if fr.Index == s.CursorIndex {
				activeLineIdx = lIdx
				targetCaretX = fr.X
				targetCaretY = fr.Y
				foundCursor = true
				break
			}
		}
		if foundCursor {
			break
		}
	}

	if !foundCursor && len(lines) > 0 {
		lastLine := lines[len(lines)-1]
		if len(lastLine) > 0 {
			lastRune := lastLine[len(lastLine)-1]
			targetCaretX = lastRune.X + charW
			targetCaretY = lastRune.Y
			activeLineIdx = len(lines) - 1
		}
	}

	scrollOffset := float32(0)
	if activeLineIdx > 1 {
		scrollOffset = float32(activeLineIdx-1) * lineH
	}
	targetCaretY -= scrollOffset

	s.CaretTargetX = targetCaretX
	s.CaretTargetY = targetCaretY

	for _, l := range lines {
		for _, fr := range l {
			renderY := fr.Y - scrollOffset
			if renderY < topY+r.S(10) || renderY > topY+height-r.S(30) {
				continue
			}

			var runeClr color.RGBA
			if fr.Index < s.CursorIndex && fr.Index < len(s.InputRunes) {
				typedRune := s.InputRunes[fr.Index]
				if typedRune == fr.Rune {
					runeClr = ColorTextCorrect
				} else {
					runeClr = ColorTextError
				}
			} else if fr.Index == s.CursorIndex {
				runeClr = ColorTextLight
			} else {
				runeClr = ColorTextDim
			}

			if fr.Rune == ' ' {
				if fr.Index < s.CursorIndex && fr.Index < len(s.InputRunes) && s.InputRunes[fr.Index] != ' ' {
					DrawRoundedRect(dst, fr.X+r.S(2), renderY+r.S(22), charW-r.S(4), r.S(3), r.S(1), ColorTextError)
				}
			} else {
				DrawText(dst, string(fr.Rune), r.FaceMain, fr.X, renderY, runeClr)
			}
		}
	}

	// Smooth Apple Blue Caret
	caretX := s.CaretCurrentX
	caretY := s.CaretCurrentY
	if caretX > boxX+r.S(10) && caretX < boxX+boxW-r.S(10) && caretY >= topY+r.S(10) && caretY <= topY+height-r.S(20) {
		pulse := float32((math.Sin(float64(s.CaretPulse))+1.0)*0.25 + 0.5)
		caretAlpha := uint8(pulse * 255)
		caretColor := RGBAWithAlpha(ColorCaret, caretAlpha)

		caretW := r.S(3.0)
		caretH := r.S(26)
		DrawRoundedRect(dst, caretX, caretY+r.S(2), caretW, caretH, r.S(1.5), caretColor)
	}
}

// buildCachedKeyboard renders the static keyboard background and keys once into an offscreen image.
func (r *UIRenderer) buildCachedKeyboard(s *state.AppState, screenW float32) {
	layout := s.CurrentLayout()
	if layout == nil {
		return
	}

	kbW := r.S(960)
	if kbW > screenW-r.S(48) {
		kbW = screenW - r.S(48)
	}
	kbX := (screenW - kbW) / 2

	unitW := (kbW - (14 * r.S(6))) / 15.0
	keyH := r.S(42)
	gap := r.S(6)

	cacheH := int(r.S(250))
	cacheW := int(screenW)
	r.cachedKeyboard = ebiten.NewImage(cacheW, cacheH)
	r.cachedKeyboardLang = string(s.Language)
	r.cachedKeyboardMode = string(s.Mode)
	r.cachedKeyboardLetters = string(s.Trainer.GetUnlockedRunes())
	r.cachedKeyboardScale = r.Scale
	r.cachedKeyboardW = screenW

	curY := float32(0)

	for _, row := range layout.Rows {
		totalRatio := float32(0)
		for _, k := range row {
			totalRatio += k.WidthRatio
		}
		gapTotal := float32(len(row)-1) * gap
		rowW := totalRatio*unitW + gapTotal
		rowX := kbX + (kbW-rowW)/2

		for _, k := range row {
			w := k.WidthRatio*unitW + (k.WidthRatio-1.0)*gap
			if w < unitW {
				w = unitW
			}

			// In Trainer mode, dim letters outside the selected set
			isLocked := false
			if s.Mode == state.ModeTrainer && !k.IsSpecial && k.Primary != ' ' {
				if !s.Trainer.IsRuneUnlocked(k.Primary) {
					isLocked = true
				}
			}

			keyBg := ColorKeyBg
			keyBorder := ColorKeyBorder
			keyTextClr := ColorKeyText
			if isLocked {
				keyBg = ColorSurfaceSub
				keyBorder = ColorBorderSub
				keyTextClr = ColorTextDim
			}

			// Render resting keycap
			DrawRoundedRect(r.cachedKeyboard, rowX, curY, w, keyH, r.S(6), keyBg)
			StrokeRoundedRect(r.cachedKeyboard, rowX, curY, w, keyH, r.S(6), 1, keyBorder)

			// Finger zone pastel bar (only for unlocked keys)
			if !isLocked && k.FingerZone >= 0 && k.FingerZone < len(FingerZoneColors) {
				zoneColor := FingerZoneColors[k.FingerZone]
				zoneBarW := w - r.S(16)
				if zoneBarW > 0 {
					DrawRoundedRect(r.cachedKeyboard, rowX+r.S(8), curY+r.S(3), zoneBarW, r.S(2), r.S(1), zoneColor)
				}
			}

			// Key text
			label := k.Display
			labelFace := r.FaceKey
			if k.IsSpecial {
				labelFace = r.FaceSmall
			}
			txtW, txtH := MeasureText(label, labelFace)
			txtX := rowX + (w-txtW)/2
			txtY := curY + (keyH-txtH)/2 + r.S(1)

			DrawText(r.cachedKeyboard, label, labelFace, txtX, txtY, keyTextClr)
			rowX += w + gap
		}
		curY += keyH + gap
	}
}

// renderVirtualKeyboard renders GPU-cached keyboard and interactive Hand & Finger Guidance.
func (r *UIRenderer) renderVirtualKeyboard(dst *ebiten.Image, s *state.AppState, screenW, topY float32) {
	layout := s.CurrentLayout()
	if layout == nil {
		return
	}

	if s.Mode == state.ModeTrainer {
		hint := fmt.Sprintf("Click letters to select  ·  %d selected  ·  Keep at least one", len(s.Trainer.GetUnlockedRunes()))
		DrawText(dst, hint, r.FaceSmall, r.S(160), topY-r.S(18), ColorTextMuted)
	}

	// 1. Rebuild keyboard cache if needed
	if r.cachedKeyboard == nil ||
		r.cachedKeyboardLang != string(s.Language) ||
		r.cachedKeyboardMode != string(s.Mode) ||
		r.cachedKeyboardLetters != string(s.Trainer.GetUnlockedRunes()) ||
		r.cachedKeyboardScale != r.Scale ||
		r.cachedKeyboardW != screenW {
		r.buildCachedKeyboard(s, screenW)
	}

	// 2. Fast single-blit hardware drawing of 60 keys
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(0, float64(topY))
	dst.DrawImage(r.cachedKeyboard, &op)

	// 3. Highlight only active or next required keys on top
	kbW := r.S(960)
	if kbW > screenW-r.S(48) {
		kbW = screenW - r.S(48)
	}
	kbX := (screenW - kbW) / 2

	unitW := (kbW - (14 * r.S(6))) / 15.0
	keyH := r.S(42)
	gap := r.S(6)

	var nextExpectedRune rune
	var nextFingerZone int = -1
	if s.CursorIndex < len(s.TargetRunes) {
		nextExpectedRune = s.TargetRunes[s.CursorIndex]
	}

	curY := topY

	for _, row := range layout.Rows {
		totalRatio := float32(0)
		for _, k := range row {
			totalRatio += k.WidthRatio
		}
		gapTotal := float32(len(row)-1) * gap
		rowW := totalRatio*unitW + gapTotal
		rowX := kbX + (kbW-rowW)/2

		for _, k := range row {
			w := k.WidthRatio*unitW + (k.WidthRatio-1.0)*gap
			if w < unitW {
				w = unitW
			}

			if s.Mode == state.ModeTrainer && !s.IsStatsOpen && unicode.IsLetter(k.Primary) {
				letter := k.Primary
				r.RegisterClickable("trainer_letter_"+string(letter), rowX, curY, w, keyH, func() {
					s.ToggleTrainerLetter(letter)
				})
			}

			lowPrimary := unicode.ToLower(k.Primary)
			animIntensity := float32(0)
			if anim, ok := s.ActiveKeys[lowPrimary]; ok {
				animIntensity = anim.Intensity
			}
			if k.Primary == ' ' && s.LastSpecialKey == "Space" {
				if s.SpecialKeyFade > animIntensity {
					animIntensity = s.SpecialKeyFade
				}
			}
			if k.Display == "Backspace" && s.LastSpecialKey == "Backspace" {
				if s.SpecialKeyFade > animIntensity {
					animIntensity = s.SpecialKeyFade
				}
			}

			isNextExpected := false
			if nextExpectedRune != 0 {
				if unicode.ToLower(nextExpectedRune) == lowPrimary ||
					(nextExpectedRune == ' ' && k.Primary == ' ') {
					isNextExpected = true
					nextFingerZone = k.FingerZone
				}
			}

			// Only redraw if key is active or next expected!
			if animIntensity > 0 || isNextExpected {
				keyBg := ColorKeyBg
				keyBorder := ColorKeyBorder
				keyTextClr := ColorKeyText
				yOffset := float32(0)

				if animIntensity > 0 {
					keyBg = InterpolateColor(ColorKeyBg, ColorKeyPressed, animIntensity)
					keyBorder = InterpolateColor(ColorKeyBorder, ColorAccent, animIntensity)
					keyTextClr = ColorTextLight
					yOffset = animIntensity * r.S(1.5)
				} else if isNextExpected {
					keyBorder = ColorKeyFocus
					keyBg = RGBAWithAlpha(ColorKeyFocus, 45)
					keyTextClr = ColorAccent
				}

				DrawRoundedRect(dst, rowX, curY+yOffset, w, keyH, r.S(6), keyBg)
				StrokeRoundedRect(dst, rowX, curY+yOffset, w, keyH, r.S(6), 1.5, keyBorder)

				label := k.Display
				labelFace := r.FaceKey
				if k.IsSpecial {
					labelFace = r.FaceSmall
				}
				txtW, txtH := MeasureText(label, labelFace)
				txtX := rowX + (w-txtW)/2
				txtY := curY + yOffset + (keyH-txtH)/2 + r.S(1)
				DrawText(dst, label, labelFace, txtX, txtY, keyTextClr)
			}

			rowX += w + gap
		}
		curY += keyH + gap
	}

	// 4. Modern macOS Hand & Finger Guidance System
	r.renderHandFingerGuide(dst, screenW, curY+r.S(10), nextFingerZone, nextExpectedRune)
}

// renderHandFingerGuide renders a sleek visual indicator for which hand and finger should press the target key.
func (r *UIRenderer) renderHandFingerGuide(dst *ebiten.Image, screenW, guideY float32, activeZone int, nextRune rune) {
	guideW := r.S(780)
	guideH := r.S(38)
	guideX := (screenW - guideW) / 2

	// Glass container pill
	DrawRoundedRect(dst, guideX, guideY, guideW, guideH, r.S(8), ColorSurfaceSub)
	StrokeRoundedRect(dst, guideX, guideY, guideW, guideH, r.S(8), 1, ColorBorderSub)

	type FingerItem struct {
		Name  string
		Short string
		Zone  int
		Hand  string // "L" or "R"
	}

	leftFingers := []FingerItem{
		{"Pinky", "P", 0, "L"},
		{"Ring", "R", 1, "L"},
		{"Middle", "M", 2, "L"},
		{"Index", "I", 3, "L"},
		{"Thumb", "T", 4, "L"},
	}

	rightFingers := []FingerItem{
		{"Thumb", "T", 4, "R"},
		{"Index", "I", 5, "R"},
		{"Middle", "M", 6, "R"},
		{"Ring", "R", 7, "R"},
		{"Pinky", "P", 8, "R"},
	}

	// Left Hand Section
	leftStartX := guideX + r.S(16)
	DrawText(dst, "LEFT HAND", r.FaceSmall, leftStartX, guideY+r.S(12), ColorTextMuted)

	fPillW := r.S(24)
	fPillH := r.S(22)
	curFX := leftStartX + r.S(78)

	for _, f := range leftFingers {
		isActive := (f.Zone == activeZone)
		bgClr := ColorSurface
		txtClr := ColorTextDim
		if isActive {
			bgClr = FingerZoneColors[f.Zone]
			txtClr = ColorBg
		}

		DrawRoundedRect(dst, curFX, guideY+r.S(8), fPillW, fPillH, r.S(5), bgClr)
		DrawText(dst, f.Short, r.FaceSmall, curFX+r.S(7), guideY+r.S(12), txtClr)
		curFX += fPillW + r.S(5)
	}

	// Center Dynamic Badge (e.g. "Use: Left Index [ F ]")
	centerBoxX := guideX + r.S(275)
	centerBoxW := r.S(230)
	DrawRoundedRect(dst, centerBoxX, guideY+r.S(6), centerBoxW, r.S(26), r.S(6), ColorSurface)
	StrokeRoundedRect(dst, centerBoxX, guideY+r.S(6), centerBoxW, r.S(26), r.S(6), 1, ColorBorder)

	var instruction string
	badgeColor := ColorTextMuted
	if activeZone >= 0 && activeZone < len(FingerZoneNames) {
		keyName := string(unicode.ToUpper(nextRune))
		if nextRune == ' ' {
			keyName = "Space"
		}
		instruction = fmt.Sprintf("%s  [%s]", FingerZoneNames[activeZone], keyName)
		badgeColor = FingerZoneColors[activeZone]
	} else {
		instruction = "Ready to Type"
	}
	txtW, txtH := MeasureText(instruction, r.FaceSmall)
	DrawText(dst, instruction, r.FaceSmall, centerBoxX+(centerBoxW-txtW)/2, guideY+r.S(6)+(r.S(26)-txtH)/2, badgeColor)

	// Right Hand Section
	rightStartX := guideX + guideW - r.S(240)
	curRX := rightStartX

	for _, f := range rightFingers {
		isActive := (f.Zone == activeZone)
		bgClr := ColorSurface
		txtClr := ColorTextDim
		if isActive {
			bgClr = FingerZoneColors[f.Zone]
			txtClr = ColorBg
		}

		DrawRoundedRect(dst, curRX, guideY+r.S(8), fPillW, fPillH, r.S(5), bgClr)
		DrawText(dst, f.Short, r.FaceSmall, curRX+r.S(7), guideY+r.S(12), txtClr)
		curRX += fPillW + r.S(5)
	}

	DrawText(dst, "RIGHT HAND", r.FaceSmall, curRX+r.S(6), guideY+r.S(12), ColorTextMuted)
}

// renderResultsModal renders speed test completion card.
func (r *UIRenderer) renderResultsModal(dst *ebiten.Image, s *state.AppState, screenW, screenH float32) {
	vector.DrawFilledRect(dst, 0, 0, screenW, screenH, color.RGBA{15, 18, 24, 215}, false)

	modalW := r.S(540)
	modalH := r.S(360)
	modalX := (screenW - modalW) / 2
	modalY := (screenH - modalH) / 2

	DrawRoundedRect(dst, modalX, modalY, modalW, modalH, r.S(14), ColorSurface)
	StrokeRoundedRect(dst, modalX, modalY, modalW, modalH, r.S(14), 1.5, ColorBorder)

	DrawText(dst, "Test Complete", r.FaceTitle, modalX+r.S(40), modalY+r.S(36), ColorTextLight)

	scoreKey := string(s.Mode) + "_" + string(s.Language)
	bestWPM := s.Config.HighScores[scoreKey]
	subText := fmt.Sprintf("Language: %s  •  Best: %.1f WPM", strings.ToUpper(string(s.Language)), bestWPM)
	DrawText(dst, subText, r.FaceSmall, modalX+r.S(40), modalY+r.S(68), ColorTextMuted)

	// Net WPM Card
	wpmCardX := modalX + r.S(40)
	wpmCardY := modalY + r.S(104)
	wpmCardW := r.S(210)
	wpmCardH := r.S(105)
	DrawRoundedRect(dst, wpmCardX, wpmCardY, wpmCardW, wpmCardH, r.S(10), ColorSurfaceSub)
	StrokeRoundedRect(dst, wpmCardX, wpmCardY, wpmCardW, wpmCardH, r.S(10), 1, ColorBorderSub)

	DrawText(dst, "NET SPEED", r.FaceSmall, wpmCardX+r.S(18), wpmCardY+r.S(16), ColorTextMuted)
	wpmVal := fmt.Sprintf("%.0f", s.LiveWPM)
	DrawText(dst, wpmVal, r.FaceHero, wpmCardX+r.S(18), wpmCardY+r.S(40), ColorAccent)
	DrawText(dst, "WPM", r.FaceButton, wpmCardX+r.S(115), wpmCardY+r.S(62), ColorTextMuted)

	// Accuracy Card
	accCardX := modalX + r.S(270)
	accCardY := modalY + r.S(104)
	accCardW := r.S(230)
	accCardH := r.S(105)
	DrawRoundedRect(dst, accCardX, accCardY, accCardW, accCardH, r.S(10), ColorSurfaceSub)
	StrokeRoundedRect(dst, accCardX, accCardY, accCardW, accCardH, r.S(10), 1, ColorBorderSub)

	DrawText(dst, "ACCURACY", r.FaceSmall, accCardX+r.S(18), accCardY+r.S(16), ColorTextMuted)
	accVal := fmt.Sprintf("%.1f%%", s.LiveAccuracy)
	accColor := ColorAccentGreen
	if s.LiveAccuracy < 94 {
		accColor = ColorTextWarn
	}
	DrawText(dst, accVal, r.FaceHero, accCardX+r.S(18), accCardY+r.S(40), accColor)

	// Secondary Stats row
	statRowY := modalY + r.S(230)
	rawText := fmt.Sprintf("Raw: %.0f WPM", s.LiveRawWPM)
	errText := fmt.Sprintf("Mistakes: %d", s.ErrorCount)
	keysText := fmt.Sprintf("Keys: %d", s.TotalKeystrokes)
	timeText := fmt.Sprintf("Time: %.1fs", s.ElapsedSec)

	DrawText(dst, rawText, r.FaceSmall, modalX+r.S(44), statRowY, ColorTextMuted)
	DrawText(dst, errText, r.FaceSmall, modalX+r.S(165), statRowY, ColorTextError)
	DrawText(dst, keysText, r.FaceSmall, modalX+r.S(275), statRowY, ColorTextMuted)
	DrawText(dst, timeText, r.FaceSmall, modalX+r.S(385), statRowY, ColorTextMuted)

	// Action button
	btnW := r.S(260)
	btnH := r.S(44)
	btnX := modalX + (modalW-btnW)/2
	btnY := modalY + r.S(275)

	DrawRoundedRect(dst, btnX, btnY, btnW, btnH, r.S(22), ColorAccent)
	restartLabel := "Restart  (Tab / Enter)"
	lblW, lblH := MeasureText(restartLabel, r.FaceButton)
	DrawText(dst, restartLabel, r.FaceButton, btnX+(btnW-lblW)/2, btnY+(btnH-lblH)/2, ColorTextLight)

	r.RegisterClickable("btn_modal_restart", btnX, btnY, btnW, btnH, func() {
		s.ResetSession()
	})
}

// renderStatsModal renders comprehensive lifetime statistics and letter mastery dashboard.
func (r *UIRenderer) renderStatsModal(dst *ebiten.Image, s *state.AppState, screenW, screenH float32) {
	// Dark backdrop overlay
	vector.DrawFilledRect(dst, 0, 0, screenW, screenH, color.RGBA{10, 12, 16, 230}, false)

	cardW := r.S(900)
	cardH := r.S(600)
	if cardW > screenW-r.S(40) {
		cardW = screenW - r.S(40)
	}
	if cardH > screenH-r.S(40) {
		cardH = screenH - r.S(40)
	}
	cardX := (screenW - cardW) / 2
	cardY := (screenH - cardH) / 2

	DrawRoundedRect(dst, cardX, cardY, cardW, cardH, r.S(14), ColorSurface)
	StrokeRoundedRect(dst, cardX, cardY, cardW, cardH, r.S(14), 1.5, ColorBorder)

	// Header
	DrawText(dst, "Performance Dashboard", r.FaceTitle, cardX+r.S(36), cardY+r.S(26), ColorTextLight)
	DrawText(dst, "Lifetime records, recent history & letter mastery analysis", r.FaceSmall, cardX+r.S(36), cardY+r.S(52), ColorTextMuted)

	// Close button [ ✕ ]
	closeX := cardX + cardW - r.S(46)
	closeY := cardY + r.S(22)
	DrawRoundedRect(dst, closeX, closeY, r.S(28), r.S(28), r.S(6), ColorSurfaceAct)
	DrawText(dst, "✕", r.FaceButton, closeX+r.S(8), closeY+r.S(5), ColorTextLight)
	r.RegisterClickable("btn_close_stats", closeX, closeY, r.S(28), r.S(28), func() {
		s.ToggleStats()
	})

	// Tab Switcher: [ Overview & History ] | [ Letter Mastery ]
	tabY := cardY + r.S(80)
	tab0W := r.S(180)
	tab1W := r.S(160)

	tab0Bg := ColorSurfaceSub
	tab0Txt := ColorTextMuted
	if s.StatsTab == 0 {
		tab0Bg = ColorSurfaceAct
		tab0Txt = ColorTextLight
	}
	DrawRoundedRect(dst, cardX+r.S(36), tabY, tab0W, r.S(32), r.S(8), tab0Bg)
	if s.StatsTab == 0 {
		StrokeRoundedRect(dst, cardX+r.S(36), tabY, tab0W, r.S(32), r.S(8), 1, ColorAccent)
	}
	DrawText(dst, "Overview & History", r.FaceSmall, cardX+r.S(52), tabY+r.S(9), tab0Txt)
	r.RegisterClickable("btn_tab_overview", cardX+r.S(36), tabY, tab0W, r.S(32), func() {
		s.SetStatsTab(0)
	})

	tab1Bg := ColorSurfaceSub
	tab1Txt := ColorTextMuted
	if s.StatsTab == 1 {
		tab1Bg = ColorSurfaceAct
		tab1Txt = ColorTextLight
	}
	tab1X := cardX + r.S(36) + tab0W + r.S(12)
	DrawRoundedRect(dst, tab1X, tabY, tab1W, r.S(32), r.S(8), tab1Bg)
	if s.StatsTab == 1 {
		StrokeRoundedRect(dst, tab1X, tabY, tab1W, r.S(32), r.S(8), 1, ColorAccent)
	}
	DrawText(dst, "Letter Mastery", r.FaceSmall, tab1X+r.S(24), tabY+r.S(9), tab1Txt)
	r.RegisterClickable("btn_tab_letters", tab1X, tabY, tab1W, r.S(32), func() {
		s.SetStatsTab(1)
	})

	// Tab 0: Overview & History
	if s.StatsTab == 0 {
		metricY := tabY + r.S(44)
		metricW := (cardW - r.S(72) - r.S(36)) / 4
		metricH := r.S(82)

		// 1. Peak Speed
		m1X := cardX + r.S(36)
		DrawRoundedRect(dst, m1X, metricY, metricW, metricH, r.S(10), ColorSurfaceSub)
		StrokeRoundedRect(dst, m1X, metricY, metricW, metricH, r.S(10), 1, ColorBorderSub)
		DrawText(dst, "PEAK SPEED", r.FaceSmall, m1X+r.S(16), metricY+r.S(14), ColorTextMuted)
		peakStr := fmt.Sprintf("%.1f", s.Config.Stats.BestWPM)
		DrawText(dst, peakStr, r.FaceStats, m1X+r.S(16), metricY+r.S(36), ColorAccent)
		DrawText(dst, "WPM", r.FaceSmall, m1X+r.S(75), metricY+r.S(40), ColorTextMuted)
		DrawText(dst, "All-time record", r.FaceSmall, m1X+r.S(16), metricY+r.S(60), ColorTextDim)

		// 2. Average Speed
		m2X := m1X + metricW + r.S(12)
		DrawRoundedRect(dst, m2X, metricY, metricW, metricH, r.S(10), ColorSurfaceSub)
		StrokeRoundedRect(dst, m2X, metricY, metricW, metricH, r.S(10), 1, ColorBorderSub)
		DrawText(dst, "AVERAGE SPEED", r.FaceSmall, m2X+r.S(16), metricY+r.S(14), ColorTextMuted)
		avgStr := fmt.Sprintf("%.1f", s.Config.Stats.AvgWPM)
		DrawText(dst, avgStr, r.FaceStats, m2X+r.S(16), metricY+r.S(36), ColorTextLight)
		DrawText(dst, "WPM", r.FaceSmall, m2X+r.S(75), metricY+r.S(40), ColorTextMuted)
		DrawText(dst, "Lifetime average", r.FaceSmall, m2X+r.S(16), metricY+r.S(60), ColorTextDim)

		// 3. Average Accuracy
		m3X := m2X + metricW + r.S(12)
		DrawRoundedRect(dst, m3X, metricY, metricW, metricH, r.S(10), ColorSurfaceSub)
		StrokeRoundedRect(dst, m3X, metricY, metricW, metricH, r.S(10), 1, ColorBorderSub)
		DrawText(dst, "ACCURACY", r.FaceSmall, m3X+r.S(16), metricY+r.S(14), ColorTextMuted)
		accStr := fmt.Sprintf("%.1f%%", s.Config.Stats.AvgAccuracy)
		accClr := ColorAccentGreen
		if s.Config.Stats.AvgAccuracy < 94 {
			accClr = ColorTextWarn
		}
		DrawText(dst, accStr, r.FaceStats, m3X+r.S(16), metricY+r.S(36), accClr)
		DrawText(dst, "Precision rate", r.FaceSmall, m3X+r.S(16), metricY+r.S(60), ColorTextDim)

		// 4. Practice Time
		m4X := m3X + metricW + r.S(12)
		DrawRoundedRect(dst, m4X, metricY, metricW, metricH, r.S(10), ColorSurfaceSub)
		StrokeRoundedRect(dst, m4X, metricY, metricW, metricH, r.S(10), 1, ColorBorderSub)
		DrawText(dst, "PRACTICE TIME", r.FaceSmall, m4X+r.S(16), metricY+r.S(14), ColorTextMuted)
		mins := int(s.Config.Stats.TotalTimeSec / 60)
		timeStr := fmt.Sprintf("%d mins", mins)
		DrawText(dst, timeStr, r.FaceStats, m4X+r.S(16), metricY+r.S(36), ColorTextLight)
		infoSub := fmt.Sprintf("%d tests total", s.Config.Stats.TotalSessions)
		DrawText(dst, infoSub, r.FaceSmall, m4X+r.S(16), metricY+r.S(60), ColorTextDim)

		// Recent Sessions History Table
		tableTopY := metricY + metricH + r.S(22)
		DrawText(dst, "RECENT SESSIONS (LAST 30)", r.FaceSmall, cardX+r.S(36), tableTopY, ColorTextMuted)

		tableY := tableTopY + r.S(16)
		tableW := cardW - r.S(72)
		tableH := cardH - (tableY - cardY) - r.S(24)

		DrawRoundedRect(dst, cardX+r.S(36), tableY, tableW, tableH, r.S(10), ColorSurfaceSub)
		StrokeRoundedRect(dst, cardX+r.S(36), tableY, tableW, tableH, r.S(10), 1, ColorBorderSub)

		// Column headers
		colY := tableY + r.S(12)
		tX := cardX + r.S(54)
		DrawText(dst, "DATE", r.FaceSmall, tX, colY, ColorTextDim)
		DrawText(dst, "MODE", r.FaceSmall, tX+r.S(110), colY, ColorTextDim)
		DrawText(dst, "LANG", r.FaceSmall, tX+r.S(260), colY, ColorTextDim)
		DrawText(dst, "SPEED", r.FaceSmall, tX+r.S(350), colY, ColorTextDim)
		DrawText(dst, "ACCURACY", r.FaceSmall, tX+r.S(470), colY, ColorTextDim)
		DrawText(dst, "MISTAKES", r.FaceSmall, tX+r.S(590), colY, ColorTextDim)
		DrawText(dst, "DURATION", r.FaceSmall, tX+r.S(690), colY, ColorTextDim)

		vector.StrokeLine(dst, cardX+r.S(48), tableY+r.S(30), cardX+r.S(36)+tableW-r.S(12), tableY+r.S(30), 1, ColorBorderSub, false)

		sessions := s.Config.Stats.RecentSessions
		if len(sessions) == 0 {
			emptyMsg := "No completed tests or exercises yet. Start typing to begin recording your progress!"
			DrawText(dst, emptyMsg, r.FaceSmall, tX+r.S(60), tableY+r.S(80), ColorTextMuted)
		} else {
			rowH := r.S(30)
			maxRows := int((tableH - r.S(38)) / rowH)
			for i, rec := range sessions {
				if i >= maxRows {
					break
				}
				ry := tableY + r.S(36) + float32(i)*rowH

				DrawText(dst, rec.Timestamp, r.FaceSmall, tX, ry+r.S(4), ColorTextMuted)

				modeStr := rec.Mode
				if rec.SubMode != "" {
					modeStr = fmt.Sprintf("%s (%s)", rec.Mode, rec.SubMode)
				}
				DrawText(dst, modeStr, r.FaceSmall, tX+r.S(110), ry+r.S(4), ColorTextLight)
				DrawText(dst, rec.Language, r.FaceSmall, tX+r.S(260), ry+r.S(4), ColorAccent)

				wpmStr := fmt.Sprintf("%.1f WPM", rec.WPM)
				DrawText(dst, wpmStr, r.FaceSmall, tX+r.S(350), ry+r.S(4), ColorAccent)

				accStr := fmt.Sprintf("%.1f%%", rec.Accuracy)
				accClr := ColorAccentGreen
				if rec.Accuracy < 94 {
					accClr = ColorTextWarn
				}
				DrawText(dst, accStr, r.FaceSmall, tX+r.S(470), ry+r.S(4), accClr)

				errStr := fmt.Sprintf("%d", rec.Errors)
				errClr := ColorTextMuted
				if rec.Errors > 0 {
					errClr = ColorTextError
				}
				DrawText(dst, errStr, r.FaceSmall, tX+r.S(590), ry+r.S(4), errClr)

				durStr := fmt.Sprintf("%.1fs", rec.DurationSec)
				DrawText(dst, durStr, r.FaceSmall, tX+r.S(690), ry+r.S(4), ColorTextMuted)
			}
		}
	} else {
		// Tab 1: Letter Mastery Heatmap
		gridY := tabY + r.S(38)
		langName := "ENGLISH (QWERTY)"
		letters := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z"}
		letterStats := s.Config.Stats.LetterStatsEN

		if s.Language == state.LangRU {
			langName = "РУССКИЙ (ЙЦУКЕН)"
			letters = []string{"а", "б", "в", "г", "д", "е", "ё", "ж", "з", "и", "й", "к", "л", "м", "н", "о", "п", "р", "с", "т", "у", "ф", "х", "ц", "ч", "ш", "щ", "ъ", "ы", "ь", "э", "ю", "я"}
			letterStats = s.Config.Stats.LetterStatsRU
		}

		infoTitle := fmt.Sprintf("ALPHABET MASTERY HEATMAP — %s", langName)
		DrawText(dst, infoTitle, r.FaceSmall, cardX+r.S(36), gridY, ColorTextMuted)

		cardsStartX := cardX + r.S(36)
		cardStartY := gridY + r.S(16)
		cols := 9
		if s.Language == state.LangRU {
			cols = 11
		}
		itemW := (cardW - r.S(72) - float32(cols-1)*r.S(8)) / float32(cols)
		itemH := r.S(52)

		for i, l := range letters {
			col := i % cols
			row := i / cols

			ix := cardsStartX + float32(col)*(itemW+r.S(8))
			iy := cardStartY + float32(row)*(itemH+r.S(8))

			st, hasStat := letterStats[l]

			borderClr := ColorBorderSub
			bgClr := ColorSurfaceSub
			speedStr := "--"
			accStr := "--"
			statusBadge := ColorTextDim

			if hasStat && st.TotalHits > 0 {
				speedStr = fmt.Sprintf("%.0f", st.AvgWPM)
				accStr = fmt.Sprintf("%.0f%%", st.Accuracy)
				if st.AvgWPM >= s.Config.TargetWPM && st.Accuracy >= 94 {
					statusBadge = ColorAccentGreen
					borderClr = ColorAccentGreen
				} else {
					statusBadge = ColorTextWarn
					borderClr = ColorBorder
				}
			}

			DrawRoundedRect(dst, ix, iy, itemW, itemH, r.S(8), bgClr)
			StrokeRoundedRect(dst, ix, iy, itemW, itemH, r.S(8), 1, borderClr)

			dispLetter := strings.ToUpper(l)
			DrawText(dst, dispLetter, r.FaceButton, ix+r.S(10), iy+r.S(6), ColorTextLight)
			DrawRoundedRect(dst, ix+itemW-r.S(12), iy+r.S(8), r.S(5), r.S(5), r.S(2.5), statusBadge)

			infoSpeed := speedStr + " wpm"
			DrawText(dst, infoSpeed, r.FaceSmall, ix+r.S(10), iy+r.S(22), ColorAccent)
			DrawText(dst, accStr, r.FaceSmall, ix+r.S(10), iy+r.S(36), ColorTextDim)
		}

		// Weakest Letters Callout Box
		weakBoxY := cardY + cardH - r.S(105)
		weakBoxW := cardW - r.S(72)
		weakBoxH := r.S(76)
		DrawRoundedRect(dst, cardX+r.S(36), weakBoxY, weakBoxW, weakBoxH, r.S(10), ColorSurfaceSub)
		StrokeRoundedRect(dst, cardX+r.S(36), weakBoxY, weakBoxW, weakBoxH, r.S(10), 1, ColorBorderSub)

		DrawText(dst, "🎯 WEAKEST LETTERS & RECOMMENDATIONS", r.FaceSmall, cardX+r.S(48), weakBoxY+r.S(12), ColorAccent)

		type LetterRank struct {
			Letter string
			WPM    float64
			Acc    float64
		}
		var ranked []LetterRank
		for _, l := range letters {
			if st, ok := letterStats[l]; ok && st.TotalHits >= 5 {
				ranked = append(ranked, LetterRank{Letter: strings.ToUpper(l), WPM: st.AvgWPM, Acc: st.Accuracy})
			}
		}

		if len(ranked) == 0 {
			recMsg := "Complete a few exercises in Trainer mode to discover your weakest letters and receive personalized drill recommendations."
			DrawText(dst, recMsg, r.FaceSmall, cardX+r.S(48), weakBoxY+r.S(36), ColorTextMuted)
		} else {
			for a := 0; a < len(ranked)-1; a++ {
				for b := a + 1; b < len(ranked); b++ {
					if ranked[b].Acc < ranked[a].Acc || (ranked[b].Acc == ranked[a].Acc && ranked[b].WPM < ranked[a].WPM) {
						ranked[a], ranked[b] = ranked[b], ranked[a]
					}
				}
			}
			limit := 4
			if len(ranked) < limit {
				limit = len(ranked)
			}
			parts := make([]string, 0, limit)
			for i := 0; i < limit; i++ {
				parts = append(parts, fmt.Sprintf("Letter [%s]: %.0f%% acc (%.0f WPM)", ranked[i].Letter, ranked[i].Acc, ranked[i].WPM))
			}
			recMsg := "Needs extra practice: " + strings.Join(parts, "  •  ")
			DrawText(dst, recMsg, r.FaceSmall, cardX+r.S(48), weakBoxY+r.S(34), ColorTextLight)
			tipMsg := "Tip: Practice slowly in Trainer mode to reinforce finger muscle memory before increasing speed."
			DrawText(dst, tipMsg, r.FaceSmall, cardX+r.S(48), weakBoxY+r.S(52), ColorTextDim)
		}
	}
}

// renderUnlockBanner renders an animated celebration banner when a new letter is unlocked.
func (r *UIRenderer) renderUnlockBanner(dst *ebiten.Image, s *state.AppState, screenW float32) {
	bannerW := r.S(400)
	bannerH := r.S(46)
	bannerX := (screenW - bannerW) / 2
	bannerY := r.S(14)

	alpha := float32(1.0)
	if s.UnlockBannerTimer < 0.5 {
		alpha = s.UnlockBannerTimer / 0.5
	}
	bannerBg := RGBAWithAlpha(ColorSurface, uint8(alpha*255))
	bannerBorder := RGBAWithAlpha(ColorAccentGreen, uint8(alpha*255))

	DrawRoundedRect(dst, bannerX, bannerY, bannerW, bannerH, r.S(23), bannerBg)
	StrokeRoundedRect(dst, bannerX, bannerY, bannerW, bannerH, r.S(23), 1.5, bannerBorder)

	msg := fmt.Sprintf("NEW LETTER UNLOCKED: '%s'!", strings.ToUpper(string(s.UnlockBannerRune)))
	lblW, lblH := MeasureText(msg, r.FaceButton)
	DrawText(dst, msg, r.FaceButton, bannerX+(bannerW-lblW)/2, bannerY+(bannerH-lblH)/2, ColorAccentGreen)
}
