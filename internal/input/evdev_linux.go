package input

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/holoplot/go-evdev"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

// Reads keyboards directly from /dev/input/event* (evdev), which works on both
// X11 and Wayland. The user must be able to read those devices, normally by
// being in the `input` group.

const (
	rescanInterval = 2 * time.Second
	keyReleased    = 0
	keyPressed     = 1

	noPermissionProblem = "No permission to read keyboards.\n" +
		"Run: sudo usermod -aG input $USER\n" +
		"then log out and back in."
	noKeyboardProblem = "No keyboard found in /dev/input."
)

// Keys every keyboard has; devices without them (mice, power buttons) are skipped.
var requiredKeys = []evdev.EvCode{evdev.KEY_A, evdev.KEY_Z, evdev.KEY_SPACE}

var nextSource atomic.Uint64

// RequestAccess does nothing on Linux: access comes from group membership.
func RequestAccess() {}

// Start captures keys in the background until the process exits.
func Start(s *State) {
	go scanLoop(s)
}

// scanLoop rescans periodically so keyboards plugged in later are picked up.
func scanLoop(s *State) {
	open := &openDevices{paths: map[string]bool{}}
	for {
		unreadable := openNewKeyboards(s, open)
		s.SetProblem(problemFor(open.count(), unreadable))
		time.Sleep(rescanInterval)
	}
}

// openNewKeyboards starts a reader for each keyboard not yet open and returns
// how many devices couldn't be opened for lack of permission.
func openNewKeyboards(s *State, open *openDevices) (unreadable int) {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, path := range paths {
		if open.has(path) {
			continue
		}
		dev, err := evdev.Open(path)
		switch {
		case errors.Is(err, fs.ErrPermission):
			unreadable++
		case err != nil:
		case isKeyboard(dev):
			open.add(path)
			go read(s, open, path, dev)
		default:
			_ = dev.Close()
		}
	}
	return unreadable
}

func isKeyboard(dev *evdev.InputDevice) bool {
	supported := dev.CapableEvents(evdev.EV_KEY)
	for _, k := range requiredKeys {
		if !slices.Contains(supported, k) {
			return false
		}
	}
	return true
}

func problemFor(opened, unreadable int) string {
	switch {
	case opened > 0:
		return ""
	case unreadable > 0:
		return noPermissionProblem
	default:
		return noKeyboardProblem
	}
}

// read handles one device's events until it disappears (unplugged).
func read(s *State, open *openDevices, path string, dev *evdev.InputDevice) {
	source := nextSource.Add(1)
	defer func() {
		_ = dev.Close()
		s.ClearSource(source)
		open.remove(path)
	}()
	for {
		ev, err := dev.ReadOne()
		if err != nil {
			return
		}
		handle(s, source, dev, ev)
	}
}

func handle(s *State, source uint64, dev *evdev.InputDevice, ev *evdev.InputEvent) {
	switch {
	case ev.Type == evdev.EV_SYN && ev.Code == evdev.SYN_DROPPED:
		resync(s, source, dev)
	case ev.Type == evdev.EV_KEY:
		k, ok := keys.FromLinux(uint16(ev.Code))
		if !ok {
			return
		}
		switch ev.Value {
		case keyPressed:
			s.Press(source, k)
		case keyReleased:
			s.Release(source, k)
		} // 2 = auto-repeat
	}
}

// resync rebuilds the device's held keys after the kernel dropped events, so
// a lost key-up can't leave a key stuck.
func resync(s *State, source uint64, dev *evdev.InputDevice) {
	s.ClearSource(source)
	held, err := dev.State(evdev.EV_KEY)
	if err != nil {
		return
	}
	for code, down := range held {
		if k, ok := keys.FromLinux(uint16(code)); ok && down {
			s.Press(source, k)
		}
	}
}

// openDevices tracks device paths that already have a reader.
type openDevices struct {
	mu    sync.Mutex
	paths map[string]bool
}

func (o *openDevices) has(path string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.paths[path]
}

func (o *openDevices) add(path string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.paths[path] = true
}

func (o *openDevices) remove(path string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.paths, path)
}

func (o *openDevices) count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.paths)
}
