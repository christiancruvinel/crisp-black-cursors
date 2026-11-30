// Command inspect lists what is inside .cur and .ani files and draws a
// contact sheet of them on light and dark backgrounds.
//
//	go run ./cmd/inspect -sheet out.png file.cur file.ani ...
package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cursorkit/curfmt"
	"cursorkit/sheet"
)

func main() {
	sheetPath := flag.String("sheet", "", "write a contact sheet PNG here")
	maxSize := flag.Int("max", 128, "largest entry size drawn on the sheet")
	zoom := flag.Int("zoom", 1, "pixel zoom on the sheet")
	frames := flag.Bool("frames", false, "draw every animation frame (largest size only)")
	flag.Parse()

	var rows [][]curfmt.Entry
	for _, path := range flag.Args() {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		name := filepath.Base(path)
		var cur *curfmt.Cursor
		if strings.EqualFold(filepath.Ext(path), ".ani") {
			a, err := curfmt.ReadAnimation(data)
			if err != nil {
				fmt.Printf("%-44s ERROR %v\n", name, err)
				continue
			}
			total := 0
			for _, s := range a.Sequence {
				_ = s
			}
			for _, r := range a.Rates {
				total += r
			}
			fmt.Printf("%-44s ani: %d frames, %d steps, loop %.2fs, rates %v\n", name, len(a.Frames), len(a.Sequence), float64(total)/60, a.Rates)
			cur = &a.Frames[0]
			if *frames {
				var row []curfmt.Entry
				for _, f := range a.Frames {
					row = append(row, largest(f.Entries, *maxSize))
				}
				rows = append(rows, row)
			}
		} else {
			c, err := curfmt.ReadCursor(data)
			if err != nil {
				fmt.Printf("%-44s ERROR %v\n", name, err)
				continue
			}
			cur = c
		}
		var desc []string
		es := append([]curfmt.Entry(nil), cur.Entries...)
		sort.Slice(es, func(i, j int) bool { return es[i].Image.Bounds().Dx() < es[j].Image.Bounds().Dx() })
		for _, e := range es {
			b := e.Image.Bounds()
			kind := fmt.Sprintf("%dbpp", e.BitCount)
			if e.IsPNG {
				kind = "png"
			}
			desc = append(desc, fmt.Sprintf("%dx%d %s hot(%d,%d) ink%s", b.Dx(), b.Dy(), kind, e.HotX, e.HotY, inkBox(e.Image)))
		}
		fmt.Printf("%-44s %s\n", name, strings.Join(desc, " | "))
		if !*frames {
			var row []curfmt.Entry
			for _, e := range es {
				if e.Image.Bounds().Dx() <= *maxSize {
					row = append(row, e)
				}
			}
			rows = append(rows, row)
		}
	}
	if *sheetPath != "" {
		if err := sheet.Write(*sheetPath, rows, *zoom); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func largest(es []curfmt.Entry, max int) curfmt.Entry {
	best := es[0]
	for _, e := range es {
		d := e.Image.Bounds().Dx()
		if d <= max && (d > best.Image.Bounds().Dx() || best.Image.Bounds().Dx() > max) {
			best = e
		}
	}
	return best
}

// inkBox reports the bounding box of visible pixels, which shows how much of
// the canvas the drawing really uses.
func inkBox(m *image.NRGBA) string {
	b := m.Bounds()
	x0, y0, x1, y1 := b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if m.NRGBAAt(x, y).A > 24 {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return "[empty]"
	}
	return fmt.Sprintf("[%d,%d %dx%d]", x0, y0, x1-x0+1, y1-y0+1)
}
