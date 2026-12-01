package art

import (
	"math"
	"slices"
)

// Web holds the cursors web pages ask for by name that Windows has no role
// for, so browsers draw their own old images instead. Role is the CSS name.
// The browser extension shows these in place of the browser's.
var Web = []Cursor{
	{"grab", "grab.png", 1, 0, drawGrab},
	{"grabbing", "grabbing.png", 1, 0, drawGrabbing},
	{"zoom-in", "zoom-in.png", 1, 0, drawZoomIn},
	{"zoom-out", "zoom-out.png", 1, 0, drawZoomOut},
}

// WebScales are the display scalings the browser cursors come in, one image
// each, so a browser at any common scaling from 100 % to 300 % shows one
// at its exact size.
var WebScales = []float64{1, 1.25, 1.5, 1.75, 2, 2.25, 2.5, 3}

// WebSizes is the pixel size of each of WebScales' images.
func WebSizes() []int {
	var s []int
	for _, k := range WebScales {
		s = append(s, int(32*k))
	}
	return s
}

// ---- Grab hands -----------------------------------------------------------

// The grab hands are white with a black outline, like the link hand, and
// are drawn in design units, which are pixels at 32 px: a finger whose
// white is columns 12 and 13 at 32 px spans x 12 to 14. At each size their
// upright and level edges move to the nearest pixel edges, and upright
// fingers become whole pixels wide, so straight sides stay crisp at every
// scale.

// grabHand is a grab hand's shape: the palm's outline, each finger's top
// and bottom center, the thumb's base and tip, and the crease where the
// thumb meets the palm.
type grabHand struct {
	palm    []Vec
	fingers [4][2]Vec // index to little
	little  float64   // the little finger's half width
	thumb   [2]Vec
	thumbR  float64
	crease  [2]Vec
}

// openHand is the grab hand. The fingers spread: the index finger leans
// left at the top, the middle one stands straight and tallest, the ring
// finger leans a little right, and the little finger leans out, its outer
// edge running straight into the palm. The thumb points out to the left.
var openHand = grabHand{
	// Straight on the little finger's side, then narrowing to a short
	// bottom; on the thumb's side it narrows too, below where the thumb
	// joins.
	palm: []Vec{
		V(9, 11), V(17, 11), V(17, 12), V(20.05, 12), V(19.65, 14.1), V(16, 20),
		V(9, 20), V(9, 18.2), V(5.6, 14.9), V(9, 13.6),
	},
	fingers: [4][2]Vec{
		{V(9.3, 6.3), V(10.15, 12.0)},
		{V(13.0, 5.0), V(13.0, 12.0)},
		{V(16.45, 6.0), V(15.95, 12.0)},
		{V(19.75, 9.3), V(18.8, 13.4)},
	},
	little: 1.0,
	thumb:  [2]Vec{V(8.0, 14.6), V(5.3, 12.9)},
	thumbR: 1.4,
	crease: [2]Vec{V(9.5, 13.4), V(9.5, 14.9)},
}

// closedHand is the grabbing hand: the fingers folded down to round
// knuckles, and the thumb tucked against the palm as a round knob, like
// the knuckles. Its palm is where the open hand's is, so the hand closes in
// place when a drag starts.
var closedHand = grabHand{
	palm: []Vec{
		V(9, 11), V(17, 11), V(17, 12), V(19, 12), V(19, 14.5), V(16, 20),
		V(9, 20), V(9, 18.3), V(7.8, 16.4), V(8.6, 13.4), V(9, 12.6),
	},
	fingers: [4][2]Vec{
		{V(10.0, 10.0), V(10.0, 12.0)},
		{V(13.0, 9.0), V(13.0, 12.0)},
		{V(16.0, 10.0), V(16.0, 12.0)},
		{V(18.7, 12.0), V(18.7, 13.5)},
	},
	little: 0.9,
	thumb:  [2]Vec{V(8.9, 15.5), V(7.95, 13.85)},
	thumbR: 1.15,
	crease: [2]Vec{V(8.5, 12.9), V(9.5, 14.7)},
}

func (h grabHand) glyph(g Grid) Glyph {
	var parts []Shape
	for i, f := range h.fingers {
		r := 1.0
		switch i {
		case 0:
			r = 1.15
		case 3:
			r = h.little
		}
		parts = append(parts, capsule(g, f[0], f[1], r))
	}
	// The palm with its outer corners rounded, one unit in radius; its inner
	// corners, where it meets the fingers and the thumb, stay sharp.
	palm := Grow(Polygon(inset(h.palmAt(g), 1)...), 1)
	whole := Union(append(parts, palm, capsule(g, h.thumb[0], h.thumb[1], h.thumbR))...)
	// The crease is a whole number of pixels wide.
	crease := Intersect(capsule(g, h.crease[0], h.crease[1], g.Px(0.75)/2), whole)
	// The hotspot is in the middle of the palm, as in the browsers' own
	// grab hands: at 1x, pixel (13, 13).
	hot := webPixel(g, 13)
	return Glyph{
		Layers: []Layer{
			{Grow(whole, handOutline(g)), Black},
			{whole, White},
			{crease, Black},
		},
		Hot: V(hot, hot),
	}
}

