package trainer

import (
	"math/rand"
	"strings"
	"sync"
	"time"
	"unicode"

	"blindtyper/internal/layouts"
)

// Default letter queues according to requirements
var (
	DefaultENInitial = []rune{'e', 'n', 'i', 't', 'r', 'l'}
	DefaultENQueue   = []rune{'s', 'a', 'u', 'o', 'd', 'y', 'c', 'h', 'g', 'm', 'p', 'b', 'k', 'v', 'w', 'f', 'z', 'x', 'q', 'j'}

	DefaultRUInitial = []rune{'о', 'а', 'е', 'и', 'н', 'т'}
	DefaultRUQueue   = []rune{'р', 'с', 'л', 'в', 'к', 'п', 'м', 'у', 'д', 'я', 'ы', 'ь', 'з', 'б', 'г', 'й', 'ч', 'ю', 'х', 'ж', 'ш', 'ц', 'щ', 'ф', 'э', 'ъ'}
)

// KeystrokeSample stores timing and correctness for a single rune hit.
type KeystrokeSample struct {
	Delay   time.Duration
	Correct bool
}

// RuneStat tracks performance metrics over the last 20 keystrokes for a specific rune.
type RuneStat struct {
	Rune         rune
	Samples      []KeystrokeSample
	MaxSamples   int
	LastPress    time.Time
	CurrentWPM   float64
	Accuracy     float64
	TotalHits    int
	CorrectHits  int
}

func NewRuneStat(r rune) *RuneStat {
	return &RuneStat{
		Rune:       r,
		Samples:    make([]KeystrokeSample, 0, 20),
		MaxSamples: 20,
	}
}

// AddSample records a keystroke for this rune and updates WPM and Accuracy.
func (rs *RuneStat) AddSample(delay time.Duration, correct bool) {
	// Clamp delay to sensible typing intervals (60ms to 2500ms)
	if delay < 60*time.Millisecond {
		delay = 60 * time.Millisecond
	} else if delay > 2500*time.Millisecond {
		delay = 2500 * time.Millisecond
	}

	rs.Samples = append(rs.Samples, KeystrokeSample{Delay: delay, Correct: correct})
	if len(rs.Samples) > rs.MaxSamples {
		rs.Samples = rs.Samples[1:]
	}

	rs.TotalHits++
	if correct {
		rs.CorrectHits++
	}

	rs.recalculate()
}

func (rs *RuneStat) recalculate() {
	if len(rs.Samples) == 0 {
		rs.CurrentWPM = 0
		rs.Accuracy = 100.0
		return
	}

	var totalDelay time.Duration
	correctCount := 0
	for _, s := range rs.Samples {
		totalDelay += s.Delay
		if s.Correct {
			correctCount++
		}
	}

	avgDelaySec := (float64(totalDelay) / float64(len(rs.Samples))) / float64(time.Second)
	if avgDelaySec > 0 {
		// 1 character is 0.2 of a standard 5-character word
		// WPM = (0.2 words) / (avgDelaySec / 60) = 12 / avgDelaySec
		rs.CurrentWPM = 12.0 / avgDelaySec
	} else {
		rs.CurrentWPM = 0
	}

	rs.Accuracy = (float64(correctCount) / float64(len(rs.Samples))) * 100.0
}

func (rs *RuneStat) IsMastered(targetWPM float64) bool {
	// Need at least 10 samples to judge mastery
	if len(rs.Samples) < 10 {
		return false
	}
	return rs.CurrentWPM >= targetWPM && rs.Accuracy >= 94.0
}

// TrainerEngine manages progression, letter unlocking, and text generation.
type TrainerEngine struct {
	Language       string // "en" or "ru"
	UnlockedRunes  []rune
	LockedQueue    []rune
	FocusRune      rune
	TargetWPM      float64
	Stats          map[rune]*RuneStat
	LastKeyTime    time.Time
	rng            *rand.Rand
	mu             sync.Mutex
}

