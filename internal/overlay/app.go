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

// app is the overlay window. Ebitengine calls Update 60 times a second; Draw
// only repaints when something changed. (Ebitengine began as a game engine, so
// its API calls this an ebiten.Game and starts it with RunGame.)
type app struct {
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
	a := &app{
		state:        state,
		settings:     s,
		settingsPath: settingsPath,
		font:         font,
		layout:       keys.Build(s.Sections),
		fade:         newFader(),
		dirty:        true,
	}
	configureWindow(s, a.layout)
	return ebiten.RunGameWithOptions(a, &ebiten.RunGameOptions{
		ScreenTransparent: true,
		SingleThread:      true, // keeps Update on the main thread, which RequestAccess needs
	})
}

// Update reads input and window events; it never draws.
func (a *app) Update() error {
	if !a.started {
		input.RequestAccess() // must happen after launch, on the main thread
		a.started = true
	}
	a.readState()
	a.handlePointer()
	a.syncWindow()
	if a.fade.step(a.pressed) || a.menu.open {
		a.dirty = true
	}
	if a.quit {
		return ebiten.Termination
	}
	return nil
}

// Draw repaints only when needed; otherwise the previous frame stays on screen.
func (a *app) Draw(screen *ebiten.Image) {
	if size := screen.Bounds().Size(); size != a.screen {
		a.screen = size
		a.dirty = true
	}
	if !a.dirty {
		return
	}
	a.dirty = false
	screen.Clear()

	scale := deviceScale()
	u := unitPx * a.settings.Scale * scale
	drawBackground(screen, u, a.settings.Background)
	drawKeyboard(screen, a.font, a.layout, a.pressed, a.fade, point{padding * u, padding * u}, u)
	if a.problem != "" {
		drawNotice(screen, a.font, a.problem, scale)
	}
	if a.menu.open {
		drawMenu(screen, a.font, a.menuItems(), scale)
	}
}

// Layout is required by Ebitengine; LayoutF below is what it actually uses.
func (a *app) Layout(width, height int) (int, int) {
	w, h := a.LayoutF(float64(width), float64(height))
	return int(w), int(h)
}

// LayoutF draws in device pixels so the overlay stays sharp on high-DPI screens.
func (a *app) LayoutF(width, height float64) (float64, float64) {
	s := deviceScale()
	return width * s, height * s
}

// readState picks up key changes from the capture goroutine.
func (a *app) readState() {
	v := a.state.Version()
	if v == a.seen && a.pressed != nil {
		return
	}
	a.seen = v
	a.pressed, a.problem = a.state.Snapshot()
	a.dirty = true
}

func (a *app) save() {
	if err := a.settings.Save(a.settingsPath); err != nil {
		log.Printf("saving settings: %v", err)
	}
}

func deviceScale() float64 {
	return ebiten.Monitor().DeviceScaleFactor()
}
