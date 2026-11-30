// Package curfmt reads and writes Windows cursor files: static .cur files
// (an ICO-style directory of images, each with a hotspot) and animated .ani
// files (a RIFF "ACON" container whose frames are .cur files).
package curfmt

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
)

// Entry is one image inside a .cur file, at one size.
type Entry struct {
	Image    *image.NRGBA
	HotX     int
	HotY     int
	BitCount int  // bits per pixel of a bitmap entry; 32 for PNG entries
	IsPNG    bool // stored PNG-compressed rather than as a bitmap
}

// Cursor is a decoded .cur file: the same cursor at one or more sizes.
type Cursor struct {
	Entries []Entry
}

// Animation is a decoded .ani file.
type Animation struct {
	Frames []Cursor
	// Rates holds each step's duration in jiffies (1/60 s).
	Rates []int
	// Sequence maps each step to a frame index.
	Sequence []int
	Title    string
	Artist   string
}

// ReadCursor decodes a .cur (or .ico) file.
func ReadCursor(data []byte) (*Cursor, error) {
	if len(data) < 6 {
		return nil, errors.New("file too short")
	}
	if binary.LittleEndian.Uint16(data[0:]) != 0 {
		return nil, errors.New("bad reserved field")
	}
	kind := binary.LittleEndian.Uint16(data[2:])
	if kind != 1 && kind != 2 {
		return nil, fmt.Errorf("not an icon or cursor (type %d)", kind)
	}
	count := int(binary.LittleEndian.Uint16(data[4:]))
	if count == 0 {
		return nil, errors.New("no images in the directory")
	}
	if len(data) < 6+16*count {
		return nil, errors.New("directory truncated")
	}
	c := &Cursor{}
	for i := range count {
		d := data[6+16*i:]
		w, h := int(d[0]), int(d[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		hx := int(binary.LittleEndian.Uint16(d[4:]))
		hy := int(binary.LittleEndian.Uint16(d[6:]))
		size := int(binary.LittleEndian.Uint32(d[8:]))
		off := int(binary.LittleEndian.Uint32(d[12:]))
		if off < 0 || size < 0 || off+size > len(data) {
			return nil, fmt.Errorf("entry %d: data out of range", i)
		}
		img, bpp, isPNG, err := decodeImage(data[off:off+size], w, h)
		if err != nil {
			return nil, fmt.Errorf("entry %d (%dx%d): %w", i, w, h, err)
		}
		if kind == 1 {
			hx, hy = 0, 0
		}
		c.Entries = append(c.Entries, Entry{Image: img, HotX: hx, HotY: hy, BitCount: bpp, IsPNG: isPNG})
	}
	return c, nil
}

// maxDim is the largest cursor dimension Windows supports.
const maxDim = 256

// maxSteps caps the frame and step counts accepted from an .ani file.
const maxSteps = 4096

func decodeImage(b []byte, w, h int) (*image.NRGBA, int, bool, error) {
	if bytes.HasPrefix(b, []byte("\x89PNG")) {
		cfg, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return nil, 0, true, err
		}
		if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxDim || cfg.Height > maxDim {
			return nil, 0, true, fmt.Errorf("PNG size %dx%d outside 1..%d", cfg.Width, cfg.Height, maxDim)
		}
		m, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, 0, true, err
		}
		out := image.NewNRGBA(m.Bounds())
		for y := m.Bounds().Min.Y; y < m.Bounds().Max.Y; y++ {
			for x := m.Bounds().Min.X; x < m.Bounds().Max.X; x++ {
				out.Set(x, y, m.At(x, y))
			}
		}
		return out, 32, true, nil
	}
	if len(b) < 40 {
		return nil, 0, false, errors.New("bitmap header truncated")
	}
	hdr := int(binary.LittleEndian.Uint32(b[0:]))
	bw := int(int32(binary.LittleEndian.Uint32(b[4:])))
	bh := int(int32(binary.LittleEndian.Uint32(b[8:]))) / 2
	bpp := int(binary.LittleEndian.Uint16(b[14:]))
	clrUsed := int(binary.LittleEndian.Uint32(b[32:]))
	if hdr < 40 || hdr > len(b) {
		return nil, bpp, false, fmt.Errorf("bad bitmap header size %d", hdr)
	}
	switch bpp {
	case 1, 4, 8, 24, 32:
	default:
		return nil, bpp, false, fmt.Errorf("unsupported bit depth %d", bpp)
	}
	if bw < 1 || bh < 1 || bw > maxDim || bh > maxDim {
		return nil, bpp, false, fmt.Errorf("bitmap size %dx%d outside 1..%d", bw, bh, maxDim)
	}
	if bw != w || bh != h {
		// The directory is advisory; the bitmap header decides.
		w, h = bw, bh
	}
	p := hdr
	var palette []color.NRGBA
	if bpp <= 8 {
		n := clrUsed
		if n == 0 || n > 1<<bpp {
			n = 1 << bpp
		}
		for i := range n {
			q := p + 4*i
			if q+4 > len(b) {
				return nil, bpp, false, errors.New("palette truncated")
			}
			palette = append(palette, color.NRGBA{b[q+2], b[q+1], b[q], 255})
		}
		p += 4 * n
	}
	xorStride := ((w*bpp + 31) / 32) * 4
	andStride := ((w + 31) / 32) * 4
	if p+xorStride*h > len(b) {
		return nil, bpp, false, errors.New("pixel data truncated")
	}
	andOff := p + xorStride*h
	hasAnd := andOff+andStride*h <= len(b)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	anyAlpha := false
	for y := range h {
		row := b[p+(h-1-y)*xorStride:]
		for x := range w {
			var c color.NRGBA
			switch bpp {
			case 32:
				c = color.NRGBA{row[4*x+2], row[4*x+1], row[4*x], row[4*x+3]}
				if c.A != 0 {
					anyAlpha = true
				}
			case 24:
				c = color.NRGBA{row[3*x+2], row[3*x+1], row[3*x], 255}
			case 8, 4, 1:
				var i int
				switch bpp {
				case 8:
					i = int(row[x])
				case 4:
					v := row[x/2]
					if x%2 == 0 {
						v >>= 4
					}
					i = int(v & 15)
				default:
					i = int((row[x/8] >> (7 - uint(x%8))) & 1)
				}
				if i >= len(palette) {
					return nil, bpp, false, fmt.Errorf("palette index %d out of range (%d colours)", i, len(palette))
				}
				c = palette[i]
			default:
				return nil, bpp, false, fmt.Errorf("unsupported bit depth %d", bpp)
			}
			img.SetNRGBA(x, y, c)
		}
	}
	// Without per-pixel alpha, the AND mask decides transparency.
	if (bpp != 32 || !anyAlpha) && hasAnd {
		for y := range h {
			row := b[andOff+(h-1-y)*andStride:]
			for x := range w {
				if (row[x/8]>>(7-uint(x%8)))&1 == 1 {
					c := img.NRGBAAt(x, y)
					c.A = 0
					img.SetNRGBA(x, y, c)
				} else if bpp == 32 {
					c := img.NRGBAAt(x, y)
					c.A = 255
					img.SetNRGBA(x, y, c)
				}
			}
		}
	}
	return img, bpp, false, nil
}

