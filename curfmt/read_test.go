package curfmt

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"testing"
)

// dibHeader builds a BITMAPINFOHEADER; height is the raw (doubled) biHeight.
func dibHeader(width, height int32, bpp uint16, clrUsed uint32) []byte {
	h := make([]byte, 40)
	le := binary.LittleEndian
	le.PutUint32(h[0:], 40)
	le.PutUint32(h[4:], uint32(width))
	le.PutUint32(h[8:], uint32(height))
	le.PutUint16(h[12:], 1)
	le.PutUint16(h[14:], bpp)
	le.PutUint32(h[32:], clrUsed)
	return h
}

// curFile wraps one image blob in a single-entry .cur.
func curFile(blob []byte, w, h byte) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	hdr := make([]byte, 22)
	le.PutUint16(hdr[2:], 2)
	le.PutUint16(hdr[4:], 1)
	hdr[6], hdr[7] = w, h
	le.PutUint32(hdr[14:], uint32(len(blob)))
	le.PutUint32(hdr[18:], 22)
	b.Write(hdr)
	b.Write(blob)
	return b.Bytes()
}

func mustFailCur(t *testing.T, name string, data []byte) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: panic: %v", name, r)
		}
	}()
	if _, err := ReadCursor(data); err == nil {
		t.Errorf("%s: expected an error", name)
	}
}

func TestReadCursorMalformed(t *testing.T) {
	// 8bpp, one palette entry, one pixel row/column using index 5.
	pal8 := append(dibHeader(1, 2, 8, 1), 1, 2, 3, 0) // palette: 1 colour
	pal8 = append(pal8, 5, 0, 0, 0)                   // XOR row: index 5
	pal8 = append(pal8, 0, 0, 0, 0)                   // AND row
	mustFailCur(t, "palette index out of range", curFile(pal8, 1, 1))

	// 4bpp with a 2-colour palette and index 9.
	pal4 := append(dibHeader(1, 2, 4, 2), 0, 0, 0, 0, 255, 255, 255, 0)
	pal4 = append(pal4, 0x90, 0, 0, 0, 0, 0, 0, 0)
	mustFailCur(t, "4bpp palette index out of range", curFile(pal4, 1, 1))

	// 1bpp with a 1-colour palette and a set pixel.
	pal1 := append(dibHeader(1, 2, 1, 1), 0, 0, 0, 0)
	pal1 = append(pal1, 0x80, 0, 0, 0, 0, 0, 0, 0)
	mustFailCur(t, "1bpp palette index out of range", curFile(pal1, 1, 1))

	// A huge palette count must not over-allocate or panic.
	mustFailCur(t, "huge biClrUsed", curFile(append(dibHeader(1, 2, 8, 0xFFFFFFFF), 1, 2, 3, 0), 1, 1))

	pix := make([]byte, 4*4*4+4*4)
	for name, h := range map[string][]byte{
		"negative width":  dibHeader(-100, 8, 32, 0),
		"zero width":      dibHeader(0, 8, 32, 0),
		"zero height":     dibHeader(4, 0, 32, 0),
		"negative height": dibHeader(4, -8, 32, 0),
		"width over 256":  dibHeader(300, 8, 32, 0),
		"height over 256": dibHeader(4, 2*300, 32, 0),
		"zero bit depth":  dibHeader(4, 8, 0, 0),
		"odd bit depth":   dibHeader(4, 8, 16, 0),
	} {
		mustFailCur(t, name, curFile(append(h, pix...), 4, 4))
	}

	// Header size field larger than the data / too small.
	bad := dibHeader(4, 8, 32, 0)
	binary.LittleEndian.PutUint32(bad[0:], 1<<30)
	mustFailCur(t, "huge header size", curFile(append(bad, pix...), 4, 4))
	binary.LittleEndian.PutUint32(bad[0:], 4)
	mustFailCur(t, "tiny header size", curFile(append(bad, pix...), 4, 4))

	// Truncated data.
	mustFailCur(t, "truncated pixels", curFile(dibHeader(4, 8, 32, 0), 4, 4))
}

