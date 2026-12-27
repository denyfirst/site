package site

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// pngShape reads a PNG's size and colour type, and fails on any chunk that is
// not part of the picture. A screenshot or an editor writes its own name, a
// path or a date into a PNG unless it is told not to, and none of those is
// anybody's business.
func pngShape(t *testing.T, name string, raw []byte) (width, height, colour int) {
	t.Helper()
	if !bytes.HasPrefix(raw, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("%s holds something that is not a PNG", name)
	}
	for at := 8; at+8 <= len(raw); {
		length := int(binary.BigEndian.Uint32(raw[at:]))
		switch kind := string(raw[at+4 : at+8]); kind {
		case "IHDR":
			width = int(binary.BigEndian.Uint32(raw[at+8:]))
			height = int(binary.BigEndian.Uint32(raw[at+12:]))
			colour = int(raw[at+17])
		case "PLTE", "tRNS", "IDAT", "IEND":
		default:
			t.Errorf("%s carries a %s chunk, which is not part of the picture", name, kind)
		}
		at += 12 + length
	}
	return width, height, colour
}

// The tab icons are marks and only shapes: nothing in them can run, load or
// link anything. The organisation's pages show its mark, and a product's page
// that product's, each once.
func TestTheTabIconIsTheMarkAndOnlyShapes(t *testing.T) {
	marks := map[string]struct{ file, label, stop string }{
		"/icon-denyfirst.svg": {"assets/denyfirst.svg", "denyfirst", "#ed4552"},
		"/icon-borte.svg":     {"assets/borte-icon.svg", "borte", "#8fb0ff"},
	}
	for address, m := range marks {
		svg := strings.ToLower(asset(t, m.file))
		for _, banned := range []string{"<script", "href", "<image", "<use", "<foreignobject", "<style", "url(", "javascript:", " on"} {
			if strings.Contains(svg, banned) {
				t.Errorf("%s contains %q", m.file, banned)
			}
		}
		if !strings.Contains(svg, `aria-label="`+m.label+`"`) || !strings.Contains(svg, `fill="`+m.stop+`"`) {
			t.Errorf("%s is not %s's mark with its stop", m.file, m.label)
		}
		if n := strings.Count(svg, "<path"); n != 2 {
			t.Errorf("%s draws %d paths, not a letter and a stop", m.file, n)
		}
		if res := get(t, address); res.Body.String() != asset(t, m.file) || res.Header().Get("Content-Type") != "image/svg+xml" {
			t.Errorf("%s does not serve %s", address, m.file)
		}
	}
	// Rootwell's is not a letter and a stop: the head of a well, a slot in it,
	// on its own ground, and nothing in it can run either.
	well := strings.ToLower(asset(t, "assets/rootwell-icon.svg"))
	for _, banned := range []string{"<script", "href", "<image", "<use", "<foreignobject", "<style", "url(", "javascript:", " on"} {
		if strings.Contains(well, banned) {
			t.Errorf("assets/rootwell-icon.svg contains %q", banned)
		}
	}
	if n := strings.Count(well, "<path"); n != 2 || !strings.Contains(well, `stroke="#ed4552"`) {
		t.Errorf("assets/rootwell-icon.svg draws %d paths, not the head of a well in the brand's red and its slot", n)
	}
	if res := get(t, "/icon-rootwell.svg"); res.Body.String() != asset(t, "assets/rootwell-icon.svg") || res.Header().Get("Content-Type") != "image/svg+xml" {
		t.Error("/icon-rootwell.svg does not serve assets/rootwell-icon.svg")
	}
	want := map[string]string{"/borte": "/icon-borte.svg", "/rootwell": "/icon-rootwell.svg"}
	for path := range pages {
		icon := want[path]
		if icon == "" {
			icon = "/icon-denyfirst.svg"
		}
		body := pageBody(t, path)
		if n := strings.Count(body, `rel="icon"`); n != 1 || !strings.Contains(body, `<link rel="icon" href="`+icon+`" type="image/svg+xml">`) {
			t.Errorf("%s links %d icons, not %s once", path, n, icon)
		}
	}
}

