// Command build renders the whole cursor scheme into a folder: the 17 cursor
// files, an INF for right-click Install, per-user install and uninstall
// scripts, and a preview sheet decoded back from the written files.
//
//	go run ./cmd/build -out dist
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"cursorkit/art"
	"cursorkit/curfmt"
	"cursorkit/scheme"
	"cursorkit/sheet"
)

const (
	schemeName = "Crisp Black"
	artist     = "cursorkit"
)

func main() {
	out := flag.String("out", "dist", "output root; the scheme goes in a folder named after it")
	sizes := flag.String("sizes", "32,40,48,56,64,72,80,96,112,128,160,192,256", "pixel sizes in every cursor")
	aniSizes := flag.String("ani-sizes", "32,40,48,56,64,72,80,96,128,192,256", "pixel sizes in animated cursors, whose frames Windows limits")
	flag.Parse()

	ss, as := parseSizes(*sizes), parseSizes(*aniSizes)
	dir := filepath.Join(*out, schemeName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}

	files := map[string]string{}
	var rows [][]curfmt.Entry
	for _, c := range art.Set {
		path := filepath.Join(dir, c.File)
		var data []byte
		var err error
		if c.Frames > 1 {
			a := &curfmt.Animation{Title: schemeName + " " + c.Role, Artist: artist}
			for f := range c.Frames {
				a.Frames = append(a.Frames, render(c, as, true, float64(f)/float64(c.Frames)))
				a.Rates = append(a.Rates, c.Rate)
				a.Sequence = append(a.Sequence, f)
			}
			data, err = curfmt.WriteAnimation(a)
			if err == nil {
				err = checkFrames(a)
			}
		} else {
			cur := render(c, ss, false, 0)
			data, err = curfmt.WriteCursor(&cur)
		}
		if err != nil {
			fail(fmt.Errorf("%s: %w", c.Role, err))
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			fail(err)
		}
		files[c.Role] = c.File

		// Read the file back, so the preview shows what was written.
		var back *curfmt.Cursor
		if c.Frames > 1 {
			a, err := curfmt.ReadAnimation(data)
			if err != nil {
				fail(fmt.Errorf("%s: reading back: %w", c.Role, err))
			}
			back = &a.Frames[len(a.Frames)/3]
		} else {
			back, err = curfmt.ReadCursor(data)
			if err != nil {
				fail(fmt.Errorf("%s: reading back: %w", c.Role, err))
			}
		}
		var row []curfmt.Entry
		for _, e := range back.Entries {
			if d := e.Image.Bounds().Dx(); d == 32 || d == 48 || d == 64 || d == 96 {
				row = append(row, e)
			}
		}
		rows = append(rows, row)
		fmt.Printf("%-12s %-18s %7.1f KB\n", c.Role, c.File, float64(len(data))/1024)
	}

	sc := scheme.Scheme{Name: schemeName, Folder: schemeName, Files: files}
	inf, err := sc.INF()
	if err != nil {
		fail(err)
	}
	write(filepath.Join(dir, "install.inf"), inf)
	write(filepath.Join(dir, "install.ps1"), sc.InstallPS1())
	write(filepath.Join(dir, "uninstall.ps1"), sc.UninstallPS1())
	if err := sheet.Write(filepath.Join(*out, "preview.png"), rows, 1); err != nil {
		fail(err)
	}
	fmt.Println("wrote", dir)
}

// render draws one cursor (or one animation frame) at every size. Windows
// ignores PNG entries in a file that also has bitmap entries, so a file is all
// one kind: bitmaps for static cursors, as Windows' own files are, and PNG
// for animation frames, which fail to load once a frame's bitmaps pass
// about 64 KiB.
func render(c art.Cursor, sizes []int, asPNG bool, t float64) curfmt.Cursor {
	var cur curfmt.Cursor
	for _, s := range sizes {
		g := art.NewGrid(s)
		img, hx, hy := art.Render(c.Draw(g, t), g)
		cur.Entries = append(cur.Entries, curfmt.Entry{
			Image: img, HotX: hx, HotY: hy, BitCount: 32, IsPNG: asPNG,
		})
	}
	return cur
}

func write(path, text string) {
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// frameBudget is the safe limit for an .ani frame's bytes outside its largest
// entry; Windows refuses the file at about 64 KiB.
const frameBudget = 56 << 10

func checkFrames(a *curfmt.Animation) error {
	for i := range a.Frames {
		data, err := curfmt.WriteCursor(&a.Frames[i])
		if err != nil {
			return err
		}
		largest := 0
		for _, e := range a.Frames[i].Entries {
			one, err := curfmt.WriteCursor(&curfmt.Cursor{Entries: []curfmt.Entry{e}})
			if err != nil {
				return err
			}
			largest = max(largest, len(one))
		}
		if rest := len(data) - largest; rest > frameBudget {
			return fmt.Errorf("frame %d: %d bytes outside its largest entry, over the %d budget", i, rest, frameBudget)
		}
	}
	return nil
}

func parseSizes(list string) []int {
	var ss []int
	for _, s := range strings.Split(list, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || n < 1 || n > 256 {
			fail(fmt.Errorf("bad size %q", s))
		}
		ss = append(ss, n)
	}
	return ss
}
