package site

import (
	"encoding/xml"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/denyfirst/site/internal/promises"
)

// Each page states its own address, and its title and description are the
// same in the tags a link preview reads.
func TestEveryPageSaysWhichAddressItIs(t *testing.T) {
	for path, p := range pages {
		body := pageBody(t, path)
		for _, want := range []string{
			`<title>` + p.Title + `</title>`,
			`<link rel="canonical" href="` + SiteURL + path + `">`,
			`<meta property="og:url" content="` + SiteURL + path + `">`,
			`<meta property="og:title" content="` + p.Title + `">`,
			`<meta property="og:description" content="` + p.Description + `">`,
			`<meta property="og:site_name" content="denyfirst">`,
			`<meta property="og:image" content="` + SiteURL + p.Card + `">`,
			`<meta property="og:image:alt" content="` + p.CardAlt + `">`,
			`<meta name="description" content="` + p.Description + `">`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s does not carry %s", path, want)
			}
		}
		if !strings.Contains(p.Title, "denyfirst") {
			t.Errorf("%s is titled %q, which does not name the maker", path, p.Title)
		}
	}
}

// A crawler is told what is here: robots.txt allows it and names the
// sitemap, the sitemap is the page table, and nothing in it is a redirect.
func TestACrawlerIsToldWhatIsHere(t *testing.T) {
	robots := get(t, "/robots.txt").Body.String()
	if robots != "User-agent: *\nAllow: /\n\nSitemap: "+SiteURL+"/sitemap.xml\n" {
		t.Errorf("robots.txt is %q", robots)
	}

	var sitemap struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(get(t, "/sitemap.xml").Body.Bytes(), &sitemap); err != nil {
		t.Fatal(err)
	}
	var listed, want []string
	for _, u := range sitemap.URLs {
		listed = append(listed, u.Loc)
		w := get(t, strings.TrimPrefix(u.Loc, SiteURL))
		if w.Code != http.StatusOK {
			t.Errorf("the sitemap lists %s, which answers %d", u.Loc, w.Code)
		}
	}
	for path := range pages {
		want = append(want, SiteURL+path)
	}
	sort.Strings(want)
	if strings.Join(listed, " ") != strings.Join(want, " ") {
		t.Errorf("the sitemap lists %v, and the pages are %v", listed, want)
	}
}

// llms.txt says what the pages say and no more: every page and product, the
// contact, and sentences a test holds to.
func TestWhatLLMsTxtStatesIsSo(t *testing.T) {
	body := get(t, "/llms.txt").Body.String()
	for path, p := range pages {
		if line := "- [" + p.Title + "](" + SiteURL + path + "): " + p.Description; !strings.Contains(body, line) {
			t.Errorf("llms.txt does not carry %s", line)
		}
	}
	for _, p := range promises.Products {
		// One whose page is here has no llms.txt but this one.
		line := "- [" + p.Name + "](" + p.Home + "): " + p.What
		if p.Page == "" {
			line += " ([llms.txt](" + p.Home + "llms.txt))"
		}
		if !strings.Contains(body, line+"\n") {
			t.Errorf("llms.txt does not carry %s", line)
		}
	}
	if !strings.Contains(body, "- [Reporting a vulnerability]("+SiteURL+SecurityTxtPath+")") {
		t.Error("llms.txt does not say where a vulnerability is reported")
	}
	if !strings.Contains(body, "- [Source code](https://github.com/denyfirst)\n") {
		t.Error("llms.txt does not lead to the organisation's source, every repository of it")
	}
	coming, ok := between(body, "## Coming soon\n\nNot available yet, and no date is promised.\n", "\n## ")
	if !ok {
		t.Fatal("llms.txt does not say what is coming, and that none of it is available")
	}
	links := 0
	for _, p := range promises.Coming {
		name := p.Name
		if p.Page != "" {
			name = "[" + p.Name + "](" + SiteURL + p.Page + ")"
			links++
		}
		if !strings.Contains(coming, "- "+name+": "+p.What+"\n") {
			t.Errorf("llms.txt does not name %s as coming", p.Name)
		}
	}
	if strings.Count(coming, "](") != links {
		t.Error("llms.txt links a coming product that has no page yet")
	}

	// "This site sets no cookie, loads nothing from another server, and
	// carries no tracker": held to every address here.
	if !strings.Contains(body, "This site sets no cookie, loads nothing from another server, and carries no tracker.") {
		t.Fatal("the sentence this test holds to is gone; hold its replacement")
	}
	for _, path := range []string{"/", "/privacy", "/llms.txt", "/robots.txt", "/sitemap.xml", "/style.css", SecurityTxtPath} {
		w := get(t, path)
		if w.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s sets a cookie", path)
		}
		for _, directive := range strings.Split(w.Header().Get("Content-Security-Policy"), ";") {
			if strings.Contains(directive, "http") || strings.Contains(directive, "*") {
				t.Errorf("%s lets a browser load from elsewhere: %s", path, directive)
			}
		}
	}
}

// The privacy page carries every promise the organisation makes, each with an
// anchor that outlives its wording, and says how to check it.
func TestThePrivacyPageCarriesEveryPromise(t *testing.T) {
	body := pageBody(t, "/privacy")
	ids := map[string]bool{}
	for _, p := range promises.Organisation {
		if ids[p.ID] {
			t.Errorf("two promises are %s", p.ID)
		}
		ids[p.ID] = true
		if !strings.Contains(body, `<dt id="`+p.ID+`">`+escape(p.Says)+`</dt>`) {
			t.Errorf("the privacy page does not carry %s as it is written", p.ID)
		}
		if !strings.Contains(body, `<dd><strong>How you check it.</strong> `+escape(p.Checked)+`</dd>`) {
			t.Errorf("the privacy page does not say how to check %s", p.ID)
		}
	}
	if got := strings.Count(body, "<dt id="); got != len(promises.Organisation) {
		t.Errorf("the privacy page carries %d promises, and the organisation makes %d", got, len(promises.Organisation))
	}

	// Each product is named, with the page where it says what it adds.
	_, list, _ := strings.Cut(body, `<h2 id="products">Products</h2>`)
	for _, p := range promises.Products {
		if !strings.Contains(list, `<li><a href="`+p.Promises+`">`+p.Name+`</a> &mdash; `+escape(p.What)+`</li>`) {
			t.Errorf("the privacy page does not name %s with its promises", p.Name)
		}
	}
}

func escape(s string) string {
	return strings.NewReplacer("'", "&#39;", "&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "+", "&#43;").Replace(s)
}

// The address the front page gives is on the privacy page, with what happens
// to a letter sent to it.
func TestTheAddressTheFrontPageGivesIsOnThePrivacyPage(t *testing.T) {
	const address = "hello@denyfirst.dev"
	if !strings.Contains(pageBody(t, "/"), `href="mailto:`+address+`"`) {
		t.Fatalf("the front page does not give %s", address)
	}
	mail, ok := between(pageBody(t, "/privacy"), `<h2 id="mail">Writing to us</h2>`, "<h2")
	if !ok {
		t.Fatal("the privacy page does not say what happens to a letter")
	}
	said := strings.Join(strings.Fields(mail), " ")
	for _, want := range []string{
		`<a href="mailto:` + address + `">` + address + `</a>`,
		"with the address and headers it was sent with",
		"We use it to answer you and for nothing else",
		"it is not passed on",
		`<a href="/.well-known/security.txt">security.txt</a>`,
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the privacy page's section on mail no longer says %q", want)
		}
	}
}

