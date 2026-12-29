package site

import (
	"crypto/sha256"
	"encoding/base64"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The page names one release, everywhere the same: in its first line, on its
// release card, in the lines that install it and in every link to a file that
// can change with a release. What Rootwell is not yet stands beside the lines,
// before anybody runs them, and in a list of its own.
func TestTheRootwellPageNamesOneRelease(t *testing.T) {
	if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(RootwellRelease) {
		t.Fatalf("%q is not a release: nobody is sent to a dry run", RootwellRelease)
	}
	const repo = "https://github.com/denyfirst/rootwell"
	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	status := `<p class="rw-status"><span class="badge badge-live">Free and open source</span> <a class="rw-status-note" href="` + repo + `/releases/tag/` + RootwellRelease + `">Release ` + RootwellRelease + `</a> <a class="rw-status-note" href="#start">Run it on your server</a></p>`
	if at, h1 := strings.Index(main, status), strings.Index(main, "<h1>"); at < 0 || h1 < at {
		t.Error("the Rootwell page does not begin with the release it is about")
	}
	if n := strings.Count(main, `<span class="team-card-tag">`+RootwellRelease+`</span>`); n != 1 {
		t.Errorf("the release card names the release %d times, not once", n)
	}
	for _, m := range regexp.MustCompile(`v[0-9]+\.[0-9]+\.[0-9]+(?:-rc[0-9]+)?`).FindAllString(main, -1) {
		if m != RootwellRelease {
			t.Errorf("the Rootwell page names %s beside %s", m, RootwellRelease)
		}
	}
	for _, stale := range []string{"Not released", "not released", "No date is promised", "coming soon"} {
		if strings.Contains(main, stale) {
			t.Errorf("the Rootwell page still says %q", stale)
		}
	}
	// 2048 is the size of a key.
	if regexp.MustCompile(`\b20[0-9]{2}\b`).MatchString(strings.ReplaceAll(pageText(main), "RSA 2048", "")) {
		t.Error("the Rootwell page names a year")
	}

	// The source, its licence and the list of releases are where they are
	// whatever comes out; every other file is read at the release.
	fixed := []string{"", "/releases", "/blob/main/LICENSE", "/releases/tag/" + RootwellRelease}
	links := regexp.MustCompile(`href="`+regexp.QuoteMeta(repo)+`([^"]*)"`).FindAllStringSubmatch(main, -1)
	if len(links) < 8 {
		t.Errorf("the Rootwell page links its repository %d times, and leads to its source, guide, checks and reviews", len(links))
	}
	for _, m := range links {
		if !slices.Contains(fixed, m[1]) && !strings.HasPrefix(m[1], "/blob/"+RootwellRelease+"/docs/") {
			t.Errorf("the Rootwell page links %s%s, which is not at %s", repo, m[1], RootwellRelease)
		}
	}

	start, ok := between(main, `<section class="band rw-band" id="start">`, "</section>")
	if !ok {
		t.Fatal("the Rootwell page does not say how to run it")
	}
	warned := strings.Index(start, `<p class="band-note rw-comment">No person has audited Rootwell yet. Until a specialist has, give it only certificates and keys you can replace.</p>`)
	if lines := strings.Index(start, "<pre>"); warned < 0 || lines < warned {
		t.Error("the lines that install Rootwell stand without what they are not fit for yet")
	}
	later, _ := between(main, `<h3 class="rw-later-title">What it does not do yet</h3>`, "</ul>")
	for _, want := range []string{"Renew by itself.", "Write files on your servers.", "Ask about revocation.", "Have more than one account."} {
		if !strings.Contains(later, "<li><strong>"+want+"</strong>") {
			t.Errorf("the Rootwell page no longer says that Rootwell does not yet: %s", want)
		}
	}
}

// The page tells a search engine what Rootwell is with what it shows a
// reader: the release it names, its price and its licence, and no rating,
// because nobody has given one.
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
		`<meta itemprop="softwareVersion" content="` + RootwellRelease + `">`,
		`<link itemprop="license" href="https://github.com/denyfirst/rootwell/blob/main/LICENSE">`,
		`<link itemprop="downloadUrl" href="https://github.com/denyfirst/rootwell/releases">`,
		`<div hidden itemprop="offers" itemscope itemtype="https://schema.org/Offer"><meta itemprop="price" content="0"><meta itemprop="priceCurrency" content="USD"></div>`,
		`<div hidden itemprop="publisher" itemscope itemtype="https://schema.org/Organization"><meta itemprop="name" content="denyfirst"><link itemprop="url" href="` + SiteURL + `/"></div>`,
		`<p class="rw-what" itemprop="description">Rootwell is a self-hosted place for TLS certificates and their private keys.`,
	} {
		if !strings.Contains(app, want) {
			t.Errorf("the Rootwell page does not tell a search engine %s", want)
		}
	}
	for _, shown := range []string{"<div><dt>Runs on</dt><dd>Your own Linux server</dd></div>", "<div><dt>Licence</dt><dd>AGPL-3.0</dd></div>"} {
		if !strings.Contains(body, shown) {
			t.Errorf("the release card no longer carries %s, which the page tells a search engine", shown)
		}
	}
	for _, never := range []string{"aggregateRating", "review", "installUrl"} {
		if strings.Contains(body, `itemprop="`+never+`"`) {
			t.Errorf("the Rootwell page names a %s, and there is none", never)
		}
	}
}

