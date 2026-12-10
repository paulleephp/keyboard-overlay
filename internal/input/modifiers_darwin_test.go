package input

import "testing"

const (
	leftCommand  = 55
	rightCommand = 54
	keyA         = 0
)

func TestModifierTellsLeftAndRightApart(t *testing.T) {
	rightCommandDown := uint64(flagCommand | 0x10)
	if down, _ := modifierIsDown(rightCommand, rightCommandDown); !down {
		t.Error("right command should be down")
	}
	if down, _ := modifierIsDown(leftCommand, rightCommandDown); down {
		t.Error("left command should be up")
	}
}

func TestModifierReleaseClearsTheKey(t *testing.T) {
	if down, _ := modifierIsDown(rightCommand, 0); down {
		t.Error("right command should be up")
	}
}

func TestModifierFallsBackToGenericFlagWithoutSideBits(t *testing.T) {
	if down, _ := modifierIsDown(leftCommand, flagCommand); !down {
		t.Error("command flag alone should count as down")
	}
	if down, _ := modifierIsDown(63, flagFn); !down {
		t.Error("fn should be down")
	}
}

func TestNonModifiersAreIgnored(t *testing.T) {
	if _, ok := modifierIsDown(keyA, flagCommand); ok {
		t.Error("A is not a modifier")
	}
	if _, ok := modifierStillHeld(keyA, flagCommand); ok {
		t.Error("A is not a modifier")
	}
}

// Regression: right Command used to be dropped while held.
func TestRightCommandCountsAsHeldWhileCommandFlagIsSet(t *testing.T) {
	if held, _ := modifierStillHeld(rightCommand, flagCommand); !held {
		t.Error("right command should still be held")
	}
	if held, _ := modifierStillHeld(rightCommand, 0); held {
		t.Error("right command should be released")
	}
}