// palmAt is the palm's outline at g's size, with each upright or level
// edge moved to the nearest pixel edge, so its straight sides stay crisp.
// Below 32 px, as in the extension's smallest icon, a pixel is wider than
// the palm's shortest edges, which moving could close up; there the palm
// stays as drawn.
func (h grabHand) palmAt(g Grid) []Vec {
	if g.S < 1 {
		return h.palm
	}
	pts := slices.Clone(h.palm)
	for i, a := range h.palm {
		j := (i + 1) % len(h.palm)
		b := h.palm[j]
		if a.X == b.X {
			pts[i].X, pts[j].X = g.Edge(a.X), g.Edge(a.X)
		}
		if a.Y == b.Y {
			pts[i].Y, pts[j].Y = g.Edge(a.Y), g.Edge(a.Y)
		}
	}
	return pts
}

// capsule is a capsule from a to b with radius r. When it is upright, each
// of its sides moves to the nearest pixel edge, so they stay crisp and
// neither moves more than half a pixel; it stays at least a pixel wide.
func capsule(g Grid, a, b Vec, r float64) Shape {
	if a.X == b.X {
		x0, x1 := g.Edge(a.X-r), g.Edge(a.X+r)
		x1 = max(x1, x0+1/g.S)
		a.X, b.X, r = (x0+x1)/2, (x0+x1)/2, (x1-x0)/2
	}
	return Capsule(a, b, r)
}

// inset moves each edge of the polygon pts r inward and returns the new
// corners, so Grow(Polygon(inset(pts, r)...), r) is the polygon with its
// outer corners rounded to radius r. It holds only while no edge is so
// short that moving its neighbors inward reverses it, and no two
// neighboring edges are parallel; TestGrabPalmsInset checks the palms.
func inset(pts []Vec, r float64) []Vec {
	n := len(pts)
	poly := Polygon(pts...)
	// Each edge as a line n·p = c, n its inward normal, moved r inward.
	type line struct {
		n Vec
		c float64
	}
	lines := make([]line, n)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%n]
		d := b.Sub(a)
		nrm := V(d.Y, -d.X).Mul(1 / d.Len())
		if poly(a.Add(b).Mul(0.5).Add(nrm.Mul(0.01))) >= 0 {
			nrm = nrm.Mul(-1)
		}
		lines[i] = line{nrm, nrm.Dot(a) + r}
	}
	// Each new corner is where the moved edges on either side of it cross.
	out := make([]Vec, n)
	for i := range pts {
		l1, l2 := lines[(i+n-1)%n], lines[i]
		det := l1.n.X*l2.n.Y - l1.n.Y*l2.n.X
		out[i] = V((l1.c*l2.n.Y-l2.c*l1.n.Y)/det, (l1.n.X*l2.c-l2.n.X*l1.c)/det)
	}
	return out
}

// webPixel is the center of the pixel, at g's size, that a browser takes
// as the hotspot when a CSS cursor gives 1x hotspot pixel h. The CSS value
// has one hotspot for all of its images; the browser multiplies it by the
// chosen image's scale and rounds. So the browser cursors put their
// hotspots exactly there, not where the art's own snapping would.
func webPixel(g Grid, h int) float64 { return (math.Round(float64(h)*g.S) + 0.5) / g.S }

func drawGrab(g Grid, _ float64) Glyph     { return openHand.glyph(g) }
func drawGrabbing(g Grid, _ float64) Glyph { return closedHand.glyph(g) }

// ---- Zoom -----------------------------------------------------------------

// magnifier is a lens with a white face and a black rim, a handle to the
// lower right, and a plus or minus sign in the lens. The hotspot is the
// lens's center, pixel 12 at 1x.
func magnifier(g Grid, plus bool) Glyph {
	c := V(webPixel(g, 12), webPixel(g, 12))
	r, rim := 6.3, g.Px(1.7)
	dir := V(1, 1).Mul(1 / math.Sqrt2)
	handle := Capsule(c.Add(dir.Mul(r+rim/2)), c.Add(dir.Mul(r+rim/2+6.4)), 1.7)
	ring := Ring(c, r, rim/2)
	// The sign's bars are an odd number of pixels thick, centered on the
	// lens's center pixel, so they stay crisp.
	t, arm := g.OddPx(1.6), 3.1
	sign := Box(c.X-arm, c.Y-t/2, c.X+arm, c.Y+t/2, 0)
	if plus {
		sign = Union(sign, Box(c.X-t/2, c.Y-arm, c.X+t/2, c.Y+arm, 0))
	}
	body := Union(Circle(c, r+rim/2), handle)
	return Glyph{
		Layers: []Layer{
			{Grow(body, halo(g)), White},
			{Union(ring, handle), Black},
			{sign, Black},
		},
		Hot: c,
	}
}

func drawZoomIn(g Grid, _ float64) Glyph  { return magnifier(g, true) }
func drawZoomOut(g Grid, _ float64) Glyph { return magnifier(g, false) }
