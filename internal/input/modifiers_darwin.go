package input

// A flags-changed event only says "modifiers changed"; which side (left or
// right) is in the device-specific bits (IOKit NX_DEVICE*KEYMASK).

// Side-independent modifier flags (kCGEventFlagMask*).
const (
	flagShift   = 0x2_0000
	flagControl = 0x4_0000
	flagOption  = 0x8_0000
	flagCommand = 0x10_0000
	flagFn      = 0x80_0000
)

type modifierMask struct {
	device  uint64 // bit for this exact key (left or right); 0 if none (fn)
	pair    uint64 // device bits for both sides of this modifier
	generic uint64 // side-independent flag
}

var modifierMasks = map[uint16]modifierMask{
	56: {0x02, 0x06, flagShift}, 60: {0x04, 0x06, flagShift}, // left / right shift
	59: {0x01, 0x2001, flagControl}, 62: {0x2000, 0x2001, flagControl}, // left / right control
	58: {0x20, 0x60, flagOption}, 61: {0x40, 0x60, flagOption}, // left / right option
	55: {0x08, 0x18, flagCommand}, 54: {0x10, 0x18, flagCommand}, // left / right command
	63: {0, 0, flagFn},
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