// The front page's index leads to each of its sections, in order, and each
// is numbered as the index numbers it.
func TestTheFrontPagesIndexHolds(t *testing.T) {
	body := pageBody(t, "/")
	index, ok := between(body, `<nav class="hero-index" aria-label="On this page">`, "</nav>")
	if !ok {
		t.Fatal("the opening has no index of the page")
	}
	at := 0
	for i, section := range []struct{ id, name string }{
		{"products", "Products"}, {"principles", "How we work"}, {"releases", "Releases"},
		{"this-visit", "This visit"}, {"about", "The team"},
	} {
		n := "0" + strconv.Itoa(i+1)
		if link := `<a href="#` + section.id + `"><span>` + n + `</span> ` + section.name + `</a>`; !strings.Contains(index, link) {
			t.Errorf("the index does not lead to %s", link)
		}
		where := strings.Index(body, `id="`+section.id+`"`)
		if where < at {
			t.Errorf("section %s is missing, or out of the index's order", section.id)
			continue
		}
		at = where
		if _, rest, _ := strings.Cut(body[where:], `<p class="eyebrow">`); !strings.HasPrefix(rest, n+" / "+section.name+"</p>") {
			t.Errorf("section %s is not numbered %s / %s, as the index says", section.id, n, section.name)
		}
	}
}

// frontCard is what the front page's card for a product lists, a line each.
func frontCard(t *testing.T, mark string) []string {
	t.Helper()
	card, ok := between(pageBody(t, "/"), "    <li data-of=\""+mark+"\">\n", "\n    </li>")
	if !ok {
		t.Fatalf("the front page has no card for %s", mark)
	}
	const tick = `<li><svg class="rw-i" aria-hidden="true"><use href="#i-check"/></svg>`
	var lines []string
	for _, m := range regexp.MustCompile(regexp.QuoteMeta(tick)+`([^<]+)</li>`).FindAllStringSubmatch(card, -1) {
		lines = append(lines, m[1])
	}
	if n := strings.Count(card, "<li>"); n != len(lines) {
		t.Errorf("the front page's card for %s has %d lines, and this test reads %d of them", mark, n, len(lines))
	}
	return lines
}

// frontScope is what the front page says a product does and never does.
func frontScope(t *testing.T, name string) (does, never string) {
	t.Helper()
	row := regexp.MustCompile(`<strong>`+name+`</strong><small>[a-z ]+</small></span></p><span class="dn-does"><svg class="rw-i" aria-hidden="true"><use href="#i-check"/></svg>([^<]+)</span>`+
		`<span class="dn-never"><span class="visually-hidden">Never: </span><s>([^<]+)</s></span></li>`).FindAllStringSubmatch(pageBody(t, "/"), -1)
	if len(row) != 1 {
		t.Fatalf("the front page says %d times where %s stops, not once", len(row), name)
	}
	return row[0][1], row[0][2]
}

// The front page and the menu in the header name the same products, in one
// order, and say the same about each: Porch, available and linked; a product
// still being built that has a page here, with a screen and a card that say it
// is not released; and each other one, named as coming soon and linked nowhere.
func TestTheCatalogueAndTheMenuNameTheSameProducts(t *testing.T) {
	front := pageBody(t, "/")
	if len(promises.Coming) < 3 {
		t.Fatalf("%d products are coming; this test would pass over fewer than it says", len(promises.Coming))
	}
	var all, shown []string
	badge, address, status := map[string]string{}, map[string]string{}, map[string]string{}
	for _, p := range promises.Products {
		all, shown = append(all, p.Name), append(shown, p.Name)
		badge[p.Name], address[p.Name], status[p.Name] = `<span class="badge badge-live">Available</span>`, p.Home, "available"
		if p.Page != "" {
			address[p.Name] = p.Page
		}
	}
	for _, p := range promises.Coming {
		all, status[p.Name] = append(all, p.Name), "coming soon"
		if p.Page != "" {
			shown = append(shown, p.Name)
			badge[p.Name], address[p.Name], status[p.Name] = `<span class="badge">Not released yet</span>`, p.Page, "not released yet"
		}
	}
	named := func(where, pattern string, want []string) {
		t.Helper()
		var got []string
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(front, -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s names %v, not %v", where, got, want)
		}
	}
	marks := make([]string, len(shown))
	for i, name := range shown {
		marks[i] = strings.ToLower(name)
	}
	named("the window", `<label for="dn-tab-[a-z]+"><svg class="dn-mark" aria-hidden="true"><use href="#m-[a-z]+"/></svg>([^<]+)</label>`, shown)
	named("the row of screens", `<div class="rw-page dn-app dn-app-([a-z]+)[ a-z-]*" data-of="[a-z]+">`, marks)
	named("the row of cards", `<li data-of="([a-z]+)">`, marks)
	named("the list of where each tool stops", `<p class="dn-edge-who"><svg class="dn-mark" aria-hidden="true"><use href="#m-[a-z]+"/></svg><span><strong>([^<]+)</strong>`, all)

	// Each has a screen in the window and a card under it, which carry its own
	// mark, say what state it is in, and lead to its page.
	if n := strings.Count(front, "badge-live"); n != 2*len(promises.Products) {
		t.Errorf("%d places say that a product is available, and %d is, in a screen and a card", n, len(promises.Products))
	}
	for _, name := range shown {
		mark := strings.ToLower(name)
		screen, _ := between(front, `<div class="rw-page dn-app dn-app-`+mark, "</a></div>")
		card, _ := between(front, "    <li data-of=\""+mark+"\">\n", "\n    </li>")
		if !strings.Contains(screen, badge[name]) || !strings.Contains(card, badge[name]) {
			t.Errorf("a screen or a card for %s does not say %s", name, pageText(badge[name]))
		}
		if !strings.Contains(screen, `<a class="rw-b" href="`+address[name]+`">See `+name) || !strings.Contains(card, `<a class="rw-btn" href="`+address[name]+`">`) {
			t.Errorf("a screen or a card for %s does not lead to %s", name, address[name])
		}
		wordmark := regexp.MustCompile(`<h[23]>` + mark + `<span class="dn-stop(?: dn-stop-soft)?">\.</span>`)
		if !wordmark.MatchString(screen) || !wordmark.MatchString(card) || !strings.Contains(card, `<use href="#m-`+mark+`"/>`) {
			t.Errorf("a screen or a card does not name %s by its mark", name)
		}
	}
	for _, name := range all {
		if !strings.Contains(front, `<use href="#m-`+strings.ToLower(name)+`"/></svg><span><strong>`+name+`</strong><small>`+status[name]+`</small></span></p>`) {
			t.Errorf("where %s stops is said without its mark, or without that it is %s", name, status[name])
		}
	}
	for _, p := range promises.Coming {
		if card, _ := between(front, "    <li data-of=\""+strings.ToLower(p.Name)+"\">\n", "\n    </li>"); p.Page != "" && !strings.Contains(pageText(card), p.What) {
			t.Errorf("the front page's card for %s does not say what the catalogue says it is for", p.Name)
		}
	}

	// The others are a line each in the list under the cards, in its order, and
	// none of them is a link.
	soon, ok := between(front, `<div class="dn-soon">`, "</div>")
	if !ok {
		t.Fatal("the front page does not say what is coming")
	}
	if !strings.Contains(soon, `<h3>Coming soon</h3>`) ||
		!strings.Contains(front, soon+"</div>\n"+`  <p class="rw-comment">Porch and Rootwell are available today. No date is promised for the others.</p>`) {
		t.Error("the front page does not say its coming products are not available, and that no date is promised")
	}
	at, lines := 0, 0
	for _, p := range promises.Coming {
		if p.Page != "" {
			if strings.Contains(soon, ">"+p.Name+"<") {
				t.Errorf("the front page names %s both in a card and among what is coming", p.Name)
			}
			continue
		}
		lines++
		item := `<li><strong>` + p.Name + `</strong><p>` + escape(p.What) + `</p></li>`
		where := strings.Index(soon, item)
		if where < at {
			t.Errorf("the front page does not carry %s, or not in the list's order", item)
			continue
		}
		at = where
	}
	if n := strings.Count(soon, "<li>"); n != lines {
		t.Errorf("the front page names %d coming products, and %d have no page of their own", n, lines)
	}
	if strings.Contains(soon, "<a ") {
		t.Error("the front page links a coming product that has no page yet")
	}

	for path := range pages {
		body := pageBody(t, path)
		menu, ok := between(body, `<ul class="nav-menu-list">`, "</ul>")
		if !ok {
			t.Fatalf("%s has no products menu", path)
		}
		if !strings.Contains(menu, `<a href="`+PorchURL+`/"><span class="nav-menu-name">Porch</span>`) {
			t.Errorf("%s: the products menu does not lead to Porch", path)
		}
		if n := strings.Count(menu, "<li>"); n != len(promises.Products)+len(promises.Coming) {
			t.Errorf("%s: the products menu has %d entries, and there are %d products", path, n, len(promises.Products)+len(promises.Coming))
		}
		var listed []string
		for _, m := range regexp.MustCompile(`<span class="nav-menu-name">([^<]+)</span>`).FindAllStringSubmatch(menu, -1) {
			listed = append(listed, m[1])
		}
		if !slices.Equal(listed, all) {
			t.Errorf("%s: the products menu names %v, not %v", path, listed, all)
		}
		for _, p := range promises.Coming {
			entry := `<li><span class="nav-menu-soon"><span class="nav-menu-name">` + p.Name + `</span><span class="nav-menu-note">Coming soon</span></span></li>`
			if p.Page != "" {
				// A product with a page here is drawn as Porch is, and
				// leads to that page, which says it is not released.
				entry = `<li><a href="` + SiteURL + p.Page + `"><span class="nav-menu-name">` + p.Name + `</span><span class="nav-menu-note">Not released yet</span></a></li>`
			}
			if !strings.Contains(menu, entry) {
				t.Errorf("%s: the products menu does not name %s as the catalogue does", path, p.Name)
			}
			if strings.Contains(strings.ToLower(body), strings.ToLower(p.Name)+".denyfirst.dev") {
				t.Errorf("%s links %s at an address of its own, which it does not have", path, p.Name)
			}
			if p.Page == "" && strings.Contains(body, p.Name+"</a>") {
				t.Errorf("%s links %s, which has no page yet", path, p.Name)
			}
		}
	}
}