func TestReadCursorOversizePNG(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 300, 300))); err != nil {
		t.Fatal(err)
	}
	mustFailCur(t, "300x300 PNG", curFile(buf.Bytes(), 0, 0))
	// A bogus PNG signature must be an error, not a panic.
	mustFailCur(t, "garbage PNG", curFile([]byte("\x89PNG garbage"), 0, 0))
}

// aniFile assembles a minimal .ani with the given anih numbers and extra chunks.
func aniFile(nFrames, nSteps uint32, frames int, extra ...[]byte) []byte {
	le := binary.LittleEndian
	chunk := func(id string, body []byte) []byte {
		c := append([]byte(id), 0, 0, 0, 0)
		le.PutUint32(c[4:], uint32(len(body)))
		c = append(c, body...)
		if len(body)&1 == 1 {
			c = append(c, 0)
		}
		return c
	}
	anih := make([]byte, 36)
	le.PutUint32(anih[0:], 36)
	le.PutUint32(anih[4:], nFrames)
	le.PutUint32(anih[8:], nSteps)
	le.PutUint32(anih[28:], 6)
	le.PutUint32(anih[32:], 1)
	body := []byte("ACON")
	body = append(body, chunk("anih", anih)...)
	for _, e := range extra {
		body = append(body, e...)
	}
	fram := []byte("fram")
	one, _ := WriteCursor(&Cursor{Entries: []Entry{{Image: image.NewNRGBA(image.Rect(0, 0, 4, 4))}}})
	for range frames {
		fram = append(fram, chunk("icon", one)...)
	}
	body = append(body, chunk("LIST", fram)...)
	out := []byte("RIFF\x00\x00\x00\x00")
	le.PutUint32(out[4:], uint32(len(body)))
	return append(out, body...)
}

func u32s(id string, vals ...uint32) []byte {
	b := make([]byte, 8+4*len(vals))
	copy(b, id)
	binary.LittleEndian.PutUint32(b[4:], uint32(4*len(vals)))
	for i, v := range vals {
		binary.LittleEndian.PutUint32(b[8+4*i:], v)
	}
	return b
}

func TestReadAnimationMalformed(t *testing.T) {
	cases := map[string][]byte{
		"zero frames, huge steps":   aniFile(0, 0xFFFFFFFF, 0),
		"zero frames":               aniFile(0, 3, 0),
		"huge steps":                aniFile(1, 0xFFFFFFFF, 1),
		"steps over cap":            aniFile(1, 4097, 1),
		"zero steps":                aniFile(1, 0, 1),
		"huge frame count":          aniFile(0xFFFFFFFF, 1, 1),
		"frame count mismatch":      aniFile(2, 2, 1),
		"rate length mismatch":      aniFile(1, 2, 1, u32s("rate", 6)),
		"seq length mismatch":       aniFile(2, 3, 2, u32s("seq ", 0, 1)),
		"seq index out of range":    aniFile(2, 2, 2, u32s("seq ", 0, 2)),
		"seq index huge":            aniFile(1, 1, 1, u32s("seq ", 0xFFFFFFFF)),
		"steps past frames, no seq": aniFile(2, 5, 2),
	}
	for name, data := range cases {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: panic: %v", name, r)
				}
			}()
			if _, err := ReadAnimation(data); err == nil {
				t.Errorf("%s: expected an error", name)
			}
		}()
	}
	// Sanity: the helper's well-formed file reads fine.
	a, err := ReadAnimation(aniFile(2, 3, 2, u32s("rate", 1, 2, 3), u32s("seq ", 0, 1, 0)))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Frames) != 2 || len(a.Rates) != 3 || len(a.Sequence) != 3 {
		t.Errorf("unexpected result %+v", a)
	}
}

func TestReadCursorRejectsEmptyDirectory(t *testing.T) {
	// Reserved 0, type 2 (cursor), count 0.
	if _, err := ReadCursor([]byte{0, 0, 2, 0, 0, 0}); err == nil {
		t.Fatal("a cursor with no images was accepted")
	}
}
