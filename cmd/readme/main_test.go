package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

const docs = "../../docs"

// The committed pictures in docs/ match what the art draws now, so the
// README never shows old cursors. Pixels are compared, not PNG bytes, so a
// new Go version's compressor does not fail the test, and each channel may
// differ by one level, for floating-point rounding that differs between
// processors.
func TestPicturesAreCurrent(t *testing.T) {
	for name, want := range pictures() {
		f, err := os.Open(filepath.Join(docs, filepath.FromSlash(name)))
		if err != nil {
			t.Errorf("%s: %v; run go run ./cmd/readme -out docs", name, err)
			continue
		}
		got, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !matches(got, want) {
			t.Errorf("docs/%s is out of date; run go run ./cmd/readme -out docs", name)
		}
	}
}

// docs/cursors holds a picture for each cursor and nothing else, so a
// renamed cursor leaves no old picture behind.
func TestNoLeftoverCursorPictures(t *testing.T) {
	want := pictures()
	files, err := filepath.Glob(filepath.Join(docs, "cursors", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if _, ok := want["cursors/"+filepath.Base(f)]; !ok {
			t.Errorf("docs/cursors/%s belongs to no cursor; delete it", filepath.Base(f))
		}
	}
}

// matches reports whether a and b are the same size and every channel of
// every pixel is within one level.
func matches(a image.Image, b *image.NRGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	near := func(x, y uint8) bool { d := int(x) - int(y); return d >= -1 && d <= 1 }
	r := b.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			p := color.NRGBAModel.Convert(a.At(x, y)).(color.NRGBA)
			q := b.NRGBAAt(x, y)
			if !near(p.R, q.R) || !near(p.G, q.G) || !near(p.B, q.B) || !near(p.A, q.A) {
				return false
			}
		}
	}
	return true
}
