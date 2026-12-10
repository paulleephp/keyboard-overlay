package overlay

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

// fadeStep is how far a key's level moves per Update, so a full fade takes fadeSeconds.
const fadeStep = 1 / (fadeSeconds * ebiten.DefaultTPS)

// fader animates each key between up (0) and down (1). Keys back at 0 are
// dropped, so it only tracks keys that are pressed or fading out.
type fader struct {
	levels map[keys.Key]float64
}

func newFader() fader {
	return fader{levels: map[keys.Key]float64{}}
}

func (f fader) level(k keys.Key) float64 {
	return f.levels[k]
}

// step moves every key one step toward its target and reports whether
// anything changed (i.e. whether a repaint is needed).
func (f fader) step(pressed map[keys.Key]bool) (changed bool) {
	for k := range pressed {
		if _, tracked := f.levels[k]; !tracked {
			f.levels[k] = 0
		}
	}
	for k, level := range f.levels {
		target := 0.0
		if pressed[k] {
			target = 1
		}
		moved := moveToward(level, target, fadeStep)
		changed = changed || moved != level
		if moved == 0 {
			delete(f.levels, k)
		} else {
			f.levels[k] = moved
		}
	}
	return changed
}

func moveToward(value, target, step float64) float64 {
	if value < target {
		return min(value+step, target)
	}
	return max(value-step, target)
}