// Each rule on the front page says how to check it.
func TestEachRuleOnTheFrontPageSaysHowToCheckIt(t *testing.T) {
	rules, ok := between(pageBody(t, "/"), `<fieldset class="bt-knock dn-rules">`, "\n  </fieldset>")
	if !ok {
		t.Fatal("the front page has no rules")
	}
	parts := strings.Split(rules, `<div class="bt-knock-one dn-rule-`)[1:]
	if len(parts) != 3 {
		t.Errorf("the front page shows %d rules, and says it has three", len(parts))
	}
	for i, want := range []struct{ id, says string }{{"evidence", "Evidence first."}, {"yours", "Your data stays with you."}, {"scope", "A clear scope."}} {
		if i >= len(parts) {
			break
		}
		if !strings.HasPrefix(parts[i], want.id+`">`) || !strings.Contains(parts[i], "<h3>"+want.says+"</h3>") {
			t.Errorf("rule %d is not %q", i+1, want.says)
		}
		if n := strings.Count(parts[i], `<p class="dn-check"><b>How you check it</b>`); n != 1 {
			t.Errorf("the rule %q says %d times how to check it, not once", want.says, n)
		}
	}
	if !strings.Contains(rules, `href="https://github.com/denyfirst/porch/blob/main/docs/checks.md"`) {
		t.Error("the rule about scope does not link the document that lists every connection")
	}
}

// What the front page says anybody is answered is what this server answers.
// The page quotes it, with an ellipsis where it leaves something out, so each
// quoted part is read against the response, in its order.
func TestTheAnswersOnTheFrontPageAreOurs(t *testing.T) {
	body := pageBody(t, "/")
	shown := map[string][2]string{}
	for _, m := range regexp.MustCompile(`<div class="dn-hear dn-hear-([a-z]+)"><h4>You ask</h4><pre class="dn-cmd">([^<]+)</pre><h4>The answer</h4><p class="dn-ans">(.*?)</p>`).FindAllStringSubmatch(body, -1) {
		shown[m[1]] = [2]string{m[2], pageText(strings.ReplaceAll(m[3], "<br>", "\u2026"))}
	}
	if len(shown) != 4 {
		t.Fatalf("the front page shows %d questions with their answers, not four: %v", len(shown), shown)
	}
	header := func(target, name string) string { return name + ": " + get(t, target).Header().Get(name) }
	for id, want := range map[string]struct{ ask, answer string }{
		"page": {"curl -I https://denyfirst.dev", header("/", "Content-Security-Policy")},
		"lock": {"curl -I https://denyfirst.dev", header("/", "Strict-Transport-Security")},
		"mail": {"nslookup -type=TXT _dmarc.denyfirst.dev", dmarcRecord},
		"find": {"curl https://denyfirst.dev" + SecurityTxtPath, get(t, SecurityTxtPath).Body.String()},
	} {
		if shown[id][0] != want.ask {
			t.Errorf("the question %s is asked with %q, not %q", id, shown[id][0], want.ask)
		}
		rest, parts := want.answer, 0
		for _, part := range strings.Split(shown[id][1], "\u2026") {
			if part = strings.TrimSpace(part); part == "" {
				continue
			}
			parts++
			_, after, ok := strings.Cut(rest, part)
			if !ok {
				t.Errorf("the front page says the answer to %q has %q, and it is %q", want.ask, part, want.answer)
			}
			rest = after
		}
		if parts == 0 {
			t.Errorf("the front page shows no answer to %q", want.ask)
		}
	}
	// And the policy it calls a refusal of everything is one.
	if !strings.Contains(body, `<mark>default-src &#39;none&#39;</mark>`) || !strings.Contains(body, `<mark>p=reject</mark>`) {
		t.Error("the front page no longer marks what each answer rests on")
	}
}

// dmarcRecord is the policy published at _dmarc.denyfirst.dev, but for the
// address its reports go to. No response of this server carries it, so the
// front page is held to this line, and this line to the zone once a week.
const dmarcRecord = "v=DMARC1; p=reject; adkim=s; aspf=s"

