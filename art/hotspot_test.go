package art

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

var testSizes = []int{32, 40, 48, 56, 64, 72, 80, 96, 112, 128, 160, 192, 256}

func render(t *testing.T, role string, size int) (*image.NRGBA, int, int) {
	t.Helper()
	for _, c := range Set {
		if c.Role == role {
			g := NewGrid(size)
			return Render(c.Draw(g, 0), g)
		}
	}
	t.Fatalf("no role %s", role)
	return nil, 0, 0
}

// dark reports a pixel that is mostly opaque and mostly black: ink.
func dark(m *image.NRGBA, x, y int) bool {
	if !image.Pt(x, y).In(m.Bounds()) {
		return false
	}
	c := m.NRGBAAt(x, y)
	return c.A > 200 && c.R < 160
}

// The hotspot of a pointing cursor is the first pixel its tip covers: it
// holds ink, and nothing above it in its column does.
func TestTipHotspotsAreOnTheTip(t *testing.T) {
	for _, role := range []string{"Arrow", "Help", "AppStarting", "NWPen", "UpArrow", "Hand", "Pin", "Person"} {
		for _, size := range testSizes {
			m, hx, hy := render(t, role, size)
			if !dark(m, hx, hy) {
				t.Errorf("%s at %d: hotspot (%d,%d) is not on ink: %v", role, size, hx, hy, m.NRGBAAt(hx, hy))
			}
			// The hotspot row is the topmost row with ink anywhere, so a
			// hotspot that slid down the tip's edge fails.
			top := -1
			for y := 0; y < size && top < 0; y++ {
				for x := 0; x < size; x++ {
					if dark(m, x, y) {
						top = y
						break
					}
				}
			}
			if hy != top {
				t.Errorf("%s at %d: hotspot row %d, topmost ink row %d", role, size, hy, top)
			}
		}
	}
}

// light reports a pixel that is mostly opaque and mostly white.
func light(m *image.NRGBA, x, y int) bool {
	c := m.NRGBAAt(x, y)
	return c.A > 200 && c.R > 200
}

// solid reports an opaque pixel of pure black: an outline pixel with a
// crisp edge, not a grey half-covered one.
func solid(m *image.NRGBA, x, y int) bool {
	c := m.NRGBAAt(x, y)
	return c.A > 240 && c.R < 30
}

// The hand's hotspot is in the middle of the index finger: a little below
// the tip, the hotspot column is white, and the outline is as far to its
// left as to its right. The finger's sides are on pixel edges, so the
// outline next to the white is solid black.
func TestHandHotspotsAreCenteredOnTheFinger(t *testing.T) {
	for _, role := range []string{"Hand", "Pin", "Person"} {
		for _, size := range testSizes {
			m, hx, hy := render(t, role, size)
			y := hy + size/8
			white := func(dx int) int {
				n := 0
				for x := hx + dx; light(m, x, y); x += dx {
					n++
				}
				return n
			}
			l, r := white(-1), white(1)
			if !light(m, hx, y) || l != r || !solid(m, hx-l-1, y) || !solid(m, hx+r+1, y) {
				t.Errorf("%s at %d: finger row %d has %d white pixels left of the hotspot and %d right", role, size, y, l, r)
			}
		}
	}
}

// The hand's four fingers are equally wide, give or take a pixel: a row
// through all four, below the folded fingers' round tops and above the
// palm, crosses four white runs within a pixel of each other.
func TestHandFingersAreEquallyWide(t *testing.T) {
	for _, size := range testSizes {
		m, hx, hy := render(t, "Hand", size)
		top := hy
		for top < size && !light(m, hx, top) {
			top++
		}
		if top == size {
			t.Errorf("hand at %d: no white below the hotspot", size)
			continue
		}
		y := top + int(math.Round(8*float64(size)/32))
		x := hx
		for light(m, x-1, y) {
			x--
		}
		var runs []int
		for ; light(m, x, y) || solid(m, x, y); x++ {
			if !light(m, x, y) {
				continue
			}
			if light(m, x-1, y) {
				runs[len(runs)-1]++
			} else {
				runs = append(runs, 1)
			}
		}
		if len(runs) != 4 || slices.Max(runs)-slices.Min(runs) > 1 {
			t.Errorf("hand at %d: finger widths %v in row %d", size, runs, y)
		}
	}
}

// The hand's bottom is flat: its lowest white row is one unbroken run, and
// under the run, short of its round ends, the outline is solid black, so
// the bottom has no dip or notch.
func TestHandBottomIsFlat(t *testing.T) {
	for _, size := range testSizes {
		m, _, _ := render(t, "Hand", size)
		bottom := -1
		for y := range size {
			for x := range size {
				if light(m, x, y) {
					bottom = y
				}
			}
		}
		var runs [][2]int
		for x := range size {
			switch {
			case !light(m, x, bottom):
			case len(runs) > 0 && runs[len(runs)-1][1] == x:
				runs[len(runs)-1][1]++
			default:
				runs = append(runs, [2]int{x, x + 1})
			}
		}
		if len(runs) != 1 {
			t.Errorf("hand at %d: bottom row %d breaks into runs %v", size, bottom, runs)
			continue
		}
		for x := runs[0][0] + 1; x < runs[0][1]-1; x++ {
			if !solid(m, x, bottom+1) {
				t.Errorf("hand at %d: outline pixel (%d,%d) under the bottom is %v", size, x, bottom+1, m.NRGBAAt(x, bottom+1))
			}
		}
	}
}

