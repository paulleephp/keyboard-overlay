package input

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include "tap_darwin.h"
*/
import "C"

import (
	"runtime"
	"time"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

const (
	tapSource           = 0
	capsLockCode        = 57
	capsFlash           = 150 * time.Millisecond
	tick                = 50 * time.Millisecond
	accessCheckInterval = time.Second
	// Apple's top-row system keys (codes ≥ 128) can't be queried for state.
	firstUncheckableCode = 128

	// CGEventType values delivered to goKeyEvent.
	eventKeyDown      = 10
	eventKeyUp        = 11
	eventFlagsChanged = 12

	permissionProblem = "Grant Input Monitoring permission:\n" +
		"System Settings > Privacy & Security > Input Monitoring"
)

// tap is only touched from the event-tap goroutine; its C callbacks run there
// too, so it needs no locking.
type tap struct {
	state          *State
	down           map[uint16]keys.Key // held keys by mac keycode
	capsFlashUntil time.Time
}

// current is how the C callback reaches Go state (it can't carry a Go pointer).
var current *tap

// RequestAccess asks macOS for Input Monitoring access. Call it on the main
// thread after the app has launched; earlier requests are silently ignored.
func RequestAccess() {
	C.requestAccess()
}

// Start captures keys in the background until the process exits.
func Start(s *State) {
	current = &tap{state: s, down: map[uint16]keys.Key{}}
	go current.run()
}

func (t *tap) run() {
	// The run loop and the callbacks it triggers must stay on one OS thread.
	runtime.LockOSThread()
	t.waitForTap()
	lastAccessCheck := time.Now()
	for {
		C.runLoopFor(C.double(tick.Seconds()))
		if time.Since(lastAccessCheck) >= accessCheckInterval {
			t.reportAccess()
			lastAccessCheck = time.Now()
		}
		C.tapKeepEnabled()
		t.endCapsFlash()
		t.releaseStaleKeys()
	}
}

// waitForTap blocks until the tap exists. A keyboard tap can be created
// without permission, but macOS then never delivers events, so check first.
func (t *tap) waitForTap() {
	for !(C.hasAccess() && C.tapCreate()) {
		t.state.SetProblem(permissionProblem)
		time.Sleep(time.Second)
	}
	t.state.SetProblem("")
}

//export goKeyEvent
func goKeyEvent(eventType C.uint32_t, keycode C.uint16_t, flags C.uint64_t) {
	current.handle(uint32(eventType), uint16(keycode), uint64(flags))
}

func (t *tap) handle(eventType uint32, code uint16, flags uint64) {
	switch eventType {
	case eventKeyDown:
		t.press(code)
	case eventKeyUp:
		t.release(code)
	case eventFlagsChanged:
		t.flagsChanged(code, flags)
	}
}

func (t *tap) press(code uint16) {
	k, ok := keys.FromMac(code)
	if !ok {
		return
	}
	t.down[code] = k
	t.state.Press(tapSource, k)
}

func (t *tap) release(code uint16) {
	k, ok := t.down[code]
	if !ok {
		return
	}
	delete(t.down, code)
	t.state.Release(tapSource, k)
}

func (t *tap) flagsChanged(code uint16, flags uint64) {
	if code == capsLockCode {
		// Caps Lock only reports toggles, so flash it briefly.
		t.press(code)
		t.capsFlashUntil = time.Now().Add(capsFlash)
		return
	}
	down, isModifier := modifierIsDown(code, flags)
	switch {
	case !isModifier:
	case down:
		t.press(code)
	default:
		t.release(code)
	}
}

// reportAccess shows the notice again if access is revoked while running.
func (t *tap) reportAccess() {
	if C.hasAccess() {
		t.state.SetProblem("")
	} else {
		t.state.SetProblem(permissionProblem)
	}
}

func (t *tap) endCapsFlash() {
	if !t.capsFlashUntil.IsZero() && time.Now().After(t.capsFlashUntil) {
		t.capsFlashUntil = time.Time{}
		t.release(capsLockCode)
	}
}

// releaseStaleKeys is a safety net: it drops keys the hardware no longer
// reports as held (a key-up missed during sleep, secure input, etc.).
func (t *tap) releaseStaleKeys() {
	for code := range t.down {
		checkable := code != capsLockCode && code < firstUncheckableCode
		if checkable && !stillHeld(code) {
			t.release(code)
		}
	}
}

// stillHeld checks modifiers via flags: CGEventSourceKeyState reports some of
// them (notably right Command) as up while held.
func stillHeld(code uint16) bool {
	if held, isModifier := modifierStillHeld(code, uint64(C.currentFlags())); isModifier {
		return held
	}
	return bool(C.keyIsDown(C.uint16_t(code)))
}
