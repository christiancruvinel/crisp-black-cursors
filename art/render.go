package art

import (
	"image"
	"image/color"
	"math"
)

// Design is the size of the design space: one unit is one pixel at 32 px.
const Design = 32.0

var (
	Black = color.NRGBA{0, 0, 0, 255}
	White = color.NRGBA{255, 255, 255, 255}
)

// Layer is one shape filled with one color. Layers paint in order.
type Layer struct {
	Shape Shape
	Color color.NRGBA
}

// Glyph is one cursor image, ready to render.
type Glyph struct {
	Layers []Layer
	// Hot is the hotspot in design units; the hotspot pixel is the one that
	// contains this point.
	Hot Vec
	// NoShadow turns off the soft drop shadow.
	NoShadow bool
}

// Grid knows the pixel size a glyph is being drawn at, so designs can snap
// straight edges and stroke widths to whole pixels and stay crisp.
type Grid struct {
	Size int
	S    float64 // pixels per design unit
}

func NewGrid(size int) Grid { return Grid{size, float64(size) / Design} }

// Edge snaps a coordinate to the nearest pixel boundary.
func (g Grid) Edge(v float64) float64 { return math.Round(v*g.S) / g.S }

// Mid snaps a coordinate to the center of the pixel that contains it.
func (g Grid) Mid(v float64) float64 { return (math.Floor(v*g.S) + 0.5) / g.S }

// Px returns the width w rounded to whole pixels (at least one), in units.
func (g Grid) Px(w float64) float64 { return float64(max(1, int(math.Round(w*g.S)))) / g.S }

// OddPx is like Px but always an odd number of pixels, so a stroke centered
// on a pixel center stays crisp on both sides.
func (g Grid) OddPx(w float64) float64 {
	n := max(1, int(math.Round(w*g.S)))
	if n%2 == 0 {
		if w*g.S >= float64(n) {
			n++
		} else {
			n--
		}
	}
	return float64(max(1, n)) / g.S
}

// Center snaps a center line for a stroke of width w (already snapped):
// to a pixel center for odd pixel widths, to a pixel edge for even ones.
func (g Grid) Center(v, w float64) float64 {
	if int(math.Round(w*g.S))%2 == 1 {
		return g.Mid(v)
	}
	return g.Edge(v)
}

// Shadow settings, in design units.
const (
	shadowSigma   = 0.85
	shadowOffset  = 0.75
	shadowOpacity = 0.36
)

// Render rasterizes a glyph at g.Size pixels square. It returns the image
// (straight alpha) and the hotspot pixel.
func Render(gl Glyph, g Grid) (*image.NRGBA, int, int) {
	n := g.Size
	// Premultiplied RGBA accumulators.
	buf := make([][4]float64, n*n)
	for _, l := range gl.Layers {
		cr := float64(l.Color.R) / 255
		cg := float64(l.Color.G) / 255
		cb := float64(l.Color.B) / 255
		ca := float64(l.Color.A) / 255
		for y := range n {
			for x := range n {
				cov := coverage(l.Shape, x, y, g.S)
				if cov == 0 {
					continue
				}
				a := cov * ca
				p := &buf[y*n+x]
				p[0] = cr*a + p[0]*(1-a)
				p[1] = cg*a + p[1]*(1-a)
				p[2] = cb*a + p[2]*(1-a)
				p[3] = a + p[3]*(1-a)
			}
		}
	}
	if !gl.NoShadow {
		alpha := make([]float64, n*n)
		for i := range buf {
			alpha[i] = buf[i][3]
		}
		sh := blur(alpha, n, shadowSigma*g.S)
		off := shadowOffset * g.S
		for y := range n {
			for x := range n {
				s := sample(sh, n, float64(x), float64(y)-off) * shadowOpacity
				p := &buf[y*n+x]
				// The cursor goes over its shadow; the shadow is black, so
				// only alpha changes.
				p[3] = p[3] + s*(1-p[3])
			}
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			p := buf[y*n+x]
			if p[3] <= 0.5/255 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				q(p[0] / p[3]), q(p[1] / p[3]), q(p[2] / p[3]), q(p[3]),
			})
		}
	}
	hx := clampInt(int(math.Floor(gl.Hot.X*g.S)), 0, n-1)
	hy := clampInt(int(math.Floor(gl.Hot.Y*g.S)), 0, n-1)
	return img, hx, hy
}

// coverage is how much of pixel (x,y) lies inside s, from 0 to 1.
func coverage(s Shape, x, y int, scale float64) float64 {
	cx := (float64(x) + 0.5) / scale
	cy := (float64(y) + 0.5) / scale
	d := s(V(cx, cy)) * scale // in pixels
	if d > 0.75 {
		return 0
	}
	if d < -0.75 {
		return 1
	}
	const k = 5 // k*k samples per pixel
	sum := 0.0
	for j := range k {
		for i := range k {
			px := (float64(x) + (float64(i)+0.5)/k) / scale
			py := (float64(y) + (float64(j)+0.5)/k) / scale
			ds := s(V(px, py)) * scale * k // in sample cells
			sum += clamp(0.5-ds, 0, 1)
		}
	}
	return sum / (k * k)
}

func blur(src []float64, n int, sigma float64) []float64 {
	r := int(math.Ceil(sigma * 3))
	kern := make([]float64, 2*r+1)
	total := 0.0
	for i := -r; i <= r; i++ {
		v := math.Exp(-float64(i*i) / (2 * sigma * sigma))
		kern[i+r] = v
		total += v
	}
	for i := range kern {
		kern[i] /= total
	}
	tmp := make([]float64, n*n)
	out := make([]float64, n*n)
	for y := range n {
		for x := range n {
			s := 0.0
			for i := -r; i <= r; i++ {
				if xx := x + i; xx >= 0 && xx < n {
					s += src[y*n+xx] * kern[i+r]
				}
			}
			tmp[y*n+x] = s
		}
	}
	for y := range n {
		for x := range n {
			s := 0.0
			for i := -r; i <= r; i++ {
				if yy := y + i; yy >= 0 && yy < n {
					s += tmp[yy*n+x] * kern[i+r]
				}
			}
			out[y*n+x] = s
		}
	}
	return out
}

// sample reads a float image with bilinear filtering, zero outside.
func sample(a []float64, n int, x, y float64) float64 {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	at := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= n || y >= n {
			return 0
		}
		return a[y*n+x]
	}
	top := lerp(at(x0, y0), at(x0+1, y0), fx)
	bot := lerp(at(x0, y0+1), at(x0+1, y0+1), fx)
	return lerp(top, bot, fy)
}

func q(v float64) uint8 { return uint8(math.Round(clamp(v, 0, 1) * 255)) }

func clampInt(v, lo, hi int) int { return max(lo, min(hi, v)) }
