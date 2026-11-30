package art

import (
	"image/color"
	"math"
)

// Cursor is one role of the scheme.
type Cursor struct {
	Role   string // registry value name under HKCU\Control Panel\Cursors
	File   string
	Frames int // 1 for a static cursor
	Rate   int // jiffies (1/60 s) per frame, for animations
	Draw   func(g Grid, t float64) Glyph
}

// Set is the whole scheme, in Mouse Properties order.
var Set = []Cursor{
	{"Arrow", "pointer.cur", 1, 0, drawArrow},
	{"Help", "help.cur", 1, 0, drawHelp},
	{"AppStarting", "working.ani", 36, 2, drawWorking},
	{"Wait", "busy.ani", 36, 2, drawBusy},
	{"Crosshair", "precision.cur", 1, 0, drawCrosshair},
	{"IBeam", "text.cur", 1, 0, drawBeam},
	{"NWPen", "handwriting.cur", 1, 0, drawPen},
	{"No", "unavailable.cur", 1, 0, drawNo},
	{"SizeNS", "resize-ns.cur", 1, 0, drawSizeNS},
	{"SizeWE", "resize-we.cur", 1, 0, drawSizeWE},
	{"SizeNWSE", "resize-nwse.cur", 1, 0, drawSizeNWSE},
	{"SizeNESW", "resize-nesw.cur", 1, 0, drawSizeNESW},
	{"SizeAll", "move.cur", 1, 0, drawMove},
	{"UpArrow", "alternate.cur", 1, 0, drawUp},
	{"Hand", "link.cur", 1, 0, drawHand},
	{"Pin", "location.cur", 1, 0, drawPin},
	{"Person", "person.cur", 1, 0, drawPerson},
}

var trackGray = color.NRGBA{170, 170, 170, 255}

// halo is the width of the white edge around black shapes.
func halo(_ Grid) float64 { return 1.45 }

// inked draws s in black with a white halo.
func inked(g Grid, s Shape) []Layer {
	return []Layer{{Grow(s, halo(g)), White}, {s, Black}}
}

// hairline draws a line-like shape (the I-beam, the crosshair) in black with
// a halo of whole pixels: one pixel at 32 and 40, like the Mac's.
func hairline(g Grid, s Shape) []Layer {
	return []Layer{{Grow(s, g.Px(0.9)), White}, {s, Black}}
}

func deg(d float64) float64 { return d * math.Pi / 180 }

// ---- Pointer family -------------------------------------------------------

// arrow returns the pointer's body and its tip.
func arrow(g Grid) (Shape, Vec) {
	tip := V(g.Edge(2.6), g.Edge(2.6))
	wing := g.Edge(tip.Y+11.4) - tip.Y // keep the wing's flat underside crisp
	pts := []Vec{
		{0, 0},
		{0, 15.6},
		{3.7, 12.2},
		{6.1, 17.7},
		{8.5, 16.7},
		{6.1, wing},
		{10.9, wing},
	}
	for i := range pts {
		pts[i] = pts[i].Add(tip)
	}
	return Polygon(pts...), tip
}

// tipHot puts the hotspot half a pixel inside a tip that sits on a pixel
// corner, so the clicking pixel is the first one the tip covers at any size.
func tipHot(g Grid, tip Vec) Vec { return tip.Add(V(0.5, 0.5).Mul(1 / g.S)) }

func drawArrow(g Grid, _ float64) Glyph {
	a, tip := arrow(g)
	return Glyph{Layers: inked(g, a), Hot: tipHot(g, tip)}
}

func drawHelp(g Grid, _ float64) Glyph {
	a, tip := arrow(g)
	c := V(21.6, 21.2)
	disc := Circle(c, 5.5)
	layers := inked(g, Union(a, disc))
	layers = append(layers, Layer{question(c), White})
	return Glyph{Layers: layers, Hot: tipHot(g, tip)}
}

// question is a question mark centered on c, sized for a 5.5-unit disc.
func question(c Vec) Shape {
	hw := 0.78
	hc := c.Add(V(0, -1.45))
	r := 1.85
	end := deg(48)
	e := hc.Add(V(math.Cos(end), math.Sin(end)).Mul(r))
	return Union(
		Arc(hc, r, deg(195), deg(360)+end, hw),
		Capsule(e, V(c.X, c.Y+0.9), hw),
		Circle(V(c.X, c.Y+3.15), 0.92),
	)
}

