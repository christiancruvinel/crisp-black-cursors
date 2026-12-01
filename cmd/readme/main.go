// Command readme draws the README's pictures from the art: a banner of the
// main cursors on a light and a dark band, one picture per cursor, the
// browser extension's included, and the sheet of every scheme cursor at
// four sizes on four backgrounds. Run it from the repository root whenever
// the art changes.
//
//	go run ./cmd/readme -out docs
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"cursorkit/art"
	"cursorkit/curfmt"
	"cursorkit/sheet"
)

func main() {
	out := flag.String("out", "docs", "folder for the pictures")
	flag.Parse()
	for name, m := range pictures() {
		path := filepath.Join(*out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fail(err)
		}
		if err := sheet.Save(path, m); err != nil {
			fail(err)
		}
	}
	fmt.Println("wrote the README's pictures to", *out)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// frame is the animation time the pictures show, mid-spin.
const frame = 0.3

// pictures returns every README picture by its slash-separated path under
// docs/.
func pictures() map[string]*image.NRGBA {
	ps := map[string]*image.NRGBA{
		"hero.png":    hero(),
		"preview.png": preview(),
	}
	// The browser extension's cursors' file names do not overlap the
	// scheme's.
	for _, c := range slices.Concat(art.Set, art.Web) {
		ps["cursors/"+strings.TrimSuffix(c.File, filepath.Ext(c.File))+".png"] = icon(c)
	}
	return ps
}

// icon is one cursor at 64 px on transparency. The README shows it at
// 32 px, so it stays sharp on screens with twice the pixel density.
func icon(c art.Cursor) *image.NRGBA {
	g := art.NewGrid(64)
	m, _, _ := art.Render(c.Draw(g, frame), g)
	return m
}

// preview is the sheet of every cursor at 32, 48, 64 and 96 px, one
// background per column group.
func preview() *image.NRGBA {
	var rows [][]curfmt.Entry
	for _, c := range art.Set {
		var row []curfmt.Entry
		for _, s := range []int{32, 48, 64, 96} {
			g := art.NewGrid(s)
			m, hx, hy := art.Render(c.Draw(g, frame), g)
			row = append(row, curfmt.Entry{Image: m, HotX: hx, HotY: hy})
		}
		rows = append(rows, row)
	}
	return sheet.Draw(rows, 1, sheet.Backgrounds)
}

// The banner is drawn at twice the size the README shows it at, for sharp
// high-density screens: 800 by 256 on screen.
const (
	scale   = 2
	heroW   = 800 * scale
	bandH   = 128 * scale
	radius  = 16 * scale
	curSize = 64 * scale
)

// heroRoles are the cursors on the banner, left to right.
var heroRoles = []string{"Arrow", "Help", "AppStarting", "Wait", "IBeam", "Crosshair", "Hand", "SizeAll", "No"}

// The bands are GitHub's own light and dark surfaces, so the banner sits
// well in either theme and shows the cursors on both.
var (
	lightBand = color.NRGBA{246, 248, 250, 255}
	darkBand  = color.NRGBA{22, 27, 34, 255}
)

// hero is a rounded card, light on top and dark below, with the same row of
// cursors on each band. Each cursor is centered by its ink, shadow included.
func hero() *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, heroW, 2*bandH))
	w, h := float64(heroW), float64(2*bandH)
	for y := range 2 * bandH {
		for x := range heroW {
			// Coverage of the pixel by the rounded card, from its distance.
			px, py := float64(x)+0.5, float64(y)+0.5
			dx := math.Max(math.Abs(px-w/2)-(w/2-radius), 0)
			dy := math.Max(math.Abs(py-h/2)-(h/2-radius), 0)
			cover := math.Min(math.Max(radius-math.Hypot(dx, dy)+0.5, 0), 1)
			c := lightBand
			if y >= bandH {
				c = darkBand
			}
			c.A = uint8(math.Round(cover * 255))
			m.SetNRGBA(x, y, c)
		}
	}
	// Whole-pixel cells, with the remainder split between the two ends.
	cell := heroW / len(heroRoles)
	margin := (heroW - cell*len(heroRoles)) / 2
	for i, role := range heroRoles {
		c := cursor(role)
		g := art.NewGrid(curSize)
		img, _, _ := art.Render(c.Draw(g, frame), g)
		ink := inkBounds(img)
		for band := range 2 {
			ox := margin + i*cell + (cell-ink.Dx())/2 - ink.Min.X
			oy := band*bandH + (bandH-ink.Dy())/2 - ink.Min.Y
			over(m, img, ox, oy)
		}
	}
	return m
}

func cursor(role string) art.Cursor {
	for _, c := range art.Set {
		if c.Role == role {
			return c
		}
	}
	panic("no cursor for role " + role)
}

// inkBounds is the smallest rectangle holding every visible pixel.
func inkBounds(m *image.NRGBA) image.Rectangle {
	var r image.Rectangle
	b := m.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if m.NRGBAAt(x, y).A > 8 {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

// over draws src onto the opaque pixels of dst with its top left at (ox, oy).
func over(dst, src *image.NRGBA, ox, oy int) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			s := src.NRGBAAt(x, y)
			if s.A == 0 {
				continue
			}
			d := dst.NRGBAAt(ox+x, oy+y)
			a := int(s.A)
			mix := func(s, d uint8) uint8 { return uint8((int(s)*a + int(d)*(255-a) + 127) / 255) }
			dst.SetNRGBA(ox+x, oy+y, color.NRGBA{mix(s.R, d.R), mix(s.G, d.G), mix(s.B, d.B), d.A})
		}
	}
}
