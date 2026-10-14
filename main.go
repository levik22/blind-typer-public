package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"blindtyper/internal/state"
	"blindtyper/internal/ui"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 800
)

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
	// Language toggle: F2 or Tab (when not in completed modal)
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		if g.state.Language == state.LangEN {
			g.state.SwitchLanguage(state.LangRU)
		} else {
			g.state.SwitchLanguage(state.LangEN)
		}
	}

	// Restart Hotkeys: Tab or Enter (if results modal is open)
	if g.state.IsCompleted {
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.state.ResetSession()
		}
	} else {
		// If Tab pressed during normal typing, toggle language
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			if g.state.Language == state.LangEN {
				g.state.SwitchLanguage(state.LangRU)
			} else {
				g.state.SwitchLanguage(state.LangEN)
			}
		}
	}

	// Reset on Escape
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.state.ResetSession()
	}

	// 3. Backspace and Character typing input (only when test is active)
	if !g.state.IsCompleted {
		bkDuration := inpututil.KeyPressDuration(ebiten.KeyBackspace)
		if bkDuration == 1 || (bkDuration >= 20 && bkDuration%3 == 0) {
			g.state.ProcessBackspace()
			g.state.TriggerSpecialKeyAnimation("Backspace")
		}

		g.inputChars = ebiten.AppendInputChars(g.inputChars[:0])
		for _, r := range g.inputChars {
			// Filter control runes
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

	// 5. Update physics, animations, and metrics
	g.state.UpdateTick(dt)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Render(screen, g.state, ScreenWidth, ScreenHeight)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return ScreenWidth, ScreenHeight
}

func main() {
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowTitle("Blind Typer — Minimalist Touch Typing & Speed Test")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(ebiten.SyncWithFPS) // Silky smooth 60/120 FPS on ProMotion

	game, err := NewGame()
	if err != nil {
		log.Fatalf("Initialization failed: %v", err)
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatalf("Game loop error: %v", err)
	}
}
