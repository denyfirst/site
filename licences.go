// Package licences holds the licence of this site and those of what its
// program is built from. Each asks to come with every copy, so the program
// carries them all and prints them for -licences.
package licences

import (
	"embed"
	"strings"
)

//go:embed LICENSE docs/third-party/*-LICENSE.txt internal/site/assets/schibsted-grotesk-OFL.txt
var texts embed.FS

const source = "https://github.com/denyfirst/site"

// parts are what the program is built from besides the site's own code: each
// name as docs/third-party/README.md has it, and the file with its licence.
var parts = [][2]string{
	{"Go, its runtime and standard library", "docs/third-party/go-LICENSE.txt"},
	{"Schibsted Grotesk, the typeface of the pages", "internal/site/assets/schibsted-grotesk-OFL.txt"},
}

// Text is the site's own licence, with where the source of this release is, and
// then the text of each other one.
func Text(release string) string {
	at := source
	if strings.HasPrefix(release, "v") {
		at += "/tree/" + release
	}
	var out strings.Builder
	out.WriteString("denyfirstd is free software under the GNU Affero General Public License, version 3.\n" +
		"Its source: " + at + "\n\n" + text("LICENSE") +
		"\nIt is built from what follows, each under a licence of its own.\n")
	for _, part := range parts {
		out.WriteString("\n--- " + part[0] + "\n\n" + text(part[1]))
	}
	return out.String()
}

// text is a file built in above. The names are written in this file, so one
// that is not there is a fault of the build, which the tests find.
func text(name string) string {
	content, err := texts.ReadFile(name)
	if err != nil {
		return "missing: " + name + "\n"
	}
	return string(content)
}