// ReadAnimation decodes an .ani file.
func ReadAnimation(data []byte) (*Animation, error) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "ACON" {
		return nil, errors.New("not a RIFF ACON file")
	}
	a := &Animation{}
	var nFrames, nSteps, dispRate int
	err := walkChunks(data[12:], func(id string, body []byte) error {
		switch id {
		case "anih":
			if len(body) < 36 {
				return errors.New("anih too short")
			}
			nFrames = int(binary.LittleEndian.Uint32(body[4:]))
			nSteps = int(binary.LittleEndian.Uint32(body[8:]))
			dispRate = int(binary.LittleEndian.Uint32(body[28:]))
		case "rate":
			for i := 0; i+4 <= len(body); i += 4 {
				a.Rates = append(a.Rates, int(binary.LittleEndian.Uint32(body[i:])))
			}
		case "seq ":
			for i := 0; i+4 <= len(body); i += 4 {
				a.Sequence = append(a.Sequence, int(binary.LittleEndian.Uint32(body[i:])))
			}
		case "LIST":
			if len(body) < 4 {
				return errors.New("LIST too short")
			}
			kind := string(body[0:4])
			return walkChunks(body[4:], func(id string, sub []byte) error {
				switch {
				case kind == "fram" && id == "icon":
					c, err := ReadCursor(sub)
					if err != nil {
						return fmt.Errorf("frame %d: %w", len(a.Frames), err)
					}
					a.Frames = append(a.Frames, *c)
				case kind == "INFO" && id == "INAM":
					a.Title = string(bytes.TrimRight(sub, "\x00"))
				case kind == "INFO" && id == "IART":
					a.Artist = string(bytes.TrimRight(sub, "\x00"))
				}
				return nil
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if nFrames < 1 || nFrames > maxSteps {
		return nil, fmt.Errorf("anih frame count %d outside 1..%d", nFrames, maxSteps)
	}
	if nSteps < 1 || nSteps > maxSteps {
		return nil, fmt.Errorf("anih step count %d outside 1..%d", nSteps, maxSteps)
	}
	if nFrames != len(a.Frames) {
		return nil, fmt.Errorf("anih says %d frames, found %d", nFrames, len(a.Frames))
	}
	if a.Rates != nil && len(a.Rates) != nSteps {
		return nil, fmt.Errorf("rate chunk has %d entries for %d steps", len(a.Rates), nSteps)
	}
	if a.Sequence != nil {
		if len(a.Sequence) != nSteps {
			return nil, fmt.Errorf("seq chunk has %d entries for %d steps", len(a.Sequence), nSteps)
		}
		for i, s := range a.Sequence {
			if s < 0 || s >= nFrames {
				return nil, fmt.Errorf("seq step %d: frame %d out of range", i, s)
			}
		}
	}
	if a.Rates == nil {
		for range nSteps {
			a.Rates = append(a.Rates, dispRate)
		}
	}
	if a.Sequence == nil {
		// Without a seq chunk, step i shows frame i.
		if nSteps > nFrames {
			return nil, fmt.Errorf("%d steps but only %d frames and no seq chunk", nSteps, nFrames)
		}
		for i := range nSteps {
			a.Sequence = append(a.Sequence, i)
		}
	}
	return a, nil
}

func walkChunks(b []byte, fn func(id string, body []byte) error) error {
	for len(b) >= 8 {
		id := string(b[0:4])
		n := int(binary.LittleEndian.Uint32(b[4:]))
		if 8+n > len(b) {
			return fmt.Errorf("chunk %q truncated", id)
		}
		if err := fn(id, b[8:8+n]); err != nil {
			return err
		}
		n += n & 1
		if 8+n > len(b) {
			return nil
		}
		b = b[8+n:]
	}
	return nil
}
