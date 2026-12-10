// Package overlay is the on-screen keyboard window, drawn with Ebitengine.
package overlay

import (
	"bytes"
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/paulleephp/keyboard-overlay/assets"
	"github.com/paulleephp/keyboard-overlay/internal/input"
	"github.com/paulleephp/keyboard-overlay/internal/keys"
	"github.com/paulleephp/keyboard-overlay/internal/settings"
)

// Title is the window title, also the window name in OBS capture lists.
const Title = "Keyboard Overlay"

// Game is the overlay. Ebitengine calls Update 60 times a second; Draw only
// repaints when something changed.
type Game struct {
	state        *input.State
	settings     settings.Settings
	settingsPath string
	font         *text.GoTextFaceSource

	layout  keys.Layout
	pressed map[keys.Key]bool
	problem string // why keys aren't captured; "" when fine
	seen    uint64 // state version last read

	fade   fader
	drag   dragger
	menu   menu
	window windowState // size and level last sent to the OS
	screen image.Point // screen size last drawn

	dirty   bool // repaint on the next Draw
	started bool
	quit    bool
}

// Run opens the overlay window and blocks until it's closed.
func Run(state *input.State, s settings.Settings, settingsPath string) error {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(assets.KeyFont))
	if err != nil {
		return err
	}
	g := &Game{
		state:        state,
		settings:     s,
		settingsPath: settingsPath,
		font:         font,
		layout:       keys.Build(s.Sections),
		fade:         newFader(),
		dirty:        true,
	}
	configureWindow(s, g.layout)
	return ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{
		ScreenTransparent: true,
		SingleThread:      true, // keeps Update on the main thread, which RequestAccess needs
	})
}

// Update reads input and window events; it never draws.
func (g *Game) Update() error {
	if !g.started {
		input.RequestAccess() // must happen after launch, on the main thread
		g.started = true
	}
	g.readState()
	g.handlePointer()
	g.syncWindow()
	if g.fade.step(g.pressed) || g.menu.open {
		g.dirty = true
	}
	if g.quit {
		return ebiten.Termination
	}
	return nil
}

// Draw repaints only when needed; otherwise the previous frame stays on screen.
func (g *Game) Draw(screen *ebiten.Image) {
	if size := screen.Bounds().Size(); size != g.screen {
		g.screen = size
		g.dirty = true
	}
	if !g.dirty {
		return
	}
	g.dirty = false
	screen.Clear()

	scale := deviceScale()
	u := unitPx * g.settings.Scale * scale
	drawBackground(screen, u, g.settings.Background)
	drawKeyboard(screen, g.font, g.layout, g.pressed, g.fade, point{padding * u, padding * u}, u)
	if g.problem != "" {
		drawNotice(screen, g.font, g.problem, scale)
	}
	if g.menu.open {
		drawMenu(screen, g.font, g.menuItems(), scale)
	}
}

// Layout is required by Ebitengine; LayoutF below is what it actually uses.
func (g *Game) Layout(width, height int) (int, int) {
	w, h := g.LayoutF(float64(width), float64(height))
	return int(w), int(h)
}

// LayoutF draws in device pixels so the overlay stays sharp on high-DPI screens.
func (g *Game) LayoutF(width, height float64) (float64, float64) {
	s := deviceScale()
	return width * s, height * s
}

// readState picks up key changes from the capture goroutine.
func (g *Game) readState() {
	v := g.state.Version()
	if v == g.seen && g.pressed != nil {
		return
	}
	g.seen = v
	g.pressed, g.problem = g.state.Snapshot()
	g.dirty = true
}

func (g *Game) save() {
	if err := g.settings.Save(g.settingsPath); err != nil {
		log.Printf("saving settings: %v", err)
	}
}

func deviceScale() float64 {
	return ebiten.Monitor().DeviceScaleFactor()
}
