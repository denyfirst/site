package site

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// mohursPolicies are the two pages, with the file each is made of here and the
// place it has in Mohur's repository.
var mohursPolicies = []struct{ path, here, there string }{
	{"/mohur/privacy", "assets/mohur-privacy.md", "docs/policies/privacy.md"},
	{"/mohur/terms", "assets/mohur-terms.md", "docs/policies/terms.md"},
}

// The app shows the same two files, offline, so a reader of either reads the
// same words. CI reads Mohur's main branch beside this one.
func TestMohursPoliciesAreItsOwnFiles(t *testing.T) {
	root := os.Getenv("MOHUR_CHECKOUT")
	if root == "" {
		t.Skip("MOHUR_CHECKOUT names no checkout of denyfirst/mohur")
	}
	for _, p := range mohursPolicies {
		theirs, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p.there)))
		if err != nil {
			t.Fatal(err)
		}
		if asset(t, p.here) != strings.ReplaceAll(string(theirs), "\r\n", "\n") {
			t.Errorf("%s is not Mohur's %s; copy it here as it is", p.here, p.there)
		}
	}
}

// Every word of both is on its page, in its order, and no word of ours is
// among them.
func TestMohursPoliciesAreShownWordForWord(t *testing.T) {
	for _, p := range mohursPolicies {
		text := asset(t, p.here)
		text = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`).ReplaceAllString(text, "$1")
		text = regexp.MustCompile(`(?m)^(?:#+ |- )`).ReplaceAllString(text, "")
		want := strings.Fields(strings.NewReplacer("**", "", "`", "").Replace(text))

		page, ok := between(pageBody(t, p.path), `<article class="lg">`, "</article>")
		if !ok {
			t.Fatalf("%s has no text", p.path)
		}
		for _, ours := range []string{`(?s)<div class="lg-side">.*?</nav>`, `(?s)<nav class="lg-nav".*?</nav>`, `<span class="rw-mark lg-dn" aria-hidden="true"><span>d<b>\.</b></span></span>`, `<wbr>`} {
			page = regexp.MustCompile(ours).ReplaceAllString(page, "")
		}
		page = regexp.MustCompile(`</?(?:p|li|h[1-3]|div|section|ul|ol|header)\b[^>]*>`).ReplaceAllString(page, " ")
		page = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(page, "")
		got := strings.Fields(strings.ReplaceAll(html.UnescapeString(page), "’", "'"))

		if len(want) < 400 || len(want) != len(got) {
			t.Errorf("%s shows %d words, and the text has %d", p.path, len(got), len(want))
		}
		for i := range min(len(want), len(got)) {
			if want[i] != got[i] {
				t.Errorf("%s shows %q where the text has %q", p.path, strings.Join(got[max(0, i-3):i+1], " "), strings.Join(want[max(0, i-3):i+1], " "))
				break
			}
		}
	}
}

// A promise keeps its address when its wording improves: the ID is what a link
// names, and each says how it is checked.
func TestMohursPromisesCanBeLinked(t *testing.T) {
	page := pageBody(t, "/mohur/privacy")
	list, ok := between(page, `<ol class="lg-rows lg-promises">`, "</ol>")
	if !ok {
		t.Fatal("the privacy page has no promises")
	}
	ids := regexp.MustCompile("ID: `([^`]+)`").FindAllStringSubmatch(asset(t, "assets/mohur-privacy.md"), -1)
	if len(ids) != 7 || !strings.Contains(pages["/mohur/privacy"].Description, "seven promises") {
		t.Errorf("there are %d promises, and the page's description says seven", len(ids))
	}
	for _, id := range ids {
		promise, ok := between(list, `<li id="`+id[1]+`"><span class="rw-mark">`, "</li>")
		if !ok {
			t.Errorf("no promise answers at #%s with its drawing", id[1])
			continue
		}
		if !strings.Contains(promise, `<div class="lg-proof"><p><strong>How you check it.</strong>`) || !strings.Contains(promise, `<a class="lg-id" href="#`+id[1]+`">`) {
			t.Errorf("the promise %s does not say how it is checked, or not by its address", id[1])
		}
	}
	if n := strings.Count(list, "<li id="); n != len(ids) {
		t.Errorf("%d promises are on the page, and the text has %d", n, len(ids))
	}
}

// The two lead to each other and back to Mohur, each says which it is and that
// Mohur is not released, and Mohur's page leads to both.
func TestMohursPoliciesAreFound(t *testing.T) {
	for _, p := range mohursPolicies {
		body := pageBody(t, p.path)
		side, ok := between(body, `<div class="lg-side">`, "</nav>")
		if !ok {
			t.Fatalf("%s does not say whose it is", p.path)
		}
		if strings.Count(side, ` aria-current="page"`) != 1 || !strings.Contains(side, `<a href="`+p.path+`" aria-current="page">`) {
			t.Errorf("%s does not say that it is the one open: %s", p.path, side)
		}
		if !strings.Contains(side, `<a href="/mohur">`) || !strings.Contains(side, "Not released yet") {
			t.Errorf("%s does not lead back to Mohur, or not as what is not released", p.path)
		}
		contents, _ := between(body, `<ul class="lg-list">`, "</ul>")
		if got, want := strings.Count(contents, `<li><a href="#`), strings.Count(body, `<section id="`); got != want || want < 7 {
			t.Errorf("%s has %d parts, and names %d of them", p.path, want, got)
		}
		if !strings.Contains(pageBody(t, "/mohur"), `<a class="text-link" href="`+p.path+`">`) {
			t.Errorf("Mohur's page does not lead to %s", p.path)
		}
	}
}

// What the app would show in another way, or not at all, is refused here
// before the site starts.
func TestAPolicyIsReadOrRefused(t *testing.T) {
	for name, text := range map[string]string{
		"no title":                      "Mohur\n\nText.\n",
		"a smaller heading":             "# T\n\n## A\n\n#### B\n",
		"a quotation":                   "# T\n\n## A\n\n> Said.\n",
		"a table":                       "# T\n\n## A\n\n| a | b |\n",
		"a numbered list":               "# T\n\n## A\n\n1. One\n",
		"another list":                  "# T\n\n## A\n\n* One\n",
		"a list in a paragraph":         "# T\n\n## A\n\nText\n- One\n",
		"a paragraph in a list":         "# T\n\n## A\n\n- One\nText\n",
		"an indented block":             "# T\n\n## A\n\n    code\n",
		"a list before the first part":  "# T\n\n- One\n\n## A\n",
		"bold that does not end":        "# T\n\n## A\n\n**Text.\n",
		"code that does not end":        "# T\n\n## A\n\n`Text.\n",
		"a link that is not to https":   "# T\n\n## A\n\n[a](http://denyfirst.dev)\n",
		"a link that is a script":       "# T\n\n## A\n\n[a](javascript:alert(1))\n",
		"a link that leaves its quotes": "# T\n\n## A\n\n[a](https://denyfirst.dev/\"onclick=\"x)\n",
		"a promise with no ID":          "# T\n\n## A\n\n### B\n\nText.\n",
		"one ID twice":                  "# T\n\n## A\n\n### B\n\nID: `a`.\n\n### C\n\nID: `a`.\n",
	} {
		if p, err := readPolicy(text); err == nil {
			t.Errorf("%s is shown: %s%s", name, p.Opening, p.Text)
		}
	}
	p, err := readPolicy("# T\n\nA <b>word</b> & another's.\n\n## It's \"here\"\n\n- **One** is `<i>`,\n  two\n- hello@denyfirst.dev\n")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(p.Opening), "<p>A &lt;b&gt;word&lt;/b&gt; &amp; another&rsquo;s.</p>\n"; got != want {
		t.Errorf("the opening is %q, not %q", got, want)
	}
	want := `<section id="its-here"><h2>It&rsquo;s &#34;here&#34;</h2>` + "\n<ul class=\"lg-rows\">\n" +
		"<li><div><p><strong>One</strong> is <code>&lt;i&gt;</code>, two</p></div></li>\n" +
		"<li><div><p><a href=\"mailto:hello@denyfirst.dev\">hello@denyfirst.dev</a></p></div></li>\n</ul>\n</section>\n"
	if got := string(p.Text); got != want {
		t.Errorf("the text is\n%s\nnot\n%s", got, want)
	}
}
