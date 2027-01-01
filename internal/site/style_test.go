package site

import (
	"crypto/sha256"
	"encoding/hex"
	"html"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// readableContrast is WCAG 2's minimum for body text, 4.5:1. Every colour
// text is set in is held to it against every surface it can sit on, in both
// schemes, so a token in the stylesheet is a promise rather than a taste.
const readableContrast = 4.5

var (
	tokenPattern      = regexp.MustCompile(`--([a-z-]+):\s*(#[0-9a-fA-F]{6})\s*;`)
	textColourPattern = regexp.MustCompile(`(?m)(?:^|[;{\s])color:\s*var\(--([a-z-]+)\)`)
)

func relativeLuminance(hex string) float64 {
	channel := func(offset int) float64 {
		v, err := strconv.ParseInt(hex[offset:offset+2], 16, 32)
		if err != nil {
			return 0
		}
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	hex = strings.TrimPrefix(hex, "#")
	return 0.2126*channel(0) + 0.7152*channel(2) + 0.0722*channel(4)
}

func contrast(a, b string) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	high, low := math.Max(la, lb), math.Min(la, lb)
	return (high + 0.05) / (low + 0.05)
}

// schemes reads the light tokens and the dark ones laid over them.
func schemes(t *testing.T, sheet string) map[string]map[string]string {
	t.Helper()
	block := func(from string) string {
		start := strings.Index(sheet, from)
		if start < 0 {
			t.Fatalf("the stylesheet has no %q block", from)
		}
		rest := sheet[start:]
		end := strings.Index(rest, "\n}")
		if end < 0 {
			t.Fatalf("the %q block is not closed", from)
		}
		return rest[:end]
	}
	parse := func(text string) map[string]string {
		found := map[string]string{}
		for _, m := range tokenPattern.FindAllStringSubmatch(text, -1) {
			found[m[1]] = strings.ToLower(m[2])
		}
		return found
	}
	light := parse(block(":root {"))
	if len(light) < 8 {
		t.Fatalf("only %d colour tokens were found, which is too few to be right", len(light))
	}
	dark := map[string]string{}
	for k, v := range light {
		dark[k] = v
	}
	for k, v := range parse(block("@media screen and (prefers-color-scheme: dark)")) {
		dark[k] = v
	}
	return map[string]map[string]string{"light": light, "dark": dark}
}

func TestEveryColourTextIsSetInIsLegible(t *testing.T) {
	sheet := stylesheet(t)
	tables := schemes(t, sheet)

	used := map[string]bool{}
	for _, m := range textColourPattern.FindAllStringSubmatch(sheet, -1) {
		used[m[1]] = true
	}
	if len(used) < 5 {
		t.Fatalf("only %d text colours were found in the stylesheet, which is too few to be right", len(used))
	}

	// Each owner's pages override four tokens with its own colours
	// (body[data-owner="organisation"], body[data-owner="borte"],
	// body[data-owner="rootwell"], body[data-owner="mohur"],
	// body[data-owner="keybash"]); text is set in those there, so each owner's
	// are held as well.
	owners := map[string]map[string]string{
		"organisation": {"link": "brand-link", "tool": "brand", "accent": "brand-accent"},
		"borte":        {"link": "borte-link", "tool": "borte-tool", "accent": "borte-accent"},
		"rootwell":     {"link": "rootwell-link", "tool": "rootwell-tool", "accent": "rootwell-accent"},
		"mohur":        {"link": "mohur-link", "tool": "mohur-tool", "accent": "mohur-link"},
		"keybash":      {"link": "keybash-link", "tool": "keybash-tool", "accent": "keybash-accent"},
	}
	// Mohur's gold is a ground and never carries words, so what its page writes
	// in the accent is held to what it writes links in, and there is none of it.
	if regexp.MustCompile(`\.(?:mh|bt|rw)-[^{}]*\{[^}]*[\s{]color: var\(--accent\)`).MatchString(sheet) {
		t.Error("something a page of a product may use is written in the accent, which Mohur's page cannot read")
	}

	// A person in Mohur's window is two letters in one of five colours, on
	// that colour thinned over the card.
	people := regexp.MustCompile(`--hue: var\(--(mohur-[a-z]+)\);`).FindAllStringSubmatch(sheet, -1)
	if len(people) != 5 {
		t.Errorf("the people of Mohur's window have %d colours, and this test knows five", len(people))
	}
	delete(used, "hue")
	// The stop of a wordmark is part of a mark, as in its icon, and no word:
	// Mohur's is its gold by day too, and that is the one thing set in it.
	if n := len(regexp.MustCompile(`var\(--mohur-stop\)`).FindAllString(sheet, -1)); n != 1 || !strings.Contains(sheet, `[data-owner="mohur"] .bt-stop { color: var(--mohur-stop); }`) {
		t.Errorf("%d things are written in the gold of Mohur's stop, which only the stop is light enough for", n)
	}
	delete(used, "mohur-stop")
	for _, m := range people {
		used[m[1]] = true
	}
	// What Mohur's part of the sheet writes in may stand in its window too.
	part, _ := between(sheet, "/* ── Mohur's page", "/* ── denyfirst's front page")
	window := map[string]bool{"mohur-tool": true, "mohur-link": true}
	for _, m := range append(textColourPattern.FindAllStringSubmatch(part, -1), people...) {
		window[m[1]] = true
	}
	if len(window) < 12 {
		t.Errorf("found %d colours Mohur's window writes in, and there are more: the check reads too little", len(window))
	}

	for owner, overrides := range owners {
		for _, scheme := range []string{"light", "dark"} {
			tokens := tables[scheme]
			for token := range used {
				if over, ok := overrides[token]; ok {
					token = over
				}
				value, ok := tokens[token]
				if !ok {
					t.Errorf("%s: text is set in --%s, which is not defined", scheme, token)
					continue
				}
				if token == "paper" {
					if got := contrast(value, tokens["ink"]); got < readableContrast {
						t.Errorf("%s: --paper on --ink is %.2f:1", scheme, got)
					}
					continue
				}
				on := []string{"paper", "paper-sunk"}
				if owner == "mohur" && window[token] {
					on = append(on, "mohur-paper", "mohur-side", "mohur-card")
				}
				switch {
				case token == "mohur-on-accent":
					on = []string{"mohur-accent", "mohur-accent-hover"}
				case strings.HasPrefix(token, "term-"):
					on = []string{"term-bg", "term-bar"}
				case strings.HasPrefix(token, "slip-"):
					on = []string{"slip-paper"}
				case strings.HasPrefix(token, "qr-"):
					on = []string{"qr-paper"}
				}
				for _, surface := range on {
					if got := contrast(value, tokens[surface]); got < readableContrast {
						t.Errorf("%s pages, %s: --%s (%s) on --%s (%s) is %.2f:1, below %.1f:1",
							owner, scheme, token, value, surface, tokens[surface], got, readableContrast)
					}
				}
			}
		}
	}
}

func TestTheContrastArithmeticIsRight(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#ffffff", 1},
		{"#777777", "#ffffff", 4.48},
		{"#767676", "#ffffff", 4.54},
	} {
		if got := contrast(c.a, c.b); math.Abs(got-c.want) > 0.01 {
			t.Errorf("contrast(%s, %s) = %.2f, want %.2f", c.a, c.b, got, c.want)
		}
	}
}

