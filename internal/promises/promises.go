// Package promises holds what denyfirst undertakes as an organisation, and
// the products that add their own undertakings to it.
//
// The organisation's list is about its own conduct and names no product. A
// product adds narrower undertakings of its own and never rewords these. Each
// product's own list lives with that product's source, where the code that
// keeps it is; what this site carries of a product is its name, one line on
// what it is for, and the address of the page where its undertakings are.
package promises

// Promise is one undertaking, and how somebody can check it rather than believe
// it.
type Promise struct {
	// ID is a stable identifier, used to say which undertaking is meant
	// without quoting it. It outlives rewording: the sentence may be improved,
	// and anything referring to it still refers to the same undertaking.
	ID string

	// Says is the undertaking, in the words it is made in.
	Says string

	// Checked is how somebody establishes it for themselves.
	//
	// Required, and the reason it is required is the whole argument of this
	// package: an undertaking nobody can check is a request to be trusted, and
	// a request to be trusted is what this organisation is trying not to make.
	Checked string
}

// Organisation is what denyfirst undertakes, whatever you run.
var Organisation = []Promise{
	{
		ID:      "nothing-reaches-us",
		Says:    "Nothing we publish reports back to us: no telemetry, no crash reports, no licence checks. A tool of ours looks for a newer release only when you ask it to, or turn that on, and then asks the public host the release is on, never us, sending nothing about you.",
		Checked: "The source is public. It contains no address of ours that a program connects to; the only one it asks about releases is GitHub's, and the request carries no identifier and no version.",
	},
	{
		ID:      "no-register-of-users",
		Says:    "You need no account with us, and we keep no list of who runs our tools.",
		Checked: "There is nothing to sign up for. A release is a set of files and a signature.",
	},
	{
		ID:      "nothing-from-third-parties",
		Says:    "Our pages load nothing from anywhere else: no analytics, no external fonts, no CDN, no tags.",
		Checked: "Your browser's network panel shows every request going only to the server you are reading.",
	},
	{
		ID:      "checkable-rather-than-believed",
		Says:    "You can check what we publish instead of trusting it. The source is public, releases are signed, and anyone can rebuild a release to the same bytes.",
		Checked: "Each product publishes its release steps with its source. A public workflow rebuilds every release and compares the hashes.",
	},
	{
		ID:      "a-product-may-only-promise-less",
		Says:    "Where we run a service, it says exactly what it keeps. A product may keep less than this list allows, never more, and may not reword these.",
		Checked: "Each product lists its additions on its own page. The texts are written once in the source, and a test fails if a product rewords one of these.",
	},
	{
		ID:      "faults-have-an-address",
		Says:    "Security problems can be reported to a published address that says when it expires.",
		Checked: "https://denyfirst.dev/.well-known/security.txt (RFC 9116) names the contact and the expiry date.",
	},
}

// Product is one thing denyfirst publishes, as this site names it.
type Product struct {
	// Name is what the product is called.
	Name string

	// What is one line saying what it is for, so that a reader of the
	// organisation's page knows which product a restriction belongs to.
	What string

	// Note is the two or three words the menu says beside the name of a
	// product that is released.
	Note string

	// Home is the product's own address: the root of its own name, where its
	// own llms.txt is, or this site's page about it where it has no other.
	Home string

	// Promises is the page that says what the product adds to the list
	// above, at the anchor of that list.
	Promises string

	// Page is this site's own page about a product, where it has one: the
	// address the menu and llms.txt link one that is being built by, and the
	// address of the card the front page gives it, in place of a line among
	// the others. Empty for Porch, whose page is on its own name, and for a
	// product being built with no page yet, which is then named and not
	// linked.
	Page string
}

// Products is every product that is released.
//
// A product is listed once it can be run, and has a page that says what it
// adds. Rootwell runs on its owner's server and has no demonstration, so its
// page is here and not on a name of its own. One that is
// being built is in Coming instead: a link to a page that does not exist yet
// would send a reader to a promise nobody has made.
var Products = []Product{
	{
		Name:     "Porch",
		What:     "Checks TLS, websites, mail, DNS and SSH, from outside or inside your own network, and grades what it finds.",
		Note:     "Infrastructure checks",
		Home:     "https://porch.denyfirst.dev/",
		Promises: "https://porch.denyfirst.dev/privacy#promises",
	},
	{
		Name:     "Rootwell",
		What:     "Keeps TLS certificates and their private keys encrypted on your own server, and checks what a website really serves.",
		Note:     "Certificates and keys",
		Home:     "https://denyfirst.dev/rootwell",
		Promises: "https://denyfirst.dev/rootwell#promises",
		Page:     "/rootwell",
	},
}

// Coming is what denyfirst is building and has not released. Each is named
// with what it is for, and no date, because none is promised. The menu, the
// front page and llms.txt are all drawn from this list, so a product announced
// in one is announced in all three, and they stand in one order everywhere.
//
// That order is Porch, Rootwell, Borte, Mohur, Keybash: what is released
// first, and then so that neither names nor colours that are easily taken for
// each other stand side by side. Porch and Borte are both: their violet and their blue are the closest
// two of the five colours, and one colour to a reader who does not tell red
// from green. So Rootwell's graphite stands between them, and Mohur's gold
// between Borte's blue and Keybash's cyan. Keybash is the largest of the five
// and moves to the front on the day it is released.
//
// A product being built has no address until this site has a page about it,
// and that page says on its first line that it is not released. Until then a
// link would send a reader to a promise nobody has made. Borte and Keybash have
// theirs because their design and their undertakings were settled in their
// source before their release; Mohur is named only.
//
// A product moves to Products on the day it is released.
var Coming = []Product{
	{
		Name: "Borte",
		What: "Hides an organisation's internal services from the internet, behind one WireGuard port.",
		Page: "/borte",
	},
	{
		Name: "Mohur",
		What: "Private messages and files between organisations that each run their own server, end-to-end encrypted, with no central service.",
	},
	{
		Name: "Keybash",
		What: "Opens your Linux and Windows servers in a browser, and keeps their keys and passwords on your own server.",
		Page: "/keybash",
	},
}
