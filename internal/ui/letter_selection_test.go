package ui

import (
	"testing"

	"blindtyper/internal/state"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestKeyboardLetterClickChangesSelection(t *testing.T) {
	for _, scale := range []int{1, 2} {
		t.Run(string(rune('0'+scale)), func(t *testing.T) {
			ren, err := NewUIRenderer()
			if err != nil {
				t.Fatal(err)
			}
			s := state.NewAppState()
			s.SwitchMode(state.ModeTrainer)
			s.SwitchLanguage(state.LangEN)
			screen := ebiten.NewImage(1280*scale, 800*scale)
			ren.Render(screen, s, 1280*scale, 800*scale)
			var key ClickableRegion
			found := false
			for _, region := range ren.Clickables {
				if region.ID == "trainer_letter_z" {
					key, found = region, true
				}
			}
			if !found {
				t.Fatal("keyboard letter has no click target")
			}
			before := s.Trainer.IsRuneUnlocked('z')
			if !ren.HandleClick(int(key.X+key.Width/2), int(key.Y+key.Height/2)) {
				t.Fatal("keyboard click was not handled")
			}
			if s.Trainer.IsRuneUnlocked('z') == before {
				t.Fatal("click did not toggle letter")
			}

			// Replace a letter without changing the total number of selected letters.
			s.SelectAllTrainerLetters()
			s.ToggleTrainerLetter('a')
			ren.Render(screen, s, 1280*scale, 800*scale)
			previousCache := ren.cachedKeyboard
			s.ToggleTrainerLetter('a')
			s.ToggleTrainerLetter('b')
			ren.Render(screen, s, 1280*scale, 800*scale)
			if previousCache == ren.cachedKeyboard {
				t.Fatal("same-size selection change did not refresh keyboard")
			}
			s.IsStatsOpen = true
			ren.Render(screen, s, 1280*scale, 800*scale)
			for _, region := range ren.Clickables {
				if region.ID == "trainer_letter_z" {
					t.Fatal("modal must block selection targets")
				}
			}
			s.IsStatsOpen = false
			s.SwitchMode(state.ModeTest)
			ren.Render(screen, s, 1280*scale, 800*scale)
			for _, region := range ren.Clickables {
				if region.ID == "trainer_letter_z" {
					t.Fatal("speed test must not expose selection")
				}
			}
		})
	}
}
