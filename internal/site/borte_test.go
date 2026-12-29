package site

import (
	"crypto/sha256"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/denyfirst/site/internal/promises"
)

// The first thing Borte's page says is that Borte is not released, and it
// promises no date and offers nothing to download. On the day Borte is
// released this test changes with the page, in the same change.
func TestTheBortePageSaysItIsNotReleased(t *testing.T) {
	body := pageBody(t, "/borte")
	main, ok := between(body, "<main>", "</main>")
	if !ok {
		t.Fatal("the Borte page has no main")
	}
	status := `<p class="bt-status"><span class="badge bt-badge">Not released yet</span> <span class="bt-status-note">No date is promised.</span></p>`
	at := strings.Index(main, status)
	if at < 0 {
		t.Fatal("the Borte page does not say that Borte is not released, and that no date is promised")
	}
	if h1 := strings.Index(main, "<h1>"); h1 < at {
		t.Error("the Borte page says something before it says that Borte is not released")
	}
	if !strings.Contains(main, `<h2 class="band-title">Not released yet.</h2>`) {
		t.Error("the Borte page's release section does not say Borte is not released")
	}
	if regexp.MustCompile(`\b20[0-9]{2}\b`).MatchString(html.UnescapeString(main)) {
		t.Error("the Borte page names a year, and no date is promised")
	}
	for _, offer := range []string{"github.com/denyfirst/borte", "/releases", ".deb", "download", "Download"} {
		if strings.Contains(main, offer) {
			t.Errorf("the Borte page offers %q before there is a release", offer)
		}
	}
}

