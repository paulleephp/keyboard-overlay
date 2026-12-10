package keys

import "testing"

// everyLayout builds every on/off combination of the optional sections.
func everyLayout() []Layout {
	var layouts []Layout
	for _, fn := range []bool{false, true} {
		for _, nav := range []bool{false, true} {
			for _, arrows := range []bool{false, true} {
				layouts = append(layouts, Build(Sections{fn, nav, arrows}))
			}
		}
	}
	return layouts
}

func contains(l Layout, k Key) bool {
	for _, p := range l.Keys {
		if p.Key == k {
			return true
		}
	}
	return false
}

func TestKeysFitInsideLayout(t *testing.T) {
	for _, l := range everyLayout() {
		for _, p := range l.Keys {
			if p.X+p.W > l.Width || p.Y+rowHeight > l.Height {
				t.Errorf("%s at (%d,%d) sticks out of %dx%d",
					Label(p.Key, false), p.X, p.Y, l.Width, l.Height)
			}
		}
	}
}

func TestKeysDoNotOverlap(t *testing.T) {
	for _, l := range everyLayout() {
		for i, a := range l.Keys {
			for _, b := range l.Keys[i+1:] {
				if a.Y == b.Y && a.X < b.X+b.W && b.X < a.X+a.W {
					t.Errorf("key %d overlaps key %d", a.Key, b.Key)
				}
			}
		}
	}
}

func TestEachKeyAppearsOnce(t *testing.T) {
	seen := map[Key]bool{}
	for _, p := range Build(AllSections()).Keys {
		if seen[p.Key] {
			t.Errorf("key %d placed twice", p.Key)
		}
		seen[p.Key] = true
	}
}

func TestHiddenSectionsAreLeftOut(t *testing.T) {
	l := Build(Sections{})
	for _, k := range []Key{F1, Home, Up} {
		if contains(l, k) {
			t.Errorf("key %d shown although its section is hidden", k)
		}
	}
	if !contains(l, Space) {
		t.Error("main block missing")
	}
}

func TestMainRowsAreEquallyWide(t *testing.T) {
	right := map[int]int{} // row y → right edge
	for _, p := range Build(Sections{}).Keys {
		right[p.Y] = max(right[p.Y], p.X+p.W)
	}
	for y, edge := range right {
		if edge != mainWidth {
			t.Errorf("row at y=%d ends at %d, want %d", y, edge, mainWidth)
		}
	}
}