func NewTrainerEngine(lang string, savedUnlocked []string, targetWPM float64) *TrainerEngine {
	t := &TrainerEngine{
		Language:  lang,
		TargetWPM: targetWPM,
		Stats:     make(map[rune]*RuneStat),
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	t.initLetters(savedUnlocked)
	return t
}

func (t *TrainerEngine) initLetters(saved []string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	var initialPool []rune
	var fullQueue []rune

	if t.Language == "ru" {
		initialPool = append([]rune{}, DefaultRUInitial...)
		fullQueue = append([]rune{}, DefaultRUQueue...)
	} else {
		initialPool = append([]rune{}, DefaultENInitial...)
		fullQueue = append([]rune{}, DefaultENQueue...)
	}

	// If saved runes provided, restore them
	unlockedMap := make(map[rune]bool)
	if len(saved) > 0 {
		for _, s := range saved {
			runes := []rune(s)
			if len(runes) > 0 {
				r := unicode.ToLower(runes[0])
				unlockedMap[r] = true
				t.UnlockedRunes = append(t.UnlockedRunes, r)
			}
		}
	} else {
		for _, r := range initialPool {
			unlockedMap[r] = true
			t.UnlockedRunes = append(t.UnlockedRunes, r)
		}
	}

	// Build remaining locked queue
	for _, r := range fullQueue {
		if !unlockedMap[r] {
			t.LockedQueue = append(t.LockedQueue, r)
		}
	}

	// Focus rune is the last unlocked rune
	if len(t.UnlockedRunes) > 0 {
		t.FocusRune = t.UnlockedRunes[len(t.UnlockedRunes)-1]
	}

	// Initialize stats for all unlocked runes
	for _, r := range t.UnlockedRunes {
		if _, exists := t.Stats[r]; !exists {
			t.Stats[r] = NewRuneStat(r)
		}
	}
}

// RecordKeystroke registers timing between keystrokes for a rune.
func (t *TrainerEngine) RecordKeystroke(r rune, correct bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	low := unicode.ToLower(r)
	stat, ok := t.Stats[low]
	if !ok {
		// If rune is not in stats yet (e.g. punctuation/space), create or skip
		return
	}

	now := time.Now()
	var delay time.Duration
	if !t.LastKeyTime.IsZero() {
		delay = now.Sub(t.LastKeyTime)
	} else {
		delay = 350 * time.Millisecond // sensible initial guess
	}
	t.LastKeyTime = now

	stat.AddSample(delay, correct)
}

// ResetTimer resets the keystroke timer (e.g. after pause or error).
func (t *TrainerEngine) ResetTimer() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.LastKeyTime = time.Time{}
}

// CheckUnlock evaluates whether all current unlocked runes meet mastery criteria.
// If yes and locked queue is non-empty, unlocks next rune and returns (newRune, true).
func (t *TrainerEngine) CheckUnlock() (rune, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if len(t.LockedQueue) == 0 {
		return 0, false
	}

	for _, r := range t.UnlockedRunes {
		stat, ok := t.Stats[r]
		if !ok || !stat.IsMastered(t.TargetWPM) {
			return 0, false
		}
	}

	// All unlocked runes mastered! Unlock next rune
	newRune := t.LockedQueue[0]
	t.LockedQueue = t.LockedQueue[1:]
	t.UnlockedRunes = append(t.UnlockedRunes, newRune)
	t.FocusRune = newRune
	t.Stats[newRune] = NewRuneStat(newRune)

	return newRune, true
}

// SetTargetWPM updates target WPM.
func (t *TrainerEngine) SetTargetWPM(target float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if target < 15.0 {
		target = 15.0
	} else if target > 150.0 {
		target = 150.0
	}
	t.TargetWPM = target
}

// GetUnlockedRunes returns a copy of unlocked runes.
func (t *TrainerEngine) GetUnlockedRunes() []rune {
	t.mu.Lock()
	defer t.mu.Unlock()
	res := make([]rune, len(t.UnlockedRunes))
	copy(res, t.UnlockedRunes)
	return res
}

// IsRuneUnlocked checks whether a given rune is currently unlocked in the trainer.
func (t *TrainerEngine) IsRuneUnlocked(r rune) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.Stats[unicode.ToLower(r)]
	return ok
}

// GetUnlockedStrings returns unlocked runes as []string for JSON saving.
func (t *TrainerEngine) GetUnlockedStrings() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	res := make([]string, len(t.UnlockedRunes))
	for i, r := range t.UnlockedRunes {
		res[i] = string(r)
	}
	return res
}

// GetStatsCopy returns a snapshot of stats for rendering UI progress bars.
func (t *TrainerEngine) GetStatsCopy() []*RuneStat {
	t.mu.Lock()
	defer t.mu.Unlock()

	res := make([]*RuneStat, 0, len(t.UnlockedRunes))
	for _, r := range t.UnlockedRunes {
		if s, ok := t.Stats[r]; ok {
			cp := *s
			res = append(res, &cp)
		}
	}
	return res
}