// For what reads no SVG: the mark at 16, 32 and 48 pixels in an .ico, and
// an opaque square of it at 180 for a phone's home screen.
func TestTheFallbackIconsAreTheMarks(t *testing.T) {
	raw := []byte(asset(t, "assets/denyfirst.ico"))
	if len(raw) < 6 || binary.LittleEndian.Uint16(raw[0:]) != 0 || binary.LittleEndian.Uint16(raw[2:]) != 1 {
		t.Fatal("denyfirst.ico is not an icon file")
	}
	var sizes []int
	for i := 0; i < int(binary.LittleEndian.Uint16(raw[4:])); i++ {
		entry := raw[6+16*i:]
		size := int(entry[0])
		length := int(binary.LittleEndian.Uint32(entry[8:]))
		offset := int(binary.LittleEndian.Uint32(entry[12:]))
		if offset+length > len(raw) {
			t.Fatal("denyfirst.ico points past its end")
		}
		if w, h, _ := pngShape(t, "denyfirst.ico", raw[offset:offset+length]); w != size || h != size {
			t.Errorf("denyfirst.ico says %dx%d and holds %dx%d", size, size, w, h)
		}
		sizes = append(sizes, size)
	}
	if fmt.Sprint(sizes) != "[16 32 48]" {
		t.Errorf("denyfirst.ico holds %v, want 16, 32 and 48", sizes)
	}
	for _, name := range []string{"denyfirst-touch.png", "borte-touch.png", "rootwell-touch.png"} {
		if w, h, c := pngShape(t, name, []byte(asset(t, "assets/"+name))); w != 180 || h != 180 || c != 2 {
			t.Errorf("%s is %dx%d with colour type %d, want an opaque 180x180", name, w, h, c)
		}
	}
	// Each page offers a phone the square of its own mark.
	for path := range pages {
		touch := "/denyfirst-touch.png"
		if path == "/borte" || path == "/rootwell" {
			touch = path + "-touch.png"
		}
		body := pageBody(t, path)
		if strings.Count(body, `rel="apple-touch-icon"`) != 1 || !strings.Contains(body, `<link rel="apple-touch-icon" href="`+touch+`">`) {
			t.Errorf("%s does not offer %s once for a home screen", path, touch)
		}
		if res := get(t, touch); res.Code != 200 || res.Header().Get("Content-Type") != "image/png" {
			t.Errorf("%s answers %d %s", touch, res.Code, res.Header().Get("Content-Type"))
		}
	}
	// The addresses a browser asks for unprompted answer with the same mark.
	for alias, file := range map[string]string{"/favicon.ico": "assets/denyfirst.ico", "/apple-touch-icon.png": "assets/denyfirst-touch.png", "/favicon.svg": "assets/denyfirst.svg"} {
		if get(t, alias).Body.String() != asset(t, file) {
			t.Errorf("%s is not the mark", alias)
		}
	}
}

// The picture a link preview shows is the size the pages say it is.
// Each page names its own, the organisation's unless a product's page has one;
// each is served from here, and says in words what it shows.
func TestTheSocialCardIsTheSizeThePagesState(t *testing.T) {
	cards := map[string]bool{}
	for path := range pages {
		body := pageBody(t, path)
		for _, want := range []string{`<meta property="og:image:width" content="1200">`, `<meta property="og:image:height" content="630">`, `<meta property="og:image:type" content="image/png">`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s does not say %s", path, want)
			}
		}
		m := regexp.MustCompile(`<meta property="og:image" content="` + regexp.QuoteMeta(SiteURL) + `(/og-[a-z]+\.png)">\n<meta property="og:image:alt" content="([^"]+)">`).FindStringSubmatch(body)
		if m == nil {
			t.Errorf("%s names no card of this site's, or does not say what it shows", path)
			continue
		}
		cards[m[1]] = true
	}
	for _, want := range []string{"/og-denyfirst.png", "/og-borte.png", "/og-rootwell.png"} {
		if !cards[want] {
			t.Errorf("no page shows %s", want)
		}
	}
	for card := range cards {
		res := get(t, card)
		if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "image/png" {
			t.Errorf("%s answers %d %s", card, res.Code, res.Header().Get("Content-Type"))
			continue
		}
		if w, h, _ := pngShape(t, card, res.Body.Bytes()); w != 1200 || h != 630 {
			t.Errorf("%s is %dx%d, and the pages say 1200x630", card, w, h)
		}
	}
}
