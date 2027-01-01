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

// The first thing Mohur's page says is that Mohur is not released, and it
// names no date and offers nothing to download. On the day Mohur is released
// this test changes with the page, in the same change.
func TestTheMohurPageSaysItIsNotReleased(t *testing.T) {
	main, ok := between(pageBody(t, "/mohur"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Mohur page has no main")
	}
	status := `<p class="bt-status"><span class="badge bt-badge">Not released yet</span></p>`
	at := strings.Index(main, status)
	if at < 0 {
		t.Fatal("the Mohur page does not say that Mohur is not released")
	}
	if h1 := strings.Index(main, "<h1>"); h1 < at {
		t.Error("the Mohur page says something before it says that Mohur is not released")
	}
	if !strings.Contains(main, `<span class="team-card-tag">Not released yet</span>`) {
		t.Error("the Mohur page's release card does not say Mohur is not released")
	}
	// Nor does the clock on the desktop it draws. A key is written in groups of
	// four, and one of those may look like a year.
	words := regexp.MustCompile(`\b[0-9a-f]{4}(?: [0-9a-f]{4}){3,}\b`).ReplaceAllString(pageText(main), "")
	if regexp.MustCompile(`\b20[0-9]{2}\b`).MatchString(words) {
		t.Error("the Mohur page names a year, and no date is set")
	}
	// The source is public, and is the only thing of Mohur's to go to.
	if n := strings.Count(main, "github.com/denyfirst/mohur"); n != 1 || !strings.Contains(main, `href="https://github.com/denyfirst/mohur">Read the source</a>`) {
		t.Errorf("the Mohur page links Mohur's repository %d times, not its source once", n)
	}
	for _, offer := range []string{"/releases", "install.sh", ".msix", "apps.microsoft.com", "docker ", "v0.", "Download"} {
		if strings.Contains(main, offer) {
			t.Errorf("the Mohur page offers %q before there is a release", offer)
		}
	}
}

// The page tells a search engine what Mohur is with what it shows a reader,
// and names no version, price or download until there is one.
func TestTheMohurPageSaysWhatItIsAndNoMore(t *testing.T) {
	body := pageBody(t, "/mohur")
	if n := strings.Count(body, `itemtype="https://schema.org/SoftwareApplication"`); n != 1 {
		t.Fatalf("the Mohur page says %d times that it describes a program, not once", n)
	}
	app, ok := between(body, `<div itemscope itemtype="https://schema.org/SoftwareApplication">`, `<fieldset class="mh-scene">`)
	if !ok {
		t.Fatal("the Mohur page's description of Mohur is not where the page introduces it")
	}
	for _, want := range []string{
		`<meta itemprop="name" content="Mohur">`,
		`<link itemprop="url" href="` + SiteURL + `/mohur">`,
		`<meta itemprop="applicationCategory" content="CommunicationApplication">`,
		`<meta itemprop="operatingSystem" content="Windows">`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p class="rw-what" itemprop="description">Mohur is a Windows app for messages and files between organizations that each run their own server.`,
	} {
		if !strings.Contains(app, want) {
			t.Errorf("the Mohur page does not tell a search engine %s", want)
		}
	}
	if !strings.Contains(body, "<div><dt>The app</dt><dd>Windows 10 and 11</dd></div>") {
		t.Error("the release card no longer says Mohur's app is for Windows, which the page tells a search engine")
	}
	for _, never := range []string{"softwareVersion", "offers", "price", "downloadUrl", "installUrl", "license"} {
		if strings.Contains(body, `itemprop="`+never+`"`) {
			t.Errorf("the Mohur page names a %s, and Mohur is not released", never)
		}
	}
}

// The people of Mohur's window, by the name its controls are called by.
var mohursPeople = []string{"elena", "tomas", "sofia", "ben"}

// What can be pressed on Mohur's page is radio buttons, nine checkboxes and
// the stylesheet, as on the others. Each has words of its own and lies over
// them, each group opens on one choice, and what a press opens is shown by
// that press alone. Nothing is asked, sent or scripted.
func TestMohursPageIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/mohur"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Mohur page has no main")
	}
	groups := map[string]choice{
		"mh-hero": {2, "ready"}, "mh-state": {5, "open"}, "mh-who": {4, "elena"}, "mh-sheet": {4, "close"},
		"mh-way": {2, "mohur"}, "mh-eyes": {4, "server"}, "mh-by": {3, "partner"}, "mh-join": {3, "ask"}, "mh-ch": {4, "key"},
	}
	for _, who := range mohursPeople {
		groups["mh-do-"+who] = choice{7, "none"}
		groups["mh-reason-"+who] = choice{4, "spam"}
	}
	ids := pressed(t, main, "mh(?:-do|-reason)?", groups)
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	hidden := func(rule string) {
		t.Helper()
		if !strings.Contains(sheet, "  "+rule+",\n") && !strings.Contains(sheet, "  "+rule+" { display: none; }") {
			t.Errorf("the stylesheet does not hide what was not pressed: no %q", rule)
		}
	}
	once := func(class string) {
		t.Helper()
		if n := len(regexp.MustCompile(`class="(?:[a-z0-9 -]* )?`+class+`(?: [a-z0-9 -]*)?"`).FindAllString(main, -1)); n != 1 {
			t.Errorf("the page carries %s %d times, not once", class, n)
		}
	}

	// The tabs: one picture each, and the others hidden while it is chosen.
	for group, in := range map[string]string{"way": ".mh-way", "eyes": ".mh-seen-by", "ch": ".mh-change"} {
		for id := range ids {
			if value, ok := strings.CutPrefix(id, "mh-"+group+"-"); ok {
				once("mh-" + group + "-is-" + value)
				hidden(in + `:not(:has([value="` + value + `"]:checked)) .mh-` + group + `-is-` + value)
			}
		}
	}
	// Who joins changes the words and the picture of each of the three steps.
	for _, who := range []string{"partner", "person", "computer"} {
		hidden(`.mh-join:not(:has([value="` + who + `"]:checked)) .mh-by-` + who)
		if n := strings.Count(main, `class="mh-by mh-by-`+who+`"`); n != 3 {
			t.Errorf("%s has %d pictures of how it joins, and there are three steps", who, n)
		}
	}
	// The window: each person has a conversation that is shown for them alone,
	// takes one message, and can be reported and blocked.
	for _, who := range mohursPeople {
		once("mh-with-" + who)
		hidden(`.mh-app:not(:has(#mh-who-` + who + `:checked)) .mh-with-` + who)
		if !ids["mh-sent-"+who] {
			t.Errorf("nothing can be sent to %s", who)
		}
		hidden(`.mh-app:not(:has(#mh-sent-` + who + `:checked)) .mh-next-` + who)
		hidden(`.mh-app:has(#mh-sent-` + who + `:checked) .mh-last-` + who)
		once("mh-sheet-report-" + who)
		hidden(`.mh-app:not(:has(#mh-do-` + who + `-report:checked)) .mh-sheet-report-` + who)
		hidden(`.mh-app:not(:has(#mh-do-` + who + `-reported:checked)) .mh-told-` + who)
		// What opens can be left again.
		report, _ := between(main, `<div class="mh-sheet mh-sheet-report-`+who+`">`, "</footer>")
		if !strings.Contains(report, `id="mh-do-`+who+`-cancel" value="cancel" aria-label="Cancel"`) {
			t.Errorf("the report about %s cannot be left", who)
		}
		blocked, _ := between(main, `<div class="mh-blocked mh-blocked-`+who+`">`, "</div>")
		if !strings.Contains(blocked, `id="mh-do-`+who+`-unblock" value="unblock"`) {
			t.Errorf("%s cannot be unblocked", who)
		}
	}
	for _, rule := range []string{
		`.mh-conv:not(:has([value="more"]:checked)) :is(.mh-menu, .mh-menu-off)`,
		`.mh-conv:not(:has([value="blocked"]:checked)) .mh-blocked`,
		`.mh-conv:has([value="blocked"]:checked) .mh-foot`,
		`.mh-app:not(:has(:is(#mh-sheet-devices, #mh-sheet-code, #mh-sheet-nocode, [value="report"]):checked)) .mh-sheets`,
		`.mh-dev-2:not(:has(input:checked)) .mh-gone`,
		`.mh-side:not(:has(#mh-fresh:checked)) .mh-toast-list`,
	} {
		hidden(rule)
	}
	for _, id := range []string{"mh-dev", "mh-fresh", "mh-save-plan", "mh-save-draft", "mh-save-offer"} {
		if !ids[id] {
			t.Errorf("the page has no %s", id)
		}
	}
	// Nothing has arrived before it is sent, and nobody has joined before they
	// are let in; a window that is closed is opened again from the taskbar.
	for _, want := range []string{
		`.mh-scene:has([value="ready"]:checked) :is(.mh-next, .mh-after),`,
		`.mh-join:has([value="ask"]:checked) .mh-then,`,
		`.mh-join:not(:has([value="out"]:checked)) .mh-given { visibility: hidden; }`,
		`.mh-desk:has(:is([value="down"], [value="shut"]):checked) .mh-big { visibility: hidden; }`,
	} {
		if !strings.Contains(sheet, "  "+want) {
			t.Errorf("the page shows something before it happens: no %q", want)
		}
	}
	if bar, _ := between(main, `<div class="mh-bar">`, "</div>"); !strings.Contains(bar, `id="mh-state-open" value="open" aria-label="Open Mohur"`) {
		t.Error("the window of Mohur cannot be opened again once it is closed")
	}
}

// Mohur's part of the stylesheet is for Mohur's page alone: it borrows what
// the other products' pages are drawn with, so a rule that names neither Mohur
// nor a class of its own would change theirs too.
func TestMohursRulesReachNoOtherPage(t *testing.T) {
	part, ok := between(stylesheet(t), "/* ── Mohur's page", "/* ── denyfirst's front page")
	if !ok {
		t.Fatal("the stylesheet has no part for Mohur's page")
	}
	_, part, _ = strings.Cut(part, "*/")
	rules := 0
	for _, m := range regexp.MustCompile(`([^{};]+)\{`).FindAllStringSubmatch(comments.ReplaceAllString(part, ""), -1) {
		for _, one := range strings.Split(strings.TrimSpace(m[1]), ",\n") {
			one = strings.TrimSpace(one)
			if strings.HasPrefix(one, "@") || regexp.MustCompile(`^(?:from|to|[\d.]+%)(?:, *[\d.]+%)*$`).MatchString(one) {
				continue
			}
			rules++
			if !regexp.MustCompile(`[.#"]mh-|"mohur"\]`).MatchString(one) {
				t.Errorf("%s reaches every page that has it, not Mohur's alone", one)
			}
		}
	}
	if rules < 300 {
		t.Errorf("Mohur's part of the stylesheet has %d rules; the check reads too little", rules)
	}
	// And no other page carries a class of Mohur's.
	for path := range pages {
		if path != "/mohur" && regexp.MustCompile(`(?:class|id|name)="(?:[^"]* )?mh-`).MatchString(pageBody(t, path)) {
			t.Errorf("%s is drawn with something of Mohur's page", path)
		}
	}
}

// What Mohur's page says about Mohur is said in Mohur's own files first: each
// test a row is held by in its source, the words of the window in the app, and
// the rest in its README, its documents and its privacy page. The repository
// is public, and CI reads its main branch beside this one.
func TestTheMohurPagesFactsAboutMohurHold(t *testing.T) {
	root := os.Getenv("MOHUR_CHECKOUT")
	if root == "" {
		t.Skip("MOHUR_CHECKOUT names no checkout of denyfirst/mohur")
	}
	raw := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("the Mohur page relies on %s in Mohur's repository: %v", name, err)
		}
		return string(body)
	}
	const (
		readmeAt  = "README.md"
		designAt  = "docs/ARCHITECTURE.md"
		installAt = "docs/INSTALL.md"
		statusAt  = "docs/STATUS.md"
		privacyAt = "docs/policies/privacy.md"
		windowAt  = "client/src/renderer/index.html"
		wordsAt   = "client/src/renderer/app.mjs"
		engineAt  = "client/src/core/engine.mjs"
		adminAt   = "web/index.html"
		inviteAt  = "internal/store/people.go"
		limitAt   = "internal/proto/types.go"
		packageAt = "packaging/windows/electron-builder.yml"
	)
	files := map[string]string{}
	for _, name := range []string{readmeAt, designAt, installAt, statusAt, privacyAt, wordsAt, engineAt, inviteAt, limitAt, packageAt} {
		files[name] = strings.NewReplacer("*", "", "`", "", "’", "'").Replace(flat(raw(name)))
	}
	// Of a page, what it says and not how it is marked up.
	for _, name := range []string{windowAt, adminAt} {
		files[name] = pageText(raw(name))
	}
	main, ok := between(pageBody(t, "/mohur"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Mohur page has no main")
	}

	// It is not released there either. The day it is in the Store, the page
	// says so.
	if !strings.Contains(files[statusAt], "## Not yet") || !strings.Contains(files[statusAt], "A Microsoft Store listing.") {
		t.Error("Mohur's docs/STATUS.md no longer says that a listing in the Microsoft Store is still to come, and the page rests on it")
	}
	// Its icon is Mohur's own.
	if asset(t, "assets/mohur-icon.svg") != raw("client/assets/mohur.svg") {
		t.Error("the icon here is not the one Mohur's window has")
	}

	// Each row names at least one test, which is in Mohur's source: of the app
	// by what it is called, of the server by the name of its function.
	rows, ok := between(main, `<ol class="rules rw-promises kb-why">`, "</ol>")
	if !ok {
		t.Fatal("the Mohur page does not say why Mohur")
	}
	items := strings.Split(rows, `<span class="rule-no" aria-hidden="true">`)[1:]
	if len(items) != 6 || !strings.Contains(main, `<h2 class="band-title">Six differences.</h2>`) {
		t.Fatalf("the Mohur page has %d rows, and its heading says six", len(items))
	}
	var source strings.Builder
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !d.IsDir() && (strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, ".test.mjs")) {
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
	for i, item := range items {
		item = strings.ReplaceAll(item, "<wbr>", "")
		named := regexp.MustCompile(`<q class="mh-test">([^<]+)</q>`).FindAllStringSubmatch(item, -1)
		if len(named) == 0 {
			t.Errorf("row %d of the Mohur page names no test that holds it", i+1)
		}
		for _, m := range named {
			test := "test('" + html.UnescapeString(m[1]) + "',"
			if strings.HasPrefix(m[1], "Test") {
				test = "func " + m[1] + "(t *testing.T)"
			}
			if !strings.Contains(source.String(), test) {
				t.Errorf("the Mohur page says %q holds a row, and Mohur's source has no such test", m[1])
			}
		}
	}

	// The rest of what the page says, each where Mohur says it. An empty quote
	// is a sentence Mohur writes as the page does.
	text := pageText(strings.NewReplacer("<br>", " ", "</small>", " ", "</strong>", " ", "</b>", " ", "</h3>", " ", "</h4>", " ", "</p>", " ", "</span>", " ", "</dt>", " ", "</label>", " ", "<wbr>", "").Replace(main))
	for _, c := range []struct{ page, quote, file string }{
		// The opening.
		{"between organizations that each run their own server", "Mohur lets two organizations that each run their own server talk privately.", readmeAt},
		{"They are sealed on the writer's computer and opened on the reader's.", "Messages and files are encrypted on the sender's computer with the libsignal library, unchanged, and opened only on the recipient's.", privacyAt},
		{"has no key to it", "No server holds message text, file contents, file names or the keys to them.", privacyAt},

		// The window, in the app's own words.
		{"Search people", "placeholder=\"Search people\"", "raw " + windowAt},
		{"The list is up to date.", "", wordsAt},
		{"can read these messages; no server can.", "", wordsAt},
		{"added a device. It was confirmed by", "added a device", designAt},
		{"Enter sends · Shift+Enter starts a new line", "", windowAt},
		{"They are not told, and nothing they send is kept.", "", wordsAt},
		{"Report to your admin…", "", windowAt},
		{"Your admin sees your name, who you reported, the reason and your note. Your messages stay encrypted between you two and are not sent.", "", windowAt},
		{"Harassment or abuse", "", windowAt},
		{"Report sent to your admin.", "", wordsAt},
		{"Your messages reach each of these. A computer you add starts empty: earlier conversations stay where they are.", "", windowAt},
		{"Joined with an invite", "", wordsAt},
		{"Added from", "", wordsAt},
		{"On the new computer, open Mohur and choose I use Mohur on another computer", "", windowAt},
		{"Enter this code there. It works once.", "", windowAt},
		{"Waiting for the new computer. The code works for ten minutes.", "", wordsAt},

		// The way.
		{"With Mohur there is no third one.", "no central service is involved", readmeAt},
		{"each knows only its own people and those they may write to.", "A partner never hears of someone it was not shown.", designAt},

		// The seal.
		{"The words, the file and its name are closed to it, and it holds no key.", "No server holds message text, file contents, file names or the keys to them.", privacyAt},
		{"It checks that nothing was changed on the way, and only then", "The recipient's app checks the hash and the GCM tag before it offers to save.", designAt},
		{"No page shows a message, because the server has none that it could show.", "Messages are never read or written in a browser", designAt},
		{"A test sends both through two real servers, then searches all three for them.", "The app's end-to-end test runs two real servers, then searches their databases, stored files and logs for the message text, a file's name and its bytes", privacyAt},
		{"Mohur uses libsignal, unchanged, and adds no cryptography of its own.", "Mohur adds no cryptography of its own.", designAt},
		{"X25519 and Kyber-1024 together, and renewed as you write.", "PQXDH for the first message (X25519 with Kyber-1024, which NIST made ML-KEM-1024 with small changes) and the Double Ratchet with its post-quantum extension after", designAt},
		{"Files, each with its own key Up to 100 MB.", "The app encrypts each file with a fresh random 256-bit key, AES-256-GCM, a single pass, up to 100 MB.", designAt},
		{"What could run a program says so", "This can run a program or change your computer.", wordsAt},
		{"is saved marked for Windows to ask first.", "Every file saved is marked as coming from the internet, with a Zone.Identifier stream, so SmartScreen asks before running it", designAt},
		{"A server lets go of a message once it is collected, and of whatever waits after 30 days.", "A server keeps an encrypted message until the recipient's app collects it, and at most 30 days.", privacyAt},

		// Joining.
		{"no codes to read out on the phone", "No codes to read aloud.", readmeAt},
		{"Connect a partner", "", adminAt},
		{"Invite someone", "", adminAt},
		{"Works once, within 72 hours.", "const InviteLifetime = 72 * time.Hour", "raw " + inviteAt},
		{"It works once, for ten minutes.", "The code works once, for ten minutes, and is stored only as a hash.", designAt},
		{"Verified by its domain record and certificate.", "", windowAt},
		{"Join your organization", "", windowAt},
		{"Add it only if the new computer shows this same number.", "", windowAt},
		{"They press Accept", "they press Accept", readmeAt},
		{"It proves your domain, and tells partners where your server is.", "It proves the domain and tells partners where the server is.", readmeAt},
		{"Nobody can write to a partner until the admins of both sides let them.", "No one here can write with a partner until you choose who; they choose for their side.", adminAt},
		{"so its own server cannot quietly swap one.", "", designAt},
		{"Each computer makes its own, and they never leave it.", "Keys are made on their computer and never leave it.", readmeAt},
		{"A person can have five.", "MaxDevices = 5", limitAt},

		// Changes.
		{"New key not confirmed", "", wordsAt},
		{"key is not confirmed yet. Your message waits until it is.", "", engineAt},
		{"Messages wait until an admin has looked and accepted the new key.", "A partner's key change pauses the connection, or our request, until an admin accepts the new, again verified, key.", designAt},
		{"Not even an admin can add one unseen.", "A device added to your account shows on your other devices and in the conversations of everyone you write with", privacyAt},
		{"its app deletes its keys and hides the conversations; seven days later it deletes those too.", "it deletes the keys then, hides the rest and deletes that 7 days later", privacyAt},
		{"You can still read this conversation; nothing more can be sent.", "", wordsAt},
		{"Their organization signs that they left.", "those partners receive a note, signed by your organization, with your address, display name and the day you left", privacyAt},
		{"the name is never given to anybody else.", "so that your user name is never given to anyone else", privacyAt},

		// What stays.
		{"We run no server for you, and nothing reports to us.", "denyfirst runs no Mohur server for you.", privacyAt},
		{"nothing reports to us", "It receives nothing from your app or from your organization's server.", privacyAt},
		{"In one encrypted file, whose key Windows guards", "in one encrypted file. Its key is protected by Windows for your Windows account.", privacyAt},
		{"Your organization can have messages deleted after 7 days up to a year", "a year, 180, 90, 30 or 7 days after a message reached your computer", privacyAt},
		{"Told to nobody, the server included", "Neither that person nor any server is told.", privacyAt},
		{"One a day, the newest seven kept", "A copy of its database each day, of which it keeps the newest seven.", privacyAt},
		{"and connects to nothing else.", "the app connects to your organization's server and to nothing else", privacyAt},

		// Why Mohur.
		{"no backup of a server has one.", "Encrypted files waiting to be collected are kept beside the database, not in the copies.", privacyAt},
		{"Mohur's window takes nothing from the network", "its content security policy says connect-src 'none'", privacyAt},
		{"the app runs only the files it was built with.", "every file in there must have the hash that Mohur.exe holds", designAt},
		{"Domain record, certificate and signed document have to name the same key.", "Mohur trusts a partner only when the TXT record, the TLS certificate and the signed document all name the same key.", designAt},
		{"It signs every person and every computer", "The server signs a device certificate with the organization key.", designAt},
		{"the app lists people under their domain, never by name alone.", "The app lists people by domain, never by name", designAt},
		{"messages to it wait up to 30 days", "When the recipient's server cannot be reached, the sender's server keeps the message until it can, and the 30 days count from when the sender's server took it", privacyAt},

		// The release.
		{"The Store will install the app and keep it up to date.", "You install and update Mohur through the Microsoft Store", privacyAt},
		{"The server is one program for your own Linux machine.", "The server: one Go binary with the admin pages, the app API and federation", readmeAt},
		{"The app Windows 10 and 11", "minVersion: 10.0.17763.0", packageAt},
		{"Your own Linux, x86-64 or arm64", "Mohur runs on a Linux server with systemd, such as Ubuntu 24.04, on x86-64 or arm64.", installAt},
		{"Licence AGPL-3.0", "AGPL-3.0-only, as libsignal requires.", readmeAt},
		{"A Linux machine with one port open.", "Port 443 open to the internet for TCP", installAt},
		{"Gets and renews its own certificate", "Mohur gets one from Let's Encrypt for that name and renews it by itself", installAt},
		{"Looks for a newer release when you ask", "The server asks GitHub for the latest release list only when an admin presses Check now, or once a day if an admin turns that on.", privacyAt},
		{"Mohur writes it for you to copy", "the Domain page shows the one DNS record to add", installAt},
		{"Pasted into the app once.", "Each gets a one-time invite and pastes it into the Mohur app.", readmeAt},
		{"No phone number, no e-mail address", "your user name and display name, which your admin gives you", privacyAt},
	} {
		if !strings.Contains(text, c.page) {
			t.Errorf("the Mohur page no longer says %q; hold what replaced it", c.page)
		}
		quote, where := c.quote, files[c.file]
		if quote == "" {
			quote = c.page
		}
		if name, ok := strings.CutPrefix(c.file, "raw "); ok {
			where = raw(name)
		}
		if !strings.Contains(where, quote) {
			t.Errorf("Mohur's %s does not say %q", c.file, quote)
		}
	}

	// The front page's card is the page's own words.
	if _, has := frontCard(t, "Mohur"); has != "Messages and files, sealed" {
		t.Errorf("the front page's card for Mohur says %q; hold what replaced it", has)
	}
}
