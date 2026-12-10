package overlay

import (
	"math"
	"testing"
)

const epsilon = 1e-9

func bounds(points []point) rect {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range points {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		minY, maxY = min(minY, p.y), max(maxY, p.y)
	}
	return rect{minX, minY, maxX - minX, maxY - minY}
}

func TestUprightRoundedRectFillsItsRect(t *testing.T) {
	r := rect{10, 20, 100, 40}
	b := bounds(roundedRect(r, 8, 0))
	if math.Abs(b.x-r.x) > epsilon || math.Abs(b.w-r.w) > epsilon || math.Abs(b.h-r.h) > epsilon {
		t.Errorf("bounds %+v, want %+v", b, r)
	}
}

func TestSkewLeansTopRightAndKeepsTheMiddle(t *testing.T) {
	centerY := 50.0
	if got := skew(point{0, centerY}, centerY, 0.2); got.x != 0 {
		t.Errorf("middle moved to x=%v", got.x)
	}
	if got := skew(point{0, centerY - 10}, centerY, 0.2); math.Abs(got.x-2) > epsilon {
		t.Errorf("top moved to x=%v, want 2", got.x)
	}
	if got := skew(point{0, centerY + 10}, centerY, 0.2); math.Abs(got.x+2) > epsilon {
		t.Errorf("bottom moved to x=%v, want -2", got.x)
	}
}

func TestRadiusIsCappedForSmallRects(t *testing.T) {
	r := rect{0, 0, 10, 4}
	if b := bounds(roundedRect(r, 100, 0)); math.Abs(b.h-r.h) > epsilon {
		t.Errorf("height %v, want %v", b.h, r.h)
	}
}
