package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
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

type UIRenderer struct {
	FaceSource *text.GoTextFaceSource

	// Text faces of various sizes
	FaceTitle  *text.GoTextFace // 20pt
	FaceMain   *text.GoTextFace // 24pt (typing text)
	FaceStats  *text.GoTextFace // 18pt
	FaceButton *text.GoTextFace // 14pt
	FaceKey    *text.GoTextFace // 13pt
	FaceSmall  *text.GoTextFace // 11pt
	FaceHero   *text.GoTextFace // 36pt (results modal)

	// Clickable UI regions
	Clickables []ClickableRegion
}

func NewUIRenderer() (*UIRenderer, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, fmt.Errorf("failed to load gomono font: %w", err)
	}

	return &UIRenderer{
		FaceSource: src,
		FaceTitle:  &text.GoTextFace{Source: src, Size: 20},
		FaceMain:   &text.GoTextFace{Source: src, Size: 24},
		FaceStats:  &text.GoTextFace{Source: src, Size: 18},
		FaceButton: &text.GoTextFace{Source: src, Size: 14},
		FaceKey:    &text.GoTextFace{Source: src, Size: 13},
		FaceSmall:  &text.GoTextFace{Source: src, Size: 11},
		FaceHero:   &text.GoTextFace{Source: src, Size: 38},
		Clickables: make([]ClickableRegion, 0, 32),
	}, nil
}

// DrawRoundedRect renders a filled anti-aliased rounded rectangle.
func DrawRoundedRect(dst *ebiten.Image, x, y, w, h, r float32, clr color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if r <= 0 {
		vector.DrawFilledRect(dst, x, y, w, h, clr, true)
		return
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}

	var path vector.Path
	path.MoveTo(x+r, y)
	path.ArcTo(x+w, y, x+w, y+h, r)
	path.ArcTo(x+w, y+h, x, y+h, r)
	path.ArcTo(x, y+h, x, y, r)
	path.ArcTo(x, y, x+w, y, r)
	path.Close()

	var op vector.DrawPathOptions
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, &path, &vector.FillOptions{}, &op)
}

// StrokeRoundedRect renders an anti-aliased stroked rounded rectangle.
func StrokeRoundedRect(dst *ebiten.Image, x, y, w, h, r, strokeWidth float32, clr color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if r <= 0 {
		vector.StrokeRect(dst, x, y, w, h, strokeWidth, clr, true)
		return
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}

	var path vector.Path
	path.MoveTo(x+r, y)
	path.ArcTo(x+w, y, x+w, y+h, r)
	path.ArcTo(x+w, y+h, x, y+h, r)
	path.ArcTo(x, y+h, x, y, r)
	path.ArcTo(x, y, x+w, y, r)
	path.Close()

	var op vector.DrawPathOptions
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: strokeWidth}, &op)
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

	// 1. Background
	vector.DrawFilledRect(screen, 0, 0, wF, hF, ColorBg, false)

	// 2. Top Bar
	r.renderTopBar(screen, s, wF)

	// 3. Trainer Progress Bars (if Trainer mode)
	textTopY := float32(140)
	if s.Mode == state.ModeTrainer {
		r.renderTrainerProgress(screen, s, wF, 88)
		textTopY = float32(148)
	} else {
		r.renderTestSubModeBar(screen, s, wF, 88)
		textTopY = float32(148)
	}

	// 4. Central Text Display with LERP Caret
	textHeight := float32(190)
	r.renderTextArea(screen, s, wF, textTopY, textHeight)

	// 5. Virtual Keyboard
	kbTopY := textTopY + textHeight + 22
	r.renderVirtualKeyboard(screen, s, wF, kbTopY)

	// 6. Overlays: Results Modal or Unlock Banner
	if s.IsCompleted {
		r.renderResultsModal(screen, s, wF, hF)
	}

	if s.UnlockBannerTimer > 0 {
		r.renderUnlockBanner(screen, s, wF)
	}
}

