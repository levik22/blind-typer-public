package state

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"
	"unicode"

	"blindtyper/internal/config"
	"blindtyper/internal/layouts"
	"blindtyper/internal/trainer"
)

type AppMode string

const (
	ModeTest    AppMode = "test"
	ModeTrainer AppMode = "trainer"
)

type Language string

const (
	LangEN Language = "en"
	LangRU Language = "ru"
)

type TestSubMode string

const (
	SubModeTime  TestSubMode = "time"
	SubModeWords TestSubMode = "words"
)

// ActiveKeyVisual holds visual animation state for a keyboard key.
type ActiveKeyVisual struct {
	Intensity float32 // 1.0 (pressed) -> 0.0 (idle)
}

type AppState struct {
	Config  *config.Config
	Trainer *trainer.TrainerEngine

	// Modes
	Mode        AppMode
	Language    Language
	TestSubMode TestSubMode
	TimeLimit   int  // 15, 30, 60
	WordLimit   int  // 10, 25, 50, 100
	Punctuation bool // whether punctuation and capitalization are enabled in speed test

	// Active text & input
	TargetRunes     []rune
	InputRunes      []rune
	CursorIndex     int
	CorrectCount    int
	ErrorCount      int
	TotalKeystrokes int

	// Session timing
	IsStarted   bool
	IsCompleted bool
	StartTime   time.Time
	EndTime     time.Time
	ElapsedSec  float64

	// Live Metrics
	LiveWPM      float64
	LiveRawWPM   float64
	LiveAccuracy float64

	// Animations
	CaretTargetX   float32
	CaretTargetY   float32
	CaretCurrentX  float32
	CaretCurrentY  float32
	CaretPulse     float32
	ShakeTimer     float32
	ShakeOffsetX   float32
	ActiveKeys     map[rune]*ActiveKeyVisual
	LastSpecialKey string // "Space", "Backspace", etc.
	SpecialKeyFade float32

	// Progression celebration banner
	UnlockBannerTimer float32
	UnlockBannerRune  rune

	// Statistics modal
	IsStatsOpen bool
	StatsTab    int // 0 = Overview & History, 1 = Letter Mastery

	// Keyboards
	LayoutQWERTY *layouts.KeyboardLayout
	LayoutJCUKEN *layouts.KeyboardLayout

	rng *rand.Rand
	mu  sync.Mutex
}

func NewAppState() *AppState {
	cfg := config.LoadConfig()

	appMode := ModeTrainer
	if cfg.Mode == string(ModeTest) {
		appMode = ModeTest
	}

	appLang := LangEN
	if cfg.Language == string(LangRU) {
		appLang = LangRU
	}

	appSubMode := SubModeTime
	if cfg.TestSubMode == string(SubModeWords) {
		appSubMode = SubModeWords
	}

	savedUnlocked := cfg.UnlockedEN
	if appLang == LangRU {
		savedUnlocked = cfg.UnlockedRU
	}

	tr := trainer.NewTrainerEngine(string(appLang), savedUnlocked, cfg.TargetWPM)

	s := &AppState{
		Config:        cfg,
		Trainer:       tr,
		Mode:          appMode,
		Language:      appLang,
		TestSubMode:   appSubMode,
		TimeLimit:     cfg.TimeLimit,
		WordLimit:     cfg.WordLimit,
		Punctuation:   cfg.Punctuation,
		LayoutQWERTY:  layouts.BuildQWERTY(),
		LayoutJCUKEN:  layouts.BuildJCUKEN(),
		ActiveKeys:    make(map[rune]*ActiveKeyVisual),
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
		CaretCurrentX: -100, // off-screen until first layout
		CaretCurrentY: -100,
	}

	if s.TimeLimit <= 0 {
		s.TimeLimit = 30
	}
	if s.WordLimit <= 0 {
		s.WordLimit = 25
	}

	s.ResetSession()
	return s
}

// CurrentLayout returns the active KeyboardLayout according to Language.
func (s *AppState) CurrentLayout() *layouts.KeyboardLayout {
	if s.Language == LangRU {
		return s.LayoutJCUKEN
	}
	return s.LayoutQWERTY
}

// ResetSession generates fresh text and clears input state (thread-safe).
func (s *AppState) ResetSession() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resetSessionLocked()
}