func drawWorking(g Grid, t float64) Glyph {
	a, tip := arrow(g)
	c := V(21.9, 21.7)
	track, arc := spinner(c, 4.3, 1.15, t)
	layers := []Layer{
		{Grow(Union(a, track), halo(g)), White},
		{a, Black},
		{track, trackGray},
		{arc, Black},
	}
	return Glyph{Layers: layers, Hot: tipHot(g, tip)}
}

func drawBusy(g Grid, t float64) Glyph {
	c := V(g.Mid(16), g.Mid(16))
	track, arc := spinner(c, 7.2, 1.4, t)
	layers := []Layer{
		{Grow(track, halo(g)), White},
		{track, trackGray},
		{arc, Black},
	}
	return Glyph{Layers: layers, Hot: c}
}

// spinner is a ring whose arc grows and shrinks as it turns, so the loop
// ends exactly where it began.
func spinner(c Vec, r, hw, t float64) (track, arc Shape) {
	const minLen, sweep = 26.0, 250.0
	ease := func(x float64) float64 { x = clamp(x, 0, 1); return x * x * (3 - 2*x) }
	rot := t * (720 - sweep)
	head := rot + sweep*ease(2*t) + minLen
	tail := rot + sweep*ease(2*t-1)
	return Ring(c, r, hw), Arc(c, r, deg(tail-90), deg(head-90), hw)
}

// Location and Person Select are link cursors with a badge at the palm's
// lower right. They draw the Link Select hand at full size, moved left, so
// all three hands match; Windows shrinks the hand instead, which leaves room
// for a bigger badge. The badge overlaps the palm's edge a little and is
// drawn in front of it, with its white edge between them. badgeTip keeps the
// thumb clear of the canvas's left edge, and the badges stay clear of its
// right edge, at every size. Badge centers sit on pixel centers, so the
// pin's hole and the person's head stay symmetric.
var badgeTip = V(9.7, 2.6)

func drawPin(g Grid, _ float64) Glyph {
	layers, hot := hand(g, badgeTip)
	c := V(g.Mid(25.6), g.Mid(19.4))
	pin := SmoothUnion(0.65,
		Circle(c, 3.3),
		Polygon(V(c.X-2.5, c.Y+2.0), V(c.X+2.5, c.Y+2.0), V(c.X, c.Y+7.3)),
	)
	layers = append(layers, inked(g, pin)...)
	layers = append(layers, Layer{Circle(c, 1.25), White})
	return Glyph{Layers: layers, Hot: hot}
}

func drawPerson(g Grid, _ float64) Glyph {
	layers, hot := hand(g, badgeTip)
	cx := g.Mid(24.8)
	head := Circle(V(cx, 19.6), 2.2)
	body := Box(cx-4.2, 23.0, cx+4.2, 28.3, 2.9)
	layers = append(layers,
		Layer{Grow(Union(head, body), halo(g)), White},
		Layer{head, Black}, Layer{body, Black},
	)
	return Glyph{Layers: layers, Hot: hot}
}

// ---- Text and precision ---------------------------------------------------

// drawBeam is the Mac's I-beam: a one-pixel stem at 32 and 40 with short
// serifs, which stays out of the way of the text under it.
func drawBeam(g Grid, _ float64) Glyph {
	w := g.Px(0.9)
	cx := g.Center(16, w)
	top, bot := g.Edge(7), g.Edge(25)
	// Serif ends land on pixel edges whatever the stem's parity.
	half := g.Edge(cx+3.0) - cx
	beam := Union(
		Box(cx-w/2, top, cx+w/2, bot, 0),
		Box(cx-half, top, cx+half, top+w, 0),
		Box(cx-half, bot-w, cx+half, bot, 0),
	)
	return Glyph{Layers: hairline(g, beam), Hot: V(cx, 16)}
}

