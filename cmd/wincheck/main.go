// Command wincheck asks Windows itself to load cursor files (LoadImageW) at a
// range of sizes, reports the hotspot and size Windows produced, and draws the
// results (DrawIconEx) onto a contact sheet. It never touches the system's
// active cursors: files are loaded into memory and drawn into an off-screen
// bitmap only.
//
//	go run ./cmd/wincheck -sheet out.png -sizes 32,40,48,64,72,96,128,256 files...
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	procLoadImageW     = user32.NewProc("LoadImageW")
	procGetIconInfo    = user32.NewProc("GetIconInfo")
	procDrawIconEx     = user32.NewProc("DrawIconEx")
	procDestroyCursor  = user32.NewProc("DestroyCursor")
	procGetObjectW     = gdi32.NewProc("GetObjectW")
	procDeleteObject   = gdi32.NewProc("DeleteObject")
	procCreateCompatDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC       = gdi32.NewProc("DeleteDC")
	procCreateDIBSect  = gdi32.NewProc("CreateDIBSection")
	procSelectObject   = gdi32.NewProc("SelectObject")
	procGdiFlush       = gdi32.NewProc("GdiFlush")
)

const (
	imageCursor    = 2    // IMAGE_CURSOR
	lrLoadFromFile = 0x10 // LR_LOADFROMFILE
	diNormal       = 3    // DI_NORMAL = DI_IMAGE | DI_MASK
	dibRGBColors   = 0    // DIB_RGB_COLORS
	biRGB          = 0    // BI_RGB
)

// iconInfo mirrors ICONINFO.
type iconInfo struct {
	fIcon    int32  // BOOL: TRUE for icons, FALSE for cursors
	xHotspot uint32 // cursor hotspot, in pixels of the loaded image
	yHotspot uint32
	hbmMask  uintptr // 1bpp AND/XOR mask bitmap (twice as tall for monochrome cursors)
	hbmColor uintptr // colour bitmap, 0 for monochrome cursors
}

// bitmap mirrors BITMAP (the 64-bit layout; Go pads bmBits to 8 bytes as C does).
type bitmap struct {
	bmType       int32
	bmWidth      int32
	bmHeight     int32
	bmWidthBytes int32
	bmPlanes     uint16
	bmBitsPixel  uint16
	bmBits       uintptr
}

// bitmapInfoHeader mirrors BITMAPINFOHEADER.
type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32 // negative: top-down rows
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

// loaded is what Windows made of one file at one requested size.
type loaded struct {
	h       uintptr
	w, hgt  int // size of the bitmap Windows produced
	hotX    int
	hotY    int
	mono    bool
	errCode syscall.Errno
}

func loadCursor(path string, size int) loaded {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return loaded{errCode: syscall.EINVAL}
	}
	h, _, e := procLoadImageW.Call(0, uintptr(unsafe.Pointer(p)), imageCursor, uintptr(size), uintptr(size), lrLoadFromFile)
	if h == 0 {
		en, _ := e.(syscall.Errno)
		if en == 0 {
			en = syscall.EINVAL
		}
		return loaded{errCode: en}
	}
	l := loaded{h: h}
	var ii iconInfo
	if r, _, _ := procGetIconInfo.Call(h, uintptr(unsafe.Pointer(&ii))); r != 0 {
		l.hotX, l.hotY = int(ii.xHotspot), int(ii.yHotspot)
		var bm bitmap
		src := ii.hbmColor
		if src == 0 {
			src = ii.hbmMask
			l.mono = true
		}
		procGetObjectW.Call(src, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
		l.w, l.hgt = int(bm.bmWidth), int(bm.bmHeight)
		if l.mono {
			l.hgt /= 2 // mask holds AND and XOR halves
		}
		if ii.hbmColor != 0 {
			procDeleteObject.Call(ii.hbmColor)
		}
		if ii.hbmMask != 0 {
			procDeleteObject.Call(ii.hbmMask)
		}
	}
	return l
}

// sheet is a 32-bit top-down DIB section selected into a memory DC.
type sheet struct {
	dc   uintptr
	bmp  uintptr
	bits unsafe.Pointer
	w, h int
}

func newSheet(w, h int) (*sheet, error) {
	dc, _, _ := procCreateCompatDC.Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC failed")
	}
	bi := bitmapInfoHeader{
		biSize: uint32(unsafe.Sizeof(bitmapInfoHeader{})), biWidth: int32(w), biHeight: -int32(h),
		biPlanes: 1, biBitCount: 32, biCompression: biRGB,
	}
	var bits unsafe.Pointer
	bmp, _, e := procCreateDIBSect.Call(dc, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		procDeleteDC.Call(dc)
		return nil, fmt.Errorf("CreateDIBSection %dx%d failed: %v", w, h, e)
	}
	procSelectObject.Call(dc, bmp)
	return &sheet{dc: dc, bmp: bmp, bits: bits, w: w, h: h}, nil
}

