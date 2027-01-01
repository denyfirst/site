package site

import (
	"errors"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"slices"
	"strings"
)

// Mohur's privacy page and its terms are Mohur's own texts, written once, in
// docs/policies of its repository: its app ships the two files and shows them
// offline, and this site shows the same two. So what is here are those files,
// byte for byte, which TestMohursPoliciesAreItsOwnFiles reads beside Mohur's
// main branch, and a layout. No word is added to them or changed here.
//
// Mohur holds the files to a small part of Markdown: three sizes of heading,
// paragraphs, lists, bold, code and links to https. This reads that part and
// refuses the rest, so that the site does not start with a sentence it would
// have shown differently from the app.

// policyPage is what assets/mohur-policy.html reads.
type policyPage struct {
	Title string

	// Terms says which of the two this is.
	Terms bool

	// Opening is what stands before the first part, Contents a link to each
	// part, and Text the parts.
	Opening, Contents, Text template.HTML
}

// policyIcons are the drawings beside a row: by the promise's ID, or by the
// bold words the row begins with. They are decoration, and say nothing.
var policyIcons = map[string]string{
	"mohur-servers-carry-only-ciphertext":   "a-lock",
	"mohur-talks-only-to-your-server":       "i-server",
	"mohur-reports-carry-no-messages":       "a-flag",
	"mohur-blocking-stays-on-your-computer": "a-block",
	"mohur-crashes-stay-on-your-computer":   "i-desktop",
	"mohur-mail-goes-after-30-days":         "a-clock",
	"mohur-updates-only-when-asked":         "a-refresh",

	"Your organization":          "i-server",
	"Partner organizations":      "i-people",
	"denyfirst":                  "denyfirst",
	"Microsoft":                  "i-desktop",
	"GitHub":                     "i-folder",
	"Block them.":                "a-block",
	"Report them to your admin.": "a-flag",
	"Your admin acts.":           "i-people",
}

// mustPolicy reads one of the two at startup, so a text this cannot show stops
// the process instead of reaching a visitor with a hole in it.
func mustPolicy(name string, terms bool) *policyPage {
	text, err := assets.ReadFile(name)
	if err != nil {
		panic("site: " + err.Error())
	}
	p, err := readPolicy(string(text))
	if err != nil {
		panic("site: " + name + ": " + err.Error())
	}
	p.Terms = terms
	return p
}

// policyBlock is a paragraph, which is one text, or a list, which is its items.
type policyBlock struct {
	list  bool
	texts []string
}

var (
	policyID    = regexp.MustCompile("ID: `([a-z0-9-]+)`")
	policyLead  = regexp.MustCompile(`^\*\*(.+?)\*\*`)
	policyMark  = regexp.MustCompile("`([^`]+)`" + `|\*\*(.+?)\*\*|\[([^\]]+)\]\((https://[^)\s"<>]+)\)|\bhello@denyfirst\.dev\b`)
	policyOther = regexp.MustCompile("^(?:#|>|\\||```|[*+] |-{2,}|[0-9]+[.)] )")
	policyTest  = regexp.MustCompile(`^Test\w+$`)
	policyHump  = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	policySlug  = regexp.MustCompile(`[^a-z0-9]+`)
)

// readPolicy lays one text out.
func readPolicy(text string) (*policyPage, error) {
	title, rest, ok := strings.Cut(text, "\n")
	if !ok || !strings.HasPrefix(title, "# ") {
		return nil, errors.New("it does not begin with its title")
	}
	// The IDs a promise can be linked by. Where one is named, it is a link.
	var ids []string
	for _, m := range policyID.FindAllStringSubmatch(text, -1) {
		if slices.Contains(ids, m[1]) {
			return nil, fmt.Errorf("two promises have the ID %s", m[1])
		}
		ids = append(ids, m[1])
	}

	parts := strings.Split("\n"+rest, "\n## ")
	blocks, err := policyBlocks(parts[0])
	if err != nil {
		return nil, err
	}
	var opening, contents, main strings.Builder
	for _, b := range blocks {
		if b.list {
			return nil, errors.New("a list stands before the first part")
		}
		says, err := policyInline(b.texts[0], ids)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(b.texts[0], "Last changed ") {
			opening.WriteString(`<p class="lg-when">` + says + "</p>\n")
		} else {
			opening.WriteString("<p>" + says + "</p>\n")
		}
	}
	for _, part := range parts[1:] {
		heading, body, _ := strings.Cut(part, "\n")
		name, err := policyInline(heading, ids)
		if err != nil {
			return nil, err
		}
		id := strings.Trim(policySlug.ReplaceAllString(strings.ReplaceAll(strings.ToLower(heading), "'", ""), "-"), "-")
		contents.WriteString(`<li><a href="#` + id + `">` + name + "</a></li>\n")
		promises := strings.Split("\n"+body, "\n### ")
		inside, err := policyBody(promises[0], ids)
		if err != nil {
			return nil, err
		}
		main.WriteString(`<section id="` + id + `"><h2>` + name + "</h2>\n" + inside)
		if len(promises) > 1 {
			main.WriteString("<ol class=\"lg-rows lg-promises\">\n")
			for _, promise := range promises[1:] {
				heading, body, _ := strings.Cut(promise, "\n")
				m := policyID.FindStringSubmatch(body)
				if m == nil {
					return nil, fmt.Errorf("the promise %q has no ID", heading)
				}
				name, err := policyInline(heading, ids)
				if err != nil {
					return nil, err
				}
				inside, err := policyBody(body, ids)
				if err != nil {
					return nil, err
				}
				main.WriteString(`<li id="` + m[1] + `">` + policyDrawing(m[1]) + "<div><h3>" + name + "</h3>\n" + inside + "</div></li>\n")
			}
			main.WriteString("</ol>\n")
		}
		main.WriteString("</section>\n")
	}
	// #nosec G203 -- every word in them went through html.EscapeString in
	// policyInline, and came from a file in this repository.
	return &policyPage{
		Title:    strings.TrimPrefix(title, "# "),
		Opening:  template.HTML(opening.String()),
		Contents: template.HTML(contents.String()),
		Text:     template.HTML(main.String()),
	}, nil
}

