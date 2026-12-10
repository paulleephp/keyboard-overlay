package overlay

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"testing"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

func TestKeyFadesInThenOut(t *testing.T) {
	f := newFader()
	pressed := map[keys.Key]bool{keys.A: true}
	for f.step(pressed) {
	}
	if f.level(keys.A) != 1 {
		t.Fatalf("level %v, want 1", f.level(keys.A))
	}
	for f.step(nil) {
	}
	if _, tracked := f.levels[keys.A]; tracked {
		t.Error("released key should be dropped once faded out")
	}
}

func TestFadeTakesAboutFadeSeconds(t *testing.T) {
	f := newFader()
	pressed := map[keys.Key]bool{keys.A: true}
	steps := 0
	for f.step(pressed) {
		steps++
	}
	if want := int(math.Ceil(fadeSeconds * ebiten.DefaultTPS)); steps != want {
		t.Errorf("took %d updates, want %d", steps, want)
	}
}

func TestIdleFaderReportsNoChange(t *testing.T) {
	if newFader().step(nil) {
		t.Error("nothing pressed: no repaint needed")
	}
}