// The mail policy the front page quotes is the one in the zone. It asks the
// network, so it runs only where LIVE_DNS says to: .github/workflows/porch.yml,
// every Monday and after a deploy.
func TestTheMailPolicyInTheZoneIsTheOneWeQuote(t *testing.T) {
	// Wherever this runs, the run that asks the zone is there, and is red
	// when this test did not pass, as well as when it was not run.
	weekly := strings.Join(releaseFile(t, ".github/workflows/porch.yml"), "\n")
	for _, want := range []string{"LIVE_DNS=1 go test -count=1 -run TheMailPolicyInTheZone -v ./internal/site/", "'--- PASS: " + t.Name() + "'"} {
		if !strings.Contains(weekly, want) {
			t.Errorf("porch.yml no longer asks the zone for the policy the front page quotes: no %q", want)
		}
	}
	if os.Getenv("LIVE_DNS") == "" {
		t.Skip("LIVE_DNS is not set; the weekly run sets it")
	}
	records, err := net.LookupTXT("_dmarc.denyfirst.dev")
	if err != nil || len(records) != 1 {
		t.Fatalf("_dmarc.denyfirst.dev answers %q, %v; one record is wanted", records, err)
	}
	published := map[string]bool{}
	for _, tag := range strings.Split(records[0], ";") {
		published[strings.ReplaceAll(strings.TrimSpace(tag), " ", "")] = true
	}
	for _, tag := range strings.Split(dmarcRecord, "; ") {
		if !published[tag] {
			t.Errorf("the zone's policy has no %s, and the front page rests on it: %s", tag, records[0])
		}
	}
}

// Mohur has no page here, and what the front page says it does and never does
// is in its own README. Its repository is not public, so that is read where a
// checkout of it is named, and held as it stands here everywhere else.
func TestWhatMohurDoesIsMohursOwn(t *testing.T) {
	if does, never := frontScope(t, "Mohur"); does != "Carries messages that arrive already sealed" || never != "Lets a server read one" {
		t.Errorf("the front page says Mohur %q and never %q; hold what replaced it", does, never)
	}
	root := os.Getenv("MOHUR_CHECKOUT")
	if root == "" {
		return
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if quote := "Servers carry only ciphertext"; !strings.Contains(flat(string(readme)), quote) {
		t.Errorf("Mohur's README.md no longer says %q, which the front page rests on", quote)
	}
}

// The marks in the front page are the products' own icons, not drawings of
// them; and the screens in its window are the ones on their own pages, with
// names nobody can own.
func TestTheWindowShowsTheProductsOwnScreens(t *testing.T) {
	front := pageBody(t, "/")
	shapes := func(s string) string {
		return strings.Join(regexp.MustCompile(`<(?:rect|path|circle)[^>]*>`).FindAllString(s, -1), "")
	}
	for _, name := range []string{"rootwell", "borte", "keybash"} {
		mark, ok := between(front, `<symbol id="m-`+name+`" viewBox="0 0 32 32">`, "</symbol>")
		icon := shapes(asset(t, "assets/"+name+"-icon.svg"))
		if !ok || icon == "" || shapes(mark) != icon {
			t.Errorf("the mark of %s in the front page is not its icon", name)
		}
	}
	for _, name := range []string{"porch", "mohur"} {
		mark, _ := between(front, `<symbol id="m-`+name+`" viewBox="0 0 32 32">`, "</symbol>")
		if !strings.HasPrefix(mark, `<rect width="32" height="32" rx="7" fill="#16181d"/><path fill="#f0f0f2" d="`) || shapes(mark) != mark || strings.Count(mark, "<") != 3 {
			t.Errorf("the mark of %s is not a letter and a stop on the ground the others have", name)
		}
	}

	same := func(name string, change *strings.Replacer, parts ...[2]string) {
		t.Helper()
		page := change.Replace(pageBody(t, "/"+name))
		for _, p := range parts {
			ours, ok := between(front, p[0], p[1])
			theirs, ok2 := between(page, p[0], p[1])
			if !ok || !ok2 || flat(ours) != flat(theirs) {
				t.Errorf("the front page's screen of %s is not the one on its own page, from %s", name, p[0])
			}
		}
	}
	same("borte", strings.NewReplacer("gate.<wbr>example.<wbr>org", "office.<wbr>example"),
		[2]string{`<p class="bt-tally">`, "</p>"}, [2]string{`<fieldset class="bt-whos">`, "</fieldset>"}, [2]string{`<div class="bt-door">`, "</div>"},
		[2]string{`<ul class="bt-where">`, "</ul>"}, [2]string{`<p class="bt-says"`, "</p>"})
	same("rootwell", strings.NewReplacer(".example.com", ".example"), [2]string{`<div class="rw-tiles">`, "</div>\n"}, [2]string{`<p class="rw-row rw-row-top"`, "</p>"})
	// There web-01 opens its files too, on a page the front page's screen has not.
	files, ok := between(pageBody(t, "/keybash"), `<span class="rw-press-in"><input type="radio" name="kb-page" id="kb-page-files-card"`, "Files</span></span>")
	if !ok {
		t.Fatal("Keybash's page no longer opens a server's files from its card")
	}
	same("keybash", strings.NewReplacer(`<span class="rw-press-in"><input type="radio" name="kb-page" id="kb-page-files-card"`+files+"Files</span></span>", ""),
		[2]string{`</span>Production<small>`, "</ul>"}, [2]string{`</span>Office<small>`, "</ul>"},
		[2]string{`<div class="kb-screen kb-session kb-open-web">`, "</pre>"}, [2]string{`<div class="kb-screen kb-session kb-open-db">`, "</pre>"},
		[2]string{`<div class="kb-screen kb-session kb-open-nas">`, "</pre>"}, [2]string{`<div class="kb-screen kb-session kb-open-desk">`, `<div class="kb-task">`})
	listed := func(s string) string {
		list, _ := between(s, `<ul class="rw-rows">`, "</ul>")
		// There a row opens, and has an arrow that says so.
		return flat(regexp.MustCompile(`<input [^>]*>|\.com|<svg class="rw-i" aria-hidden="true"><use href="#i-chev"/></svg>`).ReplaceAllString(list, ""))
	}
	if got, want := listed(front), listed(pageBody(t, "/rootwell")); got == "" || got != want {
		t.Errorf("the front page's certificates are not the ones on Rootwell's page:\n%s\n%s", got, want)
	}

	// The names in it are made up, the page says so, and none can be bought:
	// .example is kept for this (RFC 2606).
	window, _ := between(front, `<div class="rw-win dn-win">`, `<p class="rw-how rw-comment">Press the tabs. The names in them are made up;`)
	if window == "" {
		t.Fatal("the front page no longer says that the names in its window are made up")
	}
	for _, m := range regexp.MustCompile(`\b[a-z0-9-]+(?:\.[a-z0-9-]+)*\.(?:com|org|net|dev|io|local)\b`).FindAllString(strings.ReplaceAll(window, "<wbr>", ""), -1) {
		if m != "porch.denyfirst.dev" {
			t.Errorf("the window shows %s, a name somebody can own", m)
		}
	}
}

// What can be pressed on the front page is radio buttons and the stylesheet.
// Each group opens on one choice, and what a press opens is shown by that
// press alone; a browser that cannot tell which is pressed is shown it all.
func TestTheFrontPageIsTheStylesheetAlone(t *testing.T) {
	main, ok := between(pageBody(t, "/"), "<main>", "</main>")
	if !ok {
		t.Fatal("the front page has no main")
	}
	// Its one script draws the lens, and is held on its own.
	main = strings.Replace(main, `<script src="/hero.js" defer></script>`, "", 1)
	ids := pressed(t, main, "dn|rw|bt|kb", map[string]choice{
		"dn-tab": {4, "porch"}, "dn-rule": {3, "evidence"}, "dn-ask": {4, "page"}, "dn-byte": {2, "same"},
		"rw-show": {4, "all"}, "bt-who": {5, "ada"}, "kb-open": {8, "none"},
	})
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	pressing := ""
	for _, b := range regexp.MustCompile(`(?s)@supports selector\(:has\(\*\)\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		pressing += b[1]
	}
	for id := range ids {
		group, value, _ := strings.Cut(strings.TrimPrefix(id, "dn-"), "-")
		var rules []string
		switch {
		case !strings.HasPrefix(id, "dn-"):
			continue // Rootwell's, Borte's and Keybash's own, held on their pages.
		case group == "tab":
			rules = []string{".dn-win:not(:has(#" + id + ":checked)) .dn-at-" + value, ".dn-win:not(:has(#" + id + ":checked)) .dn-app-" + value}
		case group == "rule":
			rules = []string{".dn-rules:not(:has(#" + id + ":checked)) .dn-rule-" + value}
		case group == "ask":
			rules = []string{".dn-ask:not(:has(#" + id + ":checked)) .dn-hear-" + value}
		case value == "odd":
			rules = []string{".dn-build:not(:has(#" + id + ":checked)) .dn-odd", ".dn-build:has(#" + id + ":checked) .dn-same"}
		default:
			continue // Nothing changed is what is not one byte changed.
		}
		for _, rule := range rules {
			if !strings.Contains(pressing, rule+",\n") && !strings.Contains(pressing, rule+" {") {
				t.Errorf("what %s shows is shown whatever is pressed: no %q", id, rule)
			}
			if shown := rule[strings.LastIndex(rule, ".")+1:]; !strings.Contains(main, " "+shown+`"`) && !strings.Contains(main, " "+shown+" ") && !strings.Contains(main, `"`+shown+`"`) {
				t.Errorf("%s shows %s, which is not on the page", id, shown)
			}
		}
	}
	if n := strings.Count(sheet, ".dn-") - strings.Count(pressing, ".dn-"); n < 100 {
		t.Errorf("the front page's part of the stylesheet has %d rules outside what follows a press; the check reads too little", n)
	}
	// A radio button here lies unseen over its words, so where the keyboard
	// stands is drawn on it, for every group.
	for _, ring := range []string{".rw-key input:focus-visible", ".rw-app input:focus-visible", ".dn-tab input:focus-visible", ".dn-say input:focus-visible"} {
		rule := regexp.MustCompile(regexp.QuoteMeta(ring) + `(?:,\n[^{}]*)? \{([^}]*)\}`).FindStringSubmatch(sheet)
		if rule == nil || !strings.Contains(rule[1], "outline: 2px solid var(--link);") {
			t.Errorf("%s does not show where the keyboard stands", ring)
		}
	}
	if n := strings.Count(main, `aria-live="polite"`); n != 3 {
		t.Errorf("%d parts of the page say that they changed, not the rules, the release and who reaches what", n)
	}
}

