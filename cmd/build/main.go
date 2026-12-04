// Command build renders the whole cursor scheme into a folder: the cursor
// files, an INF for right-click Install, install and uninstall scripts for
// the current user with double-click batch files to run them, a how-to, and the
// license. It packs that folder into the release zip, and writes a preview
// sheet decoded back from the written files. It also writes the browser
// extension, Crisp Black for the web, as a folder and a zip of its own.
//
//	go run ./cmd/build -out dist
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cursorkit/art"
	"cursorkit/curfmt"
	"cursorkit/scheme"
	"cursorkit/sheet"
	"cursorkit/webext"
)

const (
	schemeName = "Crisp Black"
	artist     = "cursorkit"
	homepage   = "https://github.com/christiancruvinel/crisp-black-cursors"
)

// retired are the cursor files that earlier versions installed for Location
// Select and Person Select. Windows 11 never showed them, so the scheme no
// longer draws those two, and the PowerShell installers delete these files.
var retired = []string{"location.cur", "person.cur"}

func main() {
	out := flag.String("out", "dist", "output root; the scheme goes in a folder named after it")
	sizes := flag.String("sizes", "32,40,48,56,64,72,80,96,112,128,160,192,256", "pixel sizes in every cursor")
	aniSizes := flag.String("ani-sizes", "32,40,48,56,64,72,80,96,128,192,256", "pixel sizes in animated cursors, whose frames Windows limits")
	license := flag.String("license", "LICENSE", "license file to ship as LICENSE.txt")
	flag.Parse()

	lic, err := os.ReadFile(*license)
	if err != nil {
		fail(fmt.Errorf("license: %w (run the build from the repository root)", err))
	}

	ss, as := parseSizes(*sizes), parseSizes(*aniSizes)
	dir := filepath.Join(*out, schemeName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}

	// put writes one file of the scheme folder and lists it for the zip, so
	// the zip holds exactly the files this build wrote.
	var shipped []string
	put := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			fail(err)
		}
		shipped = append(shipped, name)
	}

	files := map[string]string{}
	var rows [][]curfmt.Entry
	for _, c := range art.Set {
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
		put(c.File, data)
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

	sc := scheme.Scheme{Name: schemeName, Folder: schemeName, Files: files, Retired: retired}
	inf, err := sc.INF()
	if err != nil {
		fail(err)
	}
	installCmd, err := sc.InstallCmd()
	if err != nil {
		fail(err)
	}
	uninstallCmd, err := sc.UninstallCmd()
	if err != nil {
		fail(err)
	}
	// Notepad on older Windows 10 shows LF-only text as one line.
	licText := strings.ReplaceAll(strings.ReplaceAll(string(lic), "\r\n", "\n"), "\n", "\r\n")
	for _, f := range []struct{ name, text string }{
		{sc.InstallCmdFile(), installCmd},
		{sc.UninstallCmdFile(), uninstallCmd},
		{scheme.HowToFile, sc.HowTo("License: MIT, in LICENSE.txt.", "Source: "+homepage)},
		{"install.inf", inf},
		{"install.ps1", sc.InstallPS1()},
		{"uninstall.ps1", sc.UninstallPS1()},
		{"LICENSE.txt", licText},
	} {
		put(f.name, []byte(f.text))
	}
	if err := sheet.Write(filepath.Join(*out, "preview.png"), rows, 1); err != nil {
		fail(err)
	}
	zipPath := filepath.Join(*out, strings.ReplaceAll(schemeName, " ", "-")+".zip")
	if err := writeZip(zipPath, dir, shipped, time.Now()); err != nil {
		fail(err)
	}
	fmt.Println("wrote", dir, "and", zipPath)
	extDir, extZip := buildExtension(*out, []byte(licText))
	fmt.Println("wrote", extDir, "and", extZip)
	sums := filepath.Join(*out, "SHA256SUMS.txt")
	if err := writeSums(sums, zipPath, extZip); err != nil {
		fail(err)
	}
	fmt.Println("wrote", sums)
}

// writeSums writes the release's checksum file: one "<sha256>  <name>" line
// per file, as sha256sum writes them, so `sha256sum -c` can check them.
func writeSums(path string, files ...string) error {
	var b strings.Builder
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256(data), filepath.Base(f))
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// extVersion is the browser extension's version.
const extVersion = "1.0.0"

// buildExtension writes the browser extension's folder, ready for Load
// unpacked, and packs it into its own zip, at the top level like the
// scheme's. It returns the folder and the zip.
func buildExtension(out string, license []byte) (string, string) {
	dir := filepath.Join(out, webext.Name)
	if err := os.MkdirAll(filepath.Join(dir, "icons"), 0o755); err != nil {
		fail(err)
	}
	var shipped []string
	put := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), data, 0o644); err != nil {
			fail(err)
		}
		shipped = append(shipped, name)
	}
	manifest, err := webext.Manifest(extVersion)
	if err != nil {
		fail(err)
	}
	images, err := webext.Images(art.Web)
	if err != nil {
		fail(err)
	}
	put("manifest.json", manifest)
	put("cursor-images.js", []byte(images))
	put("cursors.js", []byte(webext.Script))
	for _, s := range webext.IconSizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, webext.Icon(s)); err != nil {
			fail(err)
		}
		put(fmt.Sprintf("icons/%d.png", s), buf.Bytes())
	}
	put(webext.HowToFile, []byte(webext.HowTo("License: MIT, in LICENSE.txt.", "Source: "+homepage)))
	put("LICENSE.txt", license)
	zipPath := filepath.Join(out, strings.ReplaceAll(webext.Name, " ", "-")+".zip")
	if err := writeZip(zipPath, dir, shipped, time.Now()); err != nil {
		fail(err)
	}
	return dir, zipPath
}

// writeZip packs the named files of dir into a zip at path, at its top
// level. Explorer's Extract All already makes a folder named after the zip,
// so the user opens that one folder and finds the installer in it.
func writeZip(path, dir string, names []string, modified time.Time) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	zw := zip.NewWriter(f)
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return err
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: modified})
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return zw.Close()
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
