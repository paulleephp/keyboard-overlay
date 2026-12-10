package keys

import "runtime"

// Label is the text printed on k. While Shift is held, number and symbol keys
// show their shifted symbol (1 → !). Space and arrow keys have no text.
func Label(k Key, shift bool) string {
	if s, ok := shifted[k]; ok && shift {
		return s
	}
	return labels[k]
}

var labels = merge(commonLabels, platformLabels(runtime.GOOS == "darwin"))

var commonLabels = map[Key]string{
	// Function row
	Esc: "ESC",
	F1:  "F1",
	F2:  "F2",
	F3:  "F3",
	F4:  "F4",
	F5:  "F5",
	F6:  "F6",
	F7:  "F7",
	F8:  "F8",
	F9:  "F9",
	F10: "F10",
	F11: "F11",
	F12: "F12",

	// Number row
	Grave: "`",
	D1:    "1",
	D2:    "2",
	D3:    "3",
	D4:    "4",
	D5:    "5",
	D6:    "6",
	D7:    "7",
	D8:    "8",
	D9:    "9",
	D0:    "0",
	Minus: "-",
	Equal: "=",

	// Top letter row
	Tab:       "TAB",
	Q:         "Q",
	W:         "W",
	E:         "E",
	R:         "R",
	T:         "T",
	Y:         "Y",
	U:         "U",
	I:         "I",
	O:         "O",
	P:         "P",
	LBracket:  "[",
	RBracket:  "]",
	Backslash: `\`,

	// Home row
	Caps:      "CAPS",
	A:         "A",
	S:         "S",
	D:         "D",
	F:         "F",
	G:         "G",
	H:         "H",
	J:         "J",
	K:         "K",
	L:         "L",
	Semicolon: ";",
	Quote:     "'",

	// Bottom letter row
	LShift: "SHIFT",
	RShift: "SHIFT",
	Z:      "Z",
	X:      "X",
	C:      "C",
	V:      "V",
	B:      "B",
	N:      "N",
	M:      "M",
	Comma:  ",",
	Period: ".",
	Slash:  "/",

	// Modifier row
	LCtrl: "CTRL",
	RCtrl: "CTRL",

	// Navigation cluster
	Home:     "HOME",
	PageUp:   "PGUP",
	Delete:   "DEL",
	End:      "END",
	PageDown: "PGDN",
}

// platformLabels names the keys that are labelled differently on macOS and Linux.
func platformLabels(mac bool) map[Key]string {
	if mac {
		return map[Key]string{
			Backspace: "DELETE",
			Enter:     "RETURN",
			LMeta:     "CMD",
			RMeta:     "CMD",
			LAlt:      "OPT",
			RAlt:      "OPT",
			Menu:      "FN",
			Insert:    "HELP",
		}
	}
	return map[Key]string{
		Backspace: "BKSP",
		Enter:     "ENTER",
		LMeta:     "SUPER",
		RMeta:     "SUPER",
		LAlt:      "ALT",
		RAlt:      "ALT",
		Menu:      "MENU",
		Insert:    "INS",
	}
}

// Symbols produced with Shift held (US layout).
var shifted = map[Key]string{
	// Number row
	Grave: "~",
	D1:    "!",
	D2:    "@",
	D3:    "#",
	D4:    "$",
	D5:    "%",
	D6:    "^",
	D7:    "&",
	D8:    "*",
	D9:    "(",
	D0:    ")",
	Minus: "_",
	Equal: "+",

	// Top letter row
	LBracket:  "{",
	RBracket:  "}",
	Backslash: "|",

	// Home row
	Semicolon: ":",
	Quote:     `"`,

	// Bottom letter row
	Comma:  "<",
	Period: ">",
	Slash:  "?",
}

func merge(a, b map[Key]string) map[Key]string {
	out := make(map[Key]string, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
