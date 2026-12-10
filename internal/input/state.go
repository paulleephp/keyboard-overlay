// Package input captures global keyboard state: a CGEventTap on macOS and
// evdev on Linux. Each backend runs in its own goroutine and reports into State.
package input

import (
	"maps"
	"sync"
	"sync/atomic"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

// State is shared between the capture goroutine(s) and the UI.
type State struct {
	mu sync.Mutex
	// Held keys per input source (e.g. per Linux keyboard), so unplugging one
	// keyboard clears only its keys.
	sources map[uint64]map[keys.Key]bool
	// Why keys aren't being captured; empty when everything works.
	problem string
	// Bumped on every change; the UI redraws when it differs from last time.
	version atomic.Uint64
}

// NewState returns an empty State.
func NewState() *State {
	return &State{sources: map[uint64]map[keys.Key]bool{}}
}

// Press marks k as held on source.
func (s *State) Press(source uint64, k keys.Key) {
	s.update(func() bool {
		held := s.sources[source]
		if held == nil {
			held = map[keys.Key]bool{}
			s.sources[source] = held
		}
		changed := !held[k]
		held[k] = true
		return changed
	})
}

// Release marks k as no longer held on source.
func (s *State) Release(source uint64, k keys.Key) {
	s.update(func() bool {
		changed := s.sources[source][k]
		delete(s.sources[source], k)
		return changed
	})
}

// ClearSource forgets every key held on source (e.g. an unplugged keyboard).
func (s *State) ClearSource(source uint64) {
	s.update(func() bool {
		changed := len(s.sources[source]) > 0
		delete(s.sources, source)
		return changed
	})
}

// SetProblem records why keys can't be captured; "" means all is well.
func (s *State) SetProblem(problem string) {
	s.update(func() bool {
		changed := s.problem != problem
		s.problem = problem
		return changed
	})
}

// Snapshot returns every held key and the current problem.
func (s *State) Snapshot() (pressed map[keys.Key]bool, problem string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pressed = map[keys.Key]bool{}
	for _, held := range s.sources {
		maps.Copy(pressed, held)
	}
	return pressed, s.problem
}

// Version changes whenever the state does.
func (s *State) Version() uint64 {
	return s.version.Load()
}

// update applies change under the lock and bumps the version if it reports a change.
func (s *State) update(change func() bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if change() {
		s.version.Add(1)
	}
}