// The Borte page tells a search engine what Borte is with what the page shows
// a reader: its name, its address, the sentence under its heading, that it
// runs on Linux as the release card says, and who makes it. Until there is a
// release it names no version, price or download, as the page offers none.
func TestTheBortePageSaysWhatItIsAndNoMore(t *testing.T) {
	body := pageBody(t, "/borte")
	if n := strings.Count(body, `itemtype="https://schema.org/SoftwareApplication"`); n != 1 {
		t.Fatalf("the Borte page says %d times that it describes a program, not once", n)
	}
	app, ok := between(body, `<div itemscope itemtype="https://schema.org/SoftwareApplication">`, `<div class="bt-scene">`)
	if !ok {
		t.Fatal("the Borte page's description of Borte is not where the page introduces it")
	}
	for _, want := range []string{
		`<meta itemprop="name" content="Borte">`,
		`<link itemprop="url" href="` + SiteURL + `/borte">`,
		`<meta itemprop="applicationCategory" content="SecurityApplication">`,
		`<meta itemprop="operatingSystem" content="Linux">`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p class="rw-what" itemprop="description">Borte hides an organisation&rsquo;s internal services from the internet.`,
	} {
		if !strings.Contains(app, want) {
			t.Errorf("the Borte page does not tell a search engine %s", want)
		}
	}
	if !strings.Contains(body, "<div><dt>Runs on</dt><dd>Your own Linux server</dd></div>") {
		t.Error("the release card no longer says Borte runs on Linux, which the page tells a search engine")
	}
	for _, p := range promises.Coming {
		if p.Name != "Borte" {
			continue
		}
		for _, never := range []string{"softwareVersion", "offers", "price", "downloadUrl", "installUrl", "license"} {
			if strings.Contains(body, `itemprop="`+never+`"`) {
				t.Errorf("the Borte page names a %s, and Borte is not released", never)
			}
		}
	}
}

// What can be pressed on Borte's page is radio buttons, three checkboxes and
// the stylesheet, as on Rootwell's. Each has words of its own and lies over
// them, each group opens on one choice, and what a press opens is shown by
// that press alone. Nothing is asked, sent or scripted.
func TestBortesPageIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/borte"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Borte page has no main")
	}
	ids := pressed(t, main, "bt", map[string]choice{
		"bt-page": {8, "reach"}, "bt-who": {5, "ada"}, "bt-do": {10, "none"}, "bt-knock": {4, "scan"},
		"bt-day": {3, "wed"}, "bt-add": {3, "ask"}, "bt-with": {2, "passkey"}, "bt-code": {3, "ask"},
	})
	sheet := stylesheet(t)
	hidden := func(rule string) {
		t.Helper()
		if !strings.Contains(sheet, rule) {
			t.Errorf("the stylesheet does not hide what was not pressed: no %q", strings.TrimSpace(rule))
		}
	}
	for id := range ids {
		group, value, _ := strings.Cut(strings.TrimPrefix(id, "bt-"), "-")
		shown, rule := "", ""
		switch group {
		case "page":
			if strings.Contains(value, "-") {
				continue // A second way to a page the menu has too.
			}
			shown, rule = "rw-page bt-page-"+value, `  .bt-app:not(:has(input[name="bt-page"][value="`+value+`"]:checked)) .bt-page-`+value
		case "do":
			if strings.HasPrefix(value, "none") {
				continue
			}
			shown, rule = "bt-dialog bt-dialog-"+value, `  .bt-app:not(:has(input[name="bt-do"][value="`+value+`"]:checked)) .bt-dialog-`+value
		case "knock":
			shown, rule = "bt-knock-one bt-knock-"+value, `  .bt-knock:not(:has(input[value="`+value+`"]:checked)) .bt-knock-`+value
		case "who":
			shown, rule = "bt-say-"+value, `  .bt-map:not(:has(#`+id+`:checked)) .bt-say-`+value
			hidden(`  .bt-map:not(:has(#` + id + `:checked)) .bt-way-` + value + ",\n")
		default:
			continue
		}
		if n := strings.Count(main, `class="`+shown+`"`); n != 1 {
			t.Errorf("the page carries %s %d times, not once", shown, n)
		}
		if !strings.Contains(sheet, rule+",\n") && !strings.Contains(sheet, rule+" { display: none; }") {
			t.Errorf("%s is shown whatever is pressed", shown)
		}
	}
	// The opening: with neither device's switch on the door is shut and every
	// name struck out, and what is said follows the devices that are in.
	for _, want := range []string{
		"  .bt-scene:not(:has(input:checked)) .bt-hidden span::after,\n  .bt-scene:not(:has(input:checked)) .bt-frame i { transform: none; }",
		"  .bt-scene:has(input:checked) .bt-seen-none,",
		"  .bt-scene:not(:has(#bt-laptop:checked):not(:has(#bt-phone:checked))) .bt-seen-laptop,",
		"  .bt-scene:not(:has(#bt-phone:checked):not(:has(#bt-laptop:checked))) .bt-seen-phone,",
		"  .bt-scene:not(:has(#bt-laptop:checked):has(#bt-phone:checked)) .bt-seen-both { visibility: hidden; }",
	} {
		hidden(want)
	}
	// A drawn bar strikes a name out, and a screen reader passes over it: the
	// names stay in the page's text.
	bar := cssRule(t, sheet, ".bt-hidden span::after")
	if !strings.Contains(bar, `content: "";`) || !strings.Contains(bar, "background: var(--borte-redact);") || !strings.Contains(bar, "scaleX(0)") {
		t.Error("the bar over each name is not a drawn bar in the page's ink that draws back")
	}
	if n := strings.Count(main, `aria-live="polite"`); n != 4 {
		t.Errorf("%d parts of the page say that they changed, not the services, who reaches what, who knocks and the pass", n)
	}
}

// In the window the roads that are drawn, the places that light up and the
// sentence under them are one answer, for each of the five people.
func TestTheRoadsGoWhereTheSentenceSays(t *testing.T) {
	main, _ := between(pageBody(t, "/borte"), "<main>", "</main>")
	places, ok := between(main, `<ul class="bt-where">`, "</ul>")
	if !ok {
		t.Fatal("the window shows no places")
	}
	items := regexp.MustCompile(`<li class="bt-place ([a-z -]+)">.*?<strong>([^<]+)</strong>`).FindAllStringSubmatch(places, -1)
	if len(items) != 6 {
		t.Fatalf("the window shows %d places, not six", len(items))
	}
	people := regexp.MustCompile(`id="bt-who-([a-z]+)"`).FindAllStringSubmatch(main, -1)
	if len(people) != 5 {
		t.Fatalf("the window shows %d people, not five", len(people))
	}
	for _, p := range people {
		roads, _ := between(main, `<g class="bt-way bt-way-`+p[1]+`">`, "</g>")
		says, _ := between(main, `<span class="bt-say-`+p[1]+`">`, "</span>")
		reached := 0
		for i, place := range items {
			lit := slices.Contains(strings.Fields(place[1]), "bt-for-"+p[1])
			end := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", (float64(i)+0.5)/6*100), "0"), ".")
			road := regexp.MustCompile(` 100 ` + regexp.QuoteMeta(end) + `(\.0)?"`).MatchString(roads)
			said := strings.Contains(says, place[2])
			if lit != road || lit != said {
				t.Errorf("%s and %s: lit %v, a road %v, said %v", p[1], place[2], lit, road, said)
			}
			if lit {
				reached++
			}
		}
		if reached == 0 || strings.Count(roads, "<path ") != reached+1 {
			t.Errorf("%s reaches %d places by %d roads, and one more leads to the door", p[1], reached, strings.Count(roads, "<path "))
		}
	}
}

// drawnCode is the sum of the drawn code's squares. Read back when it was made,
// they say: This is a drawing, not a key. Borte shows the real code once.
const drawnCode = "497d62a8c22d6485722f4ad09328757293c7f9bce9d5e4c372c4f5760b219b2b"

// The code drawn in "Your devices" is a drawing: what it says, read by a
// phone that is held up to it, is that it is no key. The page's comment says
// so, and the drawing is the one that was read when it was made.
func TestTheDrawnCodeIsNoKey(t *testing.T) {
	main, _ := between(pageBody(t, "/borte"), "<main>", "</main>")
	code, ok := between(main, `<svg class="bt-code" viewBox="-2 -2 37 37" aria-hidden="true">`, "</svg>")
	if !ok {
		t.Fatal("the page draws no code of 33 by 33 squares")
	}
	if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(code))); sum != drawnCode {
		t.Errorf("the drawn code changed (%s): read it with a phone, and see that it still says it is a drawing and not a key", sum)
	}
}

