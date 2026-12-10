// Package keys defines the keys on the overlay, their platform key codes,
// labels and on-screen layout.
package keys

// Key is one key shown on the overlay: a US ANSI keyboard without numpad.
type Key uint8

// All keys, grouped by keyboard row.
const (
	// Function row
	Esc Key = iota
	F1
	F2
	F3
	F4
	F5
	F6
	F7
	F8
	F9
	F10
	F11
	F12

	// Number row
	Grave
	D1
	D2
	D3
	D4
	D5
	D6
	D7
	D8
	D9
	D0
	Minus
	Equal
	Backspace

	// Top letter row
	Tab
	Q
	W
	E
	R
	T
	Y
	U
	I
	O
	P
	LBracket
	RBracket
	Backslash

	// Home row
	Caps
	A
	S
	D
	F
	G
	H
	J
	K
	L
	Semicolon
	Quote
	Enter

	// Bottom letter row
	LShift
	Z
	X
	C
	V
	B
	N
	M
	Comma
	Period
	Slash
	RShift

	// Modifier row
	LCtrl
	LMeta
	LAlt
	Space
	RAlt
	RMeta
	Menu
	RCtrl

	// Navigation cluster
	Insert
	Home
	PageUp
	Delete
	End
	PageDown

	// Arrows
	Up
	Left
	Down
	Right
)

// IsArrow reports whether k is one of the four arrow keys.
func (k Key) IsArrow() bool {
	return k == Up || k == Down || k == Left || k == Right
}

// IsShift reports whether k is either Shift key.
func (k Key) IsShift() bool {
	return k == LShift || k == RShift
}
