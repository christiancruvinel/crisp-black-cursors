package art

import (
	"math"
	"testing"
)

// The grab hands' upright fingers have crisp sides at every scale: in a row
// through a finger's straight part, its white is pure up to its side and
// the next pixel out is solid black.
func TestGrabFingersAreCrisp(t *testing.T) {
	for _, c := range []struct {
		name   string
		h      grabHand
		finger int
		y      float64 // a row through the finger's straight part
		left   bool    // whether its left side shows there too
	}{
		{"grab", openHand, 1, 8.5, true},
		{"grabbing", closedHand, 0, 10.5, true},
		{"grabbing", closedHand, 1, 10.5, true},
		{"grabbing", closedHand, 2, 10.5, true},
		// The little finger's left side runs into the palm.
		{"grabbing", closedHand, 3, 12.75, false},
	} {
		for _, size := range WebSizes() {
			g := NewGrid(size)
			m, _, _ := Render(c.h.glyph(g), g)
			y := int(c.y * g.S)
			x := int(c.h.fingers[c.finger][0].X * g.S)
			pure := func(x int) bool { px := m.NRGBAAt(x, y); return px.A >= 250 && px.R >= 250 }
			side := func(dx int) {
				p := x
				for light(m, p+dx, y) {
					p += dx
				}
				if !pure(p) || !solid(m, p+dx, y) {
					t.Errorf("%s at %d: finger %d's side in row %d is %v then %v", c.name, size, c.finger, y, m.NRGBAAt(p, y), m.NRGBAAt(p+dx, y))
				}
			}
			if !pure(x) {
				t.Errorf("%s at %d: finger %d is not white at (%d,%d)", c.name, size, c.finger, x, y)
				continue
			}
			side(1)
			if c.left {
				side(-1)
			}
		}
	}
}

// The closed hand's knuckles stay apart at every scale: in a row through
// two neighboring knuckles, the first is white at its center and a solid
// black pixel lies between the two centers.
func TestGrabbingKnucklesAreSeparate(t *testing.T) {
	for _, c := range []struct {
		finger int     // the left one of the pair
		y      float64 // a row through both
	}{{0, 10.5}, {1, 10.5}, {2, 11.6}} {
		for _, size := range WebSizes() {
			g := NewGrid(size)
			m, _, _ := Render(closedHand.glyph(g), g)
			y := int(c.y * g.S)
			x0 := int(closedHand.fingers[c.finger][0].X * g.S)
			x1 := int(closedHand.fingers[c.finger+1][0].X * g.S)
			apart := false
			for x := x0 + 1; x < x1; x++ {
				apart = apart || solid(m, x, y)
			}
			if !light(m, x0, y) || !apart {
				t.Errorf("grabbing at %d: knuckles %d and %d run together in row %d", size, c.finger, c.finger+1, y)
			}
		}
	}
}

// The open hand's crease is crisp at every scale: across it, every pixel
// is either pure white or solid black, and some are black.
func TestGrabCreaseIsCrisp(t *testing.T) {
	for _, size := range WebSizes() {
		g := NewGrid(size)
		m, _, _ := Render(openHand.glyph(g), g)
		y := int(14.15 * g.S)
		black := 0
		for x := int(8.6 * g.S); x <= int(10.4*g.S); x++ {
			px := m.NRGBAAt(x, y)
			switch {
			case solid(m, x, y):
				black++
			case px.A < 250 || px.R < 250:
				t.Errorf("grab at %d: crease row %d has %v at x %d", size, y, px, x)
			}
		}
		if black == 0 {
			t.Errorf("grab at %d: no crease in row %d", size, y)
		}
	}
}

// The palms' upright and level edges are on pixel edges at every scale.
func TestGrabPalmEdgesOnPixels(t *testing.T) {
	onEdge := func(v float64, g Grid) bool { return math.Abs(v*g.S-math.Round(v*g.S)) < 1e-9 }
	for name, h := range map[string]grabHand{"open": openHand, "closed": closedHand} {
		for _, size := range WebSizes() {
			g := NewGrid(size)
			palm := h.palmAt(g)
			for i, a := range h.palm {
				j := (i + 1) % len(h.palm)
				b := h.palm[j]
				if a.X == b.X && !(onEdge(palm[i].X, g) && onEdge(palm[j].X, g)) {
					t.Errorf("%s palm at %d: upright edge %d at x %g", name, size, i, palm[i].X*g.S)
				}
				if a.Y == b.Y && !(onEdge(palm[i].Y, g) && onEdge(palm[j].Y, g)) {
					t.Errorf("%s palm at %d: level edge %d at y %g", name, size, i, palm[i].Y*g.S)
				}
			}
		}
	}
}

// inset rounds the grab hands' palms only while every corner it returns is
// a real crossing and every edge keeps the direction it has in the design,
// after snapping and moving inward: at every size the palms are drawn at,
// the cursors' and the extension icon's.
func TestGrabPalmsInset(t *testing.T) {
	for name, h := range map[string]grabHand{"open": openHand, "closed": closedHand} {
		for _, size := range append(WebSizes(), 16, 128) {
			in := inset(h.palmAt(NewGrid(size)), 1)
			n := len(in)
			for i, p := range in {
				if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
					t.Errorf("%s palm at %d: corner %d moved to %v", name, size, i, p)
					continue
				}
				was, is := h.palm[(i+1)%n].Sub(h.palm[i]), in[(i+1)%n].Sub(p)
				if was.Dot(is) <= 0 {
					t.Errorf("%s palm at %d: edge %d reverses", name, size, i)
				}
			}
		}
	}
}
