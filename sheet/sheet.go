// Package sheet draws contact sheets of cursor images on light and dark
// backgrounds, so contrast problems show at a glance.
package sheet

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"cursorkit/curfmt"
)

// Backgrounds are the surfaces every cursor is checked against.
var Backgrounds = []color.NRGBA{
	{255, 255, 255, 255}, // white
	{0, 0, 0, 255},       // black
	{128, 128, 128, 255}, // mid gray
	{32, 32, 32, 255},    // dark theme surface
}

// Write saves a sheet: one row per slice, each entry drawn once per
// background, at the given pixel zoom. A red dot above and left of each
// image marks the hotspot column and row.
func Write(path string, rows [][]curfmt.Entry, zoom int) error {
	return Save(path, Draw(rows, zoom, Backgrounds))
}

// Draw renders a sheet into memory.
func Draw(rows [][]curfmt.Entry, zoom int, bgs []color.NRGBA) *image.NRGBA {
	const pad = 6
	rowH := make([]int, len(rows))
	width := 0
	for i, row := range rows {
		w := 0
		for _, e := range row {
			rowH[i] = max(rowH[i], e.Image.Bounds().Dy()*zoom)
			w += e.Image.Bounds().Dx()*zoom + 2*pad
		}
		width = max(width, w*len(bgs))
	}
	height := 0
	for _, h := range rowH {
		height += h + 2*pad
	}
	out := image.NewNRGBA(image.Rect(0, 0, max(width, 1), max(height, 1)))
	draw.Draw(out, out.Bounds(), &image.Uniform{color.NRGBA{200, 60, 160, 255}}, image.Point{}, draw.Src)
	y := 0
	for i, row := range rows {
		x := 0
		for _, bg := range bgs {
			for _, e := range row {
				b := e.Image.Bounds()
				cell := image.Rect(x, y, x+b.Dx()*zoom+2*pad, y+rowH[i]+2*pad)
				draw.Draw(out, cell, &image.Uniform{bg}, image.Point{}, draw.Src)
				ox, oy := x+pad, y+pad
				for py := 0; py < b.Dy(); py++ {
					for px := 0; px < b.Dx(); px++ {
						c := e.Image.NRGBAAt(b.Min.X+px, b.Min.Y+py)
						for zy := range zoom {
							for zx := range zoom {
								blend(out, ox+px*zoom+zx, oy+py*zoom+zy, c)
							}
						}
					}
				}
				red := color.NRGBA{255, 0, 0, 255}
				for z := range zoom {
					out.SetNRGBA(ox+e.HotX*zoom+z, oy-3, red)
					out.SetNRGBA(ox-3, oy+e.HotY*zoom+z, red)
				}
				x = cell.Max.X
			}
		}
		y += rowH[i] + 2*pad
	}
	return out
}

// Save writes an image as PNG.
func Save(path string, m image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, m); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func blend(dst *image.NRGBA, x, y int, c color.NRGBA) {
	d := dst.NRGBAAt(x, y)
	a := int(c.A)
	mix := func(s, t uint8) uint8 { return uint8((int(s)*a + int(t)*(255-a) + 127) / 255) }
	dst.SetNRGBA(x, y, color.NRGBA{mix(c.R, d.R), mix(c.G, d.G), mix(c.B, d.B), 255})
}
