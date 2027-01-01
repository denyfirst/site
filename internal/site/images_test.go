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

// ownIcon is the icon of each page that is a product's, in place of the mark.
var ownIcon = map[string]string{"/borte": "/icon-borte.svg", "/rootwell": "/icon-rootwell.svg", "/mohur": "/icon-mohur.svg", "/mohur/privacy": "/icon-mohur.svg", "/mohur/terms": "/icon-mohur.svg", "/keybash": "/icon-keybash.svg"}

// product is the page a page of a product belongs to: itself, or the one above
// its policies.
func product(path string) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	return "/" + first
}

// The tab icons are marks and only shapes: nothing in them can run, load or
// link anything. The organisation's pages show its mark, and a product's page
// that product's, each once.
func TestTheTabIconIsTheMarkAndOnlyShapes(t *testing.T) {
	// One family: the same square, the letter across it in the same white from
	// 5.5 to 19.56, and the stop at 23.67, whatever the letter. Mohur's is its
	// app's own file, byte for byte: an m is wider, so its letter begins
	// further to the left, and its stop is a circle.
	letter, stop := `<path fill="#f0f0f2" d="m5.5`, `<path fill="%s" d="m23.67 `
	marks := map[string]struct{ file, label, colour, letter, stop string }{
		"/icon-denyfirst.svg": {"assets/denyfirst.svg", "denyfirst", "#ed4552", `<path fill="#f0f0f2" d="m`, stop},
		"/icon-borte.svg":     {"assets/borte-icon.svg", "borte", "#8fb0ff", letter, stop},
		"/icon-rootwell.svg":  {"assets/rootwell-icon.svg", "rootwell", "#959ba5", letter, stop},
		"/icon-mohur.svg":     {"assets/mohur-icon.svg", "mohur", "#f2b544", `<path fill="#f0f0f2" d="m`, `<circle cx="25.49" cy="19.56" r="2.49" fill="%s"/>`},
		"/icon-keybash.svg":   {"assets/keybash-icon.svg", "keybash", "#22d3ee", letter, stop},
	}
	for address, m := range marks {
		svg := strings.ToLower(asset(t, m.file))
		for _, banned := range []string{"<script", "href", "<image", "<use", "<foreignobject", "<style", "url(", "javascript:", " on"} {
			if strings.Contains(svg, banned) {
				t.Errorf("%s contains %q", m.file, banned)
			}
		}
		if !strings.Contains(svg, `aria-label="`+m.label+`"`) {
			t.Errorf("%s is not %s's mark", m.file, m.label)
		}
		if n := strings.Count(svg, "<path") + strings.Count(svg, "<circle"); n != 2 {
			t.Errorf("%s draws %d shapes, not a letter and a stop", m.file, n)
		}
		if !strings.Contains(svg, `<rect width="32" height="32" rx="7" fill="#16181d"/>`) || !strings.Contains(svg, m.letter) || !strings.Contains(svg, fmt.Sprintf(m.stop, m.colour)) {
			t.Errorf("%s is not drawn on the family's square, with its stop in the family's place", m.file)
		}
		if res := get(t, address); res.Body.String() != asset(t, m.file) || res.Header().Get("Content-Type") != "image/svg+xml" {
			t.Errorf("%s does not serve %s", address, m.file)
		}
	}
	for path := range pages {
		icon := ownIcon[path]
		if icon == "" {
			icon = "/icon-denyfirst.svg"
		}
		body := pageBody(t, path)
		links := `<link rel="icon" href="` + icon + `" type="image/svg+xml">`
		if ownIcon[path] != "" {
			// A browser that draws no SVG in a tab asks for /favicon.ico, the
			// organisation's mark, unless the page names an .ico of its own.
			links = `<link rel="icon" href="` + product(path) + `.ico" sizes="32x32">` + "\n" + links
		}
		if n := strings.Count(body, `rel="icon"`); n != strings.Count(links, `rel="icon"`) || !strings.Contains(body, links) {
			t.Errorf("%s links %d icons, not %s", path, n, links)
		}
	}
	// The browser drawn on a product's page shows in its tab what the product
	// shows in a real one: the same file.
	for path, name := range map[string]string{"/rootwell": "Rootwell", "/borte": "Borte", "/keybash": "Keybash"} {
		if n := strings.Count(pageBody(t, path), `<span class="rw-tab"><img src="`+ownIcon[path]+`" alt="" width="18" height="18">`+name+`</span>`); n != 1 {
			t.Errorf("the browser drawn on %s shows the product's own icon %d times, not once", path, n)
		}
	}
	// Mohur is an app and not a page: each window of it drawn there carries its
	// icon and its name on its bar, and the taskbar the icon once more.
	page := pageBody(t, "/mohur")
	bars := strings.Count(page, `<p class="mh-title"><img src="/icon-mohur.svg" alt="" width="16" height="16"><span>Mohur</span>`)
	if all := strings.Count(page, `class="mh-title"`); bars == 0 || bars != all || strings.Count(page, `<img src="/icon-mohur.svg"`) != bars+1 {
		t.Errorf("%d of the %d windows drawn on /mohur carry Mohur's own icon on their bar", bars, all)
	}
}

