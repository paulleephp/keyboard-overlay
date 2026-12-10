package input

// Side-independent modifier flags (kCGEventFlagMask*). macOS sets these while
// either key of the pair (e.g. left or right Shift) is held.
const (
	flagShift   = 0x2_0000
	flagControl = 0x4_0000
	flagOption  = 0x8_0000
	flagCommand = 0x10_0000
	flagFn      = 0x80_0000
)

// modifierMask holds the flag bits that describe one modifier key.
type modifierMask struct {
	device  uint64 // bit for this exact key (left or right); 0 if there is none (fn)
	pair    uint64 // device bits of both sides of this modifier together
	generic uint64 // side-independent flag, set while either side is held
}

// modifierMasks tells which bits of an event's flags belong to each modifier
// key, keyed by mac keycode.
//
// Modifiers don't send key-down / key-up events. macOS sends a single
// "flags changed" event carrying a bit field of every modifier currently held,
// and we have to work out from those bits whether this key went down or up:
//
//   - The generic flag (e.g. flagShift) only says "some Shift is held", so on
//     its own it can't tell left from right.
//   - The device bits (IOKit's NX_DEVICE*KEYMASK) say exactly which side is
//     held, e.g. 0x02 = left Shift, 0x04 = right Shift. Together they form
//     the pair mask (0x02 | 0x04 = 0x06).
//
// So for left Shift: if any device bit of the pair is set, the keyboard
// reports sides and we check bit 0x02; otherwise we fall back to flagShift.
var modifierMasks = map[uint16]modifierMask{
	// Left Shift
	56: {
		device:  0x02,
		pair:    0x06,
		generic: flagShift,
	},
	// Right Shift
	60: {
		device:  0x04,
		pair:    0x06,
		generic: flagShift,
	},
	// Left Control
	59: {
		device:  0x01,
		pair:    0x2001,
		generic: flagControl,
	},
	// Right Control
	62: {
		device:  0x2000,
		pair:    0x2001,
		generic: flagControl,
	},
	// Left Option
	58: {
		device:  0x20,
		pair:    0x60,
		generic: flagOption,
	},
	// Right Option
	61: {
		device:  0x40,
		pair:    0x60,
		generic: flagOption,
	},
	// Left Command
	55: {
		device:  0x08,
		pair:    0x18,
		generic: flagCommand,
	},
	// Right Command
	54: {
		device:  0x10,
		pair:    0x18,
		generic: flagCommand,
	},
	// fn has one key and no side bits.
	63: {
		generic: flagFn,
	},
}

// modifierIsDown reports, for a flags-changed event on code, whether that
// modifier is now down. ok is false if code isn't a modifier.
func modifierIsDown(code uint16, flags uint64) (down, ok bool) {
	m, ok := modifierMasks[code]
	if !ok {
		return false, false
	}
	hasSideInfo := m.device != 0 && flags&m.pair != 0
	if hasSideInfo {
		return flags&m.device != 0, true
	}
	return flags&m.generic != 0, true
}

// modifierStillHeld reports whether the current system flags still show
// modifier code held. Only the side-independent flag is reliable for this.
func modifierStillHeld(code uint16, flags uint64) (held, ok bool) {
	m, ok := modifierMasks[code]
	return ok && flags&m.generic != 0, ok
}