// GenerateExercise produces a training text of ~25 words strictly using unlocked runes,
// ensuring the focus rune is present in >= 60% of words.
func (t *TrainerEngine) GenerateExercise() []rune {
	t.mu.Lock()
	defer t.mu.Unlock()

	unlockedSet := make(map[rune]bool)
	for _, r := range t.UnlockedRunes {
		unlockedSet[r] = true
	}

	// 1. Filter dictionary words that ONLY contain unlocked runes
	var dict []string
	if t.Language == "ru" {
		dict = layouts.RussianWords
	} else {
		dict = layouts.EnglishWords
	}

	var validDictWords []string
	var focusDictWords []string
	for _, w := range dict {
		clean := layouts.CleanWord(w)
		runes := []rune(clean)
		if len(runes) < 2 {
			continue
		}
		allIn := true
		hasFocus := false
		for _, r := range runes {
			if !unlockedSet[r] {
				allIn = false
				break
			}
			if r == t.FocusRune {
				hasFocus = true
			}
		}
		if allIn {
			validDictWords = append(validDictWords, clean)
			if hasFocus {
				focusDictWords = append(focusDictWords, clean)
			}
		}
	}

	// 2. Identify vowels and consonants among unlocked runes for pseudo-word generator
	vowels := t.getUnlockedVowels(unlockedSet)
	consonants := t.getUnlockedConsonants(unlockedSet)

	wordCount := 28
	words := make([]string, 0, wordCount)

	for i := 0; i < wordCount; i++ {
		// Must include focus rune in >= 60% of words
		requireFocus := (i%5 != 0) // 80% have focus rune

		var word string
		// Try using dictionary words if sufficient variety exists
		if requireFocus && len(focusDictWords) >= 5 && t.rng.Float32() < 0.65 {
			word = focusDictWords[t.rng.Intn(len(focusDictWords))]
		} else if !requireFocus && len(validDictWords) >= 5 && t.rng.Float32() < 0.65 {
			word = validDictWords[t.rng.Intn(len(validDictWords))]
		} else {
			// Generate pseudo-word (syllabic 3-6 characters)
			word = t.generatePseudoWord(vowels, consonants, requireFocus)
		}
		words = append(words, word)
	}

	joined := strings.Join(words, " ")
	return []rune(joined)
}

func (t *TrainerEngine) getUnlockedVowels(unlocked map[rune]bool) []rune {
	var ruVowels = []rune{'а', 'е', 'ё', 'и', 'о', 'у', 'ы', 'э', 'ю', 'я'}
	var enVowels = []rune{'a', 'e', 'i', 'o', 'u', 'y'}

	check := enVowels
	if t.Language == "ru" {
		check = ruVowels
	}

	var res []rune
	for _, v := range check {
		if unlocked[v] {
			res = append(res, v)
		}
	}
	if len(res) == 0 {
		// Fallback to any unlocked
		for r := range unlocked {
			res = append(res, r)
		}
	}
	return res
}

func (t *TrainerEngine) getUnlockedConsonants(unlocked map[rune]bool) []rune {
	vowelMap := make(map[rune]bool)
	for _, v := range t.getUnlockedVowels(unlocked) {
		vowelMap[v] = true
	}

	var res []rune
	for r := range unlocked {
		if !vowelMap[r] {
			res = append(res, r)
		}
	}
	if len(res) == 0 {
		for r := range unlocked {
			res = append(res, r)
		}
	}
	return res
}

func (t *TrainerEngine) generatePseudoWord(vowels, consonants []rune, requireFocus bool) string {
	length := 3 + t.rng.Intn(4) // 3 to 6 runes
	res := make([]rune, length)

	// Alternate consonant - vowel - consonant
	startWithConsonant := t.rng.Intn(2) == 0
	for i := 0; i < length; i++ {
		isConsonant := (i%2 == 0) == startWithConsonant
		if isConsonant && len(consonants) > 0 {
			res[i] = consonants[t.rng.Intn(len(consonants))]
		} else if len(vowels) > 0 {
			res[i] = vowels[t.rng.Intn(len(vowels))]
		} else {
			res[i] = t.UnlockedRunes[t.rng.Intn(len(t.UnlockedRunes))]
		}
	}

	if requireFocus && t.FocusRune != 0 {
		has := false
		for _, r := range res {
			if r == t.FocusRune {
				has = true
				break
			}
		}
		if !has {
			// Replace a random rune with focus rune
			idx := t.rng.Intn(length)
			res[idx] = t.FocusRune
		}
	}

	return string(res)
}
