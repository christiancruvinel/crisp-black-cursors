// Package art draws the cursor set. Every cursor is described as signed
// distance fields (negative inside a shape) in a 32-unit design space, so the
// same description renders crisply at any pixel size, and outlines are exact
// offsets of the shapes they surround.
package art

import "math"

// Vec is a point or direction in design units (y grows downward).
type Vec struct{ X, Y float64 }

func V(x, y float64) Vec                      { return Vec{x, y} }
func (a Vec) Add(b Vec) Vec                   { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec                   { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Mul(k float64) Vec               { return Vec{a.X * k, a.Y * k} }
func (a Vec) Dot(b Vec) float64               { return a.X*b.X + a.Y*b.Y }
func (a Vec) Len() float64                    { return math.Hypot(a.X, a.Y) }
func (a Vec) Rot(rad float64) Vec             { s, c := math.Sincos(rad); return Vec{a.X*c - a.Y*s, a.X*s + a.Y*c} }
func (a Vec) RotAbout(c Vec, rad float64) Vec { return a.Sub(c).Rot(rad).Add(c) }

// Shape is a signed distance field: negative inside, positive outside.
type Shape func(p Vec) float64

// Polygon is the exact distance to a simple polygon.
func Polygon(pts ...Vec) Shape {
	return func(p Vec) float64 {
		d := p.Sub(pts[0]).Dot(p.Sub(pts[0]))
		s := 1.0
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			e := pts[j].Sub(pts[i])
			w := p.Sub(pts[i])
			h := clamp(w.Dot(e)/e.Dot(e), 0, 1)
			b := w.Sub(e.Mul(h))
			d = math.Min(d, b.Dot(b))
			c1 := p.Y >= pts[i].Y
			c2 := p.Y < pts[j].Y
			c3 := e.X*w.Y > e.Y*w.X
			if (c1 && c2 && c3) || (!c1 && !c2 && !c3) {
				s = -s
			}
		}
		return s * math.Sqrt(d)
	}
}

// Circle is a filled disc.
func Circle(c Vec, r float64) Shape {
	return func(p Vec) float64 { return p.Sub(c).Len() - r }
}

// Capsule is a line from a to b with round ends, of the given half-width.
func Capsule(a, b Vec, r float64) Shape {
	ba := b.Sub(a)
	return func(p Vec) float64 {
		pa := p.Sub(a)
		h := clamp(pa.Dot(ba)/ba.Dot(ba), 0, 1)
		return pa.Sub(ba.Mul(h)).Len() - r
	}
}

// Box is an axis-aligned rectangle from (x0,y0) to (x1,y1) with corner radius r.
func Box(x0, y0, x1, y1, r float64) Shape {
	c := V((x0+x1)/2, (y0+y1)/2)
	hx, hy := (x1-x0)/2, (y1-y0)/2
	return func(p Vec) float64 {
		qx := math.Abs(p.X-c.X) - hx + r
		qy := math.Abs(p.Y-c.Y) - hy + r
		out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
		return out + math.Min(math.Max(qx, qy), 0) - r
	}
}

// Arc is a stroke of half-width hw along a circle of radius r around c, from
// angle a0 to a1 (radians, increasing clockwise on screen), with round caps.
func Arc(c Vec, r, a0, a1, hw float64) Shape {
	span := a1 - a0
	if span >= 2*math.Pi {
		return Ring(c, r, hw)
	}
	e0 := c.Add(V(math.Cos(a0), math.Sin(a0)).Mul(r))
	e1 := c.Add(V(math.Cos(a1), math.Sin(a1)).Mul(r))
	return func(p Vec) float64 {
		q := p.Sub(c)
		ang := math.Atan2(q.Y, q.X) - a0
		ang = math.Mod(ang, 2*math.Pi)
		if ang < 0 {
			ang += 2 * math.Pi
		}
		if ang <= span {
			return math.Abs(q.Len()-r) - hw
		}
		return math.Min(p.Sub(e0).Len(), p.Sub(e1).Len()) - hw
	}
}

// Ring is a full circle stroke of half-width hw.
func Ring(c Vec, r, hw float64) Shape {
	return func(p Vec) float64 { return math.Abs(p.Sub(c).Len()-r) - hw }
}

// Union combines shapes.
func Union(ss ...Shape) Shape {
	return func(p Vec) float64 {
		d := math.Inf(1)
		for _, s := range ss {
			d = math.Min(d, s(p))
		}
		return d
	}
}

// SmoothUnion blends shapes with a fillet of radius k.
func SmoothUnion(k float64, ss ...Shape) Shape {
	return func(p Vec) float64 {
		d := ss[0](p)
		for _, s := range ss[1:] {
			e := s(p)
			h := clamp(0.5+0.5*(e-d)/k, 0, 1)
			d = lerp(e, d, h) - k*h*(1-h)
		}
		return d
	}
}

// Intersect keeps what is inside every shape.
func Intersect(ss ...Shape) Shape {
	return func(p Vec) float64 {
		d := math.Inf(-1)
		for _, s := range ss {
			d = math.Max(d, s(p))
		}
		return d
	}
}

// Subtract removes b from a.
func Subtract(a, b Shape) Shape {
	return func(p Vec) float64 { return math.Max(a(p), -b(p)) }
}

// Grow offsets a shape outward by r (inward when r < 0).
func Grow(s Shape, r float64) Shape {
	return func(p Vec) float64 { return s(p) - r }
}

// Rotate turns a shape by rad around c.
func Rotate(s Shape, c Vec, rad float64) Shape {
	return func(p Vec) float64 { return s(p.RotAbout(c, -rad)) }
}

// Move translates a shape.
func Move(s Shape, d Vec) Shape {
	return func(p Vec) float64 { return s(p.Sub(d)) }
}

// Scale resizes a shape about c.
func Scale(s Shape, c Vec, k float64) Shape {
	return func(p Vec) float64 { return s(p.Sub(c).Mul(1/k).Add(c)) * k }
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func lerp(a, b, t float64) float64    { return a + (b-a)*t }