// A dark system and the switch set to dark give the same page: the two
// blocks carry the same tokens with the same values.
func TestBothWaysToTheDarkSchemeAreTheSame(t *testing.T) {
	sheet := stylesheet(t)
	block := func(from string) map[string]string {
		start := strings.Index(sheet, from)
		if start < 0 {
			t.Fatalf("the stylesheet has no %q block", from)
		}
		rest := sheet[start:]
		rest = rest[:strings.Index(rest, "}")]
		found := map[string]string{}
		for _, m := range regexp.MustCompile(`--([a-z-]+):\s*([^;]+);`).FindAllStringSubmatch(rest, -1) {
			found[m[1]] = strings.TrimSpace(m[2])
		}
		return found
	}
	system := block(`:root:not([data-theme="light"]) {`)
	chosen := block(`:root[data-theme="dark"] {`)
	if len(system) < 8 {
		t.Fatalf("only %d tokens in the dark scheme", len(system))
	}
	if len(system) != len(chosen) {
		t.Errorf("the dark scheme has %d tokens one way and %d the other", len(system), len(chosen))
	}
	for k, v := range system {
		if chosen[k] != v {
			t.Errorf("--%s is %s on a dark system and %s when dark is chosen", k, v, chosen[k])
		}
	}
}

// Nothing at rest is faded out: a state is said in words and colour.
func TestNoRestingStateIsFadedOut(t *testing.T) {
	stripped := regexp.MustCompile(`(?s)@keyframes[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}`).ReplaceAllString(stylesheet(t), "")
	for _, m := range regexp.MustCompile(`opacity:\s*(0(?:\.\d+)?)\s*[;}]`).FindAllStringSubmatch(stripped, -1) {
		t.Errorf("a resting state is faded to opacity %s", m[1])
	}
}

// fontSHA256 is the typeface that was chosen. It changes when somebody means
// it to.
const fontSHA256 = "4c8b93f431d462c696e12b9d6a033feb3394d36e66e781357c496b95d8a75e05"