// installLines is what Copy copies from one of the page's terminals: the text
// of the element the button names.
func installLines(t *testing.T, id string) string {
	t.Helper()
	code, ok := between(pageBody(t, "/rootwell"), `<pre><code id="`+id+`">`, "</code></pre>")
	if !ok {
		t.Fatalf("the Rootwell page has no lines %s", id)
	}
	return html.UnescapeString(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(code, ""))
}

// The lines are pasted by people who will not read them, so what can be held
// here is: they name the page's release, the key they carry is the one whose
// fingerprint stands beside them, only the last asks for root, and Copy copies
// what is on the screen.
func TestRootwellsLinesAreOfOneReleaseAndOneKey(t *testing.T) {
	lines := strings.Split(installLines(t, "rw-lines-install"), "\n")
	if len(lines) != 7 || lines[0] != "V="+RootwellRelease || lines[6] != `sudo sh install.sh --version="${V}"` {
		t.Fatalf("the lines are not seven that name %s first and install last: %q", RootwellRelease, lines)
	}
	for _, line := range lines[:6] {
		if strings.Contains(line, "sudo") || strings.Contains(line, "| sh") {
			t.Errorf("a line asks for root before the download is checked: %s", line)
		}
	}
	if !strings.HasPrefix(lines[4], "ssh-keygen -Y verify -f allowed_signers -I releases@denyfirst.dev -n rootwell-release@denyfirst.dev -s SHA256SUMS.sig < SHA256SUMS && ") {
		t.Errorf("the signature is not checked for Rootwell's releases alone: %s", lines[4])
	}
	key, ok := between(lines[3], "echo 'releases@denyfirst.dev ssh-ed25519 ", "' > allowed_signers")
	raw, err := base64.StdEncoding.DecodeString(key)
	if !ok || err != nil {
		t.Fatalf("the lines carry no key: %s", lines[3])
	}
	sum := sha256.Sum256(raw)
	print := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
	if n := strings.Count(pageBody(t, "/rootwell"), `<code class="rw-print">`+print+`</code>`); n != 1 {
		t.Errorf("the fingerprint beside the lines is not their key's, %s", print)
	}
	if verify := strings.Join(releaseFile(t, "docs/verify.md"), "\n"); !strings.Contains(verify, print) {
		t.Errorf("the lines carry another key than the one denyfirst signs with: %s", print)
	}

	// The prompt is drawn by the stylesheet, so it is not in what is copied.
	for _, id := range []string{"rw-lines-install", "rw-lines-connect"} {
		for _, line := range strings.Split(installLines(t, id), "\n") {
			if strings.HasPrefix(line, "$") || line != strings.TrimSpace(line) || line == "" {
				t.Errorf("%s carries a line nobody can run: %q", id, line)
			}
		}
	}
	if !strings.Contains(stylesheet(t), `.rw-ln::before { content: "$ ";`) {
		t.Error("the prompt before a line is not the stylesheet's")
	}
}

// An older release lacks every fix made since. The page says that the install
// refuses one, and does not show a way back to one: that is in Rootwell's own
// guide, for a server the newer release does not start on.
func TestTheRootwellPageShowsNoWayBackToAnOlderRelease(t *testing.T) {
	body := pageBody(t, "/rootwell")
	text := strings.Join(strings.Fields(pageText(body)), " ")
	if !strings.Contains(text, "An older release") || !strings.Contains(text, "The install refuses it.") {
		t.Error("the page no longer says that the install refuses an older release")
	}
	if at := regexp.MustCompile(`(?i)go(es|ing)?[ -]back|--back|release before`).FindString(body); at != "" {
		t.Errorf("the page shows the way back to an older release: %q", at)
	}
}