// The policy beside the receipt is the one the page is served under.
func TestTheFrontPagesPolicyHolds(t *testing.T) {
	res := get(t, "/")
	body := res.Body.String()
	policy, ok := between(body, `<ol class="policy-rules" aria-label="The policy this page is served under">`, "</ol>")
	if !ok {
		t.Fatal("the front page has no policy beside its receipt")
	}
	line := func(verb, what, why string) string {
		return `<li><span class="policy-` + verb + `">` + verb + `</span> <span class="policy-what">` + what +
			`</span> <span class="policy-why"><span aria-hidden="true">#</span> ` + why + `</span></li>`
	}
	want := []string{
		line("deny", "cookies", "no Set-Cookie, ever"),
		line("deny", "trackers", "none in the page"),
		line("deny", "other servers", "CSP default-src &#39;none&#39;"),
		line("deny", "fingerprinting", "no canvas, no font probing"),
		line("deny", "accounts, telemetry", "nothing to sign up for"),
		line("allow", "what you can check", "released code is public"),
	}
	if got := strings.Count(policy, "<li>"); got != len(want) {
		t.Errorf("the policy has %d lines, want %d", got, len(want))
	}
	for _, l := range want {
		if !strings.Contains(policy, l) && !strings.Contains(policy, strings.ReplaceAll(l, "&#39;", "'")) {
			t.Errorf("the policy does not say %s", l)
		}
	}
	if strings.Index(policy, `policy-allow`) < strings.LastIndex(policy, `policy-deny`) {
		t.Error("the policy allows before it has finished denying")
	}
	if !strings.Contains(body, `<figcaption>Deny first, then allow only what is needed. That is where our name is from.</figcaption>`) {
		t.Error("the policy does not say what it has to do with our name")
	}
	// It stands beside the receipt that shows what the visit took.
	visit, _ := between(body, `<div class="dn-visit">`, "\n</section>")
	if !strings.Contains(visit, policy) || !strings.Contains(visit, `<article class="slip"`) {
		t.Error("the policy and the receipt for the visit do not stand side by side")
	}

	// Each line, against the response.
	if res.Header().Get("Set-Cookie") != "" {
		t.Error("the policy says no cookie is set, and the front page sets one")
	}
	if csp := res.Header().Get("Content-Security-Policy"); !strings.HasPrefix(csp, "default-src 'none';") || strings.Contains(csp, "http") {
		t.Errorf("the policy says other servers are denied, and the page's CSP is %q", csp)
	}
	if strings.Contains(body, "<form") || strings.Contains(body, `type="password"`) {
		t.Error("the policy says there is nothing to sign up for, and the page asks for something")
	}
	scripts := regexp.MustCompile(`<script src="(/[a-z]+\.js)"`).FindAllStringSubmatch(body, -1)
	if len(scripts) == 0 {
		t.Fatal("the front page loads no script, and this check would pass by reading nothing")
	}
	for _, m := range scripts {
		src := get(t, m[1]).Body.String()
		for _, probe := range []string{"canvas", "getContext", "toDataURL", "measureText", "document.fonts", "navigator.",
			"screen.", "AudioContext", "WebGL", "RTCPeerConnection", "getBattery", "deviceMemory", "hardwareConcurrency"} {
			if strings.Contains(src, probe) {
				t.Errorf("the policy says no fingerprinting, and %s uses %s", m[1], probe)
			}
		}
	}
}

