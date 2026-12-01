// Command preview renders the art straight to a contact sheet, without
// writing cursor files, for quick design iterations.
//
//	go run ./cmd/preview -out sheet.png -sizes 32,48,64 [-zoom 1] [-only Arrow,Hand] [-anim]
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"cursorkit/art"
	"cursorkit/curfmt"
	"cursorkit/sheet"
)

func main() {
	out := flag.String("out", "preview.png", "sheet to write")
	sizes := flag.String("sizes", "32,48,64,96", "pixel sizes")
	zoom := flag.Int("zoom", 1, "pixel zoom")
	only := flag.String("only", "", "comma-separated roles to draw")
	anim := flag.Bool("anim", false, "draw animation frames instead of sizes (first size only)")
	flag.Parse()

	var ss []int
	for _, s := range strings.Split(*sizes, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad size:", s)
			os.Exit(2)
		}
		ss = append(ss, n)
	}
	want := map[string]bool{}
	for _, r := range strings.Split(*only, ",") {
		if r != "" {
			want[r] = true
		}
	}
	var rows [][]curfmt.Entry
	for _, c := range slices.Concat(art.Set, art.Web) {
		if len(want) > 0 && !want[c.Role] {
			continue
		}
		var row []curfmt.Entry
		if *anim && c.Frames > 1 {
			g := art.NewGrid(ss[0])
			for f := range c.Frames {
				img, hx, hy := art.Render(c.Draw(g, float64(f)/float64(c.Frames)), g)
				row = append(row, curfmt.Entry{Image: img, HotX: hx, HotY: hy})
				if len(row) == 12 {
					rows = append(rows, row)
					row = nil
				}
			}
		} else {
			for _, s := range ss {
				g := art.NewGrid(s)
				img, hx, hy := art.Render(c.Draw(g, 0.3), g)
				row = append(row, curfmt.Entry{Image: img, HotX: hx, HotY: hy})
			}
		}
		if row != nil {
			rows = append(rows, row)
		}
	}
	bgs := sheet.Backgrounds
	if *anim {
		bgs = bgs[:2]
	}
	if err := sheet.Save(*out, sheet.Draw(rows, *zoom, bgs)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