// For what reads no SVG: each mark at 16, 32 and 48 pixels in an .ico, and
// an opaque square of it at 180 for a phone's home screen.
func TestTheFallbackIconsAreTheMarks(t *testing.T) {
	for _, name := range []string{"denyfirst.ico", "borte.ico", "rootwell.ico", "mohur.ico", "keybash.ico"} {
		raw := []byte(asset(t, "assets/"+name))
		if len(raw) < 6 || binary.LittleEndian.Uint16(raw[0:]) != 0 || binary.LittleEndian.Uint16(raw[2:]) != 1 {
			t.Fatalf("%s is not an icon file", name)
		}
		var sizes []int
		for i := 0; i < int(binary.LittleEndian.Uint16(raw[4:])); i++ {
			entry := raw[6+16*i:]
			size := int(entry[0])
			length := int(binary.LittleEndian.Uint32(entry[8:]))
			offset := int(binary.LittleEndian.Uint32(entry[12:]))
			if offset+length > len(raw) {
				t.Fatalf("%s points past its end", name)
			}
			if w, h, _ := pngShape(t, name, raw[offset:offset+length]); w != size || h != size {
				t.Errorf("%s says %dx%d and holds %dx%d", name, size, size, w, h)
			}
			sizes = append(sizes, size)
		}
		if fmt.Sprint(sizes) != "[16 32 48]" {
			t.Errorf("%s holds %v, want 16, 32 and 48", name, sizes)
		}
		if res := get(t, "/"+name); res.Body.String() != string(raw) || res.Header().Get("Content-Type") != "image/x-icon" {
			t.Errorf("/%s does not serve assets/%s", name, name)
		}
	}
	// The five are five marks, and none stands in for another.
	marks := map[string]bool{}
	for _, name := range []string{"denyfirst", "borte", "rootwell", "mohur", "keybash"} {
		marks[asset(t, "assets/"+name+".ico")] = true
	}
	if len(marks) != 5 {
		t.Error("two of the .ico files are the same mark")
	}
	for _, name := range []string{"denyfirst-touch.png", "borte-touch.png", "rootwell-touch.png", "mohur-touch.png", "keybash-touch.png"} {
		if w, h, c := pngShape(t, name, []byte(asset(t, "assets/"+name))); w != 180 || h != 180 || c != 2 {
			t.Errorf("%s is %dx%d with colour type %d, want an opaque 180x180", name, w, h, c)
		}
	}
	// Each page offers a phone the square of its own mark.
	for path := range pages {
		touch := "/denyfirst-touch.png"
		if ownIcon[path] != "" {
			touch = product(path) + "-touch.png"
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
	for _, want := range []string{"/og-denyfirst.png", "/og-borte.png", "/og-rootwell.png", "/og-mohur.png", "/og-keybash.png"} {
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
