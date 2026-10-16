package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"blindtyper/internal/state"
)

func BenchmarkRender(b *testing.B) {
	ren, err := NewUIRenderer()
	if err != nil {
		b.Fatal(err)
	}
	s := state.NewAppState()
	screen := ebiten.NewImage(2560, 1600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ren.Render(screen, s, 2560, 1600)
	}
}