// renderTopBar renders header, mode/language pills, and live stats.
func (r *UIRenderer) renderTopBar(dst *ebiten.Image, s *state.AppState, screenW float32) {
	barY := float32(18)
	barH := float32(48)

	// App Title / Logo
	DrawRoundedRect(dst, 32, barY+6, 10, 24, 3, ColorAccent)
	DrawText(dst, "BLIND TYPER", r.FaceTitle, 50, barY+8, ColorTextLight)

	// Mode Switcher Pills: [ TRAINER ] | [ SPEED TEST ]
	modeX := float32(230)
	modeW := float32(240)
	DrawRoundedRect(dst, modeX, barY+4, modeW, 36, 18, ColorSurface)
	StrokeRoundedRect(dst, modeX, barY+4, modeW, 36, 18, 1, ColorBorder)

	// Trainer Pill
	isTrainer := (s.Mode == state.ModeTrainer)
	trainerBg := ColorSurface
	trainerTxt := ColorTextMuted
	if isTrainer {
		trainerBg = ColorSurfaceAct
		trainerTxt = ColorAccent
	}
	DrawRoundedRect(dst, modeX+2, barY+6, 116, 32, 16, trainerBg)
	DrawText(dst, "Trainer", r.FaceButton, modeX+30, barY+13, trainerTxt)
	r.RegisterClickable("btn_mode_trainer", modeX+2, barY+6, 116, 32, func() {
		s.SwitchMode(state.ModeTrainer)
	})

	// Speed Test Pill
	isTest := (s.Mode == state.ModeTest)
	testBg := ColorSurface
	testTxt := ColorTextMuted
	if isTest {
		testBg = ColorSurfaceAct
		testTxt = ColorAccent
	}
	DrawRoundedRect(dst, modeX+122, barY+6, 116, 32, 16, testBg)
	DrawText(dst, "Speed Test", r.FaceButton, modeX+136, barY+13, testTxt)
	r.RegisterClickable("btn_mode_test", modeX+122, barY+6, 116, 32, func() {
		s.SwitchMode(state.ModeTest)
	})

	// Language Switcher: [ EN ] | [ RU ] (Hotkey: Tab or F2)
	langX := modeX + modeW + 24
	langW := float32(150)
	DrawRoundedRect(dst, langX, barY+4, langW, 36, 18, ColorSurface)
	StrokeRoundedRect(dst, langX, barY+4, langW, 36, 18, 1, ColorBorder)

	isEN := (s.Language == state.LangEN)
	enBg := ColorSurface
	enTxt := ColorTextMuted
	if isEN {
		enBg = ColorSurfaceAct
		enTxt = ColorAccent
	}
	DrawRoundedRect(dst, langX+2, barY+6, 71, 32, 16, enBg)
	DrawText(dst, "EN", r.FaceButton, langX+27, barY+13, enTxt)
	r.RegisterClickable("btn_lang_en", langX+2, barY+6, 71, 32, func() {
		s.SwitchLanguage(state.LangEN)
	})

	ruBg := ColorSurface
	ruTxt := ColorTextMuted
	if !isEN {
		ruBg = ColorSurfaceAct
		ruTxt = ColorAccent
	}
	DrawRoundedRect(dst, langX+77, barY+6, 71, 32, 16, ruBg)
	DrawText(dst, "RU", r.FaceButton, langX+102, barY+13, ruTxt)
	r.RegisterClickable("btn_lang_ru", langX+77, barY+6, 71, 32, func() {
		s.SwitchLanguage(state.LangRU)
	})

	// Live Stats Badge on Right
	statsX := screenW - 320
	DrawRoundedRect(dst, statsX, barY+4, 288, 36, 18, ColorSurfaceSub)
	StrokeRoundedRect(dst, statsX, barY+4, 288, 36, 18, 1, ColorBorderSub)

	wpmText := fmt.Sprintf("WPM: %.1f", s.LiveWPM)
	accText := fmt.Sprintf("ACC: %.0f%%", s.LiveAccuracy)
	DrawText(dst, wpmText, r.FaceButton, statsX+18, barY+13, ColorAccent)
	DrawText(dst, accText, r.FaceButton, statsX+120, barY+13, ColorTextLight)

	// Reset button / hint
	restartX := statsX + 220
	DrawRoundedRect(dst, restartX, barY+8, 56, 28, 14, ColorSurfaceAct)
	DrawText(dst, "Reset", r.FaceSmall, restartX+11, barY+16, ColorTextMuted)
	r.RegisterClickable("btn_reset", restartX, barY+8, 56, 28, func() {
		s.ResetSession()
	})
	_ = barH
}

