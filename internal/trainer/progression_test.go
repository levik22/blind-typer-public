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

func TestManualLetterSelection(t *testing.T) {
	for _, tc := range []struct{ lang, selected, other, invalid string }{
		{"en", "a", "z", "ё"},
		{"ru", "ё", "ф", "a"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			tr := NewTrainerEngine(tc.lang, []string{tc.selected}, 35)
			selected, other := []rune(tc.selected)[0], []rune(tc.other)[0]
			if tr.ToggleRune(selected) {
				t.Fatal("must keep the last selected letter")
			}
			if tr.ToggleRune([]rune(tc.invalid)[0]) || tr.ToggleRune(' ') || tr.ToggleRune('1') {
				t.Fatal("must reject characters outside the language alphabet")
			}
			tr.Stats[selected].AddSample(300*time.Millisecond, true)
			if !tr.ToggleRune(other) || !tr.ToggleRune(selected) {
				t.Fatal("must allow adding any letter and removing initial letters")
			}
			for _, r := range tr.GenerateExercise() {
				if r != ' ' && r != other {
					t.Fatalf("exercise contains unselected letter %q", r)
				}
			}
			if !tr.ToggleRune(selected) || tr.Stats[selected].TotalHits != 1 {
				t.Fatal("reselecting a letter must preserve its statistics")
			}
		})
	}
}

func TestSelectAllLetters(t *testing.T) {
	for _, tc := range []struct{ lang, alphabet string }{
		{"en", "abcdefghijklmnopqrstuvwxyz"},
		{"ru", "абвгдеёжзийклмнопрстуфхцчшщъыьэюя"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			tr := NewTrainerEngine(tc.lang, nil, 35)
			if !tr.SelectAllRunes() {
				t.Fatal("must expand selection to all letters")
			}
			got := tr.GetUnlockedRunes()
			if len(got) != len([]rune(tc.alphabet)) {
				t.Fatalf("got %d letters, want %d", len(got), len([]rune(tc.alphabet)))
			}
			for _, r := range tc.alphabet {
				if !tr.IsRuneUnlocked(r) {
					t.Fatalf("missing letter %c", r)
				}
			}
			if tr.SelectAllRunes() {
				t.Fatal("selecting all twice should not change the exercise")
			}
		})
	}
}

func TestSavedLetterSelectionValidation(t *testing.T) {
	tr := NewTrainerEngine("ru", []string{"Ё", "ё", "a", "", "12", "аб"}, 35)
	if got := string(tr.GetUnlockedRunes()); got != "ё" {
		t.Fatalf("saved selection must be normalized and validated, got %q", got)
	}
	for _, r := range tr.GenerateExercise() {
		if r != 'ё' && r != ' ' {
			t.Fatalf("unexpected exercise letter %q", r)
		}
	}
	fallback := NewTrainerEngine("en", []string{"!"}, 35)
	if len(fallback.GenerateExercise()) == 0 {
		t.Fatal("invalid saved selection must fall back to defaults")
	}
}