func TestTheTypefaceIsServedFromHereAndIsTheOneChosen(t *testing.T) {
	body := asset(t, "assets/schibsted-grotesk.woff2")
	if sum := sha256.Sum256([]byte(body)); hex.EncodeToString(sum[:]) != fontSHA256 {
		t.Errorf("the typeface is not the file that was chosen: sha256 %x", sum)
	}
	licence := asset(t, "assets/schibsted-grotesk-OFL.txt")
	for _, want := range []string{"SIL OPEN FONT LICENSE Version 1.1", "Copyright 2023 The Schibsted-Grotesk Project Authors"} {
		if !strings.Contains(licence, want) {
			t.Errorf("the typeface's licence does not say %q", want)
		}
	}
	if res := get(t, FontPath); res.Body.String() != body {
		t.Errorf("%s is not the font", FontPath)
	}
	sheet := stylesheet(t)
	if n := strings.Count(sheet, "@font-face"); n != 1 {
		t.Errorf("the stylesheet declares %d faces, not one", n)
	}
	// Beside it the sheet asks for the mark at a comment, which is the mark of
	// whose page it is: the picture that page already has in its tab.
	want := []string{`"` + FontPath + `"`, `"/icon-denyfirst.svg"`, `"/icon-borte.svg"`, `"/icon-rootwell.svg"`, `"/icon-keybash.svg"`, `"/icon-mohur.svg"`}
	got := []string{}
	for _, m := range regexp.MustCompile(`url\(([^)]*)\)`).FindAllStringSubmatch(sheet, -1) {
		got = append(got, m[1])
	}
	if !slices.Equal(got, want) {
		t.Errorf("the stylesheet loads %v, and not %v", got, want)
	}
	for owner, icon := range map[string]string{"organisation": "/icon-denyfirst.svg", "borte": "/icon-borte.svg", "rootwell": "/icon-rootwell.svg", "keybash": "/icon-keybash.svg", "mohur": "/icon-mohur.svg"} {
		if !regexp.MustCompile(`body\[data-owner="` + owner + `"\] \{\n  --mark: +url\("` + regexp.QuoteMeta(icon) + `"\);`).MatchString(sheet) {
			t.Errorf("a comment on a page of %s does not stand beside %s", owner, icon)
		}
	}
}

// The arrows are drawn, not set as characters a reader's fonts draw
// differently, and they keep still for a reader who asked for less motion.
func TestArrowsAreDrawnAndKeepStill(t *testing.T) {
	sheet := stylesheet(t)
	if strings.ContainsAny(sheet, "↗↘→↓▾") {
		t.Error("the stylesheet sets an arrow as a character")
	}
	for path := range pages {
		if strings.ContainsAny(pageBody(t, path), "↗↘→") {
			t.Errorf("%s writes an arrow into its text", path)
		}
	}
	shape := cssRule(t, sheet, ".arrow-ne::after")
	for _, want := range []string{`content: "";`, "border-top:", "border-right:"} {
		if !strings.Contains(shape, want) {
			t.Errorf("the arrow is not drawn: its rule lacks %q", want)
		}
	}
	still := ""
	for _, b := range regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: reduce\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		still += b[1]
	}
	for _, want := range []string{".arrow-ne::after { transition: none; }"} {
		if !strings.Contains(still, want) {
			t.Errorf("the reduced-motion rules do not include %q", want)
		}
	}
}

// Products is a menu that opens on hover or focus, drawn by the stylesheet
// alone, and is closed until somebody asks.
func TestProductsAreAMenuNotABar(t *testing.T) {
	sheet := stylesheet(t)
	for _, want := range []string{".nav-menu:hover .nav-menu-list", ".nav-menu:focus-within .nav-menu-list", ".nav-menu-list::before"} {
		if !strings.Contains(sheet, want) {
			t.Errorf("the menu does not open with %s", want)
		}
	}
	if list := cssRule(t, sheet, ".nav-menu-list"); !strings.Contains(list, "display: none") || !strings.Contains(list, "right: -1rem;") {
		t.Errorf("the menu is open before anybody asks for it, or not anchored by its right edge:\n%s", list)
	}
}

// Every class and id the stylesheet names is on a page or put there by a
// script. The sheet began as Porch's, which drew much more than these two
// pages; a rule for something that is not here is weight nobody reviews.
func TestTheStylesheetDrawsOnlyWhatIsHere(t *testing.T) {
	sheet := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(stylesheet(t), "")
	// Selectors only: what comes before each brace, outside declarations.
	var selectors strings.Builder
	for _, m := range regexp.MustCompile(`(?m)([^{};]+)\{`).FindAllStringSubmatch(sheet, -1) {
		if !strings.HasPrefix(strings.TrimSpace(m[1]), "@") {
			selectors.WriteString(m[1] + "\n")
		}
	}
	var here strings.Builder
	for path := range pages {
		here.WriteString(pageBody(t, path))
	}
	here.WriteString(asset(t, "assets/theme.js"))
	here.WriteString(asset(t, "assets/hero.js"))
	text := here.String()

	var missing []string
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`([.#])([a-zA-Z][a-zA-Z0-9_-]*)`).FindAllStringSubmatch(selectors.String(), -1) {
		name := m[2]
		if seen[m[0]] {
			continue
		}
		seen[m[0]] = true
		found := false
		if m[1] == "#" {
			found = strings.Contains(text, `id="`+name+`"`)
		} else {
			found = regexp.MustCompile(`class="[^"]*\b`+regexp.QuoteMeta(name)+`\b[^"]*"`).MatchString(text) ||
				strings.Contains(text, `"`+name+`"`)
		}
		if !found {
			missing = append(missing, m[0])
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("the stylesheet draws %d things that are on no page: %s", len(missing), strings.Join(missing, " "))
	}
}