// Copy puts what is on the screen on the clipboard, and does nothing else:
// it reads no clipboard, keeps nothing, asks for nothing, and is loaded where
// there is something to copy.
func TestCopyCopiesWhatIsOnTheScreen(t *testing.T) {
	js := asset(t, "assets/copy.js")
	for _, want := range []string{
		"document.getElementById(button.dataset.copy)",
		"await window.navigator.clipboard.writeText(source.textContent);",
		"range.selectNodeContents(source);",
		"button.hidden = false;",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("copy.js no longer contains %q", want)
		}
	}
	if n := strings.Count(js, "navigator"); n != 1 {
		t.Errorf("copy.js asks the browser %d things, not the one", n)
	}
	for _, never := range []string{"readText", ".read(", "fetch(", "XMLHttpRequest", "localStorage", "location", "setAttribute", "addEventListener(\"copy\""} {
		if strings.Contains(js, never) {
			t.Errorf("copy.js contains %q, and has no business doing so", never)
		}
	}
	for path := range pages {
		body := pageBody(t, path)
		buttons := regexp.MustCompile(`<button[^>]* data-copy="([a-z-]+)"[^>]*>`).FindAllStringSubmatch(body, -1)
		if loads := strings.Contains(body, `<script src="/copy.js" defer></script>`); loads != (len(buttons) > 0) {
			t.Errorf("%s: loads copy.js %v and has %d things to copy", path, loads, len(buttons))
		}
		for _, m := range buttons {
			if n := strings.Count(body, `<code id="`+m[1]+`">`); n != 1 {
				t.Errorf("%s: Copy copies %s, which is on the page %d times", path, m[1], n)
			}
			if !strings.HasSuffix(m[0], " hidden>") {
				t.Errorf("%s: a button to copy %s stands there before it does anything", path, m[1])
			}
		}
	}
}

// The lines are Rootwell's own, to the letter, as its guide has them at the
// release the page names: its CI runs that block against good and bad
// downloads, and a copy that differs in one character is a block nobody ran.
func TestRootwellsInstallLinesAreItsOwn(t *testing.T) {
	root := os.Getenv("ROOTWELL_RELEASE_CHECKOUT")
	if root == "" {
		t.Skip("ROOTWELL_RELEASE_CHECKOUT names no checkout of denyfirst/rootwell at " + RootwellRelease)
	}
	body, err := os.ReadFile(filepath.Join(root, "docs", "install.md"))
	if err != nil {
		t.Fatal(err)
	}
	guide := string(body)
	theirs, ok := between(guide, "<!-- scripts/install-lines-test.sh runs these lines as they are here. -->\n```sh\n", "\n```\n")
	if ours := installLines(t, "rw-lines-install"); !ok || ours != theirs {
		t.Errorf("the page's lines are not those of docs/install.md at %s:\n%s\n\n%s", RootwellRelease, ours, theirs)
	}
	if line := installLines(t, "rw-lines-connect"); !strings.Contains(guide, "```sh\n"+line+"\n```\n") {
		t.Errorf("Rootwell's guide does not connect with %q", line)
	}
	// What the page links at that release is there.
	for _, m := range regexp.MustCompile(`href="https://github\.com/denyfirst/rootwell/blob/`+regexp.QuoteMeta(RootwellRelease)+`/([^"#]+)(?:#([^"]+))?"`).FindAllStringSubmatch(pageBody(t, "/rootwell"), -1) {
		page, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m[1])))
		if err != nil {
			t.Errorf("the page links %s at %s: %v", m[1], RootwellRelease, err)
			continue
		}
		if m[2] != "" && !strings.Contains(strings.ToLower(strings.ReplaceAll(string(page), " ", "-")), "\n##-"+m[2]+"\n") {
			t.Errorf("the page links %s#%s, and there is no such heading", m[1], m[2])
		}
	}
}

// choice is a group of radio buttons: how many it has, and the one it opens on.
type choice struct {
	n     int
	opens string
}

