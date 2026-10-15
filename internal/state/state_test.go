package state

import (
	"os"
	"testing"
	"time"
)

func TestStateCyrillicInput(t *testing.T) {
	// Clean up config file after test
	defer os.Remove("config.json")

	s := NewAppState()
	s.SwitchLanguage(LangRU)

	// Set known target runes in Russian
	s.TargetRunes = []rune("привет мир")
	s.CursorIndex = 0
	s.InputRunes = nil
	s.IsStarted = false

	// Type correct Cyrillic runes
	for _, r := range []rune("привет") {
		s.ProcessRuneInput(r)
	}

	if s.CorrectCount != 6 {
		t.Fatalf("Expected 6 correct runes, got %d", s.CorrectCount)
	}
	if s.CursorIndex != 6 {
		t.Fatalf("Expected cursor at 6, got %d", s.CursorIndex)
	}

	// Type incorrect rune (simulate error)
	s.ProcessRuneInput('х')
	if s.ErrorCount != 1 {
		t.Fatalf("Expected 1 error, got %d", s.ErrorCount)
	}
	if s.ShakeOffsetX != 0 {
		t.Fatal("Expected shake offset to remain 0 after error (shake disabled)")
	}

	// Test backspace
	s.ProcessBackspace()
	if s.CursorIndex != 6 {
		t.Fatalf("Expected cursor back at 6 after backspace, got %d", s.CursorIndex)
	}

	// Update tick
	s.UpdateTick(1.0 / 60.0)
	if s.CaretCurrentX != s.CaretTargetX {
		// Caret smoothly interpolates towards target
	}
}

func TestWPMCalculation(t *testing.T) {
	defer os.Remove("config.json")

	s := NewAppState()
	s.TargetRunes = []rune("the quick brown fox")
	s.StartTime = time.Now().Add(-60 * time.Second) // 1 minute ago
	s.IsStarted = true
	s.CorrectCount = 50 // 50 runes = 10 words
	s.TotalKeystrokes = 52

	s.updateMetrics(time.Now())

	// Net WPM = (50 / 5) / 1 min = 10 WPM
	if s.LiveWPM < 9.5 || s.LiveWPM > 10.5 {
		t.Fatalf("Expected WPM ~10, got %.2f", s.LiveWPM)
	}

	expectedAcc := (50.0 / 52.0) * 100.0
	if s.LiveAccuracy < expectedAcc-0.5 || s.LiveAccuracy > expectedAcc+0.5 {
		t.Fatalf("Expected Accuracy ~%.1f%%, got %.1f%%", expectedAcc, s.LiveAccuracy)
	}
}
