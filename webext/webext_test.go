package webext

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"cursorkit/art"
)

func TestImages(t *testing.T) {
	js, err := Images(art.Web)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(js, "const crispBlackCursors = {") {
		t.Fatal("cursor-images.js does not define crispBlackCursors")
	}
	entry := regexp.MustCompile(`(?m)^  "([a-z-]+)": (".*"),$`)
	found := map[string]bool{}
	for _, m := range entry.FindAllStringSubmatch(js, -1) {
		name := m[1]
		found[name] = true
		var value string
		if err := json.Unmarshal([]byte(m[2]), &value); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// One image per scaling, each the right size, then the hotspot and
		// the CSS name as the fallback.
		var c art.Cursor
		for _, w := range art.Web {
			if w.Role == name {
				c = w
			}
		}
		crop, hot := Crop(c)
		img := regexp.MustCompile(`url\("data:image/png;base64,([A-Za-z0-9+/=]+)"\) ([0-9.]+)x`)
		ims := img.FindAllStringSubmatch(value, -1)
		if len(ims) != len(art.WebScales) {
			t.Errorf("%s: %d images, want %d", name, len(ims), len(art.WebScales))
			continue
		}
		for i, im := range ims {
			data, err := base64.StdEncoding.DecodeString(im[1])
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			k := art.WebScales[i]
			if w, h := int(float64(crop.Dx())*k), int(float64(crop.Dy())*k); cfg.Width != w || cfg.Height != h {
				t.Errorf("%s: image %d is %dx%d, want %dx%d", name, i, cfg.Width, cfg.Height, w, h)
			}
			if im[2] != strconv.FormatFloat(k, 'g', -1, 64) {
				t.Errorf("%s: image %d is for %sx, want %gx", name, i, im[2], k)
			}
		}
		tail := fmt.Sprintf(") %d %d, %s", hot.X, hot.Y, name)
		if !strings.HasSuffix(value, tail) {
			t.Errorf("%s: value ends %q, want %q", name, value[len(value)-len(tail):], tail)
		}
	}
	for _, c := range art.Web {
		if !found[c.Role] {
			t.Errorf("no entry for %s", c.Role)
		}
	}
}

// The crop keeps every visible pixel at every scale, its sides are on
// multiples of 4 px, and the hotspot is inside it.
func TestCrop(t *testing.T) {
	for _, c := range art.Web {
		crop, hot := Crop(c)
		for _, v := range []int{crop.Min.X, crop.Min.Y, crop.Max.X, crop.Max.Y} {
			if v%4 != 0 {
				t.Errorf("%s: crop %v has a side off the 4 px grid", c.Role, crop)
			}
		}
		if !hot.In(image.Rect(0, 0, crop.Dx(), crop.Dy())) {
			t.Errorf("%s: hotspot %v outside crop %v", c.Role, hot, crop)
		}
		if crop.Dx() >= 32 && crop.Dy() >= 32 {
			t.Errorf("%s: nothing cropped", c.Role)
		}
		for i, size := range art.WebSizes() {
			g := art.NewGrid(size)
			m, _, _ := art.Render(c.Draw(g, 0), g)
			k := art.WebScales[i]
			r := image.Rect(int(float64(crop.Min.X)*k), int(float64(crop.Min.Y)*k), int(float64(crop.Max.X)*k), int(float64(crop.Max.Y)*k))
			if v := visible(m); !v.In(r) {
				t.Errorf("%s at %d: visible pixels %v outside the crop %v", c.Role, size, v, r)
			}
		}
	}
}

func TestManifest(t *testing.T) {
	b, err := Manifest("1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		ManifestVersion int               `json:"manifest_version"`
		Name            string            `json:"name"`
		Version         string            `json:"version"`
		Icons           map[string]string `json:"icons"`
		ContentScripts  []struct {
			Matches               []string `json:"matches"`
			JS                    []string `json:"js"`
			AllFrames             bool     `json:"all_frames"`
			MatchAboutBlank       bool     `json:"match_about_blank"`
			MatchOriginAsFallback bool     `json:"match_origin_as_fallback"`
			RunAt                 string   `json:"run_at"`
		} `json:"content_scripts"`
		Permissions []string `json:"permissions"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m.ManifestVersion != 3 || m.Name != Name || m.Version != "1.2.3" || len(m.Icons) != len(IconSizes) {
		t.Errorf("manifest %+v", m)
	}
	// Every page and frame, from the start; the data file loads before the
	// script that reads it.
	if len(m.ContentScripts) != 1 {
		t.Fatalf("content scripts %+v", m.ContentScripts)
	}
	cs := m.ContentScripts[0]
	if strings.Join(cs.Matches, ",") != "<all_urls>" || strings.Join(cs.JS, ",") != "cursor-images.js,cursors.js" ||
		!cs.AllFrames || !cs.MatchAboutBlank || !cs.MatchOriginAsFallback || cs.RunAt != "document_start" {
		t.Errorf("content scripts %+v", cs)
	}
	if !strings.Contains(string(b), `"<all_urls>"`) {
		t.Error("<all_urls> is escaped")
	}
	// No permissions beyond running in pages.
	if len(m.Permissions) != 0 || strings.Contains(string(b), "web_accessible_resources") {
		t.Error("the manifest asks for more than it needs")
	}
}

func TestHowTo(t *testing.T) {
	h := HowTo("Source: https://example.com")
	if strings.Contains(strings.ReplaceAll(h, "\r\n", ""), "\n") {
		t.Error("bare LF")
	}
	for i := 0; i < len(h); i++ {
		if h[i] > 0x7e {
			t.Fatalf("non-ASCII byte at %d", i)
		}
	}
	for _, want := range []string{"Extract All", "chrome://extensions", "edge://extensions", "Developer mode", "Load unpacked", "Reload", "Remove"} {
		if !strings.Contains(h, want) {
			t.Errorf("how-to lacks %q", want)
		}
	}
	if !strings.HasSuffix(h, "\r\n\r\nSource: https://example.com\r\n") {
		t.Error("footer missing")
	}
}

func TestScript(t *testing.T) {
	for _, want := range []string{"crispBlackCursors", `"-webkit-"`, "getComputedStyle", "!important", "requestAnimationFrame",
		"elementFromPoint", "sheet.disabled = true", `"pointermove"`, `"pointerout"`} {
		if !strings.Contains(Script, want) {
			t.Errorf("cursors.js lacks %q", want)
		}
	}
}
