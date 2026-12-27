package site

import (
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The first thing Rootwell's page says is that Rootwell is not released, and
// it promises no date and offers nothing to download. On the day Rootwell is
// released this test changes with the page, in the same change.
func TestTheRootwellPageSaysItIsNotReleased(t *testing.T) {
	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	status := `<p class="rw-status"><span class="badge rw-badge">Not released yet</span> <span class="rw-status-note">No date is promised.</span></p>`
	at := strings.Index(main, status)
	if at < 0 {
		t.Fatal("the Rootwell page does not say that Rootwell is not released, and that no date is promised")
	}
	if h1 := strings.Index(main, "<h1>"); h1 < at {
		t.Error("the Rootwell page says something before it says that Rootwell is not released")
	}
	if !strings.Contains(main, `<h2 class="band-title">Not released yet.</h2>`) {
		t.Error("the Rootwell page's release section does not say Rootwell is not released")
	}
	if regexp.MustCompile(`\b20[0-9]{2}\b`).MatchString(html.UnescapeString(main)) {
		t.Error("the Rootwell page names a year, and no date is promised")
	}
	// The source is public, and is the only thing of Rootwell's to go to.
	if n := strings.Count(main, "github.com/denyfirst/rootwell"); n != 1 || !strings.Contains(main, `href="https://github.com/denyfirst/rootwell">Read the source</a>`) {
		t.Errorf("the Rootwell page links Rootwell's repository %d times, not its source once", n)
	}
	for _, offer := range []string{"/releases", "ghcr.io", "install.sh", "docker ", "v0."} {
		if strings.Contains(main, offer) {
			t.Errorf("the Rootwell page offers %q before there is a release", offer)
		}
	}
}

// The page tells a search engine what Rootwell is with what it shows a
// reader, and names no version, price or download until there is one.
func TestTheRootwellPageSaysWhatItIsAndNoMore(t *testing.T) {
	body := pageBody(t, "/rootwell")
	if n := strings.Count(body, `itemtype="https://schema.org/SoftwareApplication"`); n != 1 {
		t.Fatalf("the Rootwell page says %d times that it describes a program, not once", n)
	}
	app, ok := between(body, `<div itemscope itemtype="https://schema.org/SoftwareApplication">`, `<figure class="rw-well">`)
	if !ok {
		t.Fatal("the Rootwell page's description of Rootwell is not where the page introduces it")
	}
	for _, want := range []string{
		`<meta itemprop="name" content="Rootwell">`,
		`<link itemprop="url" href="` + SiteURL + `/rootwell">`,
		`<meta itemprop="applicationCategory" content="SecurityApplication">`,
		`<meta itemprop="operatingSystem" content="Linux">`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p itemprop="description">Rootwell is a self-hosted place for TLS certificates and their private keys.`,
	} {
		if !strings.Contains(app, want) {
			t.Errorf("the Rootwell page does not tell a search engine %s", want)
		}
	}
	if !strings.Contains(body, "<div><dt>Runs on</dt><dd>Your own Linux server</dd></div>") {
		t.Error("the release card no longer says Rootwell runs on Linux, which the page tells a search engine")
	}
	for _, never := range []string{"softwareVersion", "offers", "price", "downloadUrl", "installUrl", "license"} {
		if strings.Contains(body, `itemprop="`+never+`"`) {
			t.Errorf("the Rootwell page names a %s, and Rootwell is not released", never)
		}
	}
}

// What can be pressed on the page is nine radio buttons and the stylesheet:
// five marks on the well, four ways a chain can be. Each has a label, each has
// the one thing it shows, and nothing is asked, sent or scripted.
func TestRootwellsWellAndChainAreTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	for _, never := range []string{"<form", "<script", "tabindex", "contenteditable", "action="} {
		if strings.Contains(main, never) {
			t.Errorf("the Rootwell page carries %s, and needs nothing of the kind", never)
		}
	}
	sheet := stylesheet(t)
	where, ok := between(sheet, "@supports selector(:has(*)) {\n  .rw-letter + .rw-letter,", "\n}")
	if !ok {
		t.Fatal("the stylesheet does not show one letter and one finding at a time")
	}
	inputs := regexp.MustCompile(`<input type="radio" name="(rw-days|rw-fault)" id="(rw-(?:days|fault)-([a-z]+))" value="([a-z0-9]+)"( checked)?><label for="([^"]+)">`).FindAllStringSubmatch(main, -1)
	if len(inputs) != 9 || strings.Count(main, "<input") != 9 {
		t.Fatalf("the Rootwell page carries %d inputs, %d of them a labelled mark; it may have nine and no other", strings.Count(main, "<input"), len(inputs))
	}
	first := map[string]string{}
	for _, m := range inputs {
		group, id, name, value, label := m[1], m[2], m[3], m[4], m[6]
		if label != id {
			t.Errorf("%s has the label of %s", id, label)
		}
		if m[5] != "" {
			first[group] += value
		}
		holder, shown := ".rw-days", ".rw-letter-"+name
		if group == "rw-fault" {
			holder, shown = ".rw-chain", ".rw-finding-"+name
		}
		if !strings.Contains(where, holder+`:not(:has(input[value="`+value+`"]:checked)) `+shown) {
			t.Errorf("%s is shown whatever is pressed", shown)
		}
		if strings.Count(main, `<article class="`+shown[1:strings.LastIndex(shown, "-")]+` `+shown[1:]+`">`) != 1 {
			t.Errorf("the page does not carry %s once", shown)
		}
	}
	if first["rw-days"] != "64" || first["rw-fault"] != "none" {
		t.Errorf("the page opens on %v, not on a full well and a whole chain", first)
	}
	if n := strings.Count(main, `aria-live="polite"`); n != 2 {
		t.Errorf("%d parts of the page say that they changed, not the letters and the findings", n)
	}
}

