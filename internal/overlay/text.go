package overlay

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// drawText draws s vertically centred on at.y; align sets whether at.x is the
// text's start or its centre.
func drawText(dst *ebiten.Image, font *text.GoTextFaceSource, s string, size float64,
	at point, align text.Align, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(at.x, at.y)
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	text.Draw(dst, s, &text.GoTextFace{Source: font, Size: size}, op)
}

// textWidth is how wide s is when drawn on one line.
func textWidth(font *text.GoTextFaceSource, s string, size float64) float64 {
	const singleLine = 0 // line spacing; unused for one line
	width, _ := text.Measure(s, &text.GoTextFace{Source: font, Size: size}, singleLine)
	return width
}
