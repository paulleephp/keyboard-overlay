package keys

import "testing"

func TestEveryVisibleKeyHasAKeyCode(t *testing.T) {
	platforms := map[string]map[uint16]Key{
		"macOS": macCodes,
		"Linux": linuxCodes,
	}
	for name, table := range platforms {
		reachable := map[Key]bool{}
		for _, k := range table {
			reachable[k] = true
		}
		for _, p := range Build(AllSections()).Keys {
			if !reachable[p.Key] {
				t.Errorf("%s: no key code for %q", name, Label(p.Key, false))
			}
		}
	}
}

func TestLeftAndRightModifiersAreDistinct(t *testing.T) {
	cases := []struct {
		from func(uint16) (Key, bool)
		code uint16
		want Key
	}{
		{FromMac, 55, LMeta},
		{FromMac, 54, RMeta},
		{FromLinux, 125, LMeta},
		{FromLinux, 126, RMeta},
	}
	for _, c := range cases {
		if got, _ := c.from(c.code); got != c.want {
			t.Errorf("code %d: got key %d, want %d", c.code, got, c.want)
		}
	}
}

func TestAppleSystemKeysLightTheirFKey(t *testing.T) {
	if k, _ := FromMac(160); k != F3 {
		t.Errorf("Mission Control (160) → %d, want F3", k)
	}
	if k, _ := FromMac(177); k != F4 {
		t.Errorf("Spotlight (177) → %d, want F4", k)
	}
}

func TestUnknownCodesAreIgnored(t *testing.T) {
	if _, ok := FromMac(255); ok {
		t.Error("mac code 255 should be unknown")
	}
	if _, ok := FromLinux(0); ok {
		t.Error("linux code 0 should be unknown")
	}
}