// Link, Location and Person Select draw the same hand. Away from the badge
// and its shadow, the badge cursors' pixels are the link hand's, moved by
// the difference between the hotspots; and the badge covers at most a
// sliver of the hand's outline, at the palm's edge, never its white.
func TestBadgeHandsMatchTheLinkHand(t *testing.T) {
	for _, size := range testSizes {
		link, hx, hy := render(t, "Hand", size)
		g := NewGrid(size)
		handLayers, _ := hand(g, badgeTip)
		// The badge's shadow falls down and blurs, but not this far.
		reach := int(math.Ceil(3 * g.S))
		for _, c := range Set {
			if c.Role != "Pin" && c.Role != "Person" {
				continue
			}
			gl := c.Draw(g, 0)
			m, bx, by := Render(gl, g)
			if by != hy {
				t.Errorf("%s at %d: hotspot row %d, link hand's %d", c.Role, size, by, hy)
				continue
			}
			// The badge alone, without the hand or a shadow.
			badge, _, _ := Render(Glyph{Layers: gl.Layers[len(handLayers):], NoShadow: true}, g)
			box := image.Rectangle{}
			for y := range size {
				for x := range size {
					if badge.NRGBAAt(x, y).A > 0 {
						box = box.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			box = box.Inset(-reach)
			dx := hx - bx
			bad, area, covered, white := 0, 0, 0, 0
			for y := range size {
				for x := range size {
					var want color.NRGBA
					if sx := x + dx; sx >= 0 && sx < size {
						want = link.NRGBAAt(sx, y)
					}
					if badge.NRGBAAt(x, y).A > 0 {
						area++
						if want.A > 200 {
							covered++
							if want.R > 200 {
								white++
							}
						}
					}
					if !image.Pt(x, y).In(box) && m.NRGBAAt(x, y) != want {
						bad++
					}
				}
			}
			if bad > 0 {
				t.Errorf("%s at %d: %d pixels away from the badge differ from the link hand", c.Role, size, bad)
			}
			if covered*5 > area {
				t.Errorf("%s at %d: the badge covers %d of the hand's pixels, over a fifth of its own %d", c.Role, size, covered, area)
			}
			if white > 0 {
				t.Errorf("%s at %d: the badge covers %d of the hand's white pixels", c.Role, size, white)
			}
		}
	}
}

// Centered cursors put the hotspot where the arms are equally far away.
func TestCrosshairHotspotIsCentered(t *testing.T) {
	for _, size := range testSizes {
		m, hx, hy := render(t, "Crosshair", size)
		dist := func(dx, dy int) int {
			for d := 1; d < size; d++ {
				if dark(m, hx+dx*d, hy+dy*d) {
					return d
				}
			}
			return -1
		}
		l, r, u, d := dist(-1, 0), dist(1, 0), dist(0, -1), dist(0, 1)
		if l != r || u != d || l != u || l < 0 {
			t.Errorf("crosshair at %d: hotspot (%d,%d) has arms at left %d right %d up %d down %d", size, hx, hy, l, r, u, d)
		}
		if !dark(m, hx-l, hy) || dark(m, hx, hy) {
			t.Errorf("crosshair at %d: center pixel should be clear", size)
		}
	}
}

// The browser cursors' hotspots: in the grab hands, a white pixel of the
// palm; in the magnifiers, the center of the plus or minus sign, which is
// black and has as much sign to its left as to its right. At every size the
// hotspot is the pixel a browser picks from the 1x hotspot: scaled by the
// image's scale and rounded.
func TestWebHotspots(t *testing.T) {
	for _, c := range Web {
		g1 := NewGrid(32)
		_, h1x, h1y := Render(c.Draw(g1, 0), g1)
		for i, size := range WebSizes() {
			g := NewGrid(size)
			m, hx, hy := Render(c.Draw(g, 0), g)
			k := WebScales[i]
			if wx, wy := int(math.Round(float64(h1x)*k)), int(math.Round(float64(h1y)*k)); hx != wx || hy != wy {
				t.Errorf("%s at %d: hotspot (%d,%d), but a browser uses (%d,%d)", c.Role, size, hx, hy, wx, wy)
			}
			switch c.Role {
			case "grab", "grabbing":
				if !light(m, hx, hy) {
					t.Errorf("%s at %d: hotspot (%d,%d) is not on the palm", c.Role, size, hx, hy)
				}
			default:
				run := func(dx int) int {
					n := 0
					for x := hx + dx; dark(m, x, hy); x += dx {
						n++
					}
					return n
				}
				if !dark(m, hx, hy) || run(-1) != run(1) {
					t.Errorf("%s at %d: hotspot (%d,%d) is not the sign's center", c.Role, size, hx, hy)
				}
			}
		}
	}
}

// Nothing but the faintest shadow may touch the canvas edge.
func TestNothingClipped(t *testing.T) {
	for _, c := range slices.Concat(Set, Web) {
		sizes := []int{32, 40, 64, 256}
		switch c.Role {
		case "Hand", "Pin", "Person":
			// The thumb and the badges come closest to the edges.
			sizes = testSizes
		case "grab", "grabbing", "zoom-in", "zoom-out":
			sizes = WebSizes()
		}
		for _, size := range sizes {
			for _, tm := range []float64{0, 0.25, 0.5, 0.75} {
				g := NewGrid(size)
				m, _, _ := Render(c.Draw(g, tm), g)
				b := m.Bounds()
				for i := 0; i < size; i++ {
					for _, p := range []image.Point{{i, 0}, {i, b.Max.Y - 1}, {0, i}, {b.Max.X - 1, i}} {
						if a := m.NRGBAAt(p.X, p.Y).A; a > 40 {
							t.Errorf("%s at %d (t=%.2f): alpha %d at canvas edge %v", c.Role, size, tm, a, p)
						}
					}
				}
			}
		}
	}
}