// The organisation's pages keep the brand's red for their links and buttons;
// Porch's violet is only Porch's card, and Borte's blue, Rootwell's graphite,
// Mohur's gold and Keybash's cyan only their own pages and cards.
func TestTheOrganisationsPagesKeepTheBrandColour(t *testing.T) {
	sheet := stylesheet(t)
	for owner, prefix := range map[string]string{"organisation": "brand", "borte": "borte", "rootwell": "rootwell", "mohur": "mohur", "keybash": "keybash"} {
		tool := prefix + "-tool"
		if owner == "organisation" {
			tool = prefix
		}
		link, accent := prefix+"-link", prefix+"-accent"
		rule := cssRule(t, sheet, `body[data-owner="`+owner+`"]`)
		for _, want := range []string{"--tool:         var(--" + tool + ");", "--link:         var(--" + link + ");", "--accent:       var(--" + accent + ");"} {
			if !strings.Contains(rule, want) {
				t.Errorf("the %s override lacks %s", owner, want)
			}
		}
	}
	for path := range pages {
		want := "organisation"
		if path == "/borte" || path == "/rootwell" || path == "/mohur" || path == "/keybash" {
			want = path[1:]
		}
		if !strings.Contains(pageBody(t, path), `<body data-owner="`+want+`">`) {
			t.Errorf("%s is not marked as the %s's", path, want)
		}
	}
	// The masthead's mark is the brand's on every page, Borte's included.
	if !strings.Contains(sheet, ".wordmark-deny, .wordmark-stop { color: var(--brand); }") {
		t.Error("the masthead's mark no longer takes the brand's red")
	}
}

// comments are the stylesheet's, taken out before its rules are read.
var comments = regexp.MustCompile(`(?s)/\*.*?\*/`)

// The stamp on the sign-up lands as the reader reaches it. The card is the
// last thing on the front page, so an animation that ends partway up the
// window never ends there: the page runs out first, and the stamp stood
// large and faint on every screen. It ends a fixed way after the stamp has
// come in, which is less than the page keeps beneath it at any width.
func TestTheLastStampLandsBeforeThePageEnds(t *testing.T) {
	home := pageBody(t, "/")
	if strings.LastIndex(home, "<section ") != strings.Index(home, `<section class="band" id="no-sign-up">`) {
		t.Fatal("the sign-up is no longer the last section, so measure again where its stamp may land")
	}
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	moving, ok := between(sheet, "    .sign-up .sign-up-stamp {\n      animation: sign-up-stamped linear both;", "}")
	if !ok {
		t.Fatal("the stamp does not land as the card comes into view")
	}
	m := regexp.MustCompile(`animation-range: entry 0% entry calc\(100% \+ (\d+)rem\);`).FindStringSubmatch(moving)
	if m == nil {
		t.Fatalf("the stamp's landing is not measured from its coming in, and may never end:%s", moving)
	}
	// 209 pixels is the least there is beneath the stamp, at 820 wide.
	if rem, err := strconv.Atoi(m[1]); err != nil || rem*16 > 180 {
		t.Errorf("the stamp lands %s rem after it has come in, and the page may end before that", m[1])
	}
}

