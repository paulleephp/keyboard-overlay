package overlay

import (
	"image/color"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
	"github.com/paulleephp/keyboard-overlay/internal/settings"
)

func drawBackground(dst *ebiten.Image, u float64, bg settings.Background) {
	c, ok := bg.Color()
	if !ok {
		return
	}
	size := dst.Bounds().Size()
	window := rect{0, 0, float64(size.X), float64(size.Y)}
	fillShape(dst, roundedRect(window, backgroundCornerRadius*u, 0), c)
}

// drawKeyboard draws every key; origin is the keyboard's top-left corner.
func drawKeyboard(dst *ebiten.Image, font *text.GoTextFaceSource, l keys.Layout,
	pressed map[keys.Key]bool, fade fader, origin point, u float64) {
	shift := pressed[keys.LShift] || pressed[keys.RShift]
	for _, p := range l.Keys {
		slot := rect{origin.x + keyUnits(p.X)*u, origin.y + keyUnits(p.Y)*u, keyUnits(p.W) * u, u}
		// Shrink each side by half the gap so neighbours end up keyGap apart.
		r := slot.inset(keyGap / 2 * u)
		ink := drawKeyCap(dst, r, u, fade.level(p.Key))
		if p.Key.IsArrow() {
			drawArrow(dst, r.center(), arrowSize*u, p.Key, ink)
		} else {
			drawLabel(dst, font, r, u, keys.Label(p.Key, shift), ink)
		}
	}
}

// drawKeyCap draws a slanted outline plus a white fill that fades in as the
// key goes down (0 = up, 1 = down). It returns the label colour: white when
// up, black when down.
func drawKeyCap(dst *ebiten.Image, r rect, u, down float64) color.Color {
	width := max(keyOutlineWidth*u, minOutlinePx)
	// Inset by half the line width so the outline's outer edge sits on r.
	outline := roundedRect(r.inset(width/2), keyCornerRadius*u, keySlant)
	if down > 0 {
		fillShape(dst, outline, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(255 * down)})
	}
	strokeShape(dst, outline, width, keyColor)
	return color.Gray{Y: uint8(255 * (1 - down))}
}

// drawLabel centres the label on the key, shrinking it if it's too wide.
func drawLabel(dst *ebiten.Image, font *text.GoTextFaceSource, r rect, u float64,
	label string, ink color.Color) {
	if label == "" {
		return
	}
	size := wordTextSize * u
	if utf8.RuneCountInString(label) == 1 {
		size = charTextSize * u
	}
	maxWidth := r.w - 2*textSideMargin*u
	if w := textWidth(font, label, size); w > maxWidth {
		size *= maxWidth / w
	}
	drawText(dst, font, label, size, r.center(), text.AlignCenter, ink)
}

// drawArrow draws a filled triangle pointing the arrow key's way.
func drawArrow(dst *ebiten.Image, c point, size float64, k keys.Key, ink color.Color) {
	fx, fy := direction(k)
	sx, sy := -fy, fx // sideways: forward turned 90°
	tip := point{c.x + fx*size, c.y + fy*size}
	base := point{c.x - fx*size*arrowBack, c.y - fy*size*arrowBack}
	triangle := []point{
		tip,
		{base.x + sx*size, base.y + sy*size},
		{base.x - sx*size, base.y - sy*size},
	}
	for i, p := range triangle {
		triangle[i] = skew(p, c.y, keySlant)
	}
	fillShape(dst, triangle, ink)
}

// direction is the unit vector an arrow key points along (y grows downward).
func direction(k keys.Key) (x, y float64) {
	switch k {
	case keys.Up:
		return 0, -1
	case keys.Down:
		return 0, 1
	case keys.Left:
		return -1, 0
	default:
		return 1, 0
	}
}
