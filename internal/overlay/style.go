package overlay

import "image/color"

// Keyboard sizes are in key units (1 = one letter key). They are multiplied by
// u, the pixels per key unit, which grows with the Size setting.
const (
	unitPx                 = 46.0 // pixels per key unit at 100 % on a 1× screen
	padding                = 0.3  // space around the keyboard
	keyGap                 = 0.12 // empty space between neighbouring keys
	keyCornerRadius        = 0.16
	keyOutlineWidth        = 0.05
	minOutlinePx           = 1.5
	keySlant               = 0.2  // sideways lean per unit of height (about 11°)
	charTextSize           = 0.56 // single characters: "A", "!"
	wordTextSize           = 0.36 // words: "SHIFT"
	textSideMargin         = 0.1  // space between a label and the key's sides
	arrowSize              = 0.17 // distance from an arrow triangle's centre to its tip
	arrowBack              = 0.7  // triangle base distance behind the centre, × arrowSize
	backgroundCornerRadius = 0.25
	fadeSeconds            = 0.06 // how long a key takes to fade between up and down
	cornerPoints           = 6    // points per rounded corner; more = smoother
)

var (
	keyColor   = color.White
	noticeFill = color.NRGBA{A: 230}
	noticeLine = color.NRGBA{R: 255, G: 214, A: 255}
	menuFill   = color.NRGBA{R: 28, G: 28, B: 30, A: 245}
	menuLine   = color.NRGBA{R: 80, G: 80, B: 84, A: 255}
	menuHover  = color.NRGBA{R: 60, G: 60, B: 66, A: 255}
	menuDimmed = color.NRGBA{R: 150, G: 150, B: 155, A: 255}
)
