package trainer

import (
	"strings"
	"testing"
	"time"
)

func TestTrainerInitialSetup(t *testing.T) {
	trEN := NewTrainerEngine("en", nil, 35.0)
	if len(trEN.UnlockedRunes) != 6 {
		t.Fatalf("Expected 6 initial runes for EN, got %d", len(trEN.UnlockedRunes))
	}
	if trEN.FocusRune != 'l' {
		t.Fatalf("Expected focus rune 'l', got %c", trEN.FocusRune)
	}

	trRU := NewTrainerEngine("ru", nil, 35.0)
	if len(trRU.UnlockedRunes) != 6 {
		t.Fatalf("Expected 6 initial runes for RU, got %d", len(trRU.UnlockedRunes))
	}
	if trRU.FocusRune != 'т' {
		t.Fatalf("Expected focus rune 'т', got %c", trRU.FocusRune)
	}
}

func TestExerciseGeneratorFocusRune(t *testing.T) {
	tr := NewTrainerEngine("en", nil, 35.0)
	exercise := tr.GenerateExercise()
	text := string(exercise)
	words := strings.Fields(text)

	if len(words) == 0 {
		t.Fatal("Generated exercise is empty")
	}

	focusCount := 0
	focusRune := tr.FocusRune

	for _, w := range words {
		// Verify word strictly uses unlocked runes
		for _, r := range []rune(w) {
			found := false
			for _, u := range tr.UnlockedRunes {
				if r == u {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("Word '%s' contains locked rune '%c'", w, r)
			}
		}

		if strings.ContainsRune(w, focusRune) {
			focusCount++
		}
	}

	ratio := float64(focusCount) / float64(len(words))
	if ratio < 0.60 {
		t.Fatalf("Expected focus rune to be present in >= 60%% of words, got %.1f%% (%d/%d)", ratio*100, focusCount, len(words))
	}
}

func TestUnlockCondition(t *testing.T) {
	tr := NewTrainerEngine("en", nil, 30.0)

	// Simulate mastering all initial runes
	for _, r := range tr.UnlockedRunes {
		stat := tr.Stats[r]
		for i := 0; i < 15; i++ {
			// 300ms delay = (1/5)/(0.3/60) = 40 WPM > 30 WPM
			stat.AddSample(300*time.Millisecond, true)
		}
		if !stat.IsMastered(30.0) {
			t.Fatalf("Rune '%c' should be mastered (WPM=%.1f, Acc=%.1f%%)", r, stat.CurrentWPM, stat.Accuracy)
		}
	}

	newRune, unlocked := tr.CheckUnlock()
	if !unlocked {
		t.Fatal("Expected new rune to be unlocked")
	}
	if newRune != 's' { // 's' is next in EN queue
		t.Fatalf("Expected unlocked rune 's', got '%c'", newRune)
	}
	if tr.FocusRune != 's' {
		t.Fatalf("Expected focus rune to become 's', got '%c'", tr.FocusRune)
	}
}
