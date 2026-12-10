package keys

import (
	"runtime"
	"testing"
)

func TestShiftShowsSymbols(t *testing.T) {
	cases := map[Key][2]string{
		D1:    {"1", "!"},
		Quote: {"'", `"`},
		Slash: {"/", "?"},
	}
	for k, want := range cases {
		if got := Label(k, false); got != want[0] {
			t.Errorf("Label(%q) = %q", want[0], got)
		}
		if got := Label(k, true); got != want[1] {
			t.Errorf("shifted Label(%q) = %q, want %q", want[0], got, want[1])
		}
	}
}

func TestShiftLeavesOtherKeysAlone(t *testing.T) {
	unshifted := map[Key]string{
		A:   "A",
		Tab: "TAB",
	}
	for k, want := range unshifted {
		if got := Label(k, true); got != want {
			t.Errorf("shifted Label = %q, want %q", got, want)
		}
	}
}

func TestArrowsAndSpaceHaveNoText(t *testing.T) {
	for _, k := range []Key{Up, Down, Left, Right, Space} {
		if got := Label(k, false); got != "" {
			t.Errorf("key %d has label %q, want none", k, got)
		}
	}
}

func TestModifiersUsePlatformNames(t *testing.T) {
	meta, alt := "SUPER", "ALT"
	if runtime.GOOS == "darwin" {
		meta, alt = "CMD", "OPT"
	}
	if got := Label(LMeta, false); got != meta {
		t.Errorf("meta = %q, want %q", got, meta)
	}
	if got := Label(RAlt, false); got != alt {
		t.Errorf("alt = %q, want %q", got, alt)
	}
}

func TestEveryKeyHasALabelEntry(t *testing.T) {
	for _, p := range Build(AllSections()).Keys {
		if _, ok := labels[p.Key]; !ok && !p.Key.IsArrow() && p.Key != Space {
			t.Errorf("key %d has no label", p.Key)
		}
	}
}