// resetSessionLocked must be called when s.mu is ALREADY locked.
func (s *AppState) resetSessionLocked() {
	s.IsStarted = false
	s.IsCompleted = false
	s.StartTime = time.Time{}
	s.EndTime = time.Time{}
	s.ElapsedSec = 0
	s.InputRunes = make([]rune, 0)
	s.CursorIndex = 0
	s.CorrectCount = 0
	s.ErrorCount = 0
	s.TotalKeystrokes = 0
	s.LiveWPM = 0
	s.LiveRawWPM = 0
	s.LiveAccuracy = 100.0
	s.ShakeTimer = 0
	s.ShakeOffsetX = 0

	s.Trainer.ResetTimer()

	if s.Mode == ModeTrainer {
		s.TargetRunes = s.Trainer.GenerateExercise()
	} else {
		// Speed Test mode: coherent words or sentences
		count := 35
		if s.TestSubMode == SubModeWords {
			count = s.WordLimit
		} else {
			// For time mode, pick enough words so user never runs out
			if s.TimeLimit == 15 {
				count = 35
			} else if s.TimeLimit == 30 {
				count = 60
			} else {
				count = 110
			}
		}

		if s.Punctuation {
			// Coherent sentences with punctuation and capitalization
			sentences := layouts.EnglishSentences
			if s.Language == LangRU {
				sentences = layouts.RussianSentences
			}
			var words []string
			for len(words) < count {
				sent := sentences[s.rng.Intn(len(sentences))]
				sentWords := strings.Fields(sent)
				words = append(words, sentWords...)
			}
			if len(words) > count && s.TestSubMode == SubModeWords {
				words = words[:count]
			}
			s.TargetRunes = []rune(strings.Join(words, " "))
		} else {
			// Clean words without punctuation
			dict := layouts.EnglishWords
			if s.Language == LangRU {
				dict = layouts.RussianWords
			}
			var words []string
			for i := 0; i < count; i++ {
				words = append(words, layouts.CleanWord(dict[s.rng.Intn(len(dict))]))
			}
			s.TargetRunes = []rune(strings.Join(words, " "))
		}
	}
}

// SwitchLanguage toggles or sets language.
func (s *AppState) SwitchLanguage(lang Language) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Language == lang {
		return
	}
	s.Language = lang
	s.Config.Language = string(lang)

	savedUnlocked := s.Config.UnlockedEN
	if lang == LangRU {
		savedUnlocked = s.Config.UnlockedRU
	}
	s.Trainer = trainer.NewTrainerEngine(string(lang), savedUnlocked, s.Config.TargetWPM)
	s.resetSessionLocked()
	go func() {
		_ = s.Config.Save()
	}()
}

// SwitchMode toggles or sets test/trainer mode.
func (s *AppState) SwitchMode(m AppMode) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Mode == m {
		return
	}
	s.Mode = m
	s.Config.Mode = string(m)
	s.resetSessionLocked()
	go func() {
		_ = s.Config.Save()
	}()
}

// ToggleTrainerLetter includes or excludes a letter in the active exercise set.
func (s *AppState) ToggleTrainerLetter(r rune) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Mode != ModeTrainer || s.IsStatsOpen || !s.Trainer.ToggleRune(r) {
		return
	}
	s.saveTrainerSelectionLocked()
}

// SelectAllTrainerLetters enables the full alphabet for the current language.
func (s *AppState) SelectAllTrainerLetters() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Mode != ModeTrainer || s.IsStatsOpen || !s.Trainer.SelectAllRunes() {
		return
	}
	s.saveTrainerSelectionLocked()
}

func (s *AppState) saveTrainerSelectionLocked() {
	if s.Language == LangRU {
		s.Config.UnlockedRU = s.Trainer.GetUnlockedStrings()
	} else {
		s.Config.UnlockedEN = s.Trainer.GetUnlockedStrings()
	}
	s.UnlockBannerTimer = 0
	s.resetSessionLocked()
	_ = s.Config.Save()
}

// AdjustTargetWPM increments or decrements target WPM for trainer.
func (s *AppState) AdjustTargetWPM(delta float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Config.TargetWPM += delta
	if s.Config.TargetWPM < 15.0 {
		s.Config.TargetWPM = 15.0
	} else if s.Config.TargetWPM > 120.0 {
		s.Config.TargetWPM = 120.0
	}
	s.Trainer.SetTargetWPM(s.Config.TargetWPM)
	_ = s.Config.Save()
}

// SetTestSubMode changes between Time and Words mode.
func (s *AppState) SetTestSubMode(m TestSubMode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.TestSubMode == m {
		return
	}
	s.TestSubMode = m
	s.Config.TestSubMode = string(m)
	s.resetSessionLocked()
	go func() {
		_ = s.Config.Save()
	}()
}

// SetTimeLimit sets duration for time-based speed test.
func (s *AppState) SetTimeLimit(limit int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.TimeLimit == limit {
		return
	}
	s.TimeLimit = limit
	s.Config.TimeLimit = limit
	s.resetSessionLocked()
	go func() {
		_ = s.Config.Save()
	}()
}

