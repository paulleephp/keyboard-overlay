package overlay

import "testing"

func TestMenuItemAt(t *testing.T) {
	const rows = 3
	cases := []struct {
		x, y  int
		scale float64
		want  int
	}{
		{menuMargin + 1, menuMargin + 1, 1, 0},
		{menuMargin + 1, menuMargin + menuRowHeight + 1, 1, 1},
		{2 * (menuMargin + 1), 2 * (menuMargin + 1), 2, 0}, // Retina
		{0, 0, 1, -1}, // in the margin
		{menuMargin + 1, menuMargin + rows*menuRowHeight + 1, 1, -1}, // below
		{menuMargin + menuWidth + 1, menuMargin + 1, 1, -1},          // right of it
	}
	for _, c := range cases {
		if got := menuItemAt(c.x, c.y, c.scale, rows); got != c.want {
			t.Errorf("menuItemAt(%d, %d, %v) = %d, want %d", c.x, c.y, c.scale, got, c.want)
		}
	}
}

func TestNextWrapsAround(t *testing.T) {
	list := []int{1, 2, 3}
	if got := next(list, 3); got != 1 {
		t.Errorf("next after last = %d, want 1", got)
	}
	if got := next(list, 99); got != 1 {
		t.Errorf("next after unknown = %d, want first", got)
	}
}

func TestToggleFlipsValue(t *testing.T) {
	on := true
	item := toggle("Arrows", &on)
	if item.label != "Arrows: on" {
		t.Errorf("label %q", item.label)
	}
	item.action()
	if on {
		t.Error("toggle should switch it off")
	}
}