// What takes another colour under the pointer takes it over a moment: every
// rule for a hovered thing that changes its ground, its border or its text
// has a transition for that on the thing itself. And a reader who asked for
// less motion is given the change at once.
func TestWhatChangesColourUnderThePointerFades(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	rule := regexp.MustCompile(`([^{};]+)\{([^{}]*)\}`)
	transition := regexp.MustCompile(`(?s)\btransition:([^;]*);`)
	colour := regexp.MustCompile(`(?:^|[;\s])(color|background|background-color|border-color|border-bottom-color):`)

	// Something hovered that is the same element as another selector's.
	same := map[string]string{".nav-menu-list a": ".masthead-nav a"}

	fades := map[string]string{}
	for _, m := range rule.FindAllStringSubmatch(sheet, -1) {
		if v := transition.FindStringSubmatch(m[2]); v != nil && strings.TrimSpace(v[1]) != "none" {
			for _, s := range strings.Split(m[1], ",") {
				fades[strings.TrimSpace(s)] = v[1]
			}
		}
	}
	seen := 0
	for _, m := range rule.FindAllStringSubmatch(sheet, -1) {
		for _, s := range strings.Split(m[1], ",") {
			s = strings.TrimSpace(s)
			if !strings.Contains(s, ":hover") {
				continue
			}
			thing := strings.Replace(s, ":hover", "", 1)
			words := strings.Fields(thing)
			if last := words[len(words)-1]; !strings.HasSuffix(s, ":hover") && strings.HasPrefix(last, ".") {
				thing = last
			}
			if other, ok := same[thing]; ok {
				thing = other
			}
			for _, c := range colour.FindAllStringSubmatch(m[2], -1) {
				seen++
				property := strings.Replace(c[1], "border-bottom-color", "border-color", 1)
				if property == "background" {
					property = "background-color"
				}
				if !regexp.MustCompile(`(?:^|[,\s])` + property + ` \d+ms`).MatchString(fades[thing]) {
					t.Errorf("%s changes its %s at once: %s has no transition for it", s, property, thing)
				}
			}
		}
	}
	if seen < 12 {
		t.Errorf("found %d colours that change under the pointer, and there are more: the check reads too little", seen)
	}

	still := ""
	for _, b := range regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: reduce\) \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		still += b[1]
	}
	if !strings.Contains(still, "  .farewell-go,\n  .farewell-address,\n  .masthead-nav a,\n  .colophon-links a,\n  .theme-toggle { transition: none; }") {
		t.Error("the buttons and the bars' links still fade for a reader who asked for less motion")
	}
}

// A policy's lines are laid out by the card's own width: beside the opening
// on a middling screen the card is as narrow as on a phone, and its comments
// were cut short there.
func TestThePolicysCommentsAreNotCutShort(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	if !strings.Contains(cssRule(t, sheet, ".policy"), "container: policy / inline-size;") {
		t.Fatal("the policy is not laid out by its own width")
	}
	narrow, ok := between(sheet, "@container policy (width < 31rem) {", "\n}")
	if !ok {
		t.Fatal("the policy has no layout for a card narrower than its longest line, 30rem")
	}
	for _, want := range []string{"white-space: normal;", ".policy-why { grid-column: 3; padding-left: 0; }"} {
		if !strings.Contains(narrow, want) {
			t.Errorf("a narrow policy does not put its comments under its rules: no %q", want)
		}
	}
}

// The links in the bars are at least the 24
// pixels high WCAG 2.2 asks of a target (2.5.8).
func TestTheBarsLinksAreTallEnoughToPress(t *testing.T) {
	sheet := stylesheet(t)
	for _, selector := range []string{".masthead-nav a", ".colophon-links a"} {
		if !strings.Contains(cssRule(t, sheet, selector), "padding-block: 0.3rem;") {
			t.Errorf("%s has no room above and below its words to press", selector)
		}
	}
}

// The stamp refuses the card, so it stands in the card's middle, and its word
// in the stamp's: the space that follows the last letter is given back on the
// side it falls.
func TestTheStampStandsInTheMiddle(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	rule, ok := between(sheet, "\n.sign-up .sign-up-stamp {", "}")
	if !ok {
		t.Fatal("the stylesheet does not draw the stamp")
	}
	for _, want := range []string{"position: absolute;", "top: 50%;", "left: 50%;", "letter-spacing: 0.16em;", "padding: 0.45rem calc(1.1rem - 0.16em) 0.45rem 1.1rem;", "translate(-50%, -50%)"} {
		if !strings.Contains(rule, want) {
			t.Errorf("the stamp, or its word, is not in the middle: no %q", want)
		}
	}
	// It is the card's own child, so the card is what it is in the middle of.
	if !strings.Contains(pageBody(t, "/"), `<div class="sign-up" aria-hidden="true">`+"\n"+`      <span class="sign-up-stamp">Denied</span>`) {
		t.Error("the stamp stands on a part of the card, not on the card")
	}
	if !strings.Contains(cssRule(t, sheet, ".sign-up"), "position: relative;") {
		t.Error("the stamp's middle is not the card's")
	}
}