// policyBlocks reads paragraphs and lists, and refuses what is neither.
func policyBlocks(text string) ([]policyBlock, error) {
	var blocks []policyBlock
	open := false
	for _, line := range strings.Split(text, "\n") {
		last := len(blocks) - 1
		switch {
		case strings.TrimSpace(line) == "":
			open = false
		case strings.HasPrefix(line, "- "):
			if open && !blocks[last].list {
				return nil, fmt.Errorf("a list begins inside a paragraph: %q", line)
			}
			if !open {
				blocks = append(blocks, policyBlock{list: true})
				last, open = last+1, true
			}
			blocks[last].texts = append(blocks[last].texts, strings.TrimPrefix(line, "- "))
		case strings.HasPrefix(line, "  ") && open && blocks[last].list:
			item := &blocks[last].texts[len(blocks[last].texts)-1]
			*item += " " + strings.TrimSpace(line)
		case strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || policyOther.MatchString(line):
			return nil, fmt.Errorf("neither a paragraph nor a list: %q", line)
		case open && blocks[last].list:
			return nil, fmt.Errorf("a paragraph begins inside a list: %q", line)
		case open:
			blocks[last].texts[0] += " " + line
		default:
			blocks = append(blocks, policyBlock{texts: []string{line}})
			open = true
		}
	}
	return blocks, nil
}

// policyBody is the paragraphs and lists of one part or one promise.
func policyBody(text string, ids []string) (string, error) {
	blocks, err := policyBlocks(text)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for _, b := range blocks {
		if b.list {
			out.WriteString("<ul class=\"lg-rows\">\n")
		}
		for _, text := range b.texts {
			says, err := policyInline(text, ids)
			if err != nil {
				return "", err
			}
			switch {
			case b.list:
				drawing := ""
				if m := policyLead.FindStringSubmatch(text); m != nil {
					drawing = policyDrawing(m[1])
				}
				out.WriteString("<li>" + drawing + "<div><p>" + says + "</p></div></li>\n")
			case strings.HasPrefix(text, "**How you check it.**"):
				out.WriteString(`<div class="lg-proof"><p>` + says + "</p></div>\n")
			default:
				out.WriteString("<p>" + says + "</p>\n")
			}
		}
		if b.list {
			out.WriteString("</ul>\n")
		}
	}
	return out.String(), nil
}

// policyDrawing is the drawing beside a row, or nothing.
func policyDrawing(of string) string {
	switch icon := policyIcons[of]; icon {
	case "":
		return ""
	case "denyfirst":
		return `<span class="rw-mark lg-dn" aria-hidden="true"><span>d<b>.</b></span></span>`
	default:
		return `<span class="rw-mark"><svg class="rw-i" aria-hidden="true"><use href="#` + icon + `"/></svg></span>`
	}
}

// policyInline is one text with its bold words, its code and its links. All
// that is not one of these is escaped, and a mark that opens nothing is an
// error: the reader would see it.
func policyInline(text string, ids []string) (string, error) {
	var out strings.Builder
	plain := func(s string) error {
		if i := strings.IndexAny(s, "*`[]"); i >= 0 {
			return fmt.Errorf("%q has a %q that marks nothing", text, s[i])
		}
		out.WriteString(strings.ReplaceAll(html.EscapeString(s), "&#39;", "&rsquo;"))
		return nil
	}
	at := 0
	for _, m := range policyMark.FindAllStringSubmatchIndex(text, -1) {
		if err := plain(text[at:m[0]]); err != nil {
			return "", err
		}
		at = m[1]
		switch {
		case m[2] >= 0:
			code := text[m[2]:m[3]]
			shown := html.EscapeString(code)
			if policyTest.MatchString(code) {
				// A test's name is one long word; it may part between its own.
				shown = policyHump.ReplaceAllString(shown, "$1<wbr>$2")
			}
			if slices.Contains(ids, code) {
				out.WriteString(`<a class="lg-id" href="#` + code + `"><code>` + shown + "</code></a>")
			} else {
				out.WriteString("<code>" + shown + "</code>")
			}
		case m[4] >= 0:
			bold, err := policyInline(text[m[4]:m[5]], ids)
			if err != nil {
				return "", err
			}
			out.WriteString("<strong>" + bold + "</strong>")
		case m[6] >= 0:
			out.WriteString(`<a href="` + html.EscapeString(text[m[8]:m[9]]) + `">`)
			if err := plain(text[m[6]:m[7]]); err != nil {
				return "", err
			}
			out.WriteString("</a>")
		default:
			out.WriteString(`<a href="mailto:hello@denyfirst.dev">hello@denyfirst.dev</a>`)
		}
	}
	if err := plain(text[at:]); err != nil {
		return "", err
	}
	return out.String(), nil
}
