package keys

import "runtime"

// QuartersPerKey is the layout's unit: positions and sizes are whole numbers
// of quarter keys, so a 1.25-wide key is 5 and a letter key is 4.
const QuartersPerKey = 4

const (
	navX              = 61 // left edge of the navigation / arrow cluster (15.25 keys)
	mainWidth         = 60 // every main row adds up to 15 keys
	functionRowHeight = 5  // the function row plus the gap below it (1.25 keys)
	rowHeight         = QuartersPerKey
)

// Sections are the optional parts of the keyboard.
type Sections struct {
	FunctionRow bool `json:"function_row"`
	Navigation  bool `json:"navigation"`
	Arrows      bool `json:"arrows"`
}

// AllSections shows everything.
func AllSections() Sections {
	return Sections{
		FunctionRow: true,
		Navigation:  true,
		Arrows:      true,
	}
}

// Placed is a key at a position; X, Y and W are in quarter keys.
type Placed struct {
	Key     Key
	X, Y, W int
}

// Layout is every visible key plus the overall size, in quarter keys.
type Layout struct {
	Keys          []Placed
	Width, Height int
}

// Esc and F1–F12 in four groups, each starting at x.
var functionRow = []struct {
	x    int
	keys []Key
}{
	{0, []Key{Esc}},
	{8, []Key{F1, F2, F3, F4}},
	{26, []Key{F5, F6, F7, F8}},
	{44, []Key{F9, F10, F11, F12}},
}

var mainRows = [][]Key{
	{Grave, D1, D2, D3, D4, D5, D6, D7, D8, D9, D0, Minus, Equal, Backspace},
	{Tab, Q, W, E, R, T, Y, U, I, O, P, LBracket, RBracket, Backslash},
	{Caps, A, S, D, F, G, H, J, K, L, Semicolon, Quote, Enter},
	{LShift, Z, X, C, V, B, N, M, Comma, Period, Slash, RShift},
	modifierRow(runtime.GOOS == "darwin"),
}

var navRows = [][]Key{{Insert, Home, PageUp}, {Delete, End, PageDown}}

// modifierRow uses each platform's native modifier order.
func modifierRow(mac bool) []Key {
	if mac {
		return []Key{LCtrl, LAlt, LMeta, Space, RMeta, RAlt, Menu, RCtrl}
	}
	return []Key{LCtrl, LMeta, LAlt, Space, RAlt, RMeta, Menu, RCtrl}
}

// Build lays out the keyboard with the given sections shown.
func Build(s Sections) Layout {
	var l Layout
	top := 0
	if s.FunctionRow {
		top = functionRowHeight
		for _, group := range functionRow {
			l.place(group.x, 0, group.keys)
		}
	}
	for i, row := range mainRows {
		l.place(0, top+i*rowHeight, row)
	}
	if s.Navigation {
		for i, row := range navRows {
			l.place(navX, top+i*rowHeight, row)
		}
	}
	if s.Arrows {
		l.place(navX+QuartersPerKey, top+3*rowHeight, []Key{Up})
		l.place(navX, top+4*rowHeight, []Key{Left, Down, Right})
	}

	l.Width = mainWidth
	if s.Navigation || s.Arrows {
		l.Width = navX + 3*QuartersPerKey
	}
	l.Height = top + len(mainRows)*rowHeight
	return l
}

// place adds row left to right, starting at (x, y).
func (l *Layout) place(x, y int, row []Key) {
	for _, k := range row {
		w := width(k)
		l.Keys = append(l.Keys, Placed{
			Key: k,
			X:   x,
			Y:   y,
			W:   w,
		})
		x += w
	}
}

// width of k in quarter keys.
func width(k Key) int {
	switch k {
	case Tab, Backslash:
		return 6
	case Caps:
		return 7
	case Backspace:
		return 8
	case Enter, LShift:
		return 9
	case RShift:
		return 11
	case Space:
		return 25
	case LCtrl, LMeta, LAlt, RAlt, RMeta, Menu, RCtrl:
		return 5
	default:
		return QuartersPerKey
	}
}
