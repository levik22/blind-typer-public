package state

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"blindtyper/internal/config"
	"blindtyper/internal/trainer"
)

func TestTrainerLetterSelectionPersistsPerLanguage(t *testing.T) {
	s := NewAppState()
	s.SwitchMode(ModeTrainer)
	for _, r := range s.Trainer.GetUnlockedRunes() {
		if r == 'z' {
			s.ToggleTrainerLetter('z')
		}
	}
	s.ProcessRuneInput(s.TargetRunes[0])
	s.ToggleTrainerLetter('z')
	if s.IsStarted || s.CursorIndex != 0 || !s.Trainer.IsRuneUnlocked('z') {
		t.Fatal("selecting a letter must restart with the new selection")
	}
	s.Config.UnlockedRU = []string{"о", "а", "е", "и", "н", "т"}
	s.SwitchLanguage(LangRU)
	s.ToggleTrainerLetter('ё')
	// The default RU selection never contains ё.
	if !s.Trainer.IsRuneUnlocked('ё') {
		t.Fatal("ё must be selectable")
	}
	s.SwitchLanguage(LangEN)
	if !s.Trainer.IsRuneUnlocked('z') {
		t.Fatal("EN selection was lost on language switch")
	}
	data, err := os.ReadFile(config.GetConfigFilePath())
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		t.Fatal(err)
	}
	ru := trainer.NewTrainerEngine("ru", cfg.UnlockedRU, cfg.TargetWPM)
	if !ru.IsRuneUnlocked('ё') {
		t.Fatal("RU selection was not persisted")
	}
}

func TestTrainerCompletionDoesNotAddLetters(t *testing.T) {
	s := NewAppState()
	s.SwitchMode(ModeTrainer)
	s.Language = LangEN
	s.Trainer = trainer.NewTrainerEngine("en", nil, 35)
	before := string(s.Trainer.GetUnlockedRunes())
	for _, st := range s.Trainer.GetStatsCopy() {
		for i := 0; i < 15; i++ {
			s.Trainer.Stats[st.Rune].AddSample(60*time.Millisecond, true)
		}
	}
	s.TargetRunes = []rune("e")
	s.ProcessRuneInput('e')
	if got := string(s.Trainer.GetUnlockedRunes()); got != before {
		t.Fatalf("completion changed manual selection: %q -> %q", before, got)
	}
}

func TestLetterSelectionDisabledOutsideTrainer(t *testing.T) {
	s := NewAppState()
	s.SwitchMode(ModeTest)
	before := string(s.Trainer.GetUnlockedRunes())
	s.ToggleTrainerLetter('z')
	s.SelectAllTrainerLetters()
	if string(s.Trainer.GetUnlockedRunes()) != before {
		t.Fatal("speed test must not change trainer selection")
	}
	s.SwitchMode(ModeTrainer)
	s.IsStatsOpen = true
	s.ToggleTrainerLetter('z')
	s.SelectAllTrainerLetters()
	if string(s.Trainer.GetUnlockedRunes()) != before {
		t.Fatal("statistics modal must block selection")
	}
}