// SetWordLimit sets word count for words-based speed test.
func (s *AppState) SetWordLimit(limit int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.WordLimit == limit {
		return
	}
	s.WordLimit = limit
	s.Config.WordLimit = limit
	s.resetSessionLocked()
	go func() {
		_ = s.Config.Save()
	}()
}

// TogglePunctuation toggles punctuation and capitalization in Speed Test mode.
func (s *AppState) TogglePunctuation() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Punctuation = !s.Punctuation
	s.Config.Punctuation = s.Punctuation
	s.resetSessionLocked()
	go func() {
		_ = s.Config.Save()
	}()
}

// ToggleStats toggles the statistics modal view.
func (s *AppState) ToggleStats() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.IsStatsOpen = !s.IsStatsOpen
}

// SetStatsTab switches between Statistics tabs (0: Overview, 1: Letter Mastery).
func (s *AppState) SetStatsTab(tab int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.StatsTab = tab
}

// TriggerKeyAnimation sets visual key press animation.
func (s *AppState) TriggerKeyAnimation(r rune) {
	low := unicode.ToLower(r)
	if s.ActiveKeys[low] == nil {
		s.ActiveKeys[low] = &ActiveKeyVisual{}
	}
	s.ActiveKeys[low].Intensity = 1.0
}

// TriggerSpecialKeyAnimation activates animation for Space, Backspace, etc.
func (s *AppState) TriggerSpecialKeyAnimation(name string) {
	s.LastSpecialKey = name
	s.SpecialKeyFade = 1.0
}

// ProcessRuneInput handles typing of a single character.
func (s *AppState) ProcessRuneInput(r rune) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.IsCompleted || s.IsStatsOpen {
		return
	}

	now := time.Now()
	if !s.IsStarted {
		s.IsStarted = true
		s.StartTime = now
	}

	s.TotalKeystrokes++

	// Check against target rune
	if s.CursorIndex < len(s.TargetRunes) {
		expected := s.TargetRunes[s.CursorIndex]
		isCorrect := (r == expected)

		if isCorrect {
			s.CorrectCount++
			s.InputRunes = append(s.InputRunes, r)
			s.CursorIndex++

			if s.Mode == ModeTrainer {
				s.Trainer.RecordKeystroke(r, true)
			}
		} else {
			s.ErrorCount++
			s.InputRunes = append(s.InputRunes, r)
			s.CursorIndex++

			// No screen shaking on error - serene and focused typing experience
			s.ShakeTimer = 0
			s.ShakeOffsetX = 0

			if s.Mode == ModeTrainer {
				s.Trainer.RecordKeystroke(expected, false)
			}
		}
	}

	// Update live metrics
	s.updateMetrics(now)

	// Check if session completed
	s.checkCompletion(now)
}

// ProcessBackspace handles removing the last input rune.
func (s *AppState) ProcessBackspace() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.IsCompleted || s.IsStatsOpen || len(s.InputRunes) == 0 {
		return
	}

	// Pop last input rune
	s.InputRunes = s.InputRunes[:len(s.InputRunes)-1]
	s.CursorIndex--
	if s.CursorIndex < 0 {
		s.CursorIndex = 0
	}
}

func (s *AppState) updateMetrics(now time.Time) {
	if !s.IsStarted {
		return
	}
	s.ElapsedSec = now.Sub(s.StartTime).Seconds()
	if s.ElapsedSec <= 0.05 {
		return
	}

	elapsedMinutes := s.ElapsedSec / 60.0
	// Standard WPM: (correct characters / 5) / minutes
	s.LiveWPM = (float64(s.CorrectCount) / 5.0) / elapsedMinutes
	if s.LiveWPM < 0 {
		s.LiveWPM = 0
	}

	// Raw WPM: (total typed characters / 5) / minutes
	s.LiveRawWPM = (float64(s.TotalKeystrokes) / 5.0) / elapsedMinutes

	// Accuracy: correct / total
	if s.TotalKeystrokes > 0 {
		s.LiveAccuracy = (float64(s.CorrectCount) / float64(s.TotalKeystrokes)) * 100.0
	} else {
		s.LiveAccuracy = 100.0
	}
}

