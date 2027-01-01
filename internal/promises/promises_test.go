package promises

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var stableID = regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)

// Every promise has a stable name, says something, and says how it is
// checked: an undertaking nobody can check is a request to be trusted.
func TestEveryPromiseSaysHowItIsChecked(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Organisation {
		if !stableID.MatchString(p.ID) {
			t.Errorf("%q is not a stable name of lowercase words", p.ID)
		}
		if seen[p.ID] {
			t.Errorf("two promises are %s", p.ID)
		}
		seen[p.ID] = true
		if strings.TrimSpace(p.Says) == "" || strings.TrimSpace(p.Checked) == "" {
			t.Errorf("%s says nothing, or nothing about how it is checked", p.ID)
		}
		if !strings.HasSuffix(p.Says, ".") || !strings.HasSuffix(p.Checked, ".") {
			t.Errorf("%s is not written in sentences", p.ID)
		}
	}
	if len(Organisation) != 6 {
		t.Errorf("the organisation makes %d promises; a change to that is a change of what it undertakes, and this number moves with it", len(Organisation))
	}
}

// The organisation's list names no product: each product's additions are its
// own, on its own page.
//
// Nor is any of its identifiers named for one. Each product names its own
// undertakings for itself (Porch's test there holds every one of Porch's to
// "porch-"), so an identifier here that began with a product's name is the
// one way the two lists could share a name, and a reader comparing the pages
// would find them agreeing on it and disagreeing on the meaning.
func TestTheOrganisationsPromisesNameNoProduct(t *testing.T) {
	for _, p := range Organisation {
		for _, product := range append(append([]Product{}, Products...), Coming...) {
			if strings.Contains(p.Says, product.Name) || strings.Contains(p.Checked, product.Name) {
				t.Errorf("%s names %s", p.ID, product.Name)
			}
			if strings.HasPrefix(p.ID, strings.ToLower(product.Name)+"-") {
				t.Errorf("%s is named for %s, as that product's own undertakings are", p.ID, product.Name)
			}
		}
	}
}

// What is coming is named and described, has a page here and no address of its
// own, and is not also released: a product is in one list or the other.
func TestEveryComingProductIsNamedAndHasItsPage(t *testing.T) {
	names := map[string]bool{}
	for _, p := range Products {
		names[p.Name] = true
	}
	for _, p := range Coming {
		if p.Name == "" || !strings.HasSuffix(p.What, ".") {
			t.Errorf("%q is not named and described in a sentence", p.Name)
		}
		if p.Home != "" || p.Promises != "" {
			t.Errorf("%s is coming and has an address of its own, which is for a product that can be had", p.Name)
		}
		if p.Page != "/"+strings.ToLower(p.Name) {
			t.Errorf("%s is coming and its page is %q, not one here under its name", p.Name, p.Page)
		}
		if names[p.Name] {
			t.Errorf("%s is both released and coming", p.Name)
		}
		names[p.Name] = true
	}
}

// The products stand in one order everywhere, and it is this one: what is
// released first, and never side by side two that are easily taken for each
// other. Porch and Borte are, by their names and by their colours; so are
// Borte's blue and Keybash's cyan to a reader who does not tell red from green.
// Having a page moves none of them: on the day Keybash is released it goes to
// the front, and this order with it.
func TestProductsThatLookAlikeStandApart(t *testing.T) {
	var order []string
	for _, p := range Products {
		order = append(order, p.Name)
	}
	for _, p := range Coming {
		order = append(order, p.Name)
	}
	if want := []string{"Porch", "Rootwell", "Borte", "Mohur", "Keybash"}; !slices.Equal(order, want) {
		t.Errorf("the products stand as %v, and their order was settled as %v", order, want)
	}
	for i := 1; i < len(order); i++ {
		for _, alike := range [][2]string{{"Porch", "Borte"}, {"Borte", "Keybash"}, {"Porch", "Keybash"}} {
			if pair := [2]string{order[i-1], order[i]}; pair == alike || pair == [2]string{alike[1], alike[0]} {
				t.Errorf("%s and %s stand side by side, and are easily taken for each other: %v", order[i-1], order[i], order)
			}
		}
	}
}

// A product's addresses are on its own name under denyfirst.dev or, where this
// site is its page, there, over TLS; its promises are at an anchor, and the
// menu says in a few words what it is.
func TestEveryProductHasItsOwnAddress(t *testing.T) {
	if len(Products) == 0 {
		t.Fatal("no product is listed")
	}
	for _, p := range Products {
		if p.Name == "" || p.What == "" || !strings.HasSuffix(p.What, ".") {
			t.Errorf("%q is not named and described in a sentence", p.Name)
		}
		if n := len(strings.Fields(p.Note)); n < 1 || n > 3 {
			t.Errorf("the menu says %q beside %s, which is not a few words", p.Note, p.Name)
		}
		home, err := url.Parse(p.Home)
		own := err == nil && strings.HasSuffix(home.Host, ".denyfirst.dev") && home.Path == "/" && p.Page == ""
		here := err == nil && home.Host == "denyfirst.dev" && home.Path == p.Page && p.Page == "/"+strings.ToLower(p.Name)
		if err != nil || home.Scheme != "https" || !own && !here {
			t.Errorf("%s's home %q is neither the root of its own name under denyfirst.dev nor its page here", p.Name, p.Home)
		}
		promises, err := url.Parse(p.Promises)
		if err != nil || promises.Scheme != "https" || promises.Host != home.Host || promises.Fragment == "" {
			t.Errorf("%s's promises %q are not at an anchor on its own name", p.Name, p.Promises)
		}
	}
}
