package ui

import (
	"bytes"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestAppleFonts(t *testing.T) {
	paths := []string{
		"/System/Library/Fonts/SFNSMono.ttf",
		"/System/Library/Fonts/SFNS.ttf",
		"/System/Library/Fonts/SFCompact.ttf",
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Logf("Could not read %s: %v", p, err)
			continue
		}
		src, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			t.Logf("Failed parsing %s: %v", p, err)
			continue
		}
		t.Logf("SUCCESS: loaded %s, %v", p, src)
	}
}
