package overlay

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// The settings menu, drawn inside the window at its top-left corner.
// Sizes are in screen points (multiplied by the device scale when drawn).
const (
	menuMargin     = 8
	menuWidth      = 230
	menuRowHeight  = 26
	menuTextSize   = 16
	menuTextInset  = 12
	menuCorner     = 6
	menuBorderSize = 1
)

type menu struct {
	open bool
}

type menuItem struct {
	label  string
	action func() // nil for an information-only row
}

// menuSize is the window size, in screen points, needed to show rows items.
func menuSize(rows int) (width, height int) {
	return menuWidth + 2*menuMargin, rows*menuRowHeight + 2*menuMargin
}

// menuItemAt returns the row under (x, y) in device pixels, or -1 if none.
func menuItemAt(x, y int, scale float64, rows int) int {
	px := float64(x)/scale - menuMargin
	py := float64(y)/scale - menuMargin
	if px < 0 || px >= menuWidth || py < 0 {
		return -1
	}
	if row := int(py / menuRowHeight); row < rows {
		return row
	}
	return -1
}

func drawMenu(dst *ebiten.Image, font *text.GoTextFaceSource, items []menuItem, scale float64) {
	panel := rect{
		x: menuMargin * scale,
		y: menuMargin * scale,
		w: menuWidth * scale,
		h: float64(len(items)*menuRowHeight) * scale,
	}
	shape := roundedRect(panel, menuCorner*scale, 0)
	fillShape(dst, shape, menuFill)
	strokeShape(dst, shape, menuBorderSize*scale, menuLine)

	x, y := ebiten.CursorPosition()
	hovered := menuItemAt(x, y, scale, len(items))
	for i, item := range items {
		top := panel.y + float64(i*menuRowHeight)*scale
		row := rect{panel.x, top, panel.w, menuRowHeight * scale}
		var ink color.Color = keyColor
		switch {
		case item.action == nil:
			ink = menuDimmed
		case i == hovered:
			fillShape(dst, roundedRect(row.inset(2*scale), menuCorner*scale, 0), menuHover)
		}
		at := point{row.x + menuTextInset*scale, row.center().y}
		drawText(dst, font, item.label, menuTextSize*scale, at, text.AlignStart, ink)
	}
}
