package overlay

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Sizes in screen points (multiplied by the device scale when drawn).
const (
	noticeTextSize    = 15
	noticePadding     = 14
	noticeLineSpacing = 1.35 // line height, × text size
	noticeBorder      = 1.5
	noticeCorner      = 8
)

// drawNotice shows a warning box (e.g. "grant permission") centred in the window.
func drawNotice(dst *ebiten.Image, font *text.GoTextFaceSource, message string, scale float64) {
	lines := strings.Split(message, "\n")
	size := noticeTextSize * scale
	lineHeight := size * noticeLineSpacing
	pad := noticePadding * scale

	widest := 0.0
	for _, line := range lines {
		widest = max(widest, textWidth(font, line, size))
	}
	screen := dst.Bounds().Size()
	box := rect{w: widest + 2*pad, h: float64(len(lines))*lineHeight + 2*pad}
	box.x = (float64(screen.X) - box.w) / 2
	box.y = (float64(screen.Y) - box.h) / 2

	shape := roundedRect(box, noticeCorner*scale, 0)
	fillShape(dst, shape, noticeFill)
	strokeShape(dst, shape, noticeBorder*scale, noticeLine)
	for i, line := range lines {
		at := point{box.center().x, box.y + pad + (float64(i)+0.5)*lineHeight}
		drawText(dst, font, line, size, at, text.AlignCenter, keyColor)
	}
}