// pressed reads what can be pressed on a page and gives back the id of each.
// prefix is the pattern of the names that page gives them. The page asks, sends and runs nothing; every input is a radio
// button or a checkbox named for its page, with words of its own; every group
// is one the test knows; a button that leads on leads to one part of the page;
// and a screen reader is given no drawing.
func pressed(t *testing.T, main, prefix string, want map[string]choice) map[string]bool {
	t.Helper()
	for _, never := range []string{"<form", "<script", "<button", "tabindex", "contenteditable", "action=", ` style="`} {
		if strings.Contains(main, never) {
			t.Errorf("the page carries %s, and needs nothing of the kind", never)
		}
	}
	inputs := regexp.MustCompile(`<input type="(radio" name="((?:`+prefix+`)-[a-z]+)|checkbox)" id="((?:`+prefix+`)-[a-z0-9-]+)"(?: value="([a-z0-9-]+)")?(?: aria-label="([^"]+)")?( checked)?>`).FindAllStringSubmatch(main, -1)
	if n := strings.Count(main, "<input"); len(inputs) != n {
		t.Fatalf("the page carries %d inputs, and %d of them are a radio button or a checkbox of its own", n, len(inputs))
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
		// A choice that can be made in two places says which after its value.
		if id != group+"-"+value && !strings.HasPrefix(id, group+"-"+value+"-") {
			t.Errorf("%s of %s has the value %q", id, group, value)
		}
		groups[group]++
		if checked {
			opens[group] += value
		}
	}
	for group, want := range want {
		if groups[group] != want.n || opens[group] != want.opens {
			t.Errorf("%s has %d buttons and opens on %q, not %d and %q", group, groups[group], opens[group], want.n, want.opens)
		}
		delete(groups, group)
	}
	if len(groups) != 0 {
		t.Errorf("this test does not know the groups %v", groups)
	}
	for _, m := range regexp.MustCompile(`href="#([a-z-]+)"`).FindAllStringSubmatch(main, -1) {
		if strings.Count(main, ` id="`+m[1]+`"`) != 1 {
			t.Errorf("a button leads to #%s, which is not one part of the page", m[1])
		}
	}
	for _, svg := range regexp.MustCompile(`<svg[^>]*>`).FindAllString(main, -1) {
		if !strings.Contains(svg, `aria-hidden="true"`) {
			t.Errorf("a screen reader is given a drawing: %s", svg)
		}
	}
	return ids
}

// What can be pressed on the page is radio buttons, two checkboxes and the
// stylesheet. Each has words of its own and lies over them, each group opens
// on one choice, and what a press opens is shown by that press alone. Nothing
// is asked or sent, and a button that leads on leads to a part of this page.
// The Copy beside each of the two terminals, and the script behind it, are
// held on their own.
func TestRootwellsWindowIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/rootwell"), "<main>", "</main>")
	if !ok {
		t.Fatal("the Rootwell page has no main")
	}
	main = strings.Replace(main, `<script src="/copy.js" defer></script>`, "", 1)
	copies := regexp.MustCompile(`<button class="rw-copy" type="button" data-copy="rw-lines-[a-z]+" aria-label="Copy the lines? that [a-z ]+(?:Rootwell)?" hidden>Copy</button>`)
	if n := len(copies.FindAllString(main, -1)); n != 2 {
		t.Errorf("the page has %d buttons to copy with, and two terminals", n)
	}
	ids := pressed(t, copies.ReplaceAllString(main, ""), "rw", map[string]choice{
		"rw-page": {9, "certificates"}, "rw-row": {6, "none"}, "rw-show": {4, "all"}, "rw-look": {4, "shop"}, "rw-kind": {3, "ec"},
		"rw-renew": {3, "ask"}, "rw-site": {4, "shop"}, "rw-take": {3, "ask"}, "rw-with": {2, "digits"}, "rw-file": {4, "pfx"}, "rw-who": {2, "you"},
		"rw-start": {4, "install"},
	})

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
	if n := strings.Count(main, `aria-live="polite"`); n != 4 {
		t.Errorf("%d parts of the page say that they changed, not the two checks, who is looking and the steps", n)
	}
	for _, step := range []string{"install", "connect", "account", "later"} {
		if n := strings.Count(main, `<div class="bt-knock-one rw-start-`+step+`">`); n != 1 {
			t.Errorf("the page carries the step %s %d times, not once", step, n)
		}
		if n := strings.Count(sheet, `.rw-start:not(:has(input[value="`+step+`"]:checked)) .rw-start-`+step); n != 2 {
			t.Errorf("the step %s is shown whatever is pressed, on a wide screen or on a narrow one", step)
		}
	}
}