// A sheet of paper has no window to scroll and is given no grounds. What
// lands with scrolling is simply there, what only a screen can draw is left
// out, and white words are not printed on white.
func TestThePagesPrint(t *testing.T) {
	sheet := comments.ReplaceAllString(stylesheet(t), "")
	const scrolls = "@supports (animation-timeline: view()) {"
	if all, screen := strings.Count(sheet, scrolls), strings.Count(sheet, "@media screen and (prefers-reduced-motion: no-preference) {\n  "+scrolls); all == 0 || all != screen {
		t.Errorf("%d of the %d animations tied to scrolling are kept off paper, where they never land", screen, all)
	}
	paper := ""
	for _, b := range regexp.MustCompile(`(?s)@media print \{(.*?)\n\}`).FindAllStringSubmatch(sheet, -1) {
		paper += b[1]
	}
	// Every rule that sets white words on a colour has one here that sets them
	// in ink, by a selector that weighs as much: until v0.7.0 the pressed keys
	// and the buttons of Borte's page were printed white on white.
	const key = "[data-owner] :is(.rw-btn, .rw-b:not(.rw-b-two, .rw-b-off), .rw-key input:checked + label)"
	inked := map[string]string{
		`[data-owner="borte"] :is(.rw-btn, .rw-b:not(.rw-b-two, .rw-b-off), .rw-key input:checked + label)`:   key,
		`[data-owner="keybash"] :is(.rw-btn, .rw-b:not(.rw-b-two, .rw-b-off), .rw-key input:checked + label)`: key,
		`[data-owner="organisation"] .rw-key input:checked + label`:                                           key,
		".bt-tap > .bt-off":  ".bt-tap > .bt-off",
		".kb-vault .rw-mark": ".kb-vault .rw-mark",
		".farewell-go":       ".farewell-go",
	}
	whites := 0
	for _, m := range regexp.MustCompile(`(?m)^([^{}@]+)\{[^}]*[\s{]color: #ffffff;`).FindAllStringSubmatch(sheet, -1) {
		for _, one := range strings.Split(strings.TrimSpace(m[1]), ",\n") {
			whites++
			if ink, ok := inked[one]; !ok || !strings.Contains(paper, "  "+ink) {
				t.Errorf("%s is white, and printed white on white", one)
			}
		}
	}
	if whites != len(inked) {
		t.Errorf("found %d rules for white words, and this test knows %d", whites, len(inked))
	}
	for _, want := range []string{
		"  .hero-lens,\n  .arrow-ne::after { display: none; }",
		".band-tint { background: none; box-shadow: none; clip-path: none; }",
		"  .farewell-go { color: #16181d; }",
		"  .rw-btn,\n  .rw-b,\n  .rw-key input:checked + label { color: #16181d; background: none; border: 1px solid #16181d; }",
		".slip-shade { filter: none; }",
	} {
		if !strings.Contains(paper, want) {
			t.Errorf("the rules for paper do not include %q", want)
		}
	}
}

// The products' pages and the front page are laid out by
// one rule. Three columns with one gap between them; what is written beside a
// heading, where there is something to say, stands over the third, ends where
// the heading ends and is four lines at the most; the heading of a step stands
// in the middle, over what it names; and what a row of keys chooses is said
// over them, never beside them.
func TestTheProductPagesStandOnOneGrid(t *testing.T) {
	sheet := stylesheet(t)
	for selector, want := range map[string]string{
		".rw-band .band-head":        "align-items: end;",
		".rw-hero > div:first-child": "align-items: last baseline;",
		".rw-band .band-note":        "width: calc(var(--rw-third) - 2.7rem);",
		".rw-stops > li":             "justify-items: center;",
		".bt-step":                   "justify-self: center;",
		".rw-it":                     "flex: 1 0 100%;",
		".rw-stops":                  "repeat(3, minmax(0, 1fr)); gap: var(--rw-gap);",
		".rw-three":                  "repeat(3, minmax(0, 1fr)); gap: var(--rw-gap);",
		".st-gone":                   "repeat(3, minmax(0, 1fr)); gap: 1px;",
		".bt-scene":                  "3.6rem 9.6rem 3.6rem var(--rw-third);",
		".bt-knock-one":              "minmax(0, 1fr) var(--rw-third); align-items: center; gap: 2rem var(--rw-gap);",
		".bt-gate":                   "var(--rw-third) var(--rw-gap) minmax(0, 1fr);",
		".st-scene":                  "minmax(0, 1fr) var(--rw-gap) var(--rw-third);",
		".rw-facts":                  "repeat(4, minmax(0, 1fr)); gap: 1px;",
		".rw-promises":               "border-radius: 18px;",
		".rw-take .rw-stage":         "grid-area: 2 / 1; align-content: stretch;",
		".rw-take .rw-press":         "grid-area: 2 / 1; z-index: 1; align-self: end;",
		".rw-release > div":          "align-self: start;",
		".bt-app":                    "grid-template-columns: 13.3rem",
		".dn-cards":                  "repeat(6, minmax(0, 1fr)); gap: 1.4rem;",
		".dn-cards > li":             "grid-column: span 2; display: grid; grid-template-rows: auto auto 1fr auto;",
		".dn-visit":                  "minmax(0, 1fr) var(--rw-third); align-items: center; gap: var(--rw-gap);",
	} {
		held := false
		for _, m := range regexp.MustCompile(`(?m)^\s*`+regexp.QuoteMeta(selector)+`\s*\{([^}]*)\}`).FindAllStringSubmatch(sheet, -1) {
			held = held || strings.Contains(m[1], want)
		}
		if !held {
			t.Errorf("%s is not laid out by %q", selector, want)
		}
	}
	// Nothing puts one heading of a step at the side again, at any width.
	for _, m := range regexp.MustCompile(`(?m)^\s*(\.rw-stops h3|\.rw-stops > li|\.bt-step(?:-\d)?)\s*\{([^}]*)\}`).FindAllStringSubmatch(sheet, -1) {
		if regexp.MustCompile(`justify-(self|items): (start|end|left|right)`).MatchString(m[2]) {
			t.Errorf("%s stands at the side at some width: %s", m[1], m[2])
		}
	}
	number := regexp.MustCompile(`(?:<p class="bt-step (?:bt-step-|mh-s)\d">|<h3>)<b>(\d)</b>`)
	for path, least := range map[string]int{"/": 2, "/borte": 6, "/rootwell": 6, "/keybash": 7, "/mohur": 7} {
		body := pageBody(t, path)
		heads, beside := strings.Split(body, `<div class="band-head">`)[1:], 0
		for _, head := range heads {
			head, _, _ = strings.Cut(head, "\n  </div>")
			name, _ := between(head, `<h2 class="band-title">`, "</h2>")
			note, ok := between(head, `<p class="band-note rw-comment">`, "</p>")
			if ok {
				beside++
			}
			if n := len([]rune(html.UnescapeString(note))); n > 130 {
				t.Errorf("%s: what is written beside %q has %d letters, and stands over it in more than four lines", path, name, n)
			}
		}
		if beside < least {
			t.Errorf("%s has %d headings with something beside them, and this test holds at least %d", path, beside, least)
		}
		// The steps are numbered from one, in order, wherever there are any.
		steps := number.FindAllStringSubmatch(body, -1)
		for i, m := range steps {
			if m[1] != strconv.Itoa(i%3+1) {
				t.Errorf("%s: step %d of the page is numbered %s", path, i+1, m[1])
			}
		}
		if len(steps) == 0 || len(steps)%3 != 0 {
			t.Errorf("%s has %d numbered steps, which is not threes", path, len(steps))
		}
		// Each row of keys has its words over it: a line of its own in the row,
		// or the legend the row stands under, where the legend is one to see.
		rows := strings.Split(body, `<div class="rw-keys">`)
		for i, row := range rows[1:] {
			before := rows[i][strings.LastIndex(rows[i], "<fieldset class=")+1:]
			legend := strings.HasSuffix(strings.TrimSpace(before), "</legend>") && regexp.MustCompile(`^fieldset class="rw-(check|turn|thief)">`).MatchString(before)
			if !strings.HasPrefix(row, `<span class="rw-it">`) && !legend {
				t.Errorf("%s: row %d of keys does not say what it chooses", path, i+1)
			}
		}
	}
}

