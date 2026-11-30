package art

import (
	"image"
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

// Nothing but the faintest shadow may touch the canvas edge.
func TestNothingClipped(t *testing.T) {
	for _, c := range Set {
		for _, size := range []int{32, 40, 64, 256} {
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