func (s *AppState) checkCompletion(now time.Time) {
	if s.IsCompleted {
		return
	}

	completed := false
	if s.Mode == ModeTest {
		if s.TestSubMode == SubModeTime {
			if s.ElapsedSec >= float64(s.TimeLimit) {
				completed = true
			}
		} else {
			// By words: target completed when user reached the end
			if s.CursorIndex >= len(s.TargetRunes) {
				completed = true
			}
		}
	} else {
		// Trainer mode: completed when exercise text finishes
		if s.CursorIndex >= len(s.TargetRunes) {
			s.updateMetrics(now)

			// Record trainer session in persistent statistics
			rec := config.SessionRecord{
				Timestamp:   now.Format("02.01 15:04"),
				Mode:        "Trainer",
				Language:    strings.ToUpper(string(s.Language)),
				SubMode:     fmt.Sprintf("Target %.0f WPM", s.Config.TargetWPM),
				WPM:         math.Round(s.LiveWPM*10) / 10,
				RawWPM:      math.Round(s.LiveRawWPM*10) / 10,
				Accuracy:    math.Round(s.LiveAccuracy*10) / 10,
				DurationSec: math.Round(s.ElapsedSec*10) / 10,
				Errors:      s.ErrorCount,
				TotalChars:  s.TotalKeystrokes,
			}
			s.Config.RecordSession(rec)

			for _, st := range s.Trainer.GetStatsCopy() {
				s.Config.UpdateLetterStat(string(s.Language), string(st.Rune), st.CurrentWPM, st.Accuracy, st.TotalHits, st.CorrectHits)
			}

			go func() {
				_ = s.Config.Save()
			}()

			// Generate next exercise immediately in trainer mode without deadlock
			s.resetSessionLocked()
			return
		}
	}

	if completed {
		s.IsCompleted = true
		s.EndTime = now
		s.updateMetrics(now)

		subModeStr := fmt.Sprintf("%ds", s.TimeLimit)
		if s.TestSubMode == SubModeWords {
			subModeStr = fmt.Sprintf("%d words", s.WordLimit)
		}
		rec := config.SessionRecord{
			Timestamp:   now.Format("02.01 15:04"),
			Mode:        "Speed Test",
			Language:    strings.ToUpper(string(s.Language)),
			SubMode:     subModeStr,
			WPM:         math.Round(s.LiveWPM*10) / 10,
			RawWPM:      math.Round(s.LiveRawWPM*10) / 10,
			Accuracy:    math.Round(s.LiveAccuracy*10) / 10,
			DurationSec: math.Round(s.ElapsedSec*10) / 10,
			Errors:      s.ErrorCount,
			TotalChars:  s.TotalKeystrokes,
		}
		s.Config.RecordSession(rec)

		// Record high score
		scoreKey := string(s.Mode) + "_" + string(s.Language)
		if s.LiveWPM > s.Config.HighScores[scoreKey] {
			s.Config.HighScores[scoreKey] = math.Round(s.LiveWPM*10) / 10
		}

		go func() {
			_ = s.Config.Save()
		}()
	}
}

// UpdateTick runs every frame at 60/120 FPS.
func (s *AppState) UpdateTick(dt float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if s.IsStarted && !s.IsCompleted {
		s.updateMetrics(now)
		s.checkCompletion(now)
	}

	// 1. LERP Caret position: currentX += (targetX - currentX) * 0.3
	lerpRate := float32(0.3)
	if s.CaretCurrentX < -50 {
		s.CaretCurrentX = s.CaretTargetX
		s.CaretCurrentY = s.CaretTargetY
	} else {
		s.CaretCurrentX += (s.CaretTargetX - s.CaretCurrentX) * lerpRate
		s.CaretCurrentY += (s.CaretTargetY - s.CaretCurrentY) * lerpRate
	}

	// 2. Caret breathing pulse
	s.CaretPulse += dt * 4.0
	if s.CaretPulse > math.Pi*2 {
		s.CaretPulse -= math.Pi * 2
	}

	// 3. Shake animation decay
	if s.ShakeTimer > 0 {
		s.ShakeTimer -= dt * 60.0
		if s.ShakeTimer < 0 {
			s.ShakeTimer = 0
			s.ShakeOffsetX = 0
		} else {
			// Oscillating sine wave shake
			s.ShakeOffsetX = float32(math.Sin(float64(s.ShakeTimer*1.8))) * (s.ShakeTimer * 0.6)
		}
	}

	// 4. Keyboard key fade-out
	fadeDecay := dt * 4.5
	for r, k := range s.ActiveKeys {
		k.Intensity -= fadeDecay
		if k.Intensity <= 0 {
			delete(s.ActiveKeys, r)
		}
	}

	if s.SpecialKeyFade > 0 {
		s.SpecialKeyFade -= fadeDecay
		if s.SpecialKeyFade < 0 {
			s.SpecialKeyFade = 0
		}
	}

	// 5. Unlock banner fade
	if s.UnlockBannerTimer > 0 {
		s.UnlockBannerTimer -= dt
		if s.UnlockBannerTimer < 0 {
			s.UnlockBannerTimer = 0
		}
	}
}