// An arrow and the line it ends are one drawing. Drawn as two boxes, the head
// stood one pixel under its line on a common screen, and a measure of the
// boxes did not see it.
func TestARoadAndItsArrowAreOneDrawing(t *testing.T) {
	for path, want := range map[string]struct {
		roads int
		which string
	}{
		"/rootwell": {15, "two for a renewal, two for the key, two for each of four websites, one to connect, and an update and the way back"},
		"/":         {2, "a release is built, built again and built once more"},
		"/borte":    {7, "two in the opening, one from the pass to its door, two for a new device and two for the code"},
	} {
		main, _ := between(pageBody(t, path), "<main>", "</main>")
		roads := regexp.MustCompile(`(?s)<i class="(?:rw-road|rw-way-road|bt-road(?: bt-road-[12])?)"(?: aria-hidden="true")?>(.*?)</i>`).FindAllStringSubmatch(main, -1)
		if len(roads) != want.roads {
			t.Fatalf("%s has %d roads with an arrow, not %d: %s", path, len(roads), want.roads, want.which)
		}
		for _, road := range roads {
			drawing, ok := between(road[1], `<svg class="rw-arrow" aria-hidden="true"><line x2="100%" y1="8" y2="8"/><svg x="100%" y="8" overflow="visible" aria-hidden="true"><path d="`, `"/></svg></svg>`)
			if !ok || !strings.HasPrefix(drawing, "M-9 0H-1") {
				t.Errorf("on %s a road's arrow is not drawn with its line, at one height: %s", path, road[1])
			}
		}
	}
	sheet := stylesheet(t)
	for _, beside := range []string{".rw-road::before", ".rw-way-road::before", ".rw-way-road::after", ".bt-road::before", ".bt-road::after"} {
		if strings.Contains(sheet, beside) {
			t.Errorf("the stylesheet draws a road beside its drawing: %s", beside)
		}
	}
}

// What stays with its owner is said on both pages in one way: what is on their
// own server and what on their own device, that denyfirst gets nothing, and,
// beside it and not hidden, what does go out and when.
func TestThePagesSayWhatStaysAndWhatGoesOut(t *testing.T) {
	for path, out := range map[string]string{
		"/rootwell": "Out goes only what you ask for:",
		"/borte":    "Out goes only what you choose:",
	} {
		part, ok := between(pageBody(t, path), `<section class="band rw-band" id="stays">`, "</section>")
		if !ok {
			t.Fatalf("%s does not say what stays with its owner", path)
		}
		if n := strings.Count(part, `<div class="st-box">`); n != 2 {
			t.Errorf("%s shows %d places where things stay, not the server and the owner's own", path, n)
		}
		if !strings.Contains(part, `<strong>Nothing</strong>`) || !strings.Contains(part, `<p class="rw-comment st-out">`+out) {
			t.Errorf("%s says what stays without saying that we get nothing and what goes out", path)
		}
		if gone, with := strings.Count(part, "<s>"), len(regexp.MustCompile(`<li><s>[^<]+</s><span>[^<]+</span></li>`).FindAllString(part, -1)); gone != 6 || with != 6 {
			t.Errorf("%s strikes out %d things and says for %d what is there in their place, not six and six", path, gone, with)
		}
	}
}