// The scenes are drawn and not told: each drawing is passed over by a screen
// reader, by itself or with the scene it stands in, and what a scene says is
// said in words beside it. A letter's stamp has the day its letter names, and
// there is a letter for each day Rootwell writes on. On the last day nothing
// swims, and the machine makes as many files as it is given.
func TestRootwellsScenesAreDrawnAndNotTold(t *testing.T) {
	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	// Leave out what is hidden with its scene, then look at what is left.
	open := main
	for _, scene := range []struct{ from, to string }{
		{`<span class="rw-scene" aria-hidden="true">`, `<span class="rw-marks">`},
		{`<div class="rw-hang" aria-hidden="true">`, `<div class="rw-findings"`},
		{`<div class="rw-haul" aria-hidden="true">`, "</figure>"},
		{`<span class="rw-mill" aria-hidden="true">`, `<div class="rw-cut">`},
	} {
		inside, ok := between(open, scene.from, scene.to)
		if !ok {
			t.Fatalf("the page has no scene that begins %s", scene.from)
		}
		open = strings.Replace(open, scene.from+inside, "", 1)
	}
	drawings := regexp.MustCompile(`<svg[^>]*>`).FindAllString(open, -1)
	if len(drawings) < 15 {
		t.Fatalf("found %d drawings outside the scenes, and there are more: the check reads too little", len(drawings))
	}
	for _, svg := range drawings {
		if !strings.Contains(svg, `aria-hidden="true"`) {
			t.Errorf("a screen reader is given a drawing: %s", svg)
		}
	}

	for name, day := range map[string]string{"thirty": "30", "fourteen": "14", "seven": "7", "none": "0"} {
		letter, ok := between(main, `<article class="rw-letter rw-letter-`+name+`">`, "</article>")
		if !ok {
			t.Errorf("there is no letter for %s days", day)
			continue
		}
		if !strings.Contains(letter, `<span class="rw-stamp" aria-hidden="true">`+day+`<small>days</small></span>`) {
			t.Errorf("the letter for %s days does not have that day on its stamp", day)
		}
		if says := "ends in " + day + " days</h3>"; day != "0" && !strings.Contains(letter, says) {
			t.Errorf("the letter stamped %s does not say %q", day, says)
		}
	}
	if full, _ := between(main, `<article class="rw-letter rw-letter-full">`, "</article>"); strings.Contains(full, "rw-stamp") || strings.Contains(full, "rw-pigeon") {
		t.Error("a letter is delivered while there is nothing to say")
	}

	sheet := stylesheet(t)
	for _, gone := range []string{".rw-fish", ".rw-bubble", ".rw-glints"} {
		if !strings.Contains(sheet, `  .rw-gauge:has(input[value="0"]:checked) `+gone+",\n") {
			t.Errorf("%s is still in the well when it is dry", gone)
		}
	}
	in, _ := between(main, `<ul class="rw-lane rw-lane-in" aria-label="What goes in">`, "</ul>")
	out, _ := between(main, `<ul class="rw-lane rw-lane-out" aria-label="What comes out">`, "</ul>")
	if a, b := strings.Count(in, "<li>"), strings.Count(out, "<li>"); a != 4 || b != 4 {
		t.Errorf("%d files go into the machine and %d come out, and its belt is timed for four", a, b)
	}
}

