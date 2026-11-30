package curfmt

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"strings"
	"testing"
)

// testImage makes a w*h image with varied colours and alpha (0, partial, 255).
func testImage(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var a uint8
			switch (x + y) % 4 {
			case 0:
				a = 0
			case 1:
				a = 77
			case 2:
				a = 200
			default:
				a = 255
			}
			c := color.NRGBA{uint8(x * 7), uint8(y * 5), uint8(x + y), a}
			if a == 0 {
				c = color.NRGBA{} // fully transparent pixels carry no colour
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func samePixels(t *testing.T, got, want *image.NRGBA) {
	t.Helper()
	if got.Bounds() != want.Bounds() {
		t.Fatalf("bounds %v, want %v", got.Bounds(), want.Bounds())
	}
	for y := 0; y < want.Bounds().Dy(); y++ {
		for x := 0; x < want.Bounds().Dx(); x++ {
			if g, w := got.NRGBAAt(x, y), want.NRGBAAt(x, y); g != w {
				t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, g, w)
			}
		}
	}
}

func TestCursorRoundTrip(t *testing.T) {
	in := &Cursor{Entries: []Entry{
		{Image: testImage(256, 256), HotX: 255, HotY: 3, IsPNG: true, BitCount: 32},
		{Image: testImage(32, 32), HotX: 1, HotY: 2, BitCount: 32},
		{Image: testImage(48, 48), HotX: 5, HotY: 6, BitCount: 32},
		{Image: testImage(256, 256), HotX: 0, HotY: 0, BitCount: 32}, // DIB 256
		{Image: testImage(1, 1), HotX: 0, HotY: 0, BitCount: 32},
		{Image: testImage(33, 17), HotX: 32, HotY: 16, BitCount: 32}, // odd, non-square
	}}
	data, err := WriteCursor(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ReadCursor(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Entries) != len(in.Entries) {
		t.Fatalf("%d entries, want %d", len(out.Entries), len(in.Entries))
	}
	// Ascending size; stable for equal sizes (PNG 256 was listed before DIB 256).
	wantOrder := []int{4, 1, 5, 2, 0, 3}
	prev := 0
	for i, e := range out.Entries {
		w := in.Entries[wantOrder[i]]
		if e.Image.Bounds().Dx() < prev {
			t.Errorf("entry %d not ascending", i)
		}
		prev = e.Image.Bounds().Dx()
		if e.HotX != w.HotX || e.HotY != w.HotY {
			t.Errorf("entry %d hotspot (%d,%d), want (%d,%d)", i, e.HotX, e.HotY, w.HotX, w.HotY)
		}
		if e.IsPNG != w.IsPNG {
			t.Errorf("entry %d IsPNG=%v, want %v", i, e.IsPNG, w.IsPNG)
		}
		if e.BitCount != 32 {
			t.Errorf("entry %d bitcount %d", i, e.BitCount)
		}
		samePixels(t, e.Image, w.Image)
	}
}

func TestDirectoryFields(t *testing.T) {
	data, err := WriteCursor(&Cursor{Entries: []Entry{{Image: testImage(256, 256), HotX: 9, HotY: 11}}})
	if err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	if le.Uint16(data[2:]) != 2 || le.Uint16(data[4:]) != 1 {
		t.Fatal("bad header")
	}
	d := data[6:]
	if d[0] != 0 || d[1] != 0 {
		t.Errorf("256 should be stored as 0, got %d,%d", d[0], d[1])
	}
	if le.Uint16(d[4:]) != 9 || le.Uint16(d[6:]) != 11 {
		t.Errorf("hotspot fields %d,%d", le.Uint16(d[4:]), le.Uint16(d[6:]))
	}
	if int(le.Uint32(d[12:])) != 22 {
		t.Errorf("offset %d", le.Uint32(d[12:]))
	}
	if int(le.Uint32(d[8:])) != len(data)-22 {
		t.Errorf("size field %d", le.Uint32(d[8:]))
	}
	// DIB header: biHeight is doubled.
	dib := data[22:]
	if le.Uint32(dib[0:]) != 40 || le.Uint32(dib[8:]) != 512 || le.Uint16(dib[14:]) != 32 {
		t.Error("bad DIB header")
	}
}

func TestANDMask(t *testing.T) {
	for _, w := range []int{1, 8, 31, 32, 33, 40} {
		img := testImage(w, 5)
		data, err := WriteCursor(&Cursor{Entries: []Entry{{Image: img}}})
		if err != nil {
			t.Fatal(err)
		}
		dib := data[22:]
		h := 5
		xorSize := w * h * 4
		stride := ((w + 31) / 32) * 4
		and := dib[40+xorSize:]
		if len(and) != stride*h {
			t.Fatalf("w=%d: mask length %d, want %d", w, len(and), stride*h)
		}
		for y := 0; y < h; y++ {
			row := and[(h-1-y)*stride:]
			for x := 0; x < w; x++ {
				bit := (row[x/8]>>(7-uint(x%8)))&1 == 1
				if want := img.NRGBAAt(x, y).A == 0; bit != want {
					t.Fatalf("w=%d (%d,%d): mask bit %v, alpha %d", w, x, y, bit, img.NRGBAAt(x, y).A)
				}
			}
			// Padding bits stay clear.
			for x := w; x < stride*8; x++ {
				if (row[x/8]>>(7-uint(x%8)))&1 != 0 {
					t.Fatalf("w=%d: padding bit %d set", w, x)
				}
			}
		}
	}
}

func TestCursorErrors(t *testing.T) {
	ok := testImage(8, 8)
	cases := map[string]*Cursor{
		"nil":           nil,
		"empty":         {},
		"nil image":     {Entries: []Entry{{}}},
		"too big":       {Entries: []Entry{{Image: image.NewNRGBA(image.Rect(0, 0, 257, 8))}}},
		"zero size":     {Entries: []Entry{{Image: image.NewNRGBA(image.Rect(0, 0, 0, 0))}}},
		"hot x big":     {Entries: []Entry{{Image: ok, HotX: 8}}},
		"hot y big":     {Entries: []Entry{{Image: ok, HotY: 8}}},
		"hot negative":  {Entries: []Entry{{Image: ok, HotX: -1}}},
		"second broken": {Entries: []Entry{{Image: ok}, {Image: ok, HotY: 99}}},
	}
	for name, c := range cases {
		if _, err := WriteCursor(c); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func frame(size, hot int, png bool) Cursor {
	return Cursor{Entries: []Entry{{Image: testImage(size, size), HotX: hot, HotY: hot, IsPNG: png}}}
}

func TestAnimationRoundTrip(t *testing.T) {
	frames := []Cursor{frame(32, 1, false), frame(32, 2, true), frame(33, 3, false)} // 33 -> odd chunk sizes
	cases := []struct {
		name     string
		seq      []int
		rates    []int
		wantRate bool
		wantSeq  bool
	}{
		{"plain", nil, []int{3, 3, 3}, false, false},
		{"explicit identity", []int{0, 1, 2}, []int{3, 3, 3}, false, false},
		{"rates", nil, []int{2, 5, 5}, true, false},
		{"seq", []int{0, 2, 1, 1, 0}, []int{4, 4, 4, 4, 4}, false, true},
		{"seq and rates", []int{2, 1, 0, 1}, []int{1, 2, 3, 4}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := &Animation{Frames: frames, Rates: tc.rates, Sequence: tc.seq, Title: "Title", Artist: "Art"}
			data, err := WriteAnimation(in)
			if err != nil {
				t.Fatal(err)
			}
			if len(data)%2 != 0 {
				t.Error("odd file length")
			}
			if int(binary.LittleEndian.Uint32(data[4:])) != len(data)-8 {
				t.Error("bad RIFF size")
			}
			if got := bytes.Contains(data, []byte("rate")); got != tc.wantRate {
				t.Errorf("rate chunk present=%v", got)
			}
			if got := bytes.Contains(data, []byte("seq ")); got != tc.wantSeq {
				t.Errorf("seq chunk present=%v", got)
			}
			out, err := ReadAnimation(data)
			if err != nil {
				t.Fatal(err)
			}
			wantSeq := tc.seq
			if wantSeq == nil {
				wantSeq = []int{0, 1, 2}
			}
			if !equalInts(out.Sequence, wantSeq) || !equalInts(out.Rates, tc.rates) {
				t.Errorf("seq %v rates %v; want %v %v", out.Sequence, out.Rates, wantSeq, tc.rates)
			}
			if out.Title != "Title" || out.Artist != "Art" {
				t.Errorf("info %q %q", out.Title, out.Artist)
			}
			if len(out.Frames) != 3 {
				t.Fatalf("%d frames", len(out.Frames))
			}
			for i := range frames {
				g, w := out.Frames[i].Entries[0], frames[i].Entries[0]
				samePixels(t, g.Image, w.Image)
				if g.HotX != w.HotX || g.IsPNG != w.IsPNG {
					t.Errorf("frame %d meta mismatch", i)
				}
			}
		})
	}
}

func TestAnimationHeader(t *testing.T) {
	in := &Animation{Frames: []Cursor{frame(16, 0, false), frame(16, 0, false)},
		Rates: []int{9, 4, 4}, Sequence: []int{0, 1, 0}}
	data, err := WriteAnimation(in)
	if err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(data, []byte("anih"))
	b := data[i+8:]
	le := binary.LittleEndian
	want := []uint32{36, 2, 3, 0, 0, 32, 1, 4, 3} // dispRate = most common (4), flags icon|sequence
	for k, w := range want {
		if g := le.Uint32(b[4*k:]); g != w {
			t.Errorf("anih field %d = %d, want %d", k, g, w)
		}
	}
	if string(data[0:4]) != "RIFF" || string(data[8:12]) != "ACON" {
		t.Error("bad RIFF header")
	}
}

func TestAnimationOptionalInfo(t *testing.T) {
	in := &Animation{Frames: []Cursor{frame(16, 0, false)}, Rates: []int{6}}
	data, err := WriteAnimation(in)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("INFO")) {
		t.Error("INFO written for empty strings")
	}
	in.Title = "Only"
	data, _ = WriteAnimation(in)
	if !bytes.Contains(data, []byte("INAM")) || bytes.Contains(data, []byte("IART")) {
		t.Error("expected INAM only")
	}
	out, err := ReadAnimation(data)
	if err != nil || out.Title != "Only" || out.Artist != "" {
		t.Errorf("round trip: %v %+v", err, out)
	}
}

func TestAnimationErrors(t *testing.T) {
	f := []Cursor{frame(16, 0, false), frame(16, 0, false)}
	cases := map[string]*Animation{
		"nil":              nil,
		"no frames":        {},
		"rates short":      {Frames: f, Rates: []int{1}},
		"rates long":       {Frames: f, Rates: []int{1, 1, 1}},
		"seq/rates":        {Frames: f, Rates: []int{1, 1}, Sequence: []int{0, 1, 0}},
		"seq out of range": {Frames: f, Rates: []int{1, 1}, Sequence: []int{0, 2}},
		"seq negative":     {Frames: f, Rates: []int{1, 1}, Sequence: []int{-1, 0}},
		"bad frame":        {Frames: []Cursor{{}}, Rates: []int{1}},
		"neg rate":         {Frames: f, Rates: []int{1, -1}},
	}
	for name, a := range cases {
		if _, err := WriteAnimation(a); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	_, err := WriteAnimation(cases["bad frame"])
	if err == nil || !strings.Contains(err.Error(), "frame 0") {
		t.Errorf("error should name the frame: %v", err)
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
