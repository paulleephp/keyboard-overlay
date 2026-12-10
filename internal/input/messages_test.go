package input

import "testing"

// assertDrawable fails if message has characters outside plain ASCII. The
// overlay's font (Barlow) has no symbols such as "→", which show up as "?".
func assertDrawable(t *testing.T, message string) {
	t.Helper()
	for _, r := range message {
		if r > 0x7E {
			t.Errorf("%q contains %q, which the font can't draw", message, r)
		}
	}
}
