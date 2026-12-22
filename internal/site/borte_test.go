package site

import (
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
	app, ok := between(body, `<div itemscope itemtype="https://schema.org/SoftwareApplication">`, `<figure class="policy bt-door">`)
	if !ok {
		t.Fatal("the Borte page's description of Borte is not where the page introduces it")
	}
	for _, want := range []string{
		`<meta itemprop="name" content="Borte">`,
		`<link itemprop="url" href="` + SiteURL + `/borte">`,
		`<meta itemprop="applicationCategory" content="SecurityApplication">`,
		`<meta itemprop="operatingSystem" content="Linux">`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p itemprop="description">Borte hides an organisation&rsquo;s internal services from the internet.`,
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

// The switch in "What it hides" is two radio buttons and the stylesheet. It
// asks nothing, sends nothing and runs no script; it opens on the view from
// the internet; and its motion is only for a reader who has not asked for
// less.
func TestBortesViewSwitchIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/borte"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Borte page has no main")
	}
	view, ok := between(main, `<div class="bt-view">`, `<ul class="bt-hidden"`)
	if !ok {
		t.Fatal("the Borte page has no switch over what it hides")
	}
	if n := strings.Count(main, "<input"); n != 2 || strings.Count(view, `<input class="bt-view-input" type="radio" name="bt-view" id="bt-view-`) != 2 {
		t.Errorf("the Borte page carries %d inputs; the switch's two radio buttons are all it may", n)
	}
	if !strings.Contains(view, `<input class="bt-view-input" type="radio" name="bt-view" id="bt-view-internet" value="internet" checked>`) {
		t.Error("the switch does not open on the view from the internet")
	}
	if !strings.Contains(view, `<legend class="visually-hidden">Look at them from</legend>`) {
		t.Error("the switch does not say to a screen reader what it chooses")
	}
	for _, never := range []string{"<form", "<script", "tabindex", "contenteditable", "action="} {
		if strings.Contains(main, never) {
			t.Errorf("the Borte page carries %s, and its switch needs nothing of the kind", never)
		}
	}
	notes, ok := between(main, `<div class="bt-view-notes" aria-live="polite">`, "</div>")
	if !ok || !strings.Contains(notes, "A packet without a valid key gets no answer at all.") ||
		!strings.Contains(notes, "People reach them through one WireGuard port, from the devices the organisation enrolled, for as long as it allows.") {
		t.Error("the switch's two views do not each say, in Borte's words, what they show")
	}

	sheet := stylesheet(t)
	moving := ""
	for _, b := range regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: no-preference\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		moving += b[1]
	}
	for _, light := range []string{"bt-light", "bt-deny"} {
		if n := strings.Count(sheet, "animation: "+light+" "); n == 0 || n != strings.Count(moving, "animation: "+light+" ") {
			t.Errorf("%s runs %d times in the stylesheet, and not only for a reader who has not asked for less motion", light, n)
		}
	}
	still := ""
	for _, b := range regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: reduce\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		still += b[1]
	}
	for _, want := range []string{
		".bt-hidden li,",
		".bt-hidden li > span::after,",
		".bt-view-knob { transition: none; }",
		".bt-hidden li:hover { transform: none; }",
	} {
		if !strings.Contains(still, want) {
			t.Errorf("the reduced-motion rules do not include %q: the switch still moves for a reader who asked for less", want)
		}
	}

	// From the internet each name is struck out by a drawn bar, which a
	// screen reader passes over: the names stay in the page's text.
	bar := cssRule(t, sheet, ".bt-hidden li > span::after")
	if !strings.Contains(bar, `content: "";`) || !strings.Contains(bar, "background: var(--borte-redact);") {
		t.Error("the bar over each name is not a drawn bar in the page's ink")
	}
	if !strings.Contains(cssRule(t, sheet, `.bt-view:has(input[value="inside"]:checked) .bt-hidden li > span::after`), "scaleX(0)") {
		t.Error("from an enrolled device the bars do not draw back")
	}
	// A tile leans under a pointer that can hover, as the front page's cards do.
	if !strings.Contains(sheet, "@media (hover: hover) {\n  .bt-hidden li:hover { transform: translateY(-3px) rotate(-1.4deg); }") {
		t.Error("a tile does not lean under the pointer, or leans for a finger too")
	}
}