func drawCrosshair(g Grid, _ float64) Glyph {
	// An odd width puts one pixel at the exact center, under the hotspot.
	w := g.OddPx(1.25)
	c := g.Center(16, w)
	h := w / 2
	// Measure the arms in whole pixels from the center pixel, so rounding
	// cannot make one side longer than the other.
	px := func(v float64) float64 { return math.Round(v*g.S) / g.S }
	gap, end := h+px(3.2-h), h+px(10.6-h)
	cross := Union(
		Box(c-end, c-h, c-gap, c+h, 0),
		Box(c+gap, c-h, c+end, c+h, 0),
		Box(c-h, c-end, c+h, c-gap, 0),
		Box(c-h, c+gap, c+h, c+end, 0),
	)
	return Glyph{Layers: hairline(g, cross), Hot: V(c, c)}
}

// ---- Pen and unavailable --------------------------------------------------

func drawPen(g Grid, _ float64) Glyph {
	tip := V(g.Edge(3.2), g.Edge(3.2))
	ang := deg(45)
	hw := 2.15
	local := Union(
		Polygon(V(0, 0), V(6.0, -hw), V(6.0, hw)),
		Box(6.0, -hw, 22.0, hw, 1.1),
	)
	bands := Union(
		Box(6.0, -hw-1, 7.1, hw+1, 0),
		Box(17.4, -hw-1, 18.5, hw+1, 0),
	)
	place := func(s Shape) Shape { return Rotate(Move(s, tip), tip, ang) }
	body := place(local)
	layers := []Layer{
		{Grow(body, halo(g)), White},
		{place(Subtract(local, bands)), Black},
	}
	return Glyph{Layers: layers, Hot: tipHot(g, tip)}
}

func drawNo(g Grid, _ float64) Glyph {
	c := V(g.Mid(16), g.Mid(16))
	hw := 1.15
	r := 7.1
	d := (r - 0.5) / math.Sqrt2
	sign := Union(
		Ring(c, r, hw),
		Capsule(c.Add(V(-d, -d)), c.Add(V(d, d)), hw),
	)
	return Glyph{Layers: inked(g, sign), Hot: c}
}

// ---- Resize and move ------------------------------------------------------

// doubleArrow is a horizontal two-headed arrow centered on c.
func doubleArrow(c Vec, half, head, wing, shaft float64) Shape {
	s := shaft / 2
	return Polygon(
		V(c.X-half, c.Y),
		V(c.X-half+head, c.Y-wing),
		V(c.X-half+head, c.Y-s),
		V(c.X+half-head, c.Y-s),
		V(c.X+half-head, c.Y-wing),
		V(c.X+half, c.Y),
		V(c.X+half-head, c.Y+wing),
		V(c.X+half-head, c.Y+s),
		V(c.X-half+head, c.Y+s),
		V(c.X-half+head, c.Y+wing),
	)
}

func resizeArrow(g Grid, angle float64) Glyph {
	w := g.Px(1.8)
	c := V(g.Center(16, w), g.Center(16, w))
	half, head, wing := 10.6, 5.0, 4.2
	if angle == 0 || angle == 90 {
		// Snap the heads' flat backs to pixel edges.
		head = c.X + half - g.Edge(c.X+half-head)
	} else {
		half = 10.2
	}
	s := doubleArrow(c, half, head, wing, w)
	if angle != 0 {
		s = Rotate(s, c, deg(angle))
	}
	return Glyph{Layers: inked(g, s), Hot: c}
}

func drawSizeWE(g Grid, _ float64) Glyph   { return resizeArrow(g, 0) }
func drawSizeNS(g Grid, _ float64) Glyph   { return resizeArrow(g, 90) }
func drawSizeNWSE(g Grid, _ float64) Glyph { return resizeArrow(g, 45) }
func drawSizeNESW(g Grid, _ float64) Glyph { return resizeArrow(g, -45) }

func drawMove(g Grid, _ float64) Glyph {
	w := g.Px(1.8)
	c := V(g.Center(16, w), g.Center(16, w))
	half := 11.8
	head := c.X + half - g.Edge(c.X+half-4.6)
	wing := 3.5
	h := doubleArrow(c, half, head, wing, w)
	s := Union(h, Rotate(h, c, deg(90)))
	return Glyph{Layers: inked(g, s), Hot: c}
}

