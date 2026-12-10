package overlay

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/paulleephp/keyboard-overlay/internal/settings"
)

// handlePointer: right-click toggles the menu, left-click picks a menu item,
// and dragging anywhere else moves the window.
func (g *Game) handlePointer() {
	scale := deviceScale()
	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
		g.menu.open = !g.menu.open
		g.dirty = true
	case g.menu.open:
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.clickMenu(scale)
		}
	default:
		if g.drag.update(scale) {
			g.rememberPosition()
		}
	}
}

// clickMenu runs the clicked item, or closes the menu when clicking outside it.
func (g *Game) clickMenu(scale float64) {
	items := g.menuItems()
	x, y := ebiten.CursorPosition()
	i := menuItemAt(x, y, scale, len(items))
	switch {
	case i < 0:
		g.menu.open = false
	case items[i].action != nil:
		items[i].action()
		g.save()
	}
	g.dirty = true
}

func (g *Game) rememberPosition() {
	x, y := ebiten.WindowPosition()
	g.settings.Position = &settings.Position{X: x, Y: y}
	g.save()
}

// dragger moves the borderless window while the left button is held.
type dragger struct {
	active         bool
	startX, startY int // cursor position at the press, in device pixels
}

// update follows the cursor and reports true when a drag has just ended.
func (d *dragger) update(scale float64) (ended bool) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		d.active = true
		d.startX, d.startY = ebiten.CursorPosition()
	}
	if !d.active {
		return false
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		d.active = false
		return true
	}
	// The cursor is measured from the window's corner, so moving the window by
	// the cursor's offset brings the cursor back to where the drag started.
	x, y := ebiten.CursorPosition()
	dx := int(math.Round(float64(x-d.startX) / scale))
	dy := int(math.Round(float64(y-d.startY) / scale))
	if dx != 0 || dy != 0 {
		wx, wy := ebiten.WindowPosition()
		ebiten.SetWindowPosition(wx+dx, wy+dy)
	}
	return false
}
