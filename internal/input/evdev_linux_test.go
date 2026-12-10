package input

import "testing"

func TestProblemFor(t *testing.T) {
	cases := []struct {
		opened, unreadable int
		want               string
	}{
		{1, 0, ""},
		{1, 3, ""}, // one readable keyboard is enough
		{0, 2, noPermissionProblem},
		{0, 0, noKeyboardProblem},
	}
	for _, c := range cases {
		if got := problemFor(c.opened, c.unreadable); got != c.want {
			t.Errorf("problemFor(%d, %d) = %q, want %q", c.opened, c.unreadable, got, c.want)
		}
	}
}
