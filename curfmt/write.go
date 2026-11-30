package curfmt

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image/png"
	"sort"
)

// WriteCursor encodes c as a .cur file. Entries are written in ascending size
// order. PNG entries are stored as PNG; the rest as 32bpp bitmaps with
// straight alpha plus a 1bpp AND mask (set where alpha is 0).
func WriteCursor(c *Cursor) ([]byte, error) {
	if c == nil || len(c.Entries) == 0 {
		return nil, errors.New("cursor has no entries")
	}
	if len(c.Entries) > 0xFFFF {
		return nil, errors.New("too many entries")
	}
	entries := append([]Entry(nil), c.Entries...)
	for i, e := range entries {
		if e.Image == nil {
			return nil, fmt.Errorf("entry %d: nil image", i)
		}
		b := e.Image.Bounds()
		w, h := b.Dx(), b.Dy()
		if w < 1 || w > 256 || h < 1 || h > 256 {
			return nil, fmt.Errorf("entry %d: size %dx%d outside 1..256", i, w, h)
		}
		if e.HotX < 0 || e.HotX >= w || e.HotY < 0 || e.HotY >= h {
			return nil, fmt.Errorf("entry %d: hotspot (%d,%d) outside %dx%d image", i, e.HotX, e.HotY, w, h)
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		bi, bj := entries[i].Image.Bounds(), entries[j].Image.Bounds()
		if bi.Dx() != bj.Dx() {
			return bi.Dx() < bj.Dx()
		}
		return bi.Dy() < bj.Dy()
	})

	blobs := make([][]byte, len(entries))
	for i, e := range entries {
		var err error
		if e.IsPNG {
			blobs[i], err = encodePNG(e)
		} else {
			blobs[i] = encodeDIB(e)
		}
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
	}

	var out bytes.Buffer
	le := binary.LittleEndian
	put16 := func(v int) { _ = binary.Write(&out, le, uint16(v)) }
	put32 := func(v int) { _ = binary.Write(&out, le, uint32(v)) }
	put16(0)
	put16(2)
	put16(len(entries))
	off := 6 + 16*len(entries)
	for i, e := range entries {
		b := e.Image.Bounds()
		out.WriteByte(byte(b.Dx() & 0xFF)) // 256 -> 0
		out.WriteByte(byte(b.Dy() & 0xFF))
		out.WriteByte(0) // colour count
		out.WriteByte(0) // reserved
		put16(e.HotX)    // planes field holds hotspot X in .cur files
		put16(e.HotY)    // bit count field holds hotspot Y
		put32(len(blobs[i]))
		put32(off)
		off += len(blobs[i])
	}
	for _, b := range blobs {
		out.Write(b)
	}
	return out.Bytes(), nil
}