func (s *sheet) pix() []byte { return unsafe.Slice((*byte)(s.bits), s.w*s.h*4) }

func (s *sheet) fill(x, y, w, h int, r, g, b byte) {
	p := s.pix()
	for yy := y; yy < y+h && yy < s.h; yy++ {
		for xx := x; xx < x+w && xx < s.w; xx++ {
			o := (yy*s.w + xx) * 4
			p[o], p[o+1], p[o+2], p[o+3] = b, g, r, 255
		}
	}
}

func (s *sheet) draw(l loaded, x, y, step int) {
	// cxWidth = cyWidth = 0 without DI_DEFAULTSIZE draws at the image's own size.
	procDrawIconEx.Call(s.dc, uintptr(x), uintptr(y), l.h, 0, 0, uintptr(step), 0, diNormal)
}

func (s *sheet) image() *image.NRGBA {
	procGdiFlush.Call()
	img := image.NewNRGBA(image.Rect(0, 0, s.w, s.h))
	p := s.pix()
	for i := 0; i < s.w*s.h; i++ {
		img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = p[4*i+2], p[4*i+1], p[4*i], 255
	}
	return img
}

func (s *sheet) close() {
	procDeleteDC.Call(s.dc)
	procDeleteObject.Call(s.bmp)
}

func parseSizes(s string) ([]int, error) {
	var out []int
	for _, f := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 1 || n > 1024 {
			return nil, fmt.Errorf("bad size %q", f)
		}
		out = append(out, n)
	}
	return out, nil
}

const gap = 6

func main() {
	sheetPath := flag.String("sheet", "", "write a contact sheet PNG here")
	sizesFlag := flag.String("sizes", "32,40,48,64,72,96,128,256", "comma-separated sizes to request")
	steps := flag.Int("steps", 8, "for .ani files, draw this many steps of the largest size")
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "usage: wincheck [-sheet out.png] [-sizes 32,48,...] [-steps N] files...")
		os.Exit(2)
	}
	sizes, err := parseSizes(*sizesFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	maxSize := 0
	for _, s := range sizes {
		maxSize = max(maxSize, s)
	}

	// Layout: per file one row per size (white cell, black cell), then for
	// .ani files one row of animation steps.
	sheetW := 2*maxSize + 3*gap
	sheetH := gap
	isAni := func(f string) bool { return strings.EqualFold(filepath.Ext(f), ".ani") }
	for _, f := range files {
		for _, s := range sizes {
			sheetH += s + gap
		}
		if isAni(f) && *steps > 0 {
			sheetH += maxSize + gap
			sheetW = max(sheetW, *steps*(maxSize+gap)+gap)
		}
	}
	sh, err := newSheet(sheetW, sheetH)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer sh.close()
	sh.fill(0, 0, sheetW, sheetH, 0xB0, 0xB0, 0xB8)

	fmt.Printf("%-40s %5s  %-9s %-9s %s\n", "file", "req", "loaded", "hotspot", "note")
	failed := 0
	y := gap
	for _, f := range files {
		abs, err := filepath.Abs(f)
		if err != nil {
			abs = f
		}
		name := filepath.Base(f)
		for _, s := range sizes {
			l := loadCursor(abs, s)
			sh.fill(gap, y, maxSize, s, 255, 255, 255)
			sh.fill(2*gap+maxSize, y, maxSize, s, 0, 0, 0)
			if l.h == 0 {
				failed++
				fmt.Printf("%-40s %5d  %-9s %-9s FAILED: %v (GetLastError %d)\n", name, s, "-", "-", l.errCode, uintptr(l.errCode))
			} else {
				note := ""
				if l.mono {
					note = "monochrome"
				}
				fmt.Printf("%-40s %5d  %-9s %-9s %s\n", name, s, fmt.Sprintf("%dx%d", l.w, l.hgt), fmt.Sprintf("%d,%d", l.hotX, l.hotY), note)
				sh.draw(l, gap, y, 0)
				sh.draw(l, 2*gap+maxSize, y, 0)
				procDestroyCursor.Call(l.h)
			}
			y += s + gap
		}
		if isAni(f) && *steps > 0 {
			l := loadCursor(abs, maxSize)
			if l.h == 0 {
				failed++
				fmt.Printf("%-40s steps  FAILED: %v\n", name, l.errCode)
			} else {
				for i := 0; i < *steps; i++ {
					x := gap + i*(maxSize+gap)
					sh.fill(x, y, maxSize, maxSize, 255, 255, 255)
					sh.draw(l, x, y, i)
				}
				procDestroyCursor.Call(l.h)
			}
			y += maxSize + gap
		}
	}

	if *sheetPath != "" {
		out, err := os.Create(*sheetPath)
		if err == nil {
			err = png.Encode(out, sh.image())
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "writing sheet:", err)
			os.Exit(1)
		}
		fmt.Println("sheet written to", *sheetPath)
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%d load(s) failed\n", failed)
		os.Exit(1)
	}
}
