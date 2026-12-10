package settings

import "image/color"

// Background is what's drawn behind the keys.
type Background string

// Backgrounds, in menu order.
const (
	Black       Background = "black"
	Transparent Background = "transparent"
	GreenScreen Background = "green-screen"
)

// Backgrounds lists every choice, in menu order.
var Backgrounds = []Background{Black, Transparent, GreenScreen}

// Name is the text shown in the menu.
func (b Background) Name() string {
	switch b {
	case Transparent:
		return "Transparent"
	case GreenScreen:
		return "Green screen"
	default:
		return "Black"
	}
}

// Color is the fill colour; ok is false for a see-through window.
func (b Background) Color() (c color.Color, ok bool) {
	switch b {
	case Transparent:
		return nil, false
	case GreenScreen:
		return color.RGBA{G: 255, A: 255}, true
	default:
		return color.Black, true
	}
}