// Everything that moves on the page moves only for a reader who has not asked
// for less motion, and never on paper; what glides when a mark is pressed goes
// there at once for one who has.
func TestRootwellsPageStandsStillWhenAsked(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	moving := ""
	for _, b := range regexp.MustCompile(`(?s)@media screen and (?:\(min-width: [0-9]+rem\) and )?\(prefers-reduced-motion: no-preference\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		moving += b[1]
	}
	runs := regexp.MustCompile(`animation(?:-name)?: (rw-[a-z-]+)`)
	all := runs.FindAllStringSubmatch(sheet, -1)
	if len(all) < 15 {
		t.Fatalf("found %d animations on Rootwell's page, and there are more: the check reads too little", len(all))
	}
	if n := len(runs.FindAllStringSubmatch(moving, -1)); n != len(all) {
		t.Errorf("%d of Rootwell's %d animations run for a reader who asked for less motion, or on paper", len(all)-n, len(all))
	}
	for _, m := range all {
		if !strings.Contains(sheet, "@keyframes "+m[1]+" {") {
			t.Errorf("the stylesheet runs %s, which it does not define", m[1])
		}
	}
	still := ""
	for _, b := range regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: reduce\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		still += b[1]
	}
	if !strings.Contains(still, "  .rw-level,\n  .rw-plate,\n  .rw-visitors,\n  .rw-mark-row label,\n  .rw-faults input + label { transition: none; }") {
		t.Error("the water, the chain or their marks still glide for a reader who asked for less motion")
	}
	// The key the bucket takes down and the lock it comes up with are one
	// place: without motion only the open key is drawn, and never both.
	if !strings.Contains(cssRule(t, sheet, ".rw-load-shut"), "display: none;") {
		t.Error("without motion the bucket holds an open key and a lock at once")
	}
	// The bucket down the side hangs over the page's tinted bands: each of
	// them is painted as wide as the window, and hid it.
	side, ok := between(sheet, "    .rw-depth {\n", "    }")
	if !ok || !strings.Contains(side, "position: fixed;") || !strings.Contains(side, "z-index: 1;") {
		t.Error("the bucket down the side of the page is hidden behind the tinted bands")
	}
}

// What the page says about Rootwell is what Rootwell's own files say. Its
// repository is public, so CI clones it as it clones Porch, and a sentence
// there that changes is seen here. Where the page says it in fewer words,
// quote is Rootwell's sentence the page rests on.
func TestTheRootwellPagesFactsAboutRootwellHold(t *testing.T) {
	root := os.Getenv("ROOTWELL_CHECKOUT")
	if root == "" {
		t.Skip("ROOTWELL_CHECKOUT names no checkout of denyfirst/rootwell")
	}
	raw := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("the Rootwell page relies on %s in Rootwell's repository: %v", name, err)
		}
		return string(body)
	}
	prose := func(name string) string {
		return flat(strings.NewReplacer("**", "", "`", "").Replace(raw(name)))
	}
	const (
		readme     = "README.md"
		status     = "docs/STATUS.md"
		invariants = "docs/SECURITY-INVARIANTS.md"
		findings   = "internal/websitechain/report.go"
		letters    = "internal/alerts/service.go"
		days       = "internal/alerts/due.go"
	)
	files := map[string]string{}
	for _, name := range []string{readme, status, invariants} {
		files[name] = prose(name)
	}
	for _, name := range []string{findings, letters, days, "web/workbench/ui.js", "cmd/rootwelld/certificate_api.go"} {
		files[name] = flat(raw(name))
	}

	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	// A break in the page is a space to a reader.
	text := pageText(strings.NewReplacer("<br>", " ", "</small>", " ", "<wbr>", "").Replace(main))

	for _, c := range []struct{ page, where, quote string }{
		// The opening, and the layers of the well.
		{"Rootwell is a self-hosted place for TLS certificates and their private keys.", readme, "Rootwell is a self-hosted place for TLS certificates and their private keys."},
		{"It keeps them encrypted, and checks what a website really serves.", readme, "It keeps them encrypted, will renew them without anyone signing in, and checks what a website really serves."},
		{"None comes up unlocked.", status, "A key never leaves unlocked"},
		{"the same key, locked with a password", status, "download the key locked with a password"},
		{"HTTPS, TLS 1.3 only", invariants, "speaks HTTPS only, with TLS 1.3 only"},
		{"Anything older is refused.", invariants, "A TLS 1.2 client is refused"},
		{"A password and a phone code", status, "the name and password, then a six-digit code from the phone"},
		{"Or a passkey in the code's place.", status, "signs in in place of the phone code"},
		{"A fresh code to take a key From the last ten minutes.", status, "needs a code from the phone, or a passkey, in the last ten minutes"},
		{"Each record is sealed under its own key.", status, "Each record is sealed under its own key"},
		{"The one that opens the vault, in a file of its own, outside the data.", status, "An instance key, in its own file outside the data directory, opens the vault."},

		// Days left.
		{"by e-mail, Telegram or both.", status, "Alerts go by e-mail, Telegram or both, 30, 14 and 7 days before a certificate ends and on the day it ends, once each"},
		{"30 days", days, "var Steps = []int{30, 14, 7, 0}"},
		{"Rootwell: shop.example.com ends in 30 days", letters, `return fmt.Sprintf("ends in %d days", a.DaysLeft)`},
		{"Rootwell: shop.example.com ends in 14 days", letters, `subject := "Rootwell: " + plain(due[0].Certificate.Name) + " " + what(due[0])`},
		{"Rootwell: shop.example.com ends in 7 days", letters, `return fmt.Sprintf("ends in %d days", a.DaysLeft)`},
		{"Rootwell: shop.example.com has expired", letters, `return "has expired"`},
		{"Used on: web-1, web-2", letters, `b.WriteString("Used on: " + strings.Join(c.Places, ", ") + "\n")`},
		{"Owner: the platform team", letters, `b.WriteString("Owner: " + c.Owner + "\n")`},
		{"Once each. A certificate you have already replaced gets none.", status, "a replaced certificate gets none"},
		{"You say where each one is used and who looks after it", status, "note where it is used and who is responsible"},
		{"64 days", "web/workbench/ui.js", `kind: left <= 30 ? "soon" : "good"`},

		// The chain, in the words Website check answers with.
		{"Website check reads what your server really sends, and says which link is wrong and how to mend it.", status, "explains its chain: missing or wrong intermediates"},
		{`"Example CA 2" is missing from the chain`, findings, `issuer+" is missing from the chain"`},
		{"any browsers and apps cannot reach a trusted root.", findings, "so many browsers and apps cannot reach a trusted root."},
		{`dd it after "shop.example.com" in the server's certificate file; the provider's bundle (often called fullchain or ca-bundle) contains it.`, findings,
			`add it after "+name(last)+" in the server's certificate file; the provider's bundle (often called fullchain or ca-bundle) contains it.`},
		{`"shop.example.com" has expired`, findings, `name(c)+" has expired"`},
		{"Browsers refuse the website.", findings, "Browsers refuse the website."},
		{"Install a current certificate.", findings, "Install a current certificate."},
		{"The certificate does not cover shop.example.com", findings, `"The certificate does not cover "+hostname`},
		{"The server sent a certificate for other names. It covers old.example.com.", findings, `"The server sent a certificate for other names. "+covered`},
		{"Install a certificate that includes shop.example.com.", findings, `"Install a certificate that includes "+hostname`},
		{"Rootwell checks it every six hours", status, "Rootwell checks each watched site every six hours"},
		{"writes when it serves another certificate or has a new problem.", status, "when it serves another certificate or has a problem it did not have"},

		// The promises.
		{"A download is always locked with a password", invariants, "always locked with the download password"},
		{"The server refuses without a fresh code, and does nothing.", invariants, "Without a fresh code the server answers 428 and does nothing when asked to: - download a key"},
		{"The file does not even list your domain names.", invariants, "so the file does not list domain names"},
		{"kept outside the data.", invariants, "in a private 0700 directory outside the data directory"},
		{"opens only with the key the vault had when it was made.", invariants, "It holds no instance key and no plaintext, so it opens only with the key the vault had when it was made."},
		{"When the page says it is done, the vault has already rewritten its file without it.", status, "is gone from rootwell.db when the page says it is done: the vault rewrites its file without it."},
		{"Backups made before keep what they held.", status, "Backups and copies made before keep what they held"},
		{"A session needs a second secret, which the browser keeps for Rootwell's own address", status, "A session needs its cookie and a page key the browser keeps for Rootwell's own address"},
		{"ends after fifteen minutes without use.", status, "they end after 15 minutes without use"},

		// The files.
		{"the file you chose stays there.", status, "Selected files stay in the browser"},
		{"It reads files as Windows, .NET, OpenSSL and Java write them", status, "PFX files from Windows, .NET, OpenSSL (old and new) and Java"},
		{"by what they hold and not by their name.", status, "by content, not name"},
		{"P7B", status, "P7B bundles"},
		{"fullchain.pem", "cmd/rootwelld/certificate_api.go", `{"fullchain.pem", `},
		{"privkey.pem", "cmd/rootwelld/certificate_api.go", `{"privkey.pem", encrypted}`},

		// The release, and what it does not do.
		{"A workflow builds them in public and cannot sign; the maintainer builds them again and signs only if every byte matches.", status, "a workflow builds from the signed tag and cannot sign; the maintainer rebuilds, compares and signs"},
		{"Renew by itself.", status, "Renewal through ACME and delivery to servers come after the first one."},
		{"Rootwell makes the request and keeps its new key, and the certificate that comes back takes the old one's place.", status, "the certificate that comes back finds its key and takes the old one's place"},
		{"ready for nginx and Apache, or for Windows and IIS.", status, "for nginx and Apache"},
		{"Ask about revocation.", status, "Does not check revocation."},
		{"Up to 500 certificates", status, "The list holds up to 500 certificates"},
		{"Up to 50 websites", status, "Up to 50 sites"},
		{"Your own Linux server", status, "rootwelld runs only on Linux"},
	} {
		if !strings.Contains(text, c.page) {
			t.Errorf("the Rootwell page no longer says %q; hold what replaced it", c.page)
		}
		if !strings.Contains(files[c.where], c.quote) {
			t.Errorf("Rootwell's %s no longer says %q, which the page rests on: %q", c.where, c.quote, c.page)
		}
	}

	// Each test a promise is held by is in Rootwell's source, and among those
	// its invariants are guarded by.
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
	list, ok := between(main, `<ol class="rules rw-promises">`, "</ol>")
	if !ok {
		t.Fatal("the Rootwell page has no list of promises")
	}
	promised := strings.Split(list, "</li>")
	promised = promised[:len(promised)-1]
	if len(promised) != 5 {
		t.Errorf("the Rootwell page makes %d promises, and its heading says five", len(promised))
	}
	for _, item := range promised {
		named := regexp.MustCompile(`<code>(Test[A-Za-z0-9_]+)</code>`).FindAllStringSubmatch(strings.ReplaceAll(item, "<wbr>", ""), -1)
		if len(named) == 0 {
			t.Errorf("a promise on the Rootwell page names no test: %s", pageText(item))
		}
		for _, m := range named {
			if !strings.Contains(source.String(), "func "+m[1]+"(t *testing.T)") {
				t.Errorf("the Rootwell page says %s holds a promise, and Rootwell's source has no such test", m[1])
			}
			if !strings.Contains(raw(invariants), "`"+m[1]+"`") {
				t.Errorf("the Rootwell page says %s holds a promise, and Rootwell's invariants do not name it", m[1])
			}
		}
	}

	// The front page's card says the same in fewer words.
	card, ok := between(pageBody(t, "/"), `<a class="product-feature product-feature-rootwell" href="/rootwell">`, "</a>")
	if !ok {
		t.Fatal("the front page has no card for Rootwell")
	}
	for _, c := range []struct{ card, quote string }{
		{"A key never leaves unlocked", "A key never leaves unlocked"},
		{"Alerts 30, 14 and 7 days before the end", "30, 14 and 7 days before a certificate ends"},
		{"What is wrong with a website&rsquo;s chain", "explains its chain: missing or wrong intermediates"},
		{"Files converted inside your browser", "Convert a certificate, key or PFX into PEM files"},
		{"Backups that never carry the key", "It never holds the instance key"},
	} {
		if !strings.Contains(card, "<li>"+c.card+"</li>") {
			t.Errorf("the front page's card for Rootwell no longer says %q; hold what replaced it", c.card)
		}
		if !strings.Contains(files[status], c.quote) {
			t.Errorf("Rootwell's %s no longer says %q, which the front page's card rests on", status, c.quote)
		}
	}
	if items := strings.Count(card, "<li>"); items != 5 {
		t.Errorf("the front page's card for Rootwell lists %d things, and this test holds five", items)
	}

	// Its tab icon is its own, byte for byte, and its licence the one named.
	if raw("web/workbench/favicon.svg") != asset(t, "assets/rootwell-icon.svg") {
		t.Error("the Rootwell page's tab icon is not Rootwell's own web/workbench/favicon.svg")
	}
	if licence := raw("LICENSE"); !strings.Contains(licence, "GNU AFFERO GENERAL PUBLIC LICENSE") || !strings.Contains(licence, "Version 3") {
		t.Error("Rootwell's licence is not the AGPL-3.0 the page names")
	}

	// Not released, on both sides: the day Rootwell's README stops saying so,
	// this page changes with it.
	if !strings.Contains(files[readme], "in development, not released.") {
		t.Error("Rootwell's README no longer says it is not released, and this page still does")
	}
}