// The receipt counts what the page took, and the count is right.
func TestTheReceiptIsTrue(t *testing.T) {
	w := get(t, "/")
	body := w.Body.String()

	slip, _ := between(body, `<article class="slip"`, "</article>")
	rows := map[string]string{}
	for _, m := range regexp.MustCompile(`<div><dt>([^<]+)</dt><dd>([^<]+)</dd></div>`).FindAllStringSubmatch(slip, -1) {
		rows[m[1]] = m[2]
	}
	want := map[string]string{
		"Cookies set": "0", "Trackers": "0", "Other servers asked": "0", "Files loaded": "6",
		"Kept in your cache": "0", "Told to the next site": "nothing",
		"Recorded about you": "nothing", "Total collected": "0",
	}
	if len(rows) != len(want) {
		t.Errorf("the receipt has %d lines, want %d: %v", len(rows), len(want), rows)
	}
	for line, want := range want {
		if rows[line] != want {
			t.Errorf("the receipt says %s %q, want %q", line, rows[line], want)
		}
	}

	// The page, what it links to load, and the one icon a browser asks for.
	var loads []string
	for _, pattern := range []string{`<link rel="stylesheet" href="([^"]+)"`, `<link rel="preload" href="([^"]+)"`, `<script src="([^"]+)"`} {
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(body, -1) {
			loads = append(loads, m[1])
		}
	}
	icons := regexp.MustCompile(`<link rel="(?:icon|apple-touch-icon)" href="([^"]+)"`).FindAllStringSubmatch(body, -1)
	if len(icons) == 0 {
		t.Fatal("the front page links no icon")
	}
	if got := strconv.Itoa(1 + len(loads) + 1); got != rows["Files loaded"] {
		t.Errorf("the page loads %s files, and the receipt says %s: %v", got, rows["Files loaded"], loads)
	}
	// The rule about your data lists the same files by name, as a browser's
	// network panel does, and counts them as the receipt does.
	panel, _ := between(body, `<div class="dn-net">`, "\n          </div>")
	var listed []string
	for _, m := range regexp.MustCompile(`<li><strong>([^<]+)</strong><span>[a-z]+</span><em>denyfirst\.dev</em></li>`).FindAllStringSubmatch(panel, -1) {
		listed = append(listed, m[1])
	}
	taken := []string{"denyfirst.dev", strings.TrimPrefix(icons[0][1], "/")}
	for _, path := range loads {
		taken = append(taken, strings.TrimPrefix(path, "/"))
	}
	slices.Sort(listed)
	slices.Sort(taken)
	if !slices.Equal(listed, taken) {
		t.Errorf("the front page lists the files %v, and it takes %v", listed, taken)
	}
	if foot := `<span><b>` + rows["Files loaded"] + `</b> files from us</span><span><b>0</b> from anybody else</span><span><b>0</b> cookies</span>`; !strings.Contains(panel, foot) {
		t.Error("the list of files is not counted as the receipt counts it")
	}
	for _, m := range icons {
		loads = append(loads, m[1])
	}
	for _, path := range append([]string{"/"}, loads...) {
		if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
			t.Errorf("the front page loads %s, which is not this site", path)
			continue
		}
		r := get(t, path)
		if r.Code != http.StatusOK {
			t.Errorf("%s answers %d", path, r.Code)
		}
		if c := r.Header().Get("Set-Cookie"); c != "" {
			t.Errorf("%s sets a cookie: %s", path, c)
		}
		if c := r.Header().Get("Cache-Control"); c != "no-store" {
			t.Errorf("%s may be kept: Cache-Control %q", path, c)
		}
	}

	// Kept in your cache: nothing, by the header; and nothing in storage but
	// the one word the switch remembers.
	for _, name := range []string{"assets/theme.js", "assets/hero.js", "assets/copy.js"} {
		src := asset(t, name)
		for _, banned := range []string{"document.cookie", "sessionStorage", "indexedDB", "fetch(", "XMLHttpRequest", "sendBeacon", "WebSocket", "EventSource", "navigator.serviceWorker"} {
			if strings.Contains(src, banned) {
				t.Errorf("%s uses %s, which the receipt says nothing of", name, banned)
			}
		}
	}
	for _, name := range []string{"assets/hero.js", "assets/copy.js"} {
		if strings.Contains(asset(t, name), "localStorage") {
			t.Errorf("%s stores something, and the receipt says the page keeps nothing", name)
		}
	}

	if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy is %q, so the next site is told where its visitor came from", got)
	}

	tail, _ := between(body, `<dl class="slip-rows slip-total">`, "</article>")
	if strings.Count(tail, "<p") != 1 || !strings.Contains(tail, `<p class="slip-foot">No copy of this receipt was kept.</p>`) {
		t.Errorf("the receipt carries more than its foot after the total:\n%s", tail)
	}
}

// The page ends on the sign-up it declines, and asks for nothing.
func TestTheFrontPageAsksForNothing(t *testing.T) {
	body := pageBody(t, "/")
	end, ok := between(body, `<section class="band" id="no-sign-up">`, "</section>")
	if !ok {
		t.Fatal("the front page does not end on the sign-up it declines")
	}
	if !strings.Contains(end, "We don&rsquo;t need your email, your name, or\n      anything else about you.") {
		t.Error("the ending no longer says what it does not need")
	}
	text, drawing, ok := strings.Cut(end, `<div class="sign-up" aria-hidden="true">`)
	if !ok {
		t.Fatal("the drawn sign-up is missing, or read aloud")
	}
	if n := strings.Count(end, "<a "); n != 1 {
		t.Errorf("the ending carries %d links; it should carry one, the mail link beside the drawing", n)
	}
	if !strings.Contains(text, `<a class="farewell-field" href="mailto:hello@denyfirst.dev">`) {
		t.Error("the text beside the drawing does not give our address")
	}
	if !strings.Contains(drawing, `<span class="sign-up-stamp">Denied</span>`) || !strings.Contains(drawing, `<span class="sign-up-address">you@example.com</span>`) {
		t.Error("the drawn sign-up is not stamped")
	}
	if strings.Contains(end, "<input") {
		t.Error("the ending carries something to press")
	}
	// What the page does have to press is radio buttons, which send nothing.
	if n := strings.Count(body, "<input"); n == 0 || n != strings.Count(body, `<input type="radio" name="`) {
		t.Errorf("the front page carries %d inputs, and not all of them are radio buttons", n)
	}
	for _, control := range []string{"<form", "<textarea", "<select", "contenteditable", "tabindex"} {
		if strings.Contains(body, control) {
			t.Errorf("the front page carries %s, and says it needs nothing about the reader", control)
		}
	}
	if n := strings.Count(body, `href="#products"`); n != 1 {
		t.Errorf("the front page leads to its products %d times; the index under the opening is enough", n)
	}
}

// The front page says who this is to a search engine with what it already
// shows, and claims nothing it does not.
func TestTheFrontPageSaysWhoItIs(t *testing.T) {
	home := pageBody(t, "/")
	prop := func(name string) []string {
		var out []string
		for _, m := range regexp.MustCompile(`itemprop="`+name+`"(?: (?:content|href)="([^"]*)")?`).FindAllStringSubmatch(home, -1) {
			out = append(out, m[1])
		}
		return out
	}
	if strings.Count(home, `itemtype="https://schema.org/Organization"`) != 1 {
		t.Error("the front page does not say once that it is an organisation's")
	}
	for name, want := range map[string]string{"name": "denyfirst", "url": SiteURL + "/", "sameAs": "https://github.com/denyfirst"} {
		if got := prop(name); len(got) != 1 || got[0] != want {
			t.Errorf("the organisation's %s is %q, want %q", name, got, want)
		}
	}
	if logo := prop("logo"); len(logo) != 1 || !strings.HasPrefix(logo[0], SiteURL+"/") {
		t.Errorf("the organisation's logo is %q", logo)
	} else if w := get(t, strings.TrimPrefix(logo[0], SiteURL)); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("the organisation's logo %s answers %d %s", logo[0], w.Code, w.Header().Get("Content-Type"))
	}
	if !strings.Contains(home, `<p class="band-prose" itemprop="description">denyfirst is an independent team`) {
		t.Error("the organisation is not described by the sentence the page says it in")
	}
	for path := range pages {
		body := pageBody(t, path)
		for _, never := range []string{"application/ld+json", "aggregateRating", `itemprop="review`, "ratingValue"} {
			if strings.Contains(body, never) {
				t.Errorf("%s carries %s", path, never)
			}
		}
	}
}

