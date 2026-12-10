package input

import (
	"testing"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

const (
	keyboard1 = 1
	keyboard2 = 2
)

func TestPressAndRelease(t *testing.T) {
	s := NewState()
	s.Press(keyboard1, keys.A)
	if pressed, _ := s.Snapshot(); !pressed[keys.A] {
		t.Fatal("A should be held")
	}
	s.Release(keyboard1, keys.A)
	if pressed, _ := s.Snapshot(); len(pressed) != 0 {
		t.Fatalf("nothing should be held, got %v", pressed)
	}
}

func TestReleasingAnUnpressedKeyIsHarmless(t *testing.T) {
	s := NewState()
	s.Release(keyboard1, keys.A)
	if s.Version() != 0 {
		t.Error("a no-op release should not count as a change")
	}
}

func TestUnpluggingOneKeyboardKeepsTheOthersKeys(t *testing.T) {
	s := NewState()
	s.Press(keyboard1, keys.A)
	s.Press(keyboard2, keys.B)
	s.ClearSource(keyboard1)
	pressed, _ := s.Snapshot()
	if pressed[keys.A] || !pressed[keys.B] {
		t.Errorf("got %v, want only B held", pressed)
	}
}

func TestVersionChangesOnlyOnRealChanges(t *testing.T) {
	s := NewState()
	s.Press(keyboard1, keys.A)
	v := s.Version()
	s.Press(keyboard1, keys.A) // auto-repeat: already held
	s.SetProblem("")           // already empty
	if s.Version() != v {
		t.Error("repeated press / same problem should not bump the version")
	}
	s.SetProblem("no permission")
	if s.Version() == v {
		t.Error("new problem should bump the version")
	}
}