// Where the door is narrower than four cards fit, on a phone or beside the
// heading, its cards stand two by two, the lines drawn for four columns are
// put away, and each list draws one trunk down the gap to the port, with a
// still branch from each card. The rows are one height, so a trunk meets its
// first and last branch. Only the trunks move, as the wide lines do, and only
// for a reader who has not asked for less motion.
func TestTheDoorsLinesFlowWhenItIsNarrowToo(t *testing.T) {
	sheet := stylesheet(t)
	if !strings.Contains(cssRule(t, sheet, ".bt-door"), "container: bt-door / inline-size;") {
		t.Fatal("the door is not laid out by its own width")
	}
	phone, ok := between(sheet, "@container bt-door (width < 32rem) {\n  .bt-door-body {", "\n}")
	if !ok {
		t.Fatal("the door has no layout of its own for when it is narrow")
	}
	for _, want := range []string{
		".bt-lines { display: none; }",
		"grid-auto-rows: 1fr;",
		".bt-device:not(.bt-stranger)::before,",
		".bt-devices::after,\n  .bt-places::after {",
		".bt-stranger::before {",
	} {
		if !strings.Contains(phone, want) {
			t.Errorf("a narrow door does not draw %q", want)
		}
	}
	moving, ok := between(sheet, "@media (prefers-reduced-motion: no-preference) {\n  @container bt-door (width < 32rem) {", "\n}")
	if !ok {
		t.Fatal("a narrow door's lines do not move")
	}
	if !strings.Contains(moving, ".bt-devices::after,\n    .bt-places::after { animation: bt-flow-down 1.4s linear infinite; }") {
		t.Error("a narrow door's trunks do not move at the wide lines' pace")
	}
	if strings.Contains(moving, "::before") {
		t.Error("a narrow door moves its branches too, and a dozen flows on a small screen read as noise")
	}
	if n := strings.Count(sheet, "animation: bt-flow-down "); n != strings.Count(moving, "animation: bt-flow-down ") {
		t.Errorf("bt-flow-down runs %d times in the stylesheet, and not only in a narrow door for a reader who has not asked for less motion", n)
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
	promisesList, ok := between(main, `<ol class="rules bt-promises">`, "</ol>")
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
	text := pageText(main)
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

	// The front page's card says the same in fewer words, each where Borte
	// says it.
	card, ok := between(pageBody(t, "/"), `<a class="product-feature product-feature-borte" href="/borte">`, "</a>")
	if !ok {
		t.Fatal("the front page has no card for Borte")
	}
	said := pageText(card)
	for _, c := range []struct{ card, borte, file, where string }{
		{"<li>One UDP port faces the internet</li>", "**Only one UDP port faces the internet.**", readme, "README.md"},
		{"<li>The official WireGuard apps</li>", "Borte works with the official WireGuard apps", readme, "README.md"},
		{"<li>Each device enrolled, for as long as you allow</li>", "from the devices the organisation enrolled, for as long as it allows", readme, "README.md"},
		{"<li>Private keys never stored</li>", "**Devices' private keys are never stored.**", readme, "README.md"},
		{"<li>No telemetry, accounts or licence checks</li>", "No telemetry, accounts or licence checks.", readme, "README.md"},
		{"Runs on your own server; nothing reaches us.", "**Nothing reaches us.**", readme, "README.md"},
		{"Runs on your own server;", "A Linux server with systemd", install, "docs/INSTALL.md"},
		{"behind one WireGuard port.", "People reach them through one WireGuard port", readme, "README.md"},
	} {
		in := said
		if strings.HasPrefix(c.card, "<li>") {
			in = card
		}
		if !strings.Contains(in, c.card) {
			t.Errorf("the front page's card for Borte no longer says %q; hold what replaced it", c.card)
		}
		if !strings.Contains(c.file, c.borte) {
			t.Errorf("Borte's %s no longer says %q, which the front page's card rests on", c.where, c.borte)
		}
	}
	if items := strings.Count(card, "<li>"); items != 5 {
		t.Errorf("the front page's card for Borte lists %d things, and this test holds five", items)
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