func encodePNG(e Entry) ([]byte, error) {
	var buf bytes.Buffer
	// Best compression matters: Windows refuses an .ani frame whose entries
	// outside the largest pass about 64 KiB.
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, e.Image); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeDIB builds BITMAPINFOHEADER + bottom-up BGRA pixels + 1bpp AND mask.
func encodeDIB(e Entry) []byte {
	b := e.Image.Bounds()
	w, h := b.Dx(), b.Dy()
	andStride := ((w + 31) / 32) * 4
	xorSize := w * h * 4
	andSize := andStride * h
	buf := make([]byte, 40+xorSize+andSize)
	le := binary.LittleEndian
	le.PutUint32(buf[0:], 40)                       // biSize
	le.PutUint32(buf[4:], uint32(w))                // biWidth
	le.PutUint32(buf[8:], uint32(2*h))              // biHeight (XOR + AND)
	le.PutUint16(buf[12:], 1)                       // biPlanes
	le.PutUint16(buf[14:], 32)                      // biBitCount
	le.PutUint32(buf[16:], 0)                       // biCompression BI_RGB
	le.PutUint32(buf[20:], uint32(xorSize+andSize)) // biSizeImage (as Windows writes it)
	xor := buf[40:]
	and := buf[40+xorSize:]
	for y := 0; y < h; y++ {
		dy := h - 1 - y // bottom-up
		for x := 0; x < w; x++ {
			c := e.Image.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			p := xor[(dy*w+x)*4:]
			p[0], p[1], p[2], p[3] = c.B, c.G, c.R, c.A
			if c.A == 0 {
				and[dy*andStride+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	return buf
}

// WriteAnimation encodes a as a .ani file.
//
// Windows quirks (measured with LoadImageW): an .ani frame fails to load when
// its DIB entries, all but the largest, total about 64 KiB or more, so use PNG
// entries for big sizes; and a file mixing DIB and PNG entries never gets its
// PNG entries selected, so keep each file to one kind.
func WriteAnimation(a *Animation) ([]byte, error) {
	if a == nil || len(a.Frames) == 0 {
		return nil, errors.New("animation has no frames")
	}
	nFrames := len(a.Frames)
	steps := a.Sequence
	nSteps := len(steps)
	if steps == nil {
		nSteps = nFrames
	}
	if nSteps == 0 {
		return nil, errors.New("animation has no steps")
	}
	if len(a.Rates) != nSteps {
		return nil, fmt.Errorf("%d rates for %d steps", len(a.Rates), nSteps)
	}
	identity := steps == nil || nSteps == nFrames
	for i, s := range steps {
		if s < 0 || s >= nFrames {
			return nil, fmt.Errorf("sequence step %d: frame index %d out of range 0..%d", i, s, nFrames-1)
		}
		if s != i {
			identity = false
		}
	}
	for i, r := range a.Rates {
		if r < 0 {
			return nil, fmt.Errorf("rate %d is negative", i)
		}
	}

	frames := make([][]byte, nFrames)
	for i := range a.Frames {
		b, err := WriteCursor(&a.Frames[i])
		if err != nil {
			return nil, fmt.Errorf("frame %d: %w", i, err)
		}
		frames[i] = b
	}

	// iDispRate: the most common rate (first wins ties).
	counts := map[int]int{}
	dispRate, best := a.Rates[0], 0
	allEqual := true
	for _, r := range a.Rates {
		counts[r]++
		if r != a.Rates[0] {
			allEqual = false
		}
	}
	for _, r := range a.Rates {
		if counts[r] > best {
			dispRate, best = r, counts[r]
		}
	}

	le := binary.LittleEndian
	var body bytes.Buffer
	u32 := func(buf *bytes.Buffer, v int) { _ = binary.Write(buf, le, uint32(v)) }
	chunk := func(buf *bytes.Buffer, id string, data []byte) {
		buf.WriteString(id)
		u32(buf, len(data))
		buf.Write(data)
		if len(data)&1 == 1 {
			buf.WriteByte(0)
		}
	}
	str := func(s string) []byte { return append([]byte(s), 0) }

	body.WriteString("ACON")
	if a.Title != "" || a.Artist != "" {
		var info bytes.Buffer
		info.WriteString("INFO")
		if a.Title != "" {
			chunk(&info, "INAM", str(a.Title))
		}
		if a.Artist != "" {
			chunk(&info, "IART", str(a.Artist))
		}
		chunk(&body, "LIST", info.Bytes())
	}

	flags := 1 // AF_ICON
	if !identity {
		flags |= 2 // AF_SEQUENCE
	}
	var anih bytes.Buffer
	for _, v := range []int{
		36,      // cbSizeof
		nFrames, // cFrames
		nSteps,  // cSteps
		0, 0,    // cx, cy (0: taken from the frames)
		32,       // cBitCount
		1,        // cPlanes
		dispRate, // iDispRate (jiffies)
		flags,    // fl
	} {
		u32(&anih, v)
	}
	chunk(&body, "anih", anih.Bytes())

	if !allEqual {
		var r bytes.Buffer
		for _, v := range a.Rates {
			u32(&r, v)
		}
		chunk(&body, "rate", r.Bytes())
	}
	if !identity {
		var s bytes.Buffer
		for _, v := range steps {
			u32(&s, v)
		}
		chunk(&body, "seq ", s.Bytes())
	}

	var fram bytes.Buffer
	fram.WriteString("fram")
	for _, f := range frames {
		chunk(&fram, "icon", f)
	}
	chunk(&body, "LIST", fram.Bytes())

	var out bytes.Buffer
	out.WriteString("RIFF")
	u32(&out, body.Len())
	out.Write(body.Bytes())
	return out.Bytes(), nil
}