// The front page states facts about Porch and its repository: its key, its
// licence, its dependencies, how a release is made, what it checks, and what
// its report says. Those files are in Porch's repository, not this one, so they are read
// from a checkout of it named by PORCH_CHECKOUT; CI makes one and this test
// must then run, which the workflow checks.
func TestTheFrontPagesFactsAboutPorchHold(t *testing.T) {
	root := os.Getenv("PORCH_CHECKOUT")
	if root == "" {
		t.Skip("PORCH_CHECKOUT names no checkout of denyfirst/porch; CI sets it")
	}
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("the front page relies on %s in Porch's repository: %v", name, err)
		}
		return string(body)
	}
	body := pageBody(t, "/")

	const repo = "https://github.com/denyfirst/porch/blob/main/"
	const key = "SHA256:ut6bginhZ4lZINMSXNDv3vJ6fyvmDHhtnoBJH0/Nr9Y"
	for _, line := range []struct{ term, file, says string }{
		{"Known by", "docs/verify.md", "<code>" + key + "</code>"},
		{"Releases", "docs/verify.md", "Signed and reproducible"},
		{"Licence", "LICENSE", "AGPL-3.0"},
		{"Dependencies", "go.mod", "None"},
	} {
		if want := "<dt>" + line.term + `</dt><dd><a href="` + repo + line.file + `">` + line.says + "</a></dd>"; !strings.Contains(body, want) {
			t.Errorf("the team's card does not say %s", want)
		}
		read(line.file)
	}
	if !strings.Contains(body, "<dt>Investors</dt><dd>None</dd>") {
		t.Error("the team's card does not say it has no investors")
	}
	// Porch's releases are signed in Porch's own namespace from v0.46.0, and
	// its guide checks in it.
	verify := read("docs/verify.md")
	if !strings.Contains(verify, "Good \"porch-release@denyfirst.dev\" signature for releases@denyfirst.dev with ED25519 key "+key) {
		t.Error("the key on the team's card is not the one Porch's verification guide expects")
	}
	if !strings.Contains(verify, "Builds are reproducible.") {
		t.Error("Porch's docs/verify.md no longer says how a release is rebuilt")
	}
	if licence := read("LICENSE"); !strings.Contains(licence, "GNU AFFERO GENERAL PUBLIC LICENSE") || !strings.Contains(licence, "Version 3") {
		t.Error("Porch's licence is not the AGPL-3.0 the card names")
	}
	if strings.Contains(read("go.mod"), "require") {
		t.Error("Porch's go.mod requires a module, and the card says there are no dependencies")
	}
	if !strings.Contains(strings.Join(strings.Fields(read("SECURITY.md")), " "), "This is an unfunded project") {
		t.Error("Porch's SECURITY.md no longer says the project is unfunded, and the card says it has no investors")
	}
	// And the fingerprint Porch's SECURITY.md publishes is the one this site's
	// security.txt gives and its key has: the two places a reporter is told to
	// compare, kept in two repositories, so that whoever took this domain
	// could not change both. Until v0.37.0 Porch served the key and the file
	// too, and held them to its SECURITY.md itself.
	if !strings.Contains(strings.Join(strings.Fields(read("SECURITY.md")), ""), PGPFingerprint) {
		t.Errorf("Porch's SECURITY.md does not carry the fingerprint %s that security.txt gives", PGPFingerprint)
	}

	guide := strings.Join(strings.Fields(read("docs/releasing.md")), " ")
	made, ok := between(body, `<section class="band rw-band band-tint" id="releases">`, "</section>")
	if !ok {
		t.Fatal("the front page does not say how a release reaches a reader")
	}
	for _, step := range []struct{ title, says, file, guide string }{
		{"Tag signed", "By the maintainer: <code>git tag -s</code>", "", "| Signed tag | Which commit is being released, and by whom |"},
		{"Built in public", "By <code>build-release.yml</code>, which cannot sign", ".github/workflows/build-release.yml", "in a public log, and cannot sign"},
		{"Compared, then signed", "By <code>release.ps1</code>, into <code>SHA256SUMS.sig</code>", "scripts/release.ps1", "Any difference refuses the signature"},
		{"Repeated, then yours", `By <code>reproduce.yml</code>, and by you: <a href="` + repo + `docs/verify.md">verify a release</a>`, ".github/workflows/reproduce.yml", "A machine that is not the maintainer's rebuilds the same bytes"},
	} {
		if row := "</svg><strong>" + step.title + "</strong>" + step.says + "</li>"; !strings.Contains(made, row) {
			t.Errorf("the front page does not say of a release %s", row)
		}
		if !strings.Contains(guide, step.guide) {
			t.Errorf("Porch's docs/releasing.md no longer says %q, which the line %q stands on", step.guide, step.title)
		}
		if step.file != "" {
			read(step.file)
		}
	}
	// The three stops, with one byte changed and without. It said that no one
	// of us can ship alone until 2026-12-22, and Porch's guide says what is
	// true instead: whoever controls the maintainer's machine can.
	for _, line := range []struct{ page, guide string }{
		{"A release is signed only if two builds, made apart, are the same to the byte.", "Any difference refuses the signature"},
		{"<h3><b>1</b>Built in public</h3>", "in a public log, and cannot sign"},
		{"<strong>A workflow builds it</strong><span>and holds no key to sign with</span>", "a workflow builds from the tagged source on a machine the maintainer does not control, in a public log, and cannot sign"},
		{"<h3><b>2</b>Built again, and compared</h3>", "it rebuilds every artifact from the tag and compares"},
		{`<strong>The maintainer builds it too</strong><span class="dn-same">every byte the same</span><span class="dn-odd">not the same bytes</span>`, "it rebuilds every artifact from the tag and compares"},
		{`<span class="rw-pill rw-pill-good dn-same">Signed</span><span class="rw-pill rw-pill-bad dn-odd">Not signed</span>`, "Any difference refuses the signature"},
		{"<h3><b>3</b>Built once more</h3>", "rebuilds on a runner and compares"},
		{`<div class="rw-empty dn-odd">Nothing is published</div>`, "Any difference refuses the signature"},
		{"<strong>Another workflow repeats it</strong><span>after it is published</span>", "rebuilds on a runner and compares"},
	} {
		if !strings.Contains(made, line.page) {
			t.Errorf("the front page does not say %q", line.page)
		}
		if !strings.Contains(guide, line.guide) {
			t.Errorf("Porch's docs/releasing.md no longer says %q, which %q stands on", line.guide, line.page)
		}
	}
	if strings.Contains(body, "ship alone") {
		t.Error("the front page promises that no one can make a release alone, which nothing enforces")
	}

	// What Porch checks, does and never does.
	card, readme, checks := frontCard(t, "porch"), strings.Join(strings.Fields(read("README.md")), " "), strings.Join(strings.Fields(read("docs/checks.md")), " ")
	for _, c := range []struct{ card, quote string }{
		{"TLS and certificates", "| TLS |"},
		{"Website: HTTPS, HSTS, headers", "HSTS"},
		{"Mail: SPF, DKIM, DMARC, MTA-STS", "| Mail | SPF, DKIM, DMARC, MTA-STS"},
		{"DNS: name servers and DNSSEC", "| DNS | name servers, delegation, DNSSEC"},
		{"SSH, before any login", "SSHFP, before any login |"},
		{"Names under your domain", "| Names |"},
	} {
		if !slices.Contains(card, c.card) {
			t.Errorf("the front page's card for Porch no longer says %q; hold what replaced it", c.card)
		}
		if !strings.Contains(readme, c.quote) {
			t.Errorf("Porch's README.md no longer says %q, which the front page's card rests on", c.quote)
		}
	}
	if len(card) != 6 {
		t.Errorf("the front page's card for Porch lists %d things, and this test holds six", len(card))
	}
	does, never := frontScope(t, "Porch")
	if does != "Reads what a server shows any visitor" || never != "Tries an exploit or a password" {
		t.Errorf("the front page says Porch %q and never %q; hold what replaced it", does, never)
	}
	if !strings.Contains(checks, "no exploit is sent, no password is tried") {
		t.Error("Porch's docs/checks.md no longer says it sends no exploit and tries no password")
	}

	// The findings and the questions in its window are the ones it gives.
	screen, _ := between(body, `<div class="rw-page dn-app dn-app-porch" data-of="porch">`, `<div class="rw-page dn-app dn-app-rootwell`)
	advice, front := read("internal/policy/advice.go"), read("internal/web/assets/porch.html")
	for _, finding := range []struct{ title, fix, file, source string }{
		{"TLS 1.0 and TLS 1.1 are deprecated", "Accept TLS 1.2 and TLS 1.3 and nothing older.", "internal/policy/policy.go", `"TLS 1.0 and TLS 1.1 are deprecated"`},
		{"MySQL (3306) answers to anybody on the internet", "Close the port to the internet: bind the service to localhost or a private network", "internal/policy/exposure.go", `" to anybody on the internet"`},
		{"The DMARC policy asks receivers to do nothing", "Publish a DMARC policy that asks receivers to act on mail that fails it.", "internal/policy/mail.go", `"The DMARC policy asks receivers to do nothing"`},
	} {
		if !strings.Contains(screen, "<strong>"+finding.title+"</strong>") || !strings.Contains(screen, "<b>How to fix</b>"+finding.fix) {
			t.Errorf("the window does not show %q and how to fix it", finding.title)
		}
		if !strings.Contains(advice, finding.fix) || !strings.Contains(read(finding.file), finding.source) {
			t.Errorf("Porch no longer says %q, or how to fix it, as the window does", finding.title)
		}
	}
	asked := regexp.MustCompile(`<li class="dn-is-[a-z]+"><span>([^<]+)</span><b>(?:Yes|No|Partly)</b></li>`).FindAllStringSubmatch(screen, -1)
	if len(asked) != 5 {
		t.Errorf("the window shows %d questions with their answers, and Porch answers five", len(asked))
	}
	for _, q := range asked {
		if !strings.Contains(front, q[1]) {
			t.Errorf("Porch's own front page no longer asks %q", q[1])
		}
	}
}

