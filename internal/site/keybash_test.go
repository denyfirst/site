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

// The first thing Keybash's page says is that Keybash is not released, and it
// names no date and offers nothing to download. On the day Keybash is
// released this test changes with the page, in the same change.
func TestTheKeybashPageSaysItIsNotReleased(t *testing.T) {
	main, ok := between(pageBody(t, "/keybash"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Keybash page has no main")
	}
	status := `<p class="bt-status"><span class="badge bt-badge">Not released yet</span></p>`
	at := strings.Index(main, status)
	if at < 0 {
		t.Fatal("the Keybash page does not say that Keybash is not released")
	}
	if h1 := strings.Index(main, "<h1>"); h1 < at {
		t.Error("the Keybash page says something before it says that Keybash is not released")
	}
	if !strings.Contains(main, `<span class="team-card-tag">Not released yet</span>`) {
		t.Error("the Keybash page's release card does not say Keybash is not released")
	}
	if regexp.MustCompile(`\b20[0-9]{2}\b`).MatchString(html.UnescapeString(main)) {
		t.Error("the Keybash page names a year, and no date is set")
	}
	// The source is public, and is the only thing of Keybash's to go to.
	if n := strings.Count(main, "github.com/denyfirst/keybash"); n != 1 || !strings.Contains(main, `href="https://github.com/denyfirst/keybash">Read the source</a>`) {
		t.Errorf("the Keybash page links Keybash's repository %d times, not its source once", n)
	}
	for _, offer := range []string{"/releases", "ghcr.io", "install.sh", ".deb", "docker ", "v0."} {
		if strings.Contains(main, offer) {
			t.Errorf("the Keybash page offers %q before there is a release", offer)
		}
	}
}

// The page tells a search engine what Keybash is with what it shows a reader,
// and names no version, price or download until there is one.
func TestTheKeybashPageSaysWhatItIsAndNoMore(t *testing.T) {
	body := pageBody(t, "/keybash")
	if n := strings.Count(body, `itemtype="https://schema.org/SoftwareApplication"`); n != 1 {
		t.Fatalf("the Keybash page says %d times that it describes a program, not once", n)
	}
	app, ok := between(body, `<div itemscope itemtype="https://schema.org/SoftwareApplication">`, `<div class="kb-scene">`)
	if !ok {
		t.Fatal("the Keybash page's description of Keybash is not where the page introduces it")
	}
	for _, want := range []string{
		`<meta itemprop="name" content="Keybash">`,
		`<link itemprop="url" href="` + SiteURL + `/keybash">`,
		`<meta itemprop="applicationCategory" content="SecurityApplication">`,
		`<meta itemprop="operatingSystem" content="Linux">`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p class="rw-what" itemprop="description">Keybash opens your Linux and Windows servers in a browser.`,
	} {
		if !strings.Contains(app, want) {
			t.Errorf("the Keybash page does not tell a search engine %s", want)
		}
	}
	if !strings.Contains(body, "<div><dt>Runs on</dt><dd>Your own Linux server</dd></div>") {
		t.Error("the release card no longer says Keybash runs on Linux, which the page tells a search engine")
	}
	for _, never := range []string{"softwareVersion", "offers", "price", "downloadUrl", "installUrl", "license"} {
		if strings.Contains(body, `itemprop="`+never+`"`) {
			t.Errorf("the Keybash page names a %s, and Keybash is not released", never)
		}
	}
}

// What can be pressed on Keybash's page is radio buttons, four checkboxes and
// the stylesheet, as on Borte's and Rootwell's. Each has words of its own and
// lies over them, each group opens on one choice, and what a press opens is
// shown by that press alone. Nothing is asked, sent or scripted.
func TestKeybashsPageIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/keybash"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Keybash page has no main")
	}
	ids := pressed(t, main, "kb", map[string]choice{
		"kb-go": {2, "ssh"}, "kb-page": {7, "servers"}, "kb-open": {8, "none"}, "kb-acc": {3, "deploy"}, "kb-tab": {4, "all"},
		"kb-look": {4, "browser"}, "kb-ask": {3, "ask"}, "kb-with": {2, "passkey"}, "kb-code": {3, "ask"}, "kb-rec": {4, "terminal"},
		"kb-tap": {3, "ask"}, "kb-touch": {4, "move"}, "kb-send": {2, "ask"},
	})
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	hidden := func(rule string) {
		t.Helper()
		if !strings.Contains(sheet, "  "+rule+",\n") && !strings.Contains(sheet, "  "+rule+" { display: none; }") {
			t.Errorf("the stylesheet does not hide what was not pressed: no %q", rule)
		}
	}
	for id := range ids {
		group, value, _ := strings.Cut(strings.TrimPrefix(id, "kb-"), "-")
		shown, rule := "", ""
		switch group {
		case "go":
			other := map[string]string{"ssh": "rdp", "rdp": "ssh"}[value]
			hidden(`.kb-scene:has(#` + id + `:checked) .kb-` + other)
			if n := strings.Count(main, " kb-"+other+`"`) + strings.Count(main, `"kb-`+other+`"`); n < 2 {
				t.Errorf("a press on %s changes %d things in the opening, not what signs in and what is seen", id, n)
			}
			continue
		case "page":
			if strings.Contains(value, "-") {
				continue // A second way to a page the menu has too.
			}
			shown, rule = "rw-page kb-page-"+value, `.kb-app:not(:has([name="kb-page"][value="`+value+`"]:checked)) .kb-page-`+value
		case "open":
			if strings.HasPrefix(value, "none") {
				continue
			}
			shown, rule = "kb-screen kb-session kb-open-"+value, `.kb-app:not(:has(#`+id+`:checked)) .kb-open-`+value
			// Each session can be left again.
			session, _ := between(main, `<div class="`+shown+`">`, "</p>")
			if !strings.Contains(session, `name="kb-open"`) || !strings.Contains(session, `value="none" aria-label="Disconnect"`) {
				t.Errorf("the session %s opens cannot be left", id)
			}
		case "acc":
			shown, rule = "rw-card kb-acc-"+value, `.kb-app:not(:has(#`+id+`:checked)) .kb-acc-`+value
		case "tab":
			if value != "all" {
				hidden(`.kb-app:has(#` + id + `:checked) .kb-acty li:not(.kb-a-` + value + `)`)
				if n := len(regexp.MustCompile(`<li class="(?:[a-z -]* )?kb-a-`+value+`"`).FindAllString(main, -1)); n == 0 {
					t.Errorf("%s leaves nothing to see", id)
				}
			}
			continue
		case "look":
			shown, rule = "bt-knock-one kb-look-is-"+value, `.kb-look:not(:has([value="`+value+`"]:checked)) .kb-look-is-`+value
		case "rec":
			shown, rule = "bt-knock-one kb-rec-is-"+value, `.kb-record:not(:has([value="`+value+`"]:checked)) .kb-rec-is-`+value
		default:
			continue
		}
		if n := strings.Count(main, `class="`+shown+`"`); n != 1 {
			t.Errorf("the page carries %s %d times, not once", shown, n)
		}
		hidden(rule)
	}
	// A file is there once it is uploaded, and a session is open until it is
	// ended.
	hidden(`.kb-app:not(:has(#kb-up:checked)) .kb-new`)
	hidden(`.kb-ses .rw-press-in:has(input:checked) .kb-end`)
	hidden(`.kb-ses .rw-press-in:not(:has(input:checked)) .kb-ended`)
	for _, id := range []string{"kb-up", "kb-end-a", "kb-end-b", "kb-end-c"} {
		if !ids[id] {
			t.Errorf("the page has no %s", id)
		}
	}
	// On a phone, Ctrl waits for C and C is not there to be pressed before it;
	// what it stopped, what was uploaded, and the way back are not said before
	// they are. Each of the four touches moves something of its own.
	hidden(`.kb-hand:not(:has(#kb-tap-c:checked)) .kb-tap-end`)
	hidden(`.kb-hand:has(#kb-tap-c:checked) .kb-tap-run`)
	hidden(`.kb-hand:has(#kb-tap-ask:checked) #kb-tap-c`)
	hidden(`.kb-hand:not(:has(#kb-send-go:checked)) :is(.kb-send-2, .kb-pf-new, .kb-pf-sent)`)
	for _, want := range []string{
		`.kb-hand:has(#kb-tap-c:checked) .kb-hand-ssh .rw-again,`,
		`.kb-hand:has(#kb-send-go:checked) .kb-send-again .rw-again { visibility: visible; transform: none; }`,
		`.kb-hand:has(#kb-touch-move:checked) .kb-tip-1 {`,
		`.kb-hand:has(#kb-touch-tap:checked) .kb-roll li:nth-child(2) {`,
		`.kb-hand:has(#kb-touch-scroll:checked) .kb-roll ul {`,
		`.kb-hand:has(#kb-touch-pinch:checked) .kb-desk {`,
	} {
		if !strings.Contains(sheet, "  "+want) {
			t.Errorf("a press on the phone changes nothing: no %q", want)
		}
	}
	// Access is not there before it is given, and given is not said before it is.
	for _, want := range []string{
		`.kb-access:has([value="ask"]:checked) .kb-then,`,
		`.kb-access:has([value="code"]:checked) .rw-stop-out .kb-then,`,
		`.kb-access:not(:has([value="out"]:checked)) .kb-given { visibility: hidden; }`,
	} {
		if !strings.Contains(sheet, "  "+want) {
			t.Errorf("the page shows access before it is given: no %q", want)
		}
	}
	if n := strings.Count(main, `aria-live="polite"`); n != 5 {
		t.Errorf("%d parts of the page say that they changed, not the opening, a phone's terminal and files, who looks and what is written down", n)
	}
}

// The six digits a reader types roll past in strips that are one digit wide.
// A strip whose digits stand on one line is as wide as all of them: it pushed
// the page more than a thousand pixels to the side until each had a line.
func TestTheDigitsStandOneUnderAnother(t *testing.T) {
	for _, path := range []string{"/borte", "/rootwell", "/keybash"} {
		strips := regexp.MustCompile(`<i>(\d[\d\s]*)</i>`).FindAllStringSubmatch(pageBody(t, path), -1)
		if len(strips) == 0 || len(strips)%6 != 0 {
			t.Errorf("%s has %d strips of digits, and a code has six", path, len(strips))
		}
		for _, m := range strips {
			if !regexp.MustCompile(`^\d(?:\n\d)+$`).MatchString(m[1]) {
				t.Errorf("%s: the digits of a strip do not stand one under another: %q", path, m[1])
			}
		}
	}
}

// What Keybash's page says about Keybash is said in Keybash's own files first:
// each test a row is held by in its source and among its invariants, the menu
// in its workspace, and the rest in its README, its guide and its decisions.
// The repository is public, and CI reads its main branch beside this one.
func TestTheKeybashPagesFactsAboutKeybashHold(t *testing.T) {
	root := os.Getenv("KEYBASH_CHECKOUT")
	if root == "" {
		t.Skip("KEYBASH_CHECKOUT names no checkout of denyfirst/keybash")
	}
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("the Keybash page relies on %s in Keybash's repository: %v", name, err)
		}
		return strings.NewReplacer("*", "", "`", "").Replace(flat(string(body)))
	}
	const (
		readmeAt  = "README.md"
		guideAt   = "docs/GUIDE.md"
		heldAt    = "docs/SECURITY-INVARIANTS.md"
		planAt    = "docs/PRODUCT-PLAN.md"
		roadAt    = "docs/ROADMAP.md"
		statusAt  = "docs/STATUS.md"
		freeAt    = "docs/adr/0020-free-and-business-editions.md"
		shellAt   = "web/custody-workspace.html"
		wordsAt   = "web/custody.mjs"
		alertsAt  = "internal/alerts/message.go"
		videoAt   = "docs/adr/0008-video-path.md"
		movedAt   = "web/files.mjs"
		narrowAt  = "web/files.css"
		signInAt  = "web/custody-login.html"
		sessionAt = "internal/identity/lab.go"
	)
	files := map[string]string{}
	for _, name := range []string{readmeAt, guideAt, heldAt, planAt, roadAt, statusAt, freeAt, shellAt, wordsAt, signInAt, alertsAt, videoAt, movedAt, narrowAt} {
		files[name] = read(name)
	}
	main, ok := between(pageBody(t, "/keybash"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Keybash page has no main")
	}

	// It is not released there either, and its README, which the page leads to,
	// says what may be kept in it until it is. The day it is, the page says so.
	for _, still := range []string{"in development and not released", "keep only test data on it", "no production release has been made yet"} {
		if !strings.Contains(files[readmeAt], still) {
			t.Errorf("Keybash's README.md no longer says %q, and the page rests on it", still)
		}
	}

	// Each row names at least one test, which is in Keybash's source and among
	// what its invariants say its code holds.
	rows, ok := between(main, `<ol class="rules rw-promises kb-why">`, "</ol>")
	if !ok {
		t.Fatal("the Keybash page does not say why Keybash")
	}
	items := strings.Split(rows, `<span class="rule-no" aria-hidden="true">`)[1:]
	if len(items) != 7 || !strings.Contains(main, `<h2 class="band-title">Seven worries fewer.</h2>`) {
		t.Fatalf("the Keybash page has %d rows, and its heading says seven", len(items))
	}
	var source strings.Builder
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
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
	for i, item := range items {
		named := regexp.MustCompile(`<code>(Test[A-Za-z0-9_]+)</code>`).FindAllStringSubmatch(strings.ReplaceAll(item, "<wbr>", ""), -1)
		if len(named) == 0 {
			t.Errorf("row %d of the Keybash page names no test that holds it", i+1)
		}
		for _, m := range named {
			if !regexp.MustCompile(`func ` + m[1] + `\(t \*testing\.T\)`).MatchString(source.String()) {
				t.Errorf("the Keybash page says %s holds a row, and Keybash's source has no such test", m[1])
			}
			if !strings.Contains(files[heldAt], m[1]) {
				t.Errorf("the Keybash page says %s holds a row, and Keybash's invariants do not name it", m[1])
			}
		}
	}

	// The rest of what the page says, each where Keybash says it. An empty
	// quote is a sentence Keybash writes as the page does.
	text := pageText(strings.NewReplacer("<br>", " ", "</small>", " ", "</strong>", " ", "</h3>", " ", "</p>", " ", "</span>", " ", "</dt>", " ", "<wbr>", "").Replace(main))
	for _, c := range []struct{ page, quote, file string }{
		// The opening.
		{"Keybash opens your Linux and Windows servers in a browser.", "self-hosted SSH and RDP workspace", readmeAt},
		{"Their keys and passwords stay on your own server, and no page ever shows one.", "The keys and passwords of those servers stay in one place, and no page or role shows them again.", readmeAt},
		{"No program to install on them.", "no agent on the targets", planAt},
		{"goes to the server, and never to you", "or a password typed once, sealed under its own data key and never shown", readmeAt},

		// The window: Keybash's own words, page by page.
		{"Open one, and Keybash signs you in.", "", wordsAt},
		{"Sessions and typed commands are recorded.", "", wordsAt},
		{"The names people sign in to servers as, each with the key or password Keybash keeps for it.", "", wordsAt},
		{"Made and kept by Keybash.", "", wordsAt},
		{"Nobody ever sees it, so nobody can take it along.", "", wordsAt},
		{"Typed once by an administrator.", "Typed once by an administrator", wordsAt},
		{"Who signs in to Keybash, and where.", "", wordsAt},
		{"Signs in to no server", "", wordsAt},
		{"Who is connected now, and to what.", "", wordsAt},
		{"Who did what, where and when.", "", wordsAt},
		{"Nobody can change or remove it here.", "", wordsAt},
		{"A server allows no files until an administrator turns them on: download only, or both ways.", "Off, the default; Download only; or Upload and download.", guideAt},
		{"Reads who did what. Reaches no server", "Auditor: sees the servers and who may use them. Reaches no server.", guideAt},
		{"The ending is written down first.", "The ending is recorded first", heldAt},
		{"the person's page says that an administrator ended it.", "the person's page says An administrator ended this session", guideAt},
		{"Ends it and keeps them out of that account, until somebody unblocks them.", "It ends the session and blocks the person on that account in one step, until you unblock them", guideAt},
		{"carol needs an approver's yes each time, for up to 4 hours.", "the longest time (15 minutes to 7 days; 4 hours unless changed)", guideAt},

		// On a phone.
		{"The same page, in the phone's browser, with the keys a phone's own keyboard does not have.", "On a phone or a tablet a terminal has the keys its keyboard does not", guideAt},
		{"It stopped", "Ctrl, then C, stops a command.", guideAt},
		{"The whole screen is a touchpad", "has the whole screen as a touchpad", guideAt},
		{"One finger moves the pointer", "One finger moves the pointer, and a tap clicks where the pointer is.", guideAt},
		{"A tap clicks", "a tap clicks where the pointer is", guideAt},
		{"Two fingers scroll", "Two fingers up or down scroll.", guideAt},
		{"A pinch makes it larger", "A pinch makes the picture larger", guideAt},
		{"Uploaded · 3.1 MB", "Uploaded · ${bytes(file.size)}", movedAt},
		{"420 KB · Monday, 16:38", "Phones: the name carries size and time under it", narrowAt},

		// The key.
		{"restrict,pty ssh-ed25519 AAAA", "leaves only as signatures and its line restrict,pty <key> keybash", heldAt},
		{"Keybash makes the key itself and shows only its public half.", "the public half of its key", planAt},
		{"and never shown again, to administrators either.", "Nobody can read a saved key or password back, administrators included.", planAt},
		{"Taking them off the account ends what they have open", "Taking someone off ends their open sessions through it at once.", guideAt},
		{"It opens only with the recovery code, which you keep somewhere else.", "only this installation's recovery code", guideAt},
		{"the key that opens them is never in the backup.", "A backup holds no key and no plaintext; it opens only with its instance key", heldAt},

		// Access for a time.
		{"An approver or an administrator answers it.", "An approver or an administrator answers it", wordsAt},
		{"How long you need it", "", shellAt},
		{"Their reason", "", shellAt},
		{"Send request", "", shellAt},
		{"Request sent", "", wordsAt},
		{"When the hour is over, their sessions through it end.", "Then their sessions through it end.", wordsAt},
		{"Nobody answers their own request.", "Nobody answers their own request", guideAt},
		{"An account can name who may.", "Only an administrator, or an approver the account names", heldAt},
		{"A request that nobody answers is closed after 24 hours.", "A request nobody answers expires after 24 hours.", guideAt},
		{"The end closes what is open through it, even when nothing can be written.", "An end holds at its moment whether or not anything can be written.", heldAt},

		// Signing in.
		{"Everybody signs in with a passkey, or with a password and a code from their phone.", "mandatory TOTP, passkeys and recovery codes", readmeAt},
		{"The second step cannot be turned off.", "A security floor is never Business. The second factor", freeAt},
		{"Signed out after 15 minutes without use, and after 8 hours at most.", "Sessions end after 15 minutes idle and 8 hours at most.", planAt},
		{"With two of them you can turn the password off for yourself.", "with two passkeys or more, Turn on", guideAt},
		{"After the fifth wrong code each next one waits twice as long, up to a day.", "from the fifth wrong code in a row each next one waits twice as long, up to a day", heldAt},
		{"A second secret, kept by your browser for this address alone, has to come with it.", "A session needs two secrets of the browser's: its cookie, and a key only Keybash's own pages can read", statusAt},
		{"Half of your sign-in A second secret, for this address alone", "A session needs two secrets of the browser's: its cookie, and a key only Keybash's own pages can read", statusAt},
		{"Sign in with a passkey", "", signInAt},
		{"Every change to people, servers and accounts needs a code or a passkey from the last ten minutes.", "Server, account and people changes and account-security changes require a factor proved within ten minutes", heldAt},

		// The record.
		{"A command is written down as the screen showed it, before it runs.", "A terminal's command line is recorded, as the screen showed it, before its Enter reaches the server", heldAt},
		{"What the screen hides is not, and neither is what the server answers.", "Keybash never writes into it the passwords, keys and codes it is given, what a file holds, or a terminal's output.", guideAt},
		{"A password typed at a prompt leaves only the prompt.", "What the screen hides is never recorded: a password typed at a prompt leaves only the prompt.", guideAt},
		{"Inside an editor or tmux it keeps only how many times Enter was pressed.", "of all that is typed inside them, only that count is left.", guideAt},
		{"The line, as it was shown.", "But a line is recorded as the screen shows it, whatever is on it.", guideAt},
		{"A line that cannot be written does not run.", "a line that cannot be recorded is never sent", heldAt},
		{"Who was on it, when and for how long.", "their sessions are recorded with who, where and how long.", guideAt},
		{"The files themselves are never copied into the record.", "what a file holds", guideAt},
		{"ten sign-ins or more were refused within ten minutes", "", alertsAt},
		{"No person, no server, no address and no command is in it.", "An alert names no person, server, account, address, typed reason or command", heldAt},

		// What stays, and what goes out.
		{"We run nothing for you, so nothing can leak from us.", "no vendor relay, cloud account or telemetry", readmeAt},
		{"Each sealed on its own", "sealed under its own data key", readmeAt},
		{"Each entry holds the one before it, so a change shows", "Each entry is chained to the one before it", guideAt},
		{"so a change shows", "If the file was changed outside Keybash, you get an alert, and this page says so in red", guideAt},
		{"Made every day, and opened again before they count", "Each copy is read back and opened with this installation's key before it counts", statusAt},
		{"The fonts and the pages come from your server alone", "with bundled local assets", readmeAt},
		{"a look for a new release, once a day or when you press it.", "only when you press Check now, or once a day if you turn on Check daily", guideAt},

		// Why Keybash, and the release.
		{"If another answers in its place, Keybash stops before it sends a password or a signature.", "Changed server host keys stop before user authentication", heldAt},
		{"The kernel refuses it every other address, even if somebody breaks into it.", "the kernel denies every other address to its unit", heldAt},
		{"A request with the right cookie alone gets the answer of a stranger.", "the answer is that of someone signed out", heldAt},
		{"which draws it on your device", "draws the desktop on the GPU, decodes its video and sends input", planAt},
		{"Keybash's server draws nothing.", "The Keybash host does none of this work", videoAt},
		{"From A browser, on a computer or a phone", "Managing connections is meant to work on a phone, and so are a terminal, which has the keys a phone's keyboard does not, and a desktop, whose screen is a touchpad there", planAt},
		{"A trial on real Linux and Windows servers with Chrome, Edge, Firefox and Safari.", "real Linux and Windows servers with Chrome, Edge, Firefox and Safari", roadAt},
		{"Licence AGPL-3.0", "It is licensed under the AGPL-3.0", readmeAt},
		{"Free, for good", "What stays free, for good", freeAt},
		{"with nothing to approve.", "Just me: People, Requests and Sessions stay out of the menu.", guideAt},
		{"OpenID Connect, SAML, Active Directory", "SAML, AD/LDAP", freeAt},
		{"Sending the record to your own system", "SIEM export (outbound only)", freeAt},
		{"Nothing free today moves into it", "no feature moves from this repository to the Business edition", freeAt},
	} {
		if !strings.Contains(text, c.page) {
			t.Errorf("the Keybash page no longer says %q; hold what replaced it", c.page)
		}
		quote := c.quote
		if quote == "" {
			quote = c.page
		}
		if !strings.Contains(files[c.file], quote) {
			t.Errorf("Keybash's %s does not say %q", c.file, quote)
		}
	}
	// The two times are the ones its code counts.
	lives, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(sessionAt)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"idleLife = 15 * time.Minute", "absoluteLife = 8 * time.Hour"} {
		if !strings.Contains(string(lives), want) {
			t.Errorf("Keybash's %s no longer has %q, and the page names both times", sessionAt, want)
		}
	}

	// The window's menu is Keybash's own, in its order, with the pages that are
	// for a day's work.
	var theirs, ours []string
	for _, m := range regexp.MustCompile(`<span class="rail-label">([^<]+)</span>`).FindAllStringSubmatch(files[shellAt], -1) {
		theirs = append(theirs, m[1])
	}
	menu, _ := between(main, `<fieldset class="rw-menu">`, "</fieldset>")
	for _, m := range regexp.MustCompile(`</svg>([^<]+)<`).FindAllStringSubmatch(menu, -1) {
		ours = append(ours, m[1])
	}
	at := -1
	for _, name := range ours {
		where := slices.Index(theirs, name)
		if where <= at {
			t.Errorf("the window's menu has %q, which Keybash's own has not, or has elsewhere: %q", name, theirs)
		}
		at = where
	}
	if len(ours) != 6 {
		t.Errorf("the window's menu names %q, and this test knows six pages", ours)
	}

	// The front page's card and what it says Keybash never does are the page's
	// own words, or its README's.
	if _, has := frontCard(t, "Keybash"); has != "Terminals, desktops and files" {
		t.Errorf("the front page's card for Keybash says %q; hold what replaced it", has)
	}
	if does, never := frontScope(t, "Keybash"); does != "Opens your servers in a browser" || never != "Shows a saved password again" {
		t.Errorf("the front page says Keybash %q and never %q; hold what replaced it", does, never)
	}
}

// Keybash's part of the stylesheet is for Keybash's page and its screen on the
// front page. It borrows what Borte's and Rootwell's pages are drawn with, so
// a rule that names neither Keybash nor a class of its own changes theirs too:
// one took the grounds of the step numbers off Borte's page, and no other test
// saw it.
func TestKeybashsRulesReachNoOtherPage(t *testing.T) {
	part, ok := between(stylesheet(t), "/* ── Keybash's page", "/* ── Mohur's page")
	if !ok {
		t.Fatal("the stylesheet has no part for Keybash's page")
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
			if !strings.Contains(one, ".kb-") && !strings.Contains(one, "#kb-") && !strings.Contains(one, `"keybash"]`) {
				t.Errorf("%s reaches every page that has it, not Keybash's alone", one)
			}
		}
	}
	if rules < 300 {
		t.Errorf("Keybash's part of the stylesheet has %d rules; the check reads too little", rules)
	}
}