// What we say about a part is a comment on it: a card with a corner towards the
// mark of whose page it is. None is left as a loose line, and the key a reader
// compares is set to be seen.
func TestWhatWeSayIsAComment(t *testing.T) {
	sheet := stylesheet(t)
	for path, least := range map[string]int{"/": 3, "/borte": 12, "/rootwell": 12, "/keybash": 8, "/mohur": 7} {
		body := pageBody(t, path)
		// One is never said straight under another: two are one, in two parts.
		if two := regexp.MustCompile(`(?s)<(?:p|div) class="[^"]*\brw-comment\b[^"]*"[^>]*>(?:[^<]|<(?:/?(?:strong|em|span|a|code|small|b)\b)[^>]*>)*</p>\s*<(?:p|div) class="[^"]*\brw-comment\b`).FindString(body); two != "" {
			t.Errorf("%s: a comment stands straight under another: %.200q", path, two)
		}
		said := regexp.MustCompile(`<p class="([^"]*\b(?:band-note|rw-more|rw-own|rw-how|rw-who|st-out)\b[^"]*)"`).FindAllStringSubmatch(body, -1)
		for _, m := range said {
			if !strings.Contains(m[1], "rw-comment") {
				t.Errorf("%s: %q is not set as a comment", path, m[1])
			}
		}
		if n := len(regexp.MustCompile(`<(?:p|div) class="[^"]*\brw-comment\b`).FindAllString(body, -1)); n < least {
			t.Errorf("%s has %d comments, and this test holds at least %d", path, n, least)
		}
	}
	if rule := cssRule(t, sheet, ".rw-comment"); !strings.Contains(rule, "background: var(--rootwell-card); border: 1px solid var(--rule); border-radius: 14px;") {
		t.Errorf("a comment is not a card: %s", rule)
	}
	if rule := cssRule(t, sheet, ".rw-comment::before"); !strings.Contains(rule, "background: var(--mark) center / contain no-repeat;") {
		t.Errorf("a comment does not stand beside the mark of the page: %s", rule)
	}
	if said, ok := between(pageBody(t, "/borte"), `<div class="rw-comment bt-said">`, "</div>"); !ok || strings.Count(said, "<p>") != 2 || !strings.Contains(said, "<p>People reach them") || !strings.Contains(said, "<p><strong>Why") {
		t.Errorf("how Borte is reached and why it is called so are not one comment: %q", said)
	}
	if rule := cssRule(t, sheet, ".dn-pgp code"); !strings.Contains(rule, "font-size: 1.1rem; font-weight: 700;") {
		t.Errorf("the PGP key is not set to be seen: %s", rule)
	}
}