// The lens over the opening is decoration: it reads where the pointer is,
// keeps nothing, sends nothing, and does nothing where it would be a nuisance.
func TestTheHeroLensIsDecorationAndNothingMore(t *testing.T) {
	js := asset(t, "assets/hero.js")
	for _, want := range []string{
		`"(hover: hover) and (pointer: fine)"`,
		`"(prefers-reduced-motion: reduce)"`,
		`lens.style.setProperty("--lens-x", x + "px");`,
		`hero.classList.remove("hero-lit")`,
		"window.requestAnimationFrame(",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("hero.js no longer contains %q", want)
		}
	}
	for _, never := range []string{"fetch(", "XMLHttpRequest", "sendBeacon", "localStorage", "sessionStorage", "document.cookie", "innerHTML", `setAttribute("style"`} {
		if strings.Contains(js, never) {
			t.Errorf("hero.js contains %q, and decoration has no business doing so", never)
		}
	}
	css := stylesheet(t)
	for _, want := range []string{"@property --lens-r {", "initial-value: 0px;", ".hero-lit .hero-lens { --lens-r: 15rem; }", "pointer-events: none;"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css no longer contains %q", want)
		}
	}
	for path := range pages {
		body := pageBody(t, path)
		if carries, front := strings.Contains(body, `<script src="/hero.js" defer></script>`), path == "/"; carries != front {
			t.Errorf("%s: loads hero.js %v, want %v", path, carries, front)
		}
	}
	lens, ok := between(pageBody(t, "/"), `<div class="hero-lens" aria-hidden="true">`, "</div>")
	if !ok || !strings.Contains(lens, "Look closer.") {
		t.Errorf("the lens is missing, read aloud, or without its quiet words: %s", lens)
	}
}

// The switch is a mark that says what pressing it does, and keeps the name a
// screen reader announces.
func TestTheColourSwitchIsAMarkAndKeepsItsName(t *testing.T) {
	src := asset(t, "assets/theme.js")
	for _, want := range []string{
		`const TO_DARK = "M12 4a8 8 0 0 1 0 16Z";`,
		`const TO_LIGHT = "M12 4a8 8 0 0 0 0 16Z";`,
		`half.setAttribute("d", toLight ? TO_LIGHT : TO_DARK);`,
		"\n    button.setAttribute(\"aria-label\",\n",
		`window.localStorage.setItem(KEY, next);`,
		// The page follows the system until the switch is used, and the
		// switch has to say so when the system changes under it.
		`if (system && system.addEventListener) system.addEventListener("change", () => label(button));`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("theme.js no longer carries %s", want)
		}
	}
	// It stores the one word, under the one key, and reads nothing else.
	if n := strings.Count(src, "localStorage."); n != 2 {
		t.Errorf("theme.js touches storage %d times; it reads and writes the one word", n)
	}
	for path := range pages {
		body := pageBody(t, path)
		if !strings.Contains(body, `<button class="theme-toggle" id="theme-toggle" type="button" hidden>Dark</button>`) {
			t.Errorf("%s has no switch, or shows one before the script that works it", path)
		}
		if !strings.Contains(body, "<head>") || !strings.Contains(strings.SplitN(body, "</head>", 2)[0], `<script src="/theme.js"></script>`) {
			t.Errorf("%s does not load theme.js in its head, before anything is drawn", path)
		}
	}
	sheet := stylesheet(t)
	if !strings.Contains(cssRule(t, sheet, ".theme-toggle .theme-half"), "fill: currentColor") {
		t.Error("the filled half does not take the button's colour")
	}
	if rule := cssRule(t, sheet, ".theme-toggle"); !strings.Contains(rule, "width: 34px") || !strings.Contains(rule, "height: 34px") {
		t.Errorf("the switch is not a square target: %q", rule)
	}
}

// The wordmark ends in the brand's red: both halves of the name are marked up
// wherever it is written, so one rule colours them.
func TestTheWordmarkEndsInTheBrandColour(t *testing.T) {
	if !strings.Contains(cssRule(t, stylesheet(t), ".wordmark-deny, .wordmark-stop"), "color: var(--brand)") {
		t.Error("the first half and the full stop are not both the brand's red")
	}
	for path := range pages {
		body := pageBody(t, path)
		if strings.Contains(body, `<span class="wordmark-deny">deny</span>first.`) {
			t.Errorf("%s: the full stop is plain text, so no rule can colour it", path)
		}
		if n, m := strings.Count(body, `<span class="wordmark-deny">deny</span>first`), strings.Count(body, `first<span class="wordmark-stop">.</span>`); n != m || n < 2 {
			t.Errorf("%s: the name is written %d times and its stop marked %d", path, n, m)
		}
	}
}

// Each footer leads to the organisation's own documents.
func TestTheFooterLeadsToThePrivacyPageAndTheContacts(t *testing.T) {
	for path := range pages {
		foot, ok := between(pageBody(t, path), `<footer class="colophon">`, "</footer>")
		if !ok {
			t.Fatalf("%s has no footer", path)
		}
		for _, want := range []string{`<a href="` + SiteURL + `/privacy">Privacy</a>`, `<a href="` + SiteURL + SecurityTxtPath + `">Security</a>`} {
			if !strings.Contains(foot, want) {
				t.Errorf("%s: the footer does not carry %s", path, want)
			}
		}
	}
}
