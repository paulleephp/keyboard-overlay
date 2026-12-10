package overlay

import (
	"bytes"
	"image"
	"image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/paulleephp/keyboard-overlay/assets"
	"github.com/paulleephp/keyboard-overlay/internal/keys"
	"github.com/paulleephp/keyboard-overlay/internal/settings"
)

type windowState struct {
	width, height int
	floating      bool
}

// configureWindow sets up the borderless, transparent overlay window.
func configureWindow(s settings.Settings, l keys.Layout) {
	ebiten.SetWindowTitle(Title)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)
	ebiten.SetWindowFloating(s.AlwaysOnTop)
	ebiten.SetScreenClearedEveryFrame(false) // lets Draw skip frames when nothing changed
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetWindowSize(windowSize(l, s.Scale))
	if s.Position != nil {
		ebiten.SetWindowPosition(s.Position.X, s.Position.Y)
	}
	if icon, err := png.Decode(bytes.NewReader(assets.Icon)); err == nil {
		ebiten.SetWindowIcon([]image.Image{icon})
	}
}

// syncWindow applies settings changes to the window (size, always-on-top).
func (g *Game) syncWindow() {
	g.layout = keys.Build(g.settings.Sections)
	w, h := windowSize(g.layout, g.settings.Scale)
	if g.menu.open {
		mw, mh := menuSize(len(g.menuItems()))
		w, h = max(w, mw), max(h, mh)
	}
	want := windowState{
		width:    w,
		height:   h,
		floating: g.settings.AlwaysOnTop,
	}
	if want == g.window {
		return
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowFloating(want.floating)
	g.window = want
	g.dirty = true
}

// windowSize is the window size, in screen points, needed to show l at scale.
func windowSize(l keys.Layout, scale float64) (width, height int) {
	u := unitPx * scale
	width = int(math.Round((keyUnits(l.Width) + 2*padding) * u))
	height = int(math.Round((keyUnits(l.Height) + 2*padding) * u))
	return width, height
}

// keyUnits converts layout quarters to key units.
func keyUnits(quarters int) float64 {
	return float64(quarters) / keys.QuartersPerKey
}
