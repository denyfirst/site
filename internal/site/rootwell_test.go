package site

import (
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
	// 2048 is the size of a key.
	if regexp.MustCompile(`\b20[0-9]{2}\b`).MatchString(strings.ReplaceAll(html.UnescapeString(main), "RSA 2048", "")) {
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
	app, ok := between(body, `<div itemscope itemtype="https://schema.org/SoftwareApplication">`, `<div class="rw-win">`)
	if !ok {
		t.Fatal("the Rootwell page's description of Rootwell is not where the page introduces it")
	}
	for _, want := range []string{
		`<meta itemprop="name" content="Rootwell">`,
		`<link itemprop="url" href="` + SiteURL + `/rootwell">`,
		`<meta itemprop="applicationCategory" content="SecurityApplication">`,
		`<meta itemprop="operatingSystem" content="Linux">`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p class="rw-what" itemprop="description">Rootwell is a self-hosted place for TLS certificates and their private keys.`,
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

// What can be pressed on the page is radio buttons, two checkboxes and the
// stylesheet. Each has words of its own and lies over them, each group opens
// on one choice, and what a press opens is shown by that press alone. Nothing
// is asked, sent or scripted, and a button that leads on leads to a part of
// this page.
func TestRootwellsWindowIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	for _, never := range []string{"<form", "<script", "<button", "tabindex", "contenteditable", "action=", ` style="`} {
		if strings.Contains(main, never) {
			t.Errorf("the Rootwell page carries %s, and needs nothing of the kind", never)
		}
	}
	inputs := regexp.MustCompile(`<input type="(radio" name="(rw-[a-z]+)|checkbox)" id="(rw-[a-z0-9-]+)"(?: value="([a-z0-9-]+)")?(?: aria-label="([^"]+)")?( checked)?>`).FindAllStringSubmatch(main, -1)
	if n := strings.Count(main, "<input"); len(inputs) != n {
		t.Fatalf("the Rootwell page carries %d inputs, and %d of them are a radio button or a checkbox of its own", n, len(inputs))
	}
	groups, opens, ids := map[string]int{}, map[string]string{}, map[string]bool{}
	for _, m := range inputs {
		group, id, value, said, checked := m[2], m[3], m[4], m[5], m[6] != ""
		if ids[id] {
			t.Errorf("two inputs are %s", id)
		}
		ids[id] = true
		if said == "" && !regexp.MustCompile(`<label(?: class="[a-z -]+")? for="`+regexp.QuoteMeta(id)+`">`).MatchString(main) {
			t.Errorf("%s has no words: neither a label nor an aria-label", id)
		}
		if group == "" {
			if checked {
				t.Errorf("the page opens with %s pressed", id)
			}
			continue
		}
		if id != group+"-"+value {
			t.Errorf("%s of %s has the value %q", id, group, value)
		}
		groups[group]++
		if checked {
			opens[group] += value
		}
	}
	for group, want := range map[string]struct {
		n     int
		opens string
	}{
		"rw-page": {9, "certificates"}, "rw-row": {6, "none"}, "rw-show": {4, "all"}, "rw-look": {4, "shop"}, "rw-kind": {3, "ec"},
		"rw-renew": {3, "ask"}, "rw-site": {4, "shop"}, "rw-take": {3, "ask"}, "rw-file": {4, "pfx"}, "rw-who": {2, "you"},
	} {
		if groups[group] != want.n || opens[group] != want.opens {
			t.Errorf("%s has %d buttons and opens on %q, not %d and %q", group, groups[group], opens[group], want.n, want.opens)
		}
		delete(groups, group)
	}
	if len(groups) != 0 {
		t.Errorf("this test does not know the groups %v", groups)
	}

	// In the window each press shows its own page, certificate or answer, and
	// without it that is not there.
	sheet := stylesheet(t)
	for id := range ids {
		shown := ""
		switch {
		case strings.HasPrefix(id, "rw-page-"):
			shown = id
		case id == "rw-row-add":
			shown = "rw-dialog-app"
		case strings.HasPrefix(id, "rw-row-") && id != "rw-row-none":
			shown = "rw-open-" + strings.TrimPrefix(id, "rw-row-")
		case strings.HasPrefix(id, "rw-look-"):
			shown = "rw-found-" + strings.TrimPrefix(id, "rw-look-")
		case id == "rw-make":
			shown = "rw-ready"
		default:
			continue
		}
		if n := len(regexp.MustCompile(`class="[a-z -]*\b`+shown+`"`).FindAllString(main, -1)); n != 1 {
			t.Errorf("the page carries %s %d times, not once", shown, n)
		}
		if !strings.Contains(sheet, "  .rw-app:not(:has(#"+id+":checked)) ."+shown+",\n") {
			t.Errorf("%s is shown whatever is pressed", shown)
		}
	}
	for _, m := range regexp.MustCompile(`href="#([a-z-]+)"`).FindAllStringSubmatch(main, -1) {
		if strings.Count(main, ` id="`+m[1]+`"`) != 1 {
			t.Errorf("a button leads to #%s, which is not one part of the page", m[1])
		}
	}
	if n := strings.Count(main, `aria-live="polite"`); n != 3 {
		t.Errorf("%d parts of the page say that they changed, not the two checks and who is looking", n)
	}
	for _, svg := range regexp.MustCompile(`<svg[^>]*>`).FindAllString(main, -1) {
		if !strings.Contains(svg, `aria-hidden="true"`) {
			t.Errorf("a screen reader is given a drawing: %s", svg)
		}
	}
}

// An arrow and the line it ends are one drawing. Drawn as two boxes, the head
// stood one pixel under its line on a common screen, and a measure of the
// boxes did not see it.
func TestARoadAndItsArrowAreOneDrawing(t *testing.T) {
	main, _ := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	roads := strings.Split(main, `<i class="rw-road">`)[1:]
	if len(roads) != 12 {
		t.Fatalf("the Rootwell page has %d roads: two for a renewal, two for the key and two for each of four websites", len(roads))
	}
	for _, road := range roads {
		road, _, _ = strings.Cut(road, "</i>")
		drawing, ok := between(road, `<svg class="rw-arrow" aria-hidden="true"><line x2="100%" y1="8" y2="8"/><svg x="100%" y="8" overflow="visible" aria-hidden="true"><path d="`, `"/></svg></svg>`)
		if !ok || !strings.HasPrefix(drawing, "M-9 0H-1") {
			t.Errorf("a road's arrow is not drawn with its line, at one height: %s", road)
		}
	}
	if sheet := stylesheet(t); strings.Contains(sheet, ".rw-road::before") {
		t.Error("the stylesheet draws a road beside its drawing")
	}
}

// The code on the phone and the one that is typed are the same wheels of
// digits, turned by the same steps. In the first preview the boxes had a
// height of one line, and a turn is a share of the height: they stopped
// between two digits, on another code than the phone's. Typed, the boxes stand
// still and the phone turns on by itself, ten seconds later.
func TestTheCodeThatIsTypedIsTheOneOnThePhone(t *testing.T) {
	main, _ := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	phone, ok := between(main, `<strong class="rw-digits" aria-hidden="true">`, "</strong>")
	boxes, ok2 := between(main, `<p class="rw-digits rw-boxes" aria-hidden="true">`, "</p>")
	if !ok || !ok2 || phone != boxes {
		t.Fatal("the phone and the boxes do not carry the same digits")
	}
	wheels := regexp.MustCompile(`<b><i>([0-9\n]+)</i></b>`).FindAllStringSubmatch(phone, -1)
	if len(wheels) != 6 {
		t.Fatalf("a code has %d digits, not six", len(wheels))
	}
	codes := make([]string, 16)
	for _, w := range wheels {
		digits := strings.Split(w[1], "\n")
		if len(digits) != 16 {
			t.Fatalf("a wheel has %d digits: eight codes, and the same eight again for the phone to turn on to", len(digits))
		}
		for i, d := range digits {
			codes[i] += d
		}
	}
	for i := range 8 {
		if codes[i] != codes[i+8] {
			t.Errorf("the wheel's second turn has %s where its first has %s", codes[i+8], codes[i])
		}
		if codes[i] == codes[i+1] {
			t.Errorf("the code %s does not change", codes[i])
		}
	}
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	for _, want := range []string{
		"@keyframes rw-code {\n  to { transform: translateY(-50%); }\n}",
		"@keyframes rw-on {\n  to { translate: 0 -50%; }\n}",
		"  .rw-digits i { animation: rw-code 80s steps(8) infinite; }",
		"  .rw-tick::before { animation: rw-tick 10s linear infinite; }",
		`  .rw-take:has(input[value="out"]:checked) .rw-awake .rw-digits i { animation: rw-code 80s steps(8) infinite paused, rw-on 80s steps(8) infinite; }`,
		`  .rw-take:has(input[value="out"]:checked) .rw-tick::after { animation: rw-tick 10s linear infinite; }`,
	} {
		if !strings.Contains(sheet, want) {
			t.Errorf("eight codes no longer take eighty seconds, on the phone and typed alike: no %q", want)
		}
	}
	for _, rule := range []string{".rw-digits i", ".rw-boxes i"} {
		if strings.Contains(cssRule(t, sheet, rule), "height: ") && regexp.MustCompile(`(^|[^-])height: `).MatchString(cssRule(t, sheet, rule)) {
			t.Errorf("%s has a height of its own, and a turn is a share of it: the digits stop between two", rule)
		}
	}
}

// Everything that moves on the page moves only for a reader who has not asked
// for less motion, and never on paper; what fades when it is pressed is there
// at once for one who has.
func TestRootwellsPageStandsStillWhenAsked(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	moving := ""
	for _, b := range regexp.MustCompile(`(?s)@media screen and (?:\(min-width: [0-9]+rem\) and )?\(prefers-reduced-motion: no-preference\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		moving += b[1]
	}
	runs := regexp.MustCompile(`animation(?:-name)?: (rw-[a-z-]+)`)
	all := runs.FindAllStringSubmatch(sheet, -1)
	if len(all) < 12 {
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
	i := strings.Index(sheet, ".rw-sprite {")
	if i < 0 {
		t.Fatal("the stylesheet has no part for Rootwell's page")
	}
	fades := 0
	for _, r := range regexp.MustCompile(`(?m)^((?:[^{}@\n]+,\n)*[^{}@\n ][^{}@\n]*) \{[^}]*\btransition: `).FindAllStringSubmatch(sheet[i:], -1) {
		for _, one := range strings.Split(r[1], ",\n") {
			if !strings.Contains(one, "rw-") {
				continue
			}
			fades++
			if !strings.Contains(still, "  "+one+",\n") && !strings.Contains(still, "  "+one+" { transition: none; }") {
				t.Errorf("%s still fades for a reader who asked for less motion", one)
			}
		}
	}
	if fades < 9 {
		t.Errorf("found %d things that fade on Rootwell's page, and there are more: the check reads too little", fades)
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
		days       = "internal/alerts/due.go"
		letters    = "internal/alerts/service.go"

		// Rootwell's own pages, which the window shows.
		certificates = "web/workbench/certificates.html"
		sheet        = "web/workbench/certificates.js"
		check        = "cmd/rootwelld/auth/website-check.html"
		answer       = "cmd/rootwelld/auth/website-check.js"
		watched      = "cmd/rootwelld/auth/watched.html"
		watchedList  = "cmd/rootwelld/auth/watched.js"
		inspect      = "web/workbench/inspect.html"
		inspected    = "web/workbench/inspect.js"
		convert      = "web/workbench/convert.html"
		converted    = "web/workbench/convert.js"
		request      = "web/workbench/request.html"
		requested    = "web/workbench/request.js"
		alerts       = "web/workbench/alerts.html"
		alerted      = "web/workbench/alerts.js"
		account      = "cmd/rootwelld/auth/account.html"
		signIn       = "cmd/rootwelld/auth/auth.js"
		installation = "cmd/rootwelld/auth/installation.html"
	)
	files := map[string]string{}
	for _, name := range []string{readme, status, invariants} {
		files[name] = prose(name)
	}
	for _, name := range []string{
		findings, letters, days, "web/workbench/ui.js", "web/workbench/fresh.js", certificates, sheet, check, answer, watched, watchedList, inspect, inspected,
		convert, converted, request, requested, alerts, alerted, account, signIn, installation,
	} {
		files[name] = flat(raw(name))
	}

	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	// A break in the page is a space to a reader.
	text := pageText(strings.NewReplacer("<br>", " ", "</small>", " ", "</strong>", " ", "</h3>", " ", "</p>", " ", "</span>", " ", "<wbr>", "").Replace(main))

	for _, c := range []struct{ page, where, quote string }{
		// The opening.
		{"Rootwell is a self-hosted place for TLS certificates and their private keys.", readme, "Rootwell is a self-hosted place for TLS certificates and their private keys."},
		{"It keeps them encrypted, and checks what a website really serves.", readme, "It keeps them encrypted, will renew them without anyone signing in, and checks what a website really serves."},

		// The window: Certificates, and one of them opened.
		{"The certificates you keep here, with their keys. Rootwell tells you before one ends.", certificates, "The certificates you keep here, with their keys. Rootwell tells you before one ends."},
		{"Add certificate", certificates, "</svg>Add certificate</button>"},
		{"Needs your attention", certificates, ">Needs your attention</h3>"},
		{"vpn.example.com has ended Expired yesterday. Renew it, or delete it if nothing uses it.", sheet, `kind === "bad" ? " Renew it, or delete it if nothing uses it." : " Renew it before it ends."`},
		{"shop.example.com ends soon 12 days left. Renew it before it ends.", sheet, `(kind === "bad" ? " has ended" : " ends soon")`},
		{"Expiring soon", sheet, `statTile("soon", "Expiring soon", counts.soon, "alert")`},
		{"Certificate Used on Expires Private key", sheet, `["Certificate", "Used on", "Expires", "Private key", ""]`},
		{"Issued by Example Trust · Example CA 2", sheet, `issuerOrganization + " \u00b7 " + issuerCertificate`},
		{"Works for", certificates, `<span class="label">Works for</span>`},
		{"Drop a certificate or PFX", certificates, "Drop a certificate or PFX"},
		{"or click to choose · add the key file with the certificate", certificates, "or click to choose · add the key file with the certificate"},

		// Website check, in the words it answers with.
		{"See what a website or internal server really sends to visitors. A check keeps nothing.", check, "See what a website or internal server really sends to visitors. A check keeps nothing."},
		{"Your sites", check, ">Your sites<"},
		{"The chain visitors get", answer, `"The chain visitors get"`},
		{"Missing · The server does not send it", answer, `["Missing", "The server does not send it"]`},
		{"Root · Built into devices", answer, `facts.push("Built into devices")`},
		{"The certificate covers this name, the chain is complete and every date is valid.", answer, "The certificate covers this name, the chain is complete and every date is valid."},
		{"Rootwell does not check whether the certificate authority has revoked a certificate.", answer, "Rootwell does not check whether the certificate authority has revoked a certificate."},
		{"Everything is in order", answer, `"Everything is in order"`},
		{"shop.example.com sends a complete, valid certificate.", answer, "`${siteName(report)} sends a complete, valid certificate.`"},
		{`"Example CA 2" is missing from the chain`, findings, `issuer+" is missing from the chain"`},
		{"any browsers and apps cannot reach a trusted root.", findings, "so many browsers and apps cannot reach a trusted root."},
		{`dd it after "mail.example.com" in the server's certificate file; the provider's bundle (often called fullchain or ca-bundle) contains it.`, findings, `add it after "+name(last)+" in the server's certificate file; the provider's bundle (often called fullchain or ca-bundle) contains it.`},
		{`"vpn.example.com" has expired`, findings, `name(c)+" has expired"`},
		{"Browsers refuse the website.", findings, "Browsers refuse the website."},
		{"Install a current certificate.", findings, "Install a current certificate."},
		{"The certificate does not cover wiki.example.com", findings, `"The certificate does not cover "+hostname`},
		{"The server sent a certificate for other names. It covers old.example.com.", findings, `"The server sent a certificate for other names. "+covered`},
		{"Install a certificate that includes wiki.example.com.", findings, `"Install a certificate that includes "+hostname`},

		// Watched sites.
		{"Rootwell checks these websites every six hours, and writes to you when one sends another certificate or has a problem.", watched, "Rootwell checks these websites every six hours, and writes to you when one sends another certificate or has a problem."},
		{"its certificate lasts until 9 January", watchedList, `"its certificate lasts until " + dateOf(site.not_after)`},
		{"Stop watching", watchedList, `"Stop watching"`},
		{"Names in the certificates you keep that Rootwell does not watch yet. Watch one with a press.", watched, "Names in the certificates you keep that Rootwell does not watch yet. Watch one with a press."},

		// Inspect.
		{"See what is inside a certificate file. It never leaves this browser.", inspect, "See what is inside a certificate file. It never leaves this browser."},
		{"The public half of the key, carried in every copy of this certificate and safe to share.", inspected, "The public half of the key, carried in every copy of this certificate and safe to share."},
		{"Pin (SHA-256, base64)", inspected, "Pin (SHA-256, base64)"},
		{"Choose another file", inspect, "Choose another file"},

		// Convert.
		{"Turn a certificate, key or PFX into the format your server needs. Files, keys and passwords stay in this browser.", convert, "Turn a certificate, key or PFX into the format your server needs. Files, keys and passwords stay in this browser; Rootwell keeps nothing from this page."},
		{"Drop a certificate, key or PFX", convert, "Drop a certificate, key or PFX"},
		{"or click to choose · drop a certificate and its key together to make a PFX", convert, "or click to choose · drop a certificate and its key together to make a PFX"},
		{"Certificate, 1 intermediate and the private key", converted, `c.intermediates.length === 1 ? "1 intermediate"`},
		{"PEM files nginx, Apache, most Linux servers", converted, `title: "PEM files", hint: "nginx, Apache, most Linux servers"`},
		{"Certificate only .crt · Windows, browsers", converted, `title: "Certificate only", hint: ".crt · Windows, browsers"`},
		{"DER .cer · Java, older systems", converted, `title: "DER", hint: ".cer · Java, older systems"`},
		{"New PFX Same contents, new password", converted, `"Same contents, new password"`},
		{"Save as", convert, ">Save as</span>"},
		{"What Convert makes", convert, "What Convert makes"},
		{"PFX for Windows and IIS", convert, "PFX for Windows and IIS"},
		{"PEM files for nginx and Apache", convert, "PEM files for nginx and Apache"},
		{"DER for Java and older systems", convert, "DER for Java and older systems"},
		{"A key with a new password", convert, "A key with a new password"},
		{"A certificate or a key as one binary file.", convert, "A certificate or a key as one binary file."},
		{"Lock a key with a password you choose, or open a locked one.", convert, "Lock a key with a password you choose, or open a locked one."},

		// Request.
		{"Rootwell makes the private key and keeps it; the provider never sees it.", request, "Rootwell makes the private key and keeps it; the provider never sees it."},
		{"The website names it is for; press Enter after each", request, "The website names it is for; press Enter after each"},
		{"ECDSA P-256 Recommended · kept in Rootwell", request, "Recommended · kept in Rootwell"},
		{"RSA 2048 For older systems · kept in Rootwell", request, "For older systems · kept in Rootwell"},
		{"My own key Used here, not kept in Rootwell", request, "Used here, not kept in Rootwell"},
		{"Request ready for shop.example.com", requested, `"Request ready for " + covered[0]`},
		{"Download the request", requested, `step("Download the request"`},
		{"Give it to your certificate provider They send the certificate back.", requested, `step("Give it to your certificate provider", "They send the certificate back.")`},
		{"Rootwell puts it with the key it keeps. The request waits there until then.", requested, "Rootwell puts it with the key it keeps. The request waits there until then."},
		{"Add your key with it.", requested, "Add your key with it."},

		// Alerts.
		{"Rootwell writes to you 30, 14 and 7 days before a certificate ends, and on the day it ends.", alerts, "Rootwell writes to you 30, 14 and 7 days before a certificate ends, and on the day it ends."},
		{"Rootwell: shop.example.com ends in 14 days", letters, `subject := "Rootwell: " + plain(due[0].Certificate.Name) + " " + what(due[0])`},
		{"ends in 14 days", letters, `return fmt.Sprintf("ends in %d days", a.DaysLeft)`},
		{"14 days", days, "var Steps = []int{30, 14, 7, 0}"},
		{"Saved. Leave empty to keep it.", alerted, "Saved. Leave empty to keep it."},
		{"A number, or @channel", alerts, "A number, or @channel"},
		{"Sent lately", alerts, "Sent lately"},
		{"Send a test", alerts, "Send a test"},

		// Account.
		{"You sign in with your password and a code from your phone.", account, "You sign in with your password and a code from your phone."},
		{"Asked at every sign-in.", account, "Asked at every sign-in."},
		{"Asked at sign-in, unless a passkey stands in.", signIn, "Asked at sign-in, unless a passkey stands in."},
		{"Signs you in with a fingerprint, face or PIN.", signIn, "Signs you in with a fingerprint, face or PIN."},
		{"Each signs you in once without the phone.", signIn, "Each signs you in once without the phone."},
		{"All set", signIn, `"All set"`},
		{"8 recovery codes left", signIn, `n + " recovery codes left"`},
		{"A change here needs a code from your phone, or a passkey, from the last ten minutes.", account, "A change here needs a code from your phone, or a passkey, from the last ten minutes."},
		{"A new phone, or a new authenticator app: add Rootwell to it here. The old phone's codes stop working.", account, "A new phone, or a new authenticator app: add Rootwell to it here. The old phone's codes stop working."},
		{"A passkey signs you in with this device's fingerprint, face or PIN, in place of the phone code.", account, "A passkey signs you in with this device's fingerprint, face or PIN, in place of the phone code."},

		// Installation.
		{"How browsers reach this Rootwell, and its backups.", installation, "How browsers reach this Rootwell, and its backups."},
		{"Rootwell answers over HTTPS on these names, on port 4180:", installation, "Rootwell answers over HTTPS on these names, on port 4180:"},
		{"Browsers trust it through Rootwell's own certificate authority, or through a certificate of your own.", installation, "Browsers trust it through Rootwell's own certificate authority"},
		{"Open Rootwell at a name of yours, with a certificate your browsers trust already. At localhost it keeps its own, so a wrong choice shuts nobody out.", installation, "Open Rootwell at a name of yours, with a certificate your browsers trust already."},
		{"A backup holds every certificate, key, account and passkey, sealed. It opens only with the instance key, which it never holds", installation, "A backup holds every certificate, key, account and passkey, sealed. It opens only with the instance key, which it never holds"},
		{"rootwelld restore puts a backup back into an empty data directory.", installation, "puts a backup back into an empty data directory."},
		{"rootwelld key-rotate moves Rootwell to a new instance key.", installation, "moves Rootwell to a new instance key"},

		// Renewal, and the key.
		{"The new key is made in Rootwell, and only a request goes out.", request, "Rootwell makes the private key and keeps it; the provider never sees it."},
		{"Waiting for a certificate", certificates, ">Waiting for a certificate</h3>"},
		{"It found its key", status, "the certificate that comes back finds its key and takes the old one's place"},
		{"Your provider never gets one", request, "the provider never sees it"},
		{"Rootwell gives it out only for a code from your phone, or a passkey, and locks it with a password.", status, "needs a code from the phone, or a passkey, in the last ten minutes"},
		{"Locked with a password of yours", status, "download the key locked with a password"},
		{"ready for nginx and Apache, or for Windows and IIS.", status, "for nginx and Apache"},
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
		{"A P7B", status, "P7B bundles"},

		// The release, and what it does not do.
		{"A workflow builds them in public and cannot sign; the maintainer builds them again and signs only if every byte matches.", status, "a workflow builds from the signed tag and cannot sign; the maintainer rebuilds, compares and signs"},
		{"Renew by itself.", status, "Renewal through ACME and delivery to servers come after the first one."},
		{"Rootwell makes the request and keeps its new key, and the certificate that comes back takes the old one's place.", status, "the certificate that comes back finds its key and takes the old one's place"},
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

	// The window's menu is Rootwell's own: its pages, in its order.
	menu := func(s, item string) []string {
		var names []string
		for _, m := range regexp.MustCompile(item).FindAllStringSubmatch(s, -1) {
			names = append(names, m[1])
		}
		return names
	}
	theirs, _ := between(raw(certificates), `<div class="rail-pages">`, `<div class="rail-foot">`)
	ours, _ := between(main, `<fieldset class="rw-menu">`, "</fieldset>")
	want, got := menu(theirs, `</svg>([^<]+)</a>`), menu(ours, `</svg>([^<]+)</label>`)
	if len(want) != 9 || !slices.Equal(got, want) {
		t.Errorf("the window's menu is %q, and Rootwell's is %q", got, want)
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