// renderTrainerProgress renders Keybr-like letter mastery progress row and Target WPM controls.
func (r *UIRenderer) renderTrainerProgress(dst *ebiten.Image, s *state.AppState, screenW, topY float32) {
	// Container bar
	barW := screenW - 64
	DrawRoundedRect(dst, 32, topY, barW, 44, 8, ColorSurfaceSub)
	StrokeRoundedRect(dst, 32, topY, barW, 44, 8, 1, ColorBorderSub)

	// Target WPM Controls: "TARGET: [-] 35 WPM [+]"
	targetLabelX := float32(48)
	DrawText(dst, "TARGET:", r.FaceSmall, targetLabelX, topY+15, ColorTextMuted)

	btnMinusX := targetLabelX + 60
	DrawRoundedRect(dst, btnMinusX, topY+8, 26, 28, 6, ColorSurface)
	StrokeRoundedRect(dst, btnMinusX, topY+8, 26, 28, 6, 1, ColorBorder)
	DrawText(dst, "-", r.FaceButton, btnMinusX+9, topY+13, ColorTextLight)
	r.RegisterClickable("btn_target_minus", btnMinusX, topY+8, 26, 28, func() {
		s.AdjustTargetWPM(-5)
	})

	wpmStr := fmt.Sprintf("%.0f WPM", s.Config.TargetWPM)
	DrawText(dst, wpmStr, r.FaceButton, btnMinusX+36, topY+13, ColorAccent)

	btnPlusX := btnMinusX + 110
	DrawRoundedRect(dst, btnPlusX, topY+8, 26, 28, 6, ColorSurface)
	StrokeRoundedRect(dst, btnPlusX, topY+8, 26, 28, 6, 1, ColorBorder)
	DrawText(dst, "+", r.FaceButton, btnPlusX+8, topY+13, ColorTextLight)
	r.RegisterClickable("btn_target_plus", btnPlusX, topY+8, 26, 28, func() {
		s.AdjustTargetWPM(+5)
	})

	// Vertical separator
	sepX := btnPlusX + 42
	vector.StrokeLine(dst, sepX, topY+8, sepX, topY+36, 1, ColorBorder, false)

	// Letter Mastery Badges
	badgesStartX := sepX + 16
	stats := s.Trainer.GetStatsCopy()

	badgeSpacing := float32(44)
	for i, st := range stats {
		bx := badgesStartX + float32(i)*badgeSpacing
		if bx+40 > screenW-48 {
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

		// Color based on mastery
		statusClr := ColorTextDim
		if len(st.Samples) >= 5 {
			if st.IsMastered(s.Config.TargetWPM) {
				statusClr = ColorAccentGreen // Mastered!
			} else {
				statusClr = ColorTextWarn // In progress
			}
		}

		// Badge background
		isFocus := (st.Rune == s.Trainer.FocusRune)
		badgeBg := ColorSurface
		if isFocus {
			badgeBg = ColorSurfaceAct
		}
		DrawRoundedRect(dst, bx, topY+6, 36, 32, 6, badgeBg)
		if isFocus {
			StrokeRoundedRect(dst, bx, topY+6, 36, 32, 6, 1.5, ColorAccent)
		} else {
			StrokeRoundedRect(dst, bx, topY+6, 36, 32, 6, 1, ColorBorder)
		}

		// Letter character (uppercase display)
		charStr := strings.ToUpper(string(st.Rune))
		DrawText(dst, charStr, r.FaceButton, bx+13, topY+10, ColorTextLight)

		// Mini progress bar under letter
		barWidth := float32(26)
		fillWidth := barWidth * ratio
		DrawRoundedRect(dst, bx+5, topY+30, barWidth, 3, 1.5, ColorBorder)
		if fillWidth > 1 {
			DrawRoundedRect(dst, bx+5, topY+30, fillWidth, 3, 1.5, statusClr)
		}
	}
}

// renderTestSubModeBar renders Speed Test sub-modes (Time: 15/30/60s, Words: 10/25/50/100).
func (r *UIRenderer) renderTestSubModeBar(dst *ebiten.Image, s *state.AppState, screenW, topY float32) {
	barW := screenW - 64
	DrawRoundedRect(dst, 32, topY, barW, 44, 8, ColorSurfaceSub)
	StrokeRoundedRect(dst, 32, topY, barW, 44, 8, 1, ColorBorderSub)

	curX := float32(48)
	DrawText(dst, "MODE:", r.FaceSmall, curX, topY+15, ColorTextMuted)
	curX += 54

	// SubMode Time selector
	isTime := (s.TestSubMode == state.SubModeTime)
	timeClr := ColorTextMuted
	if isTime {
		timeClr = ColorAccent
	}
	DrawText(dst, "Time:", r.FaceButton, curX, topY+13, timeClr)
	curX += 52

	timeOptions := []int{15, 30, 60}
	for _, t := range timeOptions {
		isSelected := (isTime && s.TimeLimit == t)
		bgClr := ColorSurface
		txtClr := ColorTextMuted
		if isSelected {
			bgClr = ColorSurfaceAct
			txtClr = ColorAccent
		}

		optW := float32(42)
		DrawRoundedRect(dst, curX, topY+7, optW, 30, 6, bgClr)
		if isSelected {
			StrokeRoundedRect(dst, curX, topY+7, optW, 30, 6, 1, ColorAccent)
		}
		label := fmt.Sprintf("%ds", t)
		DrawText(dst, label, r.FaceSmall, curX+9, topY+15, txtClr)

		optTime := t
		r.RegisterClickable(fmt.Sprintf("time_%d", t), curX, topY+7, optW, 30, func() {
			s.TestSubMode = state.SubModeTime
			s.TimeLimit = optTime
			s.Config.TestSubMode = string(state.SubModeTime)
			s.Config.TimeLimit = optTime
			_ = s.Config.Save()
			s.ResetSession()
		})
		curX += optW + 8
	}

	curX += 20
	vector.StrokeLine(dst, curX, topY+8, curX, topY+36, 1, ColorBorder, false)
	curX += 24

	// SubMode Words selector
	isWords := (s.TestSubMode == state.SubModeWords)
	wordsClr := ColorTextMuted
	if isWords {
		wordsClr = ColorAccent
	}
	DrawText(dst, "Words:", r.FaceButton, curX, topY+13, wordsClr)
	curX += 60

	wordOptions := []int{10, 25, 50, 100}
	for _, w := range wordOptions {
		isSelected := (isWords && s.WordLimit == w)
		bgClr := ColorSurface
		txtClr := ColorTextMuted
		if isSelected {
			bgClr = ColorSurfaceAct
			txtClr = ColorAccent
		}

		optW := float32(42)
		DrawRoundedRect(dst, curX, topY+7, optW, 30, 6, bgClr)
		if isSelected {
			StrokeRoundedRect(dst, curX, topY+7, optW, 30, 6, 1, ColorAccent)
		}
		label := fmt.Sprintf("%d", w)
		offsetLabel := float32(13)
		if w >= 100 {
			offsetLabel = 8
		}
		DrawText(dst, label, r.FaceSmall, curX+offsetLabel, topY+15, txtClr)

		optWCount := w
		r.RegisterClickable(fmt.Sprintf("words_%d", w), curX, topY+7, optW, 30, func() {
			s.TestSubMode = state.SubModeWords
			s.WordLimit = optWCount
			s.Config.TestSubMode = string(state.SubModeWords)
			s.Config.WordLimit = optWCount
			_ = s.Config.Save()
			s.ResetSession()
		})
		curX += optW + 8
	}

	// Right side remaining indicator
	remX := screenW - 200
	if s.TestSubMode == state.SubModeTime {
		remSec := float64(s.TimeLimit) - s.ElapsedSec
		if remSec < 0 {
			remSec = 0
		}
		timeInfo := fmt.Sprintf("Time: %.0fs", remSec)
		DrawText(dst, timeInfo, r.FaceButton, remX, topY+13, ColorTextWarn)
	} else {
		remWords := len(strings.Fields(string(s.TargetRunes[s.CursorIndex:])))
		wordInfo := fmt.Sprintf("Words: %d left", remWords)
		DrawText(dst, wordInfo, r.FaceButton, remX, topY+13, ColorTextWarn)
	}
}

// renderTextArea renders scrolling multi-line typing target text with animated LERP Caret and shake.
func (r *UIRenderer) renderTextArea(dst *ebiten.Image, s *state.AppState, screenW, topY, height float32) {
	boxX := float32(32)
	boxW := screenW - 64

	// Main card frame
	DrawRoundedRect(dst, boxX, topY, boxW, height, 12, ColorSurface)
	StrokeRoundedRect(dst, boxX, topY, boxW, height, 12, 1, ColorBorder)

	// Layout target runes line by line
	// In gomono at 24pt, each character is exactly 14.4px wide, line height ~38px
	charW, _ := MeasureText("A", r.FaceMain)
	lineH := float32(40)
	startX := boxX + 36
	startY := topY + 36

	// Apply shake offset to text area when error occurs
	shakeX := s.ShakeOffsetX
	startX += shakeX

	maxLineWidth := boxW - 72

	// Break target runes into words to wrap properly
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

	// Split TargetRunes into words
	targetLen := len(s.TargetRunes)
	wordStart := 0

	for i := 0; i <= targetLen; i++ {
		isEnd := (i == targetLen)
		isSpace := (!isEnd && s.TargetRunes[i] == ' ')

		if isEnd || isSpace {
			// Measure current word width
			wordRunes := s.TargetRunes[wordStart:i]
			wordW := float32(len(wordRunes)) * charW

			// Check wrap
			if curX+wordW > startX+maxLineWidth && len(curLine) > 0 {
				lines = append(lines, curLine)
				curLine = make([]FormattedRune, 0, 60)
				curX = startX
				curY += lineH
			}

			// Add word runes
			for wIdx, r := range wordRunes {
				globalIdx := wordStart + wIdx
				curLine = append(curLine, FormattedRune{
					Rune:  r,
					Index: globalIdx,
					X:     curX,
					Y:     curY,
				})
				curX += charW
			}

			// Add space if not end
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

	// Determine active line index where the cursor currently resides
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

	// If cursor is at the very end of text
	if !foundCursor && len(lines) > 0 {
		lastLine := lines[len(lines)-1]
		if len(lastLine) > 0 {
			lastRune := lastLine[len(lastLine)-1]
			targetCaretX = lastRune.X + charW
			targetCaretY = lastRune.Y
			activeLineIdx = len(lines) - 1
		}
	}

	// Scrolling logic: keep the active line centered (e.g. at line index 1)
	scrollOffset := float32(0)
	if activeLineIdx > 1 {
		scrollOffset = float32(activeLineIdx-1) * lineH
	}
	targetCaretY -= scrollOffset

	// Update Caret target in state
	s.CaretTargetX = targetCaretX
	s.CaretTargetY = targetCaretY

	// Render visible lines within clipping area
	for _, l := range lines {
		for _, fr := range l {
			renderY := fr.Y - scrollOffset
			// Only render if within the card vertical bounds
			if renderY < topY+10 || renderY > topY+height-30 {
				continue
			}

			// Determine rune color
			var runeClr color.RGBA
			if fr.Index < s.CursorIndex && fr.Index < len(s.InputRunes) {
				// Already typed
				typedRune := s.InputRunes[fr.Index]
				if typedRune == fr.Rune {
					runeClr = ColorTextCorrect // Correct: Sky 400
				} else {
					runeClr = ColorTextError // Error: Rose 500
				}
			} else if fr.Index == s.CursorIndex {
				// Current active rune
				runeClr = ColorTextLight
			} else {
				// Pending rune
				runeClr = ColorTextDim
			}

			// Draw space as subtle middle dot or underline if error
			if fr.Rune == ' ' {
				if fr.Index < s.CursorIndex && fr.Index < len(s.InputRunes) && s.InputRunes[fr.Index] != ' ' {
					// User mistyped space
					DrawRoundedRect(dst, fr.X+2, renderY+22, charW-4, 3, 1, ColorTextError)
				}
			} else {
				DrawText(dst, string(fr.Rune), r.FaceMain, fr.X, renderY, runeClr)
			}
		}
	}

	// 5. Render Smooth LERP Caret
	caretX := s.CaretCurrentX
	caretY := s.CaretCurrentY
	if caretX > boxX+10 && caretX < boxX+boxW-10 && caretY >= topY+10 && caretY <= topY+height-20 {
		// Breathing pulse opacity
		pulse := float32((math.Sin(float64(s.CaretPulse)) + 1.0) * 0.25 + 0.5) // 0.5 to 1.0
		caretAlpha := uint8(pulse * 255)
		caretColor := RGBAWithAlpha(ColorCaret, caretAlpha)

		// Glowing caret bar
		caretW := float32(3.5)
		caretH := float32(28)
		DrawRoundedRect(dst, caretX, caretY+2, caretW, caretH, 1.75, caretColor)
	}
}

// renderVirtualKeyboard renders modern visual keyboard with finger zone indicators and press animations.
func (r *UIRenderer) renderVirtualKeyboard(dst *ebiten.Image, s *state.AppState, screenW, topY float32) {
	layout := s.CurrentLayout()
	if layout == nil {
		return
	}

	// Total keyboard width is centered on screen
	kbW := float32(960)
	if kbW > screenW-48 {
		kbW = screenW - 48
	}
	kbX := (screenW - kbW) / 2

	// Unit key width (1.0 ratio is 15 standard keys across row 0)
	unitW := (kbW - (14 * 6)) / 15.0
	keyH := float32(44)
	gap := float32(6)

	// Identify next expected rune for hint highlight
	var nextExpectedRune rune
	if s.CursorIndex < len(s.TargetRunes) {
		nextExpectedRune = s.TargetRunes[s.CursorIndex]
	}

	curY := topY

	for _, row := range layout.Rows {
		// Calculate total row width ratio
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

			// Check key animation intensity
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

			// Check if key is next expected
			isNextExpected := false
			if nextExpectedRune != 0 {
				if unicode.ToLower(nextExpectedRune) == lowPrimary ||
					(nextExpectedRune == ' ' && k.Primary == ' ') {
					isNextExpected = true
				}
			}

			// Key Colors & Animation Offset
			keyBg := ColorKeyBg
			keyBorder := ColorKeyBorder
			keyTextClr := ColorKeyText

			// Depressed key offset on press
			yOffset := float32(0)
			if animIntensity > 0 {
				// Blend color to active pressed color
				keyBg = InterpolateColor(ColorKeyBg, ColorKeyPressed, animIntensity)
				keyBorder = InterpolateColor(ColorKeyBorder, ColorAccent, animIntensity)
				keyTextClr = ColorTextLight
				yOffset = animIntensity * 2.0 // Key presses down 2px
			} else if isNextExpected {
				// Gentle highlight pulse for next key hint
				keyBorder = ColorKeyFocus
				keyBg = ColorSurfaceAct
				keyTextClr = ColorAccent
			}

			// Draw key rounded box
			DrawRoundedRect(dst, rowX, curY+yOffset, w, keyH, 7, keyBg)
			StrokeRoundedRect(dst, rowX, curY+yOffset, w, keyH, 7, 1, keyBorder)

			// Finger zone top indicator bar (a sleek 3px colored accent line at top of key)
			if k.FingerZone >= 0 && k.FingerZone < len(FingerZoneColors) {
				zoneColor := FingerZoneColors[k.FingerZone]
				zoneBarW := w - 16
				if zoneBarW > 0 {
					DrawRoundedRect(dst, rowX+8, curY+yOffset+3, zoneBarW, 2.5, 1.25, zoneColor)
				}
			}

			// Draw Key Label
			label := k.Display
			labelFace := r.FaceKey
			if k.IsSpecial {
				labelFace = r.FaceSmall
			}
			txtW, txtH := MeasureText(label, labelFace)
			txtX := rowX + (w-txtW)/2
			txtY := curY + yOffset + (keyH-txtH)/2 + 2

			DrawText(dst, label, labelFace, txtX, txtY, keyTextClr)

			rowX += w + gap
		}
		curY += keyH + gap
	}
}

// renderResultsModal renders speed test completion card.
func (r *UIRenderer) renderResultsModal(dst *ebiten.Image, s *state.AppState, screenW, screenH float32) {
	// Dark backdrop overlay with 85% opacity
	vector.DrawFilledRect(dst, 0, 0, screenW, screenH, color.RGBA{15, 23, 42, 220}, false)

	modalW := float32(560)
	modalH := float32(370)
	modalX := (screenW - modalW) / 2
	modalY := (screenH - modalH) / 2

	// Glassmorphism card frame
	DrawRoundedRect(dst, modalX, modalY, modalW, modalH, 16, ColorSurface)
	StrokeRoundedRect(dst, modalX, modalY, modalW, modalH, 16, 1.5, ColorBorder)

	// Header
	DrawText(dst, "TEST COMPLETE", r.FaceTitle, modalX+40, modalY+36, ColorTextLight)

	scoreKey := string(s.Mode) + "_" + string(s.Language)
	bestWPM := s.Config.HighScores[scoreKey]
	subText := fmt.Sprintf("Language: %s  •  Best: %.1f WPM", strings.ToUpper(string(s.Language)), bestWPM)
	DrawText(dst, subText, r.FaceSmall, modalX+40, modalY+68, ColorTextMuted)

	// Main Stat 1: Net WPM (Hero Metric)
	wpmCardX := modalX + 40
	wpmCardY := modalY + 104
	wpmCardW := float32(220)
	wpmCardH := float32(110)
	DrawRoundedRect(dst, wpmCardX, wpmCardY, wpmCardW, wpmCardH, 12, ColorSurfaceSub)
	StrokeRoundedRect(dst, wpmCardX, wpmCardY, wpmCardW, wpmCardH, 12, 1, ColorBorderSub)

	DrawText(dst, "NET SPEED", r.FaceSmall, wpmCardX+20, wpmCardY+18, ColorTextMuted)
	wpmVal := fmt.Sprintf("%.0f", s.LiveWPM)
	DrawText(dst, wpmVal, r.FaceHero, wpmCardX+20, wpmCardY+42, ColorAccent)
	DrawText(dst, "WPM", r.FaceButton, wpmCardX+120, wpmCardY+64, ColorTextMuted)

	// Main Stat 2: Accuracy
	accCardX := modalX + 280
	accCardY := modalY + 104
	accCardW := float32(240)
	accCardH := float32(110)
	DrawRoundedRect(dst, accCardX, accCardY, accCardW, accCardH, 12, ColorSurfaceSub)
	StrokeRoundedRect(dst, accCardX, accCardY, accCardW, accCardH, 12, 1, ColorBorderSub)

	DrawText(dst, "ACCURACY", r.FaceSmall, accCardX+20, accCardY+18, ColorTextMuted)
	accVal := fmt.Sprintf("%.1f%%", s.LiveAccuracy)
	accColor := ColorAccentGreen
	if s.LiveAccuracy < 94 {
		accColor = ColorTextWarn
	}
	DrawText(dst, accVal, r.FaceHero, accCardX+20, accCardY+42, accColor)

	// Secondary Stats row: Raw WPM, Errors, Total Keystrokes
	statRowY := modalY + 236
	rawText := fmt.Sprintf("Raw WPM: %.0f", s.LiveRawWPM)
	errText := fmt.Sprintf("Mistakes: %d", s.ErrorCount)
	keysText := fmt.Sprintf("Keystrokes: %d", s.TotalKeystrokes)
	timeText := fmt.Sprintf("Time: %.1fs", s.ElapsedSec)

	DrawText(dst, rawText, r.FaceSmall, modalX+44, statRowY, ColorTextMuted)
	DrawText(dst, errText, r.FaceSmall, modalX+170, statRowY, ColorTextError)
	DrawText(dst, keysText, r.FaceSmall, modalX+290, statRowY, ColorTextMuted)
	DrawText(dst, timeText, r.FaceSmall, modalX+430, statRowY, ColorTextMuted)

	// Action button: [ RESTART (Tab / Enter) ]
	btnW := float32(280)
	btnH := float32(46)
	btnX := modalX + (modalW-btnW)/2
	btnY := modalY + 280

	DrawRoundedRect(dst, btnX, btnY, btnW, btnH, 23, ColorAccent)
	restartLabel := "Restart  (Tab / Enter)"
	lblW, lblH := MeasureText(restartLabel, r.FaceButton)
	DrawText(dst, restartLabel, r.FaceButton, btnX+(btnW-lblW)/2, btnY+(btnH-lblH)/2, ColorBg)

	r.RegisterClickable("btn_modal_restart", btnX, btnY, btnW, btnH, func() {
		s.ResetSession()
	})
}

// renderUnlockBanner renders an animated celebration banner when a new letter is unlocked.
func (r *UIRenderer) renderUnlockBanner(dst *ebiten.Image, s *state.AppState, screenW float32) {
	bannerW := float32(420)
	bannerH := float32(50)
	bannerX := (screenW - bannerW) / 2
	bannerY := float32(14)

	// Smooth entry bounce / opacity
	alpha := float32(1.0)
	if s.UnlockBannerTimer < 0.5 {
		alpha = s.UnlockBannerTimer / 0.5
	}
	bannerBg := RGBAWithAlpha(ColorSurface, uint8(alpha*255))
	bannerBorder := RGBAWithAlpha(ColorAccentGreen, uint8(alpha*255))

	DrawRoundedRect(dst, bannerX, bannerY, bannerW, bannerH, 25, bannerBg)
	StrokeRoundedRect(dst, bannerX, bannerY, bannerW, bannerH, 25, 2, bannerBorder)

	msg := fmt.Sprintf("NEW LETTER UNLOCKED: '%s'!", strings.ToUpper(string(s.UnlockBannerRune)))
	lblW, lblH := MeasureText(msg, r.FaceButton)
	DrawText(dst, msg, r.FaceButton, bannerX+(bannerW-lblW)/2, bannerY+(bannerH-lblH)/2, ColorAccentGreen)
}