// The code on the phone and the one that is typed are the same wheels of
// digits, turned by the same steps. In the first preview the boxes had a
// height of one line, and a turn is a share of the height: they stopped
// between two digits, on another code than the phone's. Typed, the boxes stand
// still and the phone turns on by itself, ten seconds later.
func TestTheCodeThatIsTypedIsTheOneOnThePhone(t *testing.T) {
	for _, path := range []string{"/rootwell", "/borte"} {
		main, _ := between(pageBody(t, path), "<main>", "</main>")
		phone, ok := between(main, `<strong class="rw-digits" aria-hidden="true">`, "</strong>")
		boxes, ok2 := between(main, `<p class="rw-digits rw-boxes rw-by-code" aria-hidden="true">`, "</p>")
		if !ok || !ok2 || phone != boxes {
			t.Fatalf("on %s the phone and the boxes do not carry the same digits", path)
		}
		wheels := regexp.MustCompile(`<b><i>([0-9\n]+)</i></b>`).FindAllStringSubmatch(phone, -1)
		if len(wheels) != 6 {
			t.Fatalf("on %s a code has %d digits, not six", path, len(wheels))
		}
		codes := make([]string, 16)
		for _, w := range wheels {
			digits := strings.Split(w[1], "\n")
			if len(digits) != 16 {
				t.Fatalf("on %s a wheel has %d digits: eight codes, and the same eight again for the phone to turn on to", path, len(digits))
			}
			for i, d := range digits {
				codes[i] += d
			}
		}
		for i := range 8 {
			if codes[i] != codes[i+8] {
				t.Errorf("on %s the wheel's second turn has %s where its first has %s", path, codes[i+8], codes[i])
			}
			if codes[i] == codes[i+1] {
				t.Errorf("on %s the code %s does not change", path, codes[i])
			}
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

// Everything that moves on these pages moves only for a reader who has not asked
// for less motion, and never on paper; what fades when it is pressed is there
// at once for one who has.
func TestTheProductPagesStandStillWhenAsked(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	moving := ""
	for _, b := range regexp.MustCompile(`(?s)@media screen and (?:\(min-width: [0-9]+rem\) and )?\(prefers-reduced-motion: no-preference\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		moving += b[1]
	}
	runs := regexp.MustCompile(`animation(?:-name)?: ((?:rw|bt|st|dn)-[a-z-]+)`)
	all := runs.FindAllStringSubmatch(sheet, -1)
	if len(all) < 24 {
		t.Fatalf("found %d animations on the two pages, and there are more: the check reads too little", len(all))
	}
	if n := len(runs.FindAllStringSubmatch(moving, -1)); n != len(all) {
		t.Errorf("%d of the two pages' %d animations run for a reader who asked for less motion, or on paper", len(all)-n, len(all))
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
		t.Fatal("the stylesheet has no part for the two pages")
	}
	fades := 0
	for _, r := range regexp.MustCompile(`(?m)^((?:[^{}@\n]+,\n)*[^{}@\n ][^{}@\n]*) \{[^}]*\btransition: `).FindAllStringSubmatch(sheet[i:], -1) {
		for _, one := range strings.Split(r[1], ",\n") {
			if !regexp.MustCompile(`\b(rw|bt|st|dn)-`).MatchString(one) {
				continue
			}
			fades++
			if !strings.Contains(still, "  "+one+",\n") && !strings.Contains(still, "  "+one+" { transition: none; }") {
				t.Errorf("%s still fades for a reader who asked for less motion", one)
			}
		}
	}
	if fades < 15 {
		t.Errorf("found %d things that fade on the two pages, and there are more: the check reads too little", fades)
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
		// A link in it is its words.
		linked := regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`).ReplaceAllString(raw(name), "$1")
		return flat(strings.NewReplacer("**", "", "`", "").Replace(linked))
	}
	const (
		readme     = "README.md"
		status     = "docs/STATUS.md"
		invariants = "docs/SECURITY-INVARIANTS.md"
		guide      = "docs/install.md"
		verify     = "docs/verify.md"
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
		setup        = "cmd/rootwelld/auth/setup.html"
	)
	files := map[string]string{}
	for _, name := range []string{readme, status, invariants, guide, verify} {
		files[name] = prose(name)
	}
	for _, name := range []string{
		findings, letters, days, "web/workbench/ui.js", "web/workbench/fresh.js", certificates, sheet, check, answer, watched, watchedList, inspect, inspected,
		convert, converted, request, requested, alerts, alerted, account, signIn, installation, setup,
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
		{"It keeps them encrypted, and checks what a website really serves.", readme, "It keeps them encrypted, says when one is about to end, and checks what a website really serves."},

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
		{"Rootwell gives a private key out only for a code from your phone, or a passkey, and locks it with a password.", status, "needs a code from the phone, or a passkey, in the last ten minutes"},
		{"Locked with a password of yours", status, "download the key locked with a password"},
		{"ready for nginx and Apache, or for Windows and IIS.", status, "for nginx and Apache"},
		{"Rootwell checks it every six hours", status, "Rootwell checks each watched site every six hours"},
		{"writes when it serves another certificate or has a new problem.", status, "when it serves another certificate or has a problem it did not have"},

		// Signing in.
		{"Your name and password, then the same: a code or a passkey.", invariants, "After the password, a passkey stands in for the phone code"},
		{"A passkey works on Rootwell's own address, so a look-alike site gets nothing it can use.", invariants, "the browser lets it sign only for the name it was made on, so a look-alike site gets nothing it can use"},
		{"It only signs in, and not without the second step. It unlocks no data.", status, "The account's password only signs in; it unlocks no data."},
		{"Taking a key or a backup needs a code or a passkey from the last ten minutes.", status, "It downloads a backup while Rootwell runs, after a code from the phone, or a passkey, in the last ten minutes"},

		// What stays, and what goes out.
		{"Each record sealed under a key of its own", status, "Each record is sealed under its own key"},
		{"A file of its own, kept outside the data", status, "in its own file outside the data directory"},
		{"Sealed too, and never with that key in them", status, "all sealed, up to 64 MiB. It never holds the instance key"},
		{"The mail password and the bot's token, sealed and never shown", status, "The mail password and the bot token are sealed apart and never shown"},
		{"a file you inspect or convert does not leave your browser.", readme, "Inspect, Convert and Request work on files only inside the browser"},
		{"Rootwell keeps only its public half", invariants, "its private key never leaves the authenticator"},
		{"nothing sent to us.", readme, "Private material is never sent to Denyfirst"},
		{"Alerts 30, 14 and 7 days before", status, "30, 14 and 7 days before a certificate ends"},
		{"Locked with a password, always", status, "A key never leaves unlocked"},
		{"Where each is used, and who answers for it", status, "note where it is used and who is responsible"},
		{"alerts by e\u2011mail or Telegram.", status, "Alerts go by e-mail, Telegram or both"},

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
		{"A workflow builds each release in public and cannot sign it. The maintainer builds it again and signs only if every byte matches.", status, "a workflow builds from the signed tag and cannot sign; the maintainer rebuilds, compares and signs"},
		{"Renew by itself.", status, "Renewal through ACME, and delivery to servers: after the first release."},
		{"Rootwell makes the request and keeps its new key, and the certificate that comes back takes the old one's place.", status, "the certificate that comes back finds its key and takes the old one's place"},
		{"Ask about revocation.", status, "Does not check revocation."},
		{"Up to 500 certificates", status, "The list holds up to 500 certificates"},
		{"Up to 50 websites", status, "Up to 50 sites"},
		{"Your own Linux server", status, "rootwelld runs only on Linux"},
		{"One person signs in.", status, "One account, kept in the vault."},
		{"You can do the same, and get the same bytes.", verify, "Builds are reproducible."},
		{"AI reviewers read Rootwell before its first release, and what they found is public.", readme, "No person has audited Rootwell: AI reviewers read it before the release (what they found)."},

		// Running it.
		{"No person has audited Rootwell yet. Until a specialist has, give it only certificates and keys you can replace.", guide, "No person has audited it (what AI reviewers found): until a specialist has read how it keeps keys, give it only certificates and keys you can replace."},
		{"On a server only you administer.", guide, "Run it on a machine only you administer, and do not expose it to the internet."},
		{"Ubuntu 24.04, Debian 13 and later get Docker with it; elsewhere, install Docker 25 or later first.", guide, "On Ubuntu 24.04 or later and Debian 13 or later, install.sh installs Docker from the system's own packages. Anywhere else, install Docker 25 or later with docker compose first"},
		{`It has to print Good "rootwell-release@denyfirst.dev" signature with this key, then OK after each of two files.`, guide, `The check has to print Good "rootwell-release@denyfirst.dev" signature for releases@denyfirst.dev with ED25519 key SHA256:ut6bginhZ4lZINMSXNDv3vJ6fyvmDHhtnoBJH0/Nr9Y, then docker-compose.yml: OK and install.sh: OK.`},
		{"If not, it prints STOP and removes what it downloaded.", guide, "Otherwise it prints STOP and removes what it downloaded"},
		{"Then it shows a recovery code , once. Write it down, keep it away from the server and type SAVED.", guide, "Write it down, keep it offline and away from this server, then type SAVED"},
		{"If the key file and the code are both lost, so is every saved key.", guide, "losing both the key file and the code loses every saved certificate and key"},
		{"Run it in a terminal, as it is: sent through a pipe or into a file, it refuses, so the code never lands in one.", guide, "install.sh refuses a first install whose input or output is not the terminal"},
		{"The key is written here and not fetched", guide, "The key is written out, not fetched"},
		{"the signature counts for Rootwell's releases alone.", guide, "The signature is checked for Rootwell releases alone"},
		{"A dropped download is tried again, up to three times.", guide, "Each file is tried three times"},
		{"The install ends with this line, filled in: your name, your server's address and the port of its SSH. Keep that window open while you use Rootwell.", guide, "install.sh prints this line with your name and the server's address. Keep that window open while you use Rootwell."},
		{"Rootwell answers on the server itself and nowhere else.", guide, "Rootwell answers over HTTPS on port 4180 of the server's own loopback only."},
		{"Before it, run the one line it gives for Windows or for macOS.", guide, "install.sh printed one line for Windows and one for macOS that end it."},
		{"which only says that your computer does not know Rootwell's certificate yet.", guide, "the browser warns because Rootwell made its certificate itself and your computer does not know it yet"},
		{"It works once, for 24 hours, and a new one can always be made.", guide, "once, for 24 hours; a new one can always be made"},
		{"Create your account", setup, "Create your account</h1>"},
		{"Add Rootwell to your phone", setup, "<h1>Add Rootwell to your phone</h1>"},
		{"Save your recovery codes", setup, "<h1>Save your recovery codes</h1>"},
		{"Step 3 of 3", setup, "Step 3 of 3"},
		{"A name, and a password of at least 15 characters.", guide, "Choose a name and a password of at least 15 characters."},
		{"Ten of them. Each signs you in once without the phone.", guide, "save the ten recovery codes, which are shown only once: each stands in for the phone once"},
		{"Download a backup on the Installation page, then paste the lines of step 1 for the newer release.", guide, "Download a backup from the Installation page first. Then paste the install lines again"},
		{"They copy the vault before they change it.", guide, "it stops Rootwell and copies the vault"},
		{"The install refuses it.", guide, "install.sh refuses a release older than the one running"},
		{"you sign in again", guide, "Sessions live in memory, so everyone signs in again."},
		{"Vault, key and account", guide, "The data, the key, the account and docker-compose.override.yml stay."},
		{"They delete every certificate and key it holds.", guide, "This deletes every certificate and private key Rootwell holds."},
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

	// The front page says the same in fewer words: its card, line by line, and
	// what it says Rootwell does and never does.
	card := frontCard(t, "rootwell")
	for _, c := range []struct{ card, file, quote string }{
		{"A key never leaves unlocked", status, "A key never leaves unlocked"},
		{"Alerts 30, 14 and 7 days before the end", status, "30, 14 and 7 days before a certificate ends"},
		{"What is wrong with a website&rsquo;s chain", status, "explains its chain: missing or wrong intermediates"},
		{"Files converted inside your browser", status, "Convert a certificate, key or PFX into PEM files"},
		{"Signing in with a code or a passkey", status, "a passkey added on the Account page signs in"},
		{"Backups that never carry the key", status, "It never holds the instance key"},
	} {
		if !slices.Contains(card, c.card) {
			t.Errorf("the front page's card for Rootwell no longer says %q; hold what replaced it", c.card)
		}
		if !strings.Contains(files[c.file], c.quote) {
			t.Errorf("Rootwell's %s no longer says %q, which the front page's card rests on", c.file, c.quote)
		}
	}
	if len(card) != 6 {
		t.Errorf("the front page's card for Rootwell lists %d things, and this test holds six", len(card))
	}
	does, never := frontScope(t, "Rootwell")
	if does != "Looks only at the websites you name or watch" || never != "Lets a key out unlocked" {
		t.Errorf("the front page says Rootwell %q and never %q; hold what replaced it", does, never)
	}
	for _, quote := range []string{"Connects to a website or internal server", "after a check, Website check offers to watch the site; the Watched sites page lists them, adds one by name", "A key never leaves unlocked"} {
		if !strings.Contains(files[status], quote) {
			t.Errorf("Rootwell's %s no longer says %q, which the front page rests on", status, quote)
		}
	}

	// Its tab icon is the letter and the stop of its wordmark, the stop in the
	// colour Rootwell gives it on a dark ground. Rootwell's own still draws a
	// well; the day it draws anything else, that is this file, byte for byte.
	if !strings.Contains(raw("web/workbench/rootwell.css"), "--stop:         #959ba5;") {
		t.Error("Rootwell's stop is no longer the colour the icon here draws it in")
	}
	if own := raw("web/workbench/favicon.svg"); own != asset(t, "assets/rootwell-icon.svg") && !strings.Contains(own, `stroke="#ed4552"`) {
		t.Error("the Rootwell page's tab icon is not Rootwell's own web/workbench/favicon.svg")
	}
	// Its licence is the one named.
	if licence := raw("LICENSE"); !strings.Contains(licence, "GNU AFFERO GENERAL PUBLIC LICENSE") || !strings.Contains(licence, "Version 3") {
		t.Error("Rootwell's licence is not the AGPL-3.0 the page names")
	}

	// The first release, on both sides.
	if !strings.Contains(files[readme], "Status: the first release is v0.1.0.") {
		t.Error("Rootwell's README no longer says what its first release is; the page may be about something else")
	}
}