// pageText is a page's text as a reader reads it, entities turned into the
// characters they stand for and curly quotes into the plain ones Borte's
// files are written with, so a sentence can be looked up there.
func pageText(s string) string {
	s = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	return flat(strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(s))
}

// flat is text with every run of white space made one space, so a sentence
// wrapped in one file and not in the other is still the same sentence.
func flat(s string) string { return strings.Join(strings.Fields(s), " ") }

// What Borte's page says about Borte is said in Borte's own files first: each
// promise and its explanation in its README, each test a promise is held by in
// its source, the port and the licence where Borte states them. The page quotes
// and does not reword. Run against a checkout of Borte, which is not public
// until its release; on that day CI clones it, as it clones Porch.
func TestTheBortePagesFactsAboutBorteHold(t *testing.T) {
	root := os.Getenv("BORTE_CHECKOUT")
	if root == "" {
		t.Skip("BORTE_CHECKOUT names no checkout of denyfirst/borte")
	}
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("the Borte page relies on %s in Borte's repository: %v", name, err)
		}
		return flat(string(body))
	}
	readme := read("README.md")
	brand := read("docs/brand.md")
	install := read("docs/INSTALL.md")
	threats := read("docs/THREAT-MODEL.md")
	held, promised, ok := strings.Cut(read("docs/SECURITY-INVARIANTS.md"), "## Promised by the design")
	if !ok {
		t.Fatal("Borte's SECURITY-INVARIANTS.md no longer parts what its code holds from what its design promises")
	}
	main, ok := between(pageBody(t, "/borte"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Borte page has no main")
	}

	// The tab icon is Borte's own, byte for byte, which brand.md describes
	// and Borte's TestIconIsTheSquareTheLetterAndTheStop holds.
	if icon, err := os.ReadFile(filepath.Join(root, "web", "borte-icon.svg")); err != nil {
		t.Fatalf("the Borte page's tab icon is Borte's web/borte-icon.svg: %v", err)
	} else if string(icon) != asset(t, "assets/borte-icon.svg") {
		t.Error("the Borte page's tab icon is not Borte's own web/borte-icon.svg")
	}

	// Each promise, its heading and its explanation, as the README makes it.
	promisesList, ok := between(main, `<ol class="rules rw-promises">`, "</ol>")
	if !ok {
		t.Fatal("the Borte page has no list of promises")
	}
	items := regexp.MustCompile(`(?s)<h3>(.*?)</h3>\s*<p>(.*?)</p>`).FindAllStringSubmatch(promisesList, -1)
	if len(items) != 5 {
		t.Fatalf("the Borte page makes %d promises, and its heading says five", len(items))
	}
	for _, m := range items {
		heading, says := pageText(m[1]), pageText(m[2])
		if !strings.Contains(readme, "**"+heading+"** "+says) {
			t.Errorf("Borte's README does not make the promise %q: %q", heading, says)
		}
	}

	// Each test a promise is held by is in Borte's source, and among what
	// Borte's invariants say its code holds rather than what its design
	// promises.
	var source strings.Builder
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, "_test.go") {
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			source.Write(body)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// A long name says where it may break, between its words, and is still
	// the one name.
	named := regexp.MustCompile(`<code>(Test[A-Za-z0-9_]+)</code>`).FindAllStringSubmatch(strings.ReplaceAll(promisesList, "<wbr>", ""), -1)
	if len(named) < len(items) {
		t.Errorf("the Borte page names %d tests for %d promises", len(named), len(items))
	}
	for _, m := range named {
		if !regexp.MustCompile(`func ` + m[1] + `\(t \*testing\.T\)`).MatchString(source.String()) {
			t.Errorf("the Borte page says %s holds a promise, and Borte's source has no such test", m[1])
		}
		if !strings.Contains(held, "`"+m[1]+"`") {
			t.Errorf("the Borte page says %s holds a promise, and Borte's invariants do not list it among what its code holds", m[1])
		}
	}

	// The fifth promise is held only in part: Borte's design promises that a
	// default install opens no outbound connection, and its test is still to
	// come. The day Borte's code holds it, the page names that test instead.
	const outbound = "| A default install opens no outbound connection |"
	if strings.Contains(held, outbound) || !strings.Contains(promised, outbound) {
		t.Error("Borte's invariants no longer list \"A default install opens no outbound connection\" as promised by the design; if its code holds it now, name the test on the page")
	}
	if !strings.Contains(pageText(promisesList), "That a default install opens no outbound connection is promised by the design; its test is still to come.") ||
		strings.Count(promisesList, `<span class="rule-proof-label">Held in part by</span>`) != 1 {
		t.Error("the Borte page no longer says that one promise is held only in part, and which")
	}

	// The rest of what the page says, each where Borte says it. The first
	// sentence leaves out the README's list of services, which the page shows
	// as tiles and checks below.
	const services = " (web apps, the wiki, Git, file servers, databases, SSH, RDP)"
	// A break in the page is a space to a reader.
	text := pageText(strings.NewReplacer("<br>", " ", "</small>", " ", "</strong>", " ", "</h3>", " ", "</p>", " ", "</span>", " ", "<wbr>", "").Replace(main))
	// Borte's own pages and papers, as a reader reads them.
	drawn := func(name string) string { return pageText(strings.ReplaceAll(read(name), ">", "> ")) }
	devices, people, places, gate, unlock, audit := drawn("web/templates/devices.html"), drawn("web/templates/people.html"), drawn("web/templates/places.html"),
		drawn("web/templates/gate.html"), drawn("web/templates/unlock.html"), drawn("web/templates/audit.html")
	passkeys, sentences := read("docs/adr/0011-passkeys.md"), read("internal/pages/people.go")
	// Where a sentence begins in the middle of Borte's, quote says how Borte
	// writes it.
	for _, c := range []struct{ page, quote, file, where string }{
		// The README says "a small organisation's"; the page leaves the size
		// out, which says less rather than more.
		{"Borte hides an organisation's internal services from the internet.", "Borte hides a small organisation's internal services from the internet.", strings.Replace(readme, services, "", 1), "README.md"},
		{"They stay where they are; Borte becomes the only way in.", "", readme, "README.md"},
		{"People reach them through one WireGuard port, from the devices the organisation enrolled, for as long as it allows.", "", readme, "README.md"},
		{"Borte works with the official WireGuard apps for iOS, Android, Windows, macOS and Linux; there is no client of ours to install.", "", readme, "README.md"},
		{"A QR code is shown once; a remote device makes its own key and sends only the public half.", "", readme, "README.md"},
		{"A scan of every TCP and UDP port of the gate's public address and of the tunnel's addresses gets no answer from Borte, not even a reset.",
			"a scan of every TCP and UDP port of the gate's public address and of the tunnel's addresses gets no answer from Borte, not even a reset", held, "docs/SECURITY-INVARIANTS.md"},
		{"The admin and unlock pages live inside the tunnel", "the admin and unlock pages live inside the tunnel", readme, "README.md"},
		{"the admin page is reachable only from admin devices.", "The admin page is reachable only from admin devices", held, "docs/SECURITY-INVARIANTS.md"},
		{"How you reach the server's shell is yours to keep narrow.", "How you reach the server's shell is yours to keep narrow", install, "docs/INSTALL.md"},
		{"Its builds are reproducible, signed by a key GitHub does not hold, and rebuilt by a second party.",
			"builds are reproducible, signed by a key GitHub does not hold, and rebuilt by a second party", threats, "docs/THREAT-MODEL.md"},

		// The window: Borte's own words, page by page.
		{"Who can reach what, from which device, until when.", "who can reach what, from which device, until when.", readme, "README.md"},
		{"with a code, 10 hours at a time, and Wiki always, from 2 devices, with no end date.", `tail := " with a code, " + hours(window) + " at a time"`, sentences, "internal/pages/people.go"},
		{"Each unlock lasts 10 hours", "Each unlock lasts", people, "web/templates/people.html"},
		{"No end Until you remove them", "No end Until you remove them", people, "web/templates/people.html"},
		{"On a date It ends by itself", "On a date It ends by itself", people, "web/templates/people.html"},
		{"It ends at that minute even if these pages are down.", "", people, "web/templates/people.html"},
		{"They open these pages.", "", devices, "web/templates/devices.html"},
		{"They reach what their person's groups open.", "", devices, "web/templates/devices.html"},
		{"It leaves the tunnel at once and its open connections are cut. To come back, it must be added again with a new code.", "", devices, "web/templates/devices.html"},
		{"Removed from the tunnel", "", devices, "web/templates/devices.html"},
		{"Open connections cut", "", devices, "web/templates/devices.html"},
		{"Left every place", "", devices, "web/templates/devices.html"},
		{"Address held for a day", "", devices, "web/templates/devices.html"},
		{"Set by root at install. No place goes past it.", "", places, "web/templates/places.html"},
		{"Name people will see", "", places, "web/templates/places.html"},
		{"it is outside the ceiling.", "is outside the ceiling", read("internal/pages/places.go"), "internal/pages/places.go"},
		{"The chain is whole:", "", audit, "web/templates/audit.html"},
		{"The internet sees", "", gate, "web/templates/gate.html"},
		{"Renews on its own", "", gate, "web/templates/gate.html"},
		{"Every day on its own", "", gate, "web/templates/gate.html"},
		{"The recovery code root wrote down. This server does not have it", "This server does not have it", gate, "web/templates/gate.html"},
		{"For the day the server's key may have leaked: every device leaves at once, and the server gets a new key.", "", gate, "web/templates/gate.html"},
		{"this one too, so this page closes as soon as you confirm.", "", gate, "web/templates/gate.html"},
		{"Every configuration made so far stops working for good.", "", gate, "web/templates/gate.html"},
		{"who sent everyone out, from which device, and when.", "", gate, "web/templates/gate.html"},
		{"There is no other way in.", "", gate, "web/templates/gate.html"},

		// Who knocks.
		{"A code works once, and only from a device of the person it belongs to, inside the tunnel.", "A person's code is taken only from one of their own devices, and once", held, "docs/SECURITY-INVARIANTS.md"},

		// Until when.
		{"It ends at that minute even if Borte's own pages are down: the server's kernel counts the time.", "Grants and unlock windows end by kernel timeout with nothing else running", held, "docs/SECURITY-INVARIANTS.md"},

		// A new device.
		{"The code is gone", "The code is gone.", devices, "web/templates/devices.html"},
		{"Two minutes, and it is gone", "2:00 until the code is gone", devices, "web/templates/devices.html"},
		{"Borte never kept its key", "Borte never keeps it", devices, "web/templates/devices.html"},

		// Getting in.
		{"Nobody gets into Borte with one.", "people who have no password", passkeys, "docs/adr/0011-passkeys.md"},
		{"Your face or fingerprint", "PIN, fingerprint or face", passkeys, "docs/adr/0011-passkeys.md"},
		{"It locks by itself at 19:12, even with this phone off.", "It locks by itself at", unlock, "web/templates/unlock.html"},
		{"An admin signs in the same way, and only from an admin device of their own.", "An admin signs in with a passkey only on their own admin device", held, "docs/SECURITY-INVARIANTS.md"},
		{"Of a passkey Borte keeps only that.", "Only its public key is kept", held, "docs/SECURITY-INVARIANTS.md"},
		{"The fifth wrong code closes the way in for 15 minutes, and each one after it for longer.", "the fifth closes sign-in for 15 minutes, and each later one doubles the wait up to a day", held, "docs/SECURITY-INVARIANTS.md"},
		{"1, 4, 10 or 24 hours.", "A group's window is one of 1, 4, 10 or 24 hours", held, "docs/SECURITY-INVARIANTS.md"},

		// What stays, and what goes out.
		{"Each record holds the one before it, so a change shows", "each record holds the hash of the one before", held, "docs/SECURITY-INVARIANTS.md"},
		{"Made there and never sent anywhere", "made on this server and never sent anywhere", gate, "web/templates/gate.html"},
		{"Every day once root turns them on, on that server alone", "That is on this server alone, and Borte sends none anywhere", gate, "web/templates/gate.html"},
		{"a certificate asked of Let's Encrypt", "certificate from Let's Encrypt", install, "docs/INSTALL.md"},
		{"notices by Telegram or mail, which hold no name, no address and no place.", "Never holds A name, an address, a place or a link", gate, "web/templates/gate.html"},
		{`In Norwegian borte means "gone": what Borte does to an organisation's services, as far as the internet can tell.`, "", brand, "docs/brand.md"},
		{`Börte Chino, the "blue-grey wolf", is the ancestor in the Mongol origin story. A wolf at the door suits a door.`, "", brand, "docs/brand.md"},
	} {
		if !strings.Contains(text, c.page) {
			t.Errorf("the Borte page no longer says %q; hold what replaced it", c.page)
		}
		quote := c.quote
		if quote == "" {
			quote = c.page
		}
		if !strings.Contains(strings.NewReplacer("*", "", "_", "").Replace(c.file), quote) {
			t.Errorf("Borte's %s does not say %q", c.where, quote)
		}
	}

	// The services the page shows are the README's list.
	if !strings.Contains(readme, "internal services"+services+" from the internet") {
		t.Error("Borte's README no longer lists the services it hides as the page shows them")
	}
	tiles, ok := between(main, `<ul class="bt-hidden"`, "</ul>")
	if !ok {
		t.Fatal("the Borte page does not show what Borte hides")
	}
	tiles = strings.ToLower(pageText(tiles))
	for _, service := range []string{"web apps", "the wiki", "git", "file servers", "databases", "ssh", "rdp"} {
		if !strings.Contains(tiles, service) {
			t.Errorf("the Borte page does not show %s", service)
		}
	}

	// The window's menu is Borte's own: its pages, in its order.
	shell := read("web/templates/shell.html")
	rail, _ := between(shell, `<ul class="nav">`, "</ul>")
	menu, _ := between(main, `<fieldset class="rw-menu">`, "</fieldset>")
	names := func(s, item string) []string {
		var out []string
		for _, m := range regexp.MustCompile(item).FindAllStringSubmatch(s, -1) {
			out = append(out, m[1])
		}
		return out
	}
	if want, got := names(rail, `<span class="rail-label">([^<]+)</span>`), names(menu, `</svg>([^<]+)<`); len(want) != 6 || !slices.Equal(want, got) {
		t.Errorf("the window's menu is %q, and Borte's is %q", got, want)
	}

	// The port, and that it is the default rather than the only choice.
	if !strings.Contains(install, "51820 unless you choose another") {
		t.Error("Borte's INSTALL.md no longer makes 51820 the port unless another is chosen")
	}
	if !strings.Contains(text, "The port is 51820 unless you choose another.") {
		t.Error("the Borte page does not say 51820 is the port unless another is chosen")
	}

	// What it runs on.
	if !strings.Contains(install, "A Linux server with systemd") {
		t.Error("Borte's INSTALL.md no longer asks for a Linux server")
	}
	if !strings.Contains(main, "<dt>Runs on</dt><dd>Your own Linux server</dd>") {
		t.Error("the Borte page does not say what Borte runs on")
	}

	// The front page says the same in fewer words, each where Borte says it:
	// its card, line by line, and what it says Borte does and never does.
	card := frontCard(t, "borte")
	for _, c := range []struct{ card, borte, file, where string }{
		{"One UDP port faces the internet", "**Only one UDP port faces the internet.**", readme, "README.md"},
		{"The official WireGuard apps", "Borte works with the official WireGuard apps", readme, "README.md"},
		{"Each device enrolled, for as long as you allow", "from the devices the organisation enrolled, for as long as it allows", readme, "README.md"},
		{"Private keys never stored", "**Devices' private keys are never stored.**", readme, "README.md"},
		{"A passkey or a code, never a password", "a person may unlock with a passkey", read("docs/STATUS.md"), "docs/STATUS.md"},
		{"A passkey or a code, never a password", "people who have no password", read("docs/adr/0011-passkeys.md"), "docs/adr/0011-passkeys.md"},
		{"No telemetry, accounts or licence checks", "No telemetry, accounts or licence checks.", readme, "README.md"},
	} {
		if !slices.Contains(card, c.card) {
			t.Errorf("the front page's card for Borte no longer says %q; hold what replaced it", c.card)
		}
		if !strings.Contains(c.file, c.borte) {
			t.Errorf("Borte's %s no longer says %q, which the front page's card rests on", c.where, c.borte)
		}
	}
	if len(card) != 6 {
		t.Errorf("the front page's card for Borte lists %d things, and this test holds six", len(card))
	}
	does, never := frontScope(t, "Borte")
	if does != "Opens one UDP port, silent without a valid key" || never != "Puts a login page on the internet" {
		t.Errorf("the front page says Borte %q and never %q; hold what replaced it", does, never)
	}
	for _, quote := range []string{
		"A packet without a valid key gets no answer at all.", "No web page, no login portal",
		"People reach them through one WireGuard port",
	} {
		if !strings.Contains(readme, quote) {
			t.Errorf("Borte's README.md no longer says %q, which the front page rests on", quote)
		}
	}
	if !strings.Contains(install, "A Linux server with systemd") {
		t.Error("Borte's INSTALL.md no longer says it runs on a server of one's own, as the front page does")
	}

	// The licence.
	if licence := read("LICENSE"); !strings.Contains(licence, "GNU AFFERO GENERAL PUBLIC LICENSE") || !strings.Contains(licence, "Version 3") {
		t.Error("Borte's licence is not the AGPL-3.0 the page names")
	}
	if !strings.Contains(main, "<dt>Licence</dt><dd>AGPL-3.0</dd>") {
		t.Error("the Borte page does not name Borte's licence")
	}

	// Not released, on both sides: the day Borte's README stops saying so,
	// this page must change with it.
	if !strings.Contains(readme, "Not released yet.") {
		t.Error("Borte's README no longer says it is not released, and this page still does")
	}
}
