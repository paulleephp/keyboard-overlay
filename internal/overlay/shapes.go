package overlay

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type point struct{ x, y float64 }

type rect struct{ x, y, w, h float64 }

func (r rect) center() point {
	return point{r.x + r.w/2, r.y + r.h/2}
}

// inset returns r shrunk by d on every side, keeping the same centre: the left
// and top edges move in by d, and the width and height each lose 2*d.
// A negative d grows the rect instead.
//
// For example, rect{x: 0, y: 0, w: 10, h: 10}.inset(2) is rect{2, 2, 6, 6}.
//
// It's used to leave the gap between neighbouring keys, to keep a key's
// outline inside its slot (lines are drawn centred on the path, so half the
// line width would otherwise stick out), to find the centres of rounded
// corners, and to pad the menu's hover highlight.
func (r rect) inset(d float64) rect {
	return rect{r.x + d, r.y + d, r.w - 2*d, r.h - 2*d}
}

// roundedRect returns the outline of r with rounded corners, leaning right by
// lean (0 = upright). Points go clockwise from the top-right corner.
func roundedRect(r rect, radius, lean float64) []point {
	radius = min(radius, r.w/2, r.h/2)
	in := r.inset(radius) // its corners are the centres of the corner arcs
	corners := []struct {
		center   point
		startDeg float64 // 0 = right, 90 = down
	}{
		{point{in.x + in.w, in.y}, -90},
		{point{in.x + in.w, in.y + in.h}, 0},
		{point{in.x, in.y + in.h}, 90},
		{point{in.x, in.y}, 180},
	}
	centerY := r.center().y
	points := make([]point, 0, len(corners)*(cornerPoints+1))
	for _, c := range corners {
		for i := range cornerPoints + 1 {
			angle := (c.startDeg + 90*float64(i)/cornerPoints) * math.Pi / 180
			p := point{c.center.x + radius*math.Cos(angle), c.center.y + radius*math.Sin(angle)}
			points = append(points, skew(p, centerY, lean))
		}
	}
	return points
}

// skew shifts p sideways in proportion to its height above centerY (higher =
// further right), turning upright shapes into italic ones.
func skew(p point, centerY, lean float64) point {
	return point{p.x + (centerY-p.y)*lean, p.y}
}

func fillShape(dst *ebiten.Image, outline []point, c color.Color) {
	vector.FillPath(dst, path(outline), &vector.FillOptions{}, drawOptions(c))
}

func strokeShape(dst *ebiten.Image, outline []point, width float64, c color.Color) {
	stroke := &vector.StrokeOptions{
		Width:    float32(width),
		LineJoin: vector.LineJoinRound,
	}
	vector.StrokePath(dst, path(outline), stroke, drawOptions(c))
}

// path turns outline points into a closed vector path.
func path(outline []point) *vector.Path {
	var p vector.Path
	for i, pt := range outline {
		if i == 0 {
			p.MoveTo(float32(pt.x), float32(pt.y))
		} else {
			p.LineTo(float32(pt.x), float32(pt.y))
		}
	}
	p.Close()
	return &p
}

func drawOptions(c color.Color) *vector.DrawPathOptions {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	return op
}
