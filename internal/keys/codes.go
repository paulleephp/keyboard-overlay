package keys

// FromLinux maps a Linux evdev key code (linux/input-event-codes.h) to a Key.
func FromLinux(code uint16) (Key, bool) {
	k, ok := linuxCodes[code]
	return k, ok
}

// FromMac maps a macOS virtual key code (Carbon kVK_*) to a Key.
func FromMac(code uint16) (Key, bool) {
	k, ok := macCodes[code]
	return k, ok
}

// One key per line, grouped by keyboard row.
var linuxCodes = map[uint16]Key{
	// Function row
	1:  Esc,
	59: F1,
	60: F2,
	61: F3,
	62: F4,
	63: F5,
	64: F6,
	65: F7,
	66: F8,
	67: F9,
	68: F10,
	87: F11,
	88: F12,

	// Number row
	41: Grave,
	2:  D1,
	3:  D2,
	4:  D3,
	5:  D4,
	6:  D5,
	7:  D6,
	8:  D7,
	9:  D8,
	10: D9,
	11: D0,
	12: Minus,
	13: Equal,
	14: Backspace,

	// Top letter row
	15: Tab,
	16: Q,
	17: W,
	18: E,
	19: R,
	20: T,
	21: Y,
	22: U,
	23: I,
	24: O,
	25: P,
	26: LBracket,
	27: RBracket,
	43: Backslash,

	// Home row
	58: Caps,
	30: A,
	31: S,
	32: D,
	33: F,
	34: G,
	35: H,
	36: J,
	37: K,
	38: L,
	39: Semicolon,
	40: Quote,
	28: Enter,

	// Bottom letter row
	42: LShift,
	44: Z,
	45: X,
	46: C,
	47: V,
	48: B,
	49: N,
	50: M,
	51: Comma,
	52: Period,
	53: Slash,
	54: RShift,

	// Modifier row
	29:  LCtrl,
	125: LMeta,
	56:  LAlt,
	57:  Space,
	100: RAlt,
	126: RMeta,
	127: Menu,
	97:  RCtrl,

	// Navigation cluster
	110: Insert,
	102: Home,
	104: PageUp,
	111: Delete,
	107: End,
	109: PageDown,

	// Arrows
	103: Up,
	105: Left,
	108: Down,
	106: Right,
}

var macCodes = map[uint16]Key{
	// Function row
	53:  Esc,
	122: F1,
	120: F2,
	99:  F3,
	118: F4,
	96:  F5,
	97:  F6,
	98:  F7,
	100: F8,
	101: F9,
	109: F10,
	103: F11,
	111: F12,

	// Function row: system keys some Apple keyboards send instead of F3–F6
	160: F3, // Mission Control
	131: F4, // Launchpad
	177: F4, // Spotlight
	176: F5, // Dictation
	178: F6, // Do Not Disturb

	// Number row
	50: Grave,
	18: D1,
	19: D2,
	20: D3,
	21: D4,
	23: D5,
	22: D6,
	26: D7,
	28: D8,
	25: D9,
	29: D0,
	27: Minus,
	24: Equal,
	51: Backspace,

	// Top letter row
	48: Tab,
	12: Q,
	13: W,
	14: E,
	15: R,
	17: T,
	16: Y,
	32: U,
	34: I,
	31: O,
	35: P,
	33: LBracket,
	30: RBracket,
	42: Backslash,

	// Home row
	57: Caps,
	0:  A,
	1:  S,
	2:  D,
	3:  F,
	5:  G,
	4:  H,
	38: J,
	40: K,
	37: L,
	41: Semicolon,
	39: Quote,
	36: Enter,

	// Bottom letter row
	56: LShift,
	6:  Z,
	7:  X,
	8:  C,
	9:  V,
	11: B,
	45: N,
	46: M,
	43: Comma,
	47: Period,
	44: Slash,
	60: RShift,

	// Modifier row
	59: LCtrl,
	55: LMeta,
	58: LAlt,
	49: Space,
	61: RAlt,
	54: RMeta,
	63: Menu, // fn: Macs have no Menu key, so fn takes its place
	62: RCtrl,

	// Navigation cluster
	114: Insert,
	115: Home,
	116: PageUp,
	117: Delete,
	119: End,
	121: PageDown,

	// Arrows
	126: Up,
	123: Left,
	125: Down,
	124: Right,
}