func TestTheRoundArrowStartsEveryRowAgain(t *testing.T) {
	// It is a sign without words, so a screen reader is told what it does.
	again := regexp.MustCompile(`<span class="rw-over(?: kb-[a-z -]+)?"><input type="radio" name="[a-z-]+" id="([a-z-]+)" value="ask" checked><label class="rw-again" for="([a-z-]+)"><svg class="rw-i" aria-hidden="true"><use href="#i-renew"/></svg><span class="visually-hidden">Start again</span></label></span>`)
	// Two of Keybash's three phones have one as well: the turned one is at its
	// beginning wherever it is pressed.
	for path, want := range map[string]int{"/keybash": 4, "/rootwell": 2, "/borte": 2} {
		page := pageBody(t, path)
		found := again.FindAllStringSubmatch(page, -1)
		if rows := strings.Count(page, `<ol class="rw-stops">`); len(found) != want || rows != 2 || strings.Count(page, "rw-again") != len(found) {
			t.Errorf("%s: %d things can be started again, not %d, and it has %d rows", path, len(found), want, rows)
		}
		for _, m := range found {
			if m[1] != m[2] {
				t.Errorf("%s: the arrow presses %s, and lies over %s", path, m[2], m[1])
			}
		}
	}
	// Mohur's page has one row of stops, and the arrow that starts its opening
	// again stands beside the window the message arrived in.
	page := pageBody(t, "/mohur")
	if found := again.FindAllStringSubmatch(page, -1); len(found) != 1 || found[0][1] != found[0][2] || strings.Count(page, `<ol class="rw-stops">`) != 1 {
		t.Errorf("/mohur: %d rows of stops can be started again, not its one", len(found))
	}
	if !strings.Contains(page, `<span class="mh-over"><input type="radio" name="mh-hero" id="mh-hero-ready" value="ready" checked><label class="rw-again" for="mh-hero-ready"><svg class="rw-i" aria-hidden="true"><use href="#i-renew"/></svg><span class="visually-hidden">Start again</span></label></span>`) || strings.Count(page, "rw-again") != 2 {
		t.Error("/mohur: the message in its opening cannot be sent again")
	}
}

// One phone is drawn on the products' pages, and it is a phone: twice as tall
// as it is wide, with what a phone has on its glass. A place may say how wide
// its phone is and nothing else, so none is squat again.
func TestThePhoneIsTheSameOneEverywhere(t *testing.T) {
	sheet := stylesheet(t)
	if rule := cssRule(t, sheet, ".rw-phone"); !strings.Contains(rule, "height: calc(var(--w) * 2.06);") || !strings.Contains(rule, "width: var(--w);") {
		t.Errorf("the phone is not twice as tall as it is wide: %s", rule)
	}
	for _, m := range regexp.MustCompile(`(?m)^\s*([^{}\n]*\.rw-phone)\s*\{([^}]*)\}`).FindAllStringSubmatch(sheet, -1) {
		if m[1] != ".rw-phone" && regexp.MustCompile(`(?:^|[\s;])(?:min-|max-)?(?:width|height|aspect-ratio)\s*:`).MatchString(m[2]) {
			t.Errorf("%s gives the phone a size of its own: %s", m[1], m[2])
		}
	}
	for path, want := range map[string]int{"/borte": 3, "/rootwell": 1, "/keybash": 1} {
		body := pageBody(t, path)
		phones, lines := strings.Count(body, `class="rw-phone"`), strings.Count(body, `<div class="rw-phone"><i class="rw-line" aria-hidden="true"><b>10:24</b><svg`)
		if phones != want || lines != want {
			t.Errorf("%s draws %d phones, %d of them with the line at the top, not %d", path, phones, lines, want)
		}
	}
	// Keybash's own two are the same phone with a screen that reaches its edges,
	// and a third is that phone on its side: as wide as they are tall.
	body := pageBody(t, "/keybash")
	if n := len(regexp.MustCompile(`<div class="rw-phone kb-ph(?: kb-pf)?"><i class="rw-line" aria-hidden="true"><b>10:24</b><svg`).FindAllString(body, -1)); n != 2 || strings.Count(body, `class="kb-side"`) != 1 {
		t.Errorf("/keybash draws %d phones held upright with a screen of Keybash's, not two and one on its side", n)
	}
	if hands, side := cssRule(t, sheet, ".kb-hands"), cssRule(t, sheet, ".kb-side"); !strings.Contains(hands, "--kb-two: calc(var(--kb-w) * 2.06);") || !strings.Contains(side, "--kb-h: calc(var(--kb-two) / 2.06);") || !strings.Contains(side, "height: var(--kb-h);") {
		t.Error("the phone on its side is not the size of the two held upright")
	}
}
