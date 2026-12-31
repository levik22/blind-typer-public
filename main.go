package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"blindtyper/internal/state"
	"blindtyper/internal/ui"
)

const (
	BaseScreenWidth  = 1280
	BaseScreenHeight = 800
)

//go:embed LICENSE
var projectLicense string

//go:embed THIRD_PARTY_NOTICES.txt
var thirdPartyNotices string

type Game struct {
	state      *state.AppState
	renderer   *ui.UIRenderer
	lastUpdate time.Time
	inputChars []rune
}

func NewGame() (*Game, error) {
	renderer, err := ui.NewUIRenderer()
	if err != nil {
		return nil, err
	}

	appState := state.NewAppState()

	return &Game{
		state:      appState,
		renderer:   renderer,
		lastUpdate: time.Now(),
		inputChars: make([]rune, 0, 16),
	}, nil
}

func (g *Game) Update() error {
	now := time.Now()
	dt := float32(now.Sub(g.lastUpdate).Seconds())
	if dt <= 0 || dt > 0.1 {
		dt = 1.0 / 60.0 // clamp dt in case of pause/lag
	}
	g.lastUpdate = now

	// 1. Mouse interactions
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		g.renderer.HandleClick(mx, my)
	}

	// 2. Global Hotkeys
	// Statistics toggle: F3
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		g.state.ToggleStats()
	}

	// Language toggle: F2
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		if g.state.Language == state.LangEN {
			g.state.SwitchLanguage(state.LangRU)
		} else {
			g.state.SwitchLanguage(state.LangEN)
		}
	}

	// Escape: Close stats modal or reset session
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.state.IsStatsOpen {
			g.state.ToggleStats()
		} else {
			g.state.ResetSession()
		}
	}

	// Restart / Tab Hotkeys
	if g.state.IsCompleted {
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.state.ResetSession()
		}
	} else if !g.state.IsStatsOpen {
		// If Tab pressed during normal typing, toggle language
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			if g.state.Language == state.LangEN {
				g.state.SwitchLanguage(state.LangRU)
			} else {
				g.state.SwitchLanguage(state.LangEN)
			}
		}
	}

	// 3. Backspace and Character typing input (only when test is active and no modal is open)
	if !g.state.IsCompleted && !g.state.IsStatsOpen {
		bkDuration := inpututil.KeyPressDuration(ebiten.KeyBackspace)
		if bkDuration == 1 || (bkDuration >= 20 && bkDuration%3 == 0) {
			g.state.ProcessBackspace()
			g.state.TriggerSpecialKeyAnimation("Backspace")
		}

		g.inputChars = ebiten.AppendInputChars(g.inputChars[:0])
		for _, r := range g.inputChars {
			if r >= 32 || r == '\n' {
				if r == '\n' {
					r = ' ' // map Enter in input stream to space
				}
				g.state.ProcessRuneInput(r)
				g.state.TriggerKeyAnimation(r)
				if r == ' ' {
					g.state.TriggerSpecialKeyAnimation("Space")
				}
			}
		}
	}

	// 4. Update physics, animations, and metrics
	g.state.UpdateTick(dt)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	b := screen.Bounds()
	g.renderer.Render(screen, g.state, b.Dx(), b.Dy())
}

// Layout implements HiDPI native Retina resolution.
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	if scale <= 0 {
		scale = 1.0
	}
	return int(float64(outsideWidth) * scale), int(float64(outsideHeight) * scale)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--licenses" {
		fmt.Printf("%s\n%s", projectLicense, thirdPartyNotices)
		return
	}

	ebiten.SetWindowSize(BaseScreenWidth, BaseScreenHeight)
	ebiten.SetWindowTitle("Blind Typer — Minimalist Touch Typing & Speed Test")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(60) // Stable 60 FPS without GLFW VSync throttling

	game, err := NewGame()
	if err != nil {
		log.Fatalf("Initialization failed: %v", err)
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatalf("Game loop error: %v", err)
	}
}