func drawUp(g Grid, _ float64) Glyph {
	// An odd width keeps the apex on a pixel center.
	w := g.OddPx(2.2)
	cx := g.Center(16, w)
	tip := g.Edge(3.6)
	base := g.Edge(tip + 6.8)
	wing := 5.2
	s := Union(
		Polygon(V(cx, tip), V(cx+wing, base), V(cx-wing, base)),
		Box(cx-w/2, base-0.5, cx+w/2, g.Edge(24.6), 0),
	)
	return Glyph{Layers: inked(g, s), Hot: V(cx, tip+0.5/g.S)}
}

// ---- Hand -----------------------------------------------------------------

// handTip is the top of the link cursor's index finger.
var handTip = V(10.9, 2.6)

func drawHand(g Grid, _ float64) Glyph {
	layers, hot := hand(g, handTip)
	return Glyph{Layers: layers, Hot: hot}
}

// hand draws the pointing hand with the top of the index finger's white at
// at. Like the link cursors of Windows and the Mac, it is white with a black
// outline. Link, Location and Person Select all draw this same hand. It
// returns the layers and the hotspot.
//
// The fingers are columns with their sides on pixel edges, so the outline
// and the black lines between the fingers stay crisp at small sizes. Lengths
// below are in design units, measured from the fingertip.
func hand(g Grid, at Vec) ([]Layer, Vec) {
	// The index finger is an odd number of pixels wide and centered on a
	// pixel, so the hotspot pixel is the middle of its top row.
	wi := g.OddPx(2.45)
	at = V(g.Mid(at.X), g.Edge(at.Y))
	u := func(x, y float64) Vec { return at.Add(V(x, y)) }
	y := func(v float64) float64 { return at.Y + v }

	// Column edges, left to right: index, middle, ring, little. As in the
	// Windows hand, the four fingers are about equally wide: each folded
	// finger's column holds the line on its left plus about the index
	// finger's width. Every edge is measured from x1, so rounding does not
	// add up across the hand.
	x0 := at.X - wi/2
	x1 := at.X + wi/2
	pitch := 3.2
	x2 := g.Edge(x1 + pitch)
	x3 := g.Edge(x1 + 2*pitch)
	x4 := g.Edge(x1 + 3*pitch)
	finger := func(a, b, top float64) Shape {
		return Box(a, g.Edge(y(top)), b, y(14), (b-a)/2)
	}
	// The bottom sits on a pixel edge; the palm and the thumb share it. It
	// is round on the little-finger side, like the Windows hand.
	bottom := g.Edge(y(21.5))
	palm := Union(
		Box(x0, y(10), x4, y(16), 0),
		// Taller than twice its corner radius, so its right side is
		// straight down to the corner.
		Box(x0, y(10), x4, bottom, 5.0),
	)
	// The thumb is long and points up and to the left, like the Windows
	// hand's; its underside runs straight down to the heel of the hand.
	tr := 1.5
	heel := func(x float64) Vec { return V(u(x, 0).X, bottom-tr) }
	thumb := Grow(Polygon(u(-5.6, 12.6), u(-0.4, 15.6), heel(2.6), heel(0.6)), tr)
	whole := Union(
		// The folded fingers' tops step down as in the Windows hand.
		finger(x0, x1, 0),
		finger(x1, x2, 5.6),
		finger(x2, x3, 6.3),
		finger(x3, x4, 7.1),
		palm, thumb,
	)

	// Black lines between the fingers, each on the left side of the finger
	// to its right, running from the fingertip into the knuckles.
	lw := g.Px(0.75)
	line := func(x, top, end float64) Shape { return Box(x, y(top), x+lw, g.Edge(y(end)), 0) }
	lines := Intersect(Union(
		line(x1, 4.5, 11.8),
		line(x2, 5.2, 12.1),
		line(x3, 6.0, 12.4),
	), whole)

	// The outline is whole pixels, drawn outside the white: one at 32, two
	// at 40 to 64. 1.22 keeps each size clear of a rounding boundary.
	ol := g.Px(1.22)
	layers := []Layer{
		{Grow(whole, ol), Black},
		{whole, White},
		{lines, Black},
	}
	// The hotspot is the top pixel of the fingertip's outline.
	return layers, V(at.X, at.Y-ol+0.5/g.S)
}
