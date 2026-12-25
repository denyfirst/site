package site

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"regexp"
	"strings"
	"testing"
)

// siteNamespace is the namespace this site's release lists are signed in.
// The same key signs every denyfirst product's list; a namespace of its own
// is what makes a list this site's and not merely denyfirst's.
const siteNamespace = "site-release@denyfirst.dev"

// Every place that signs or checks a release names the site's own
// namespace, and none the namespace "file" that every product shared until
// v0.2.8: the release script that signs, the key file that trusts, the
// workflow that rebuilds, and the lines docs/verify.md gives a reader, which
// also write out the same key. Wherever else that page writes a key or its
// fingerprint, it is that one: a reader compares by eye, so the wrong one is
// worse than none.
func TestEveryReleaseCheckNamesTheSitesNamespace(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}

	var line string
	for _, l := range strings.Split(read(".allowed_signers"), "\n") {
		if strings.HasPrefix(l, "releases@denyfirst.dev ") {
			line = l
		}
	}
	fields := strings.Fields(line)
	if len(fields) < 4 || fields[1] != `namespaces="`+siteNamespace+`"` || fields[2] != "ssh-ed25519" {
		t.Fatalf(".allowed_signers does not trust the release key in %s alone: %q", siteNamespace, line)
	}
	key := fields[2] + " " + fields[3]

	release := read("scripts/release.ps1")
	for _, want := range []string{
		"$Namespace = '" + siteNamespace + "'",
		"ssh-keygen -Y sign -f $SigningKey -n $Namespace $checksums",
		"-n `\"$Namespace`\" -s",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("scripts/release.ps1 lacks %s", want)
		}
	}

	reproduce := read(".github/workflows/reproduce.yml")
	if !strings.Contains(reproduce, "-n "+siteNamespace+" \\") {
		t.Errorf("reproduce.yml does not check the signature in %s", siteNamespace)
	}
	if !strings.Contains(reproduce, `for f in "denyfirstd_${TAG}_linux_amd64" BUILD; do`) {
		t.Error("reproduce.yml does not check that the list names this release's files exactly once")
	}

	lines, ok := between(read("docs/verify.md"), "<!-- scripts/verify-lines-test.sh runs these lines as they are here. -->\n```sh\n", "\n```")
	if !ok {
		t.Fatal("docs/verify.md has no lines for scripts/verify-lines-test.sh to run")
	}
	for _, want := range []string{
		"echo 'releases@denyfirst.dev namespaces=\"" + siteNamespace + "\" " + key + "' > allowed_signers",
		"-n " + siteNamespace + " -s SHA256SUMS.sig",
		`awk -v f="denyfirstd_${V}_linux_amd64"`,
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("docs/verify.md's lines lack %s", want)
		}
	}

	blob, err := base64.StdEncoding.DecodeString(fields[3])
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(blob)
	fingerprint := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
	page := read("docs/verify.md")
	for _, want := range []struct {
		what, is string
		found    []string
	}{
		{"key", fields[3], regexp.MustCompile(`AAAAC3NzaC1lZDI1NTE5[A-Za-z0-9+/=]+`).FindAllString(page, -1)},
		{"fingerprint", fingerprint, regexp.MustCompile(`SHA256:[A-Za-z0-9+/]{43}`).FindAllString(page, -1)},
	} {
		if len(want.found) == 0 {
			t.Errorf("docs/verify.md writes no %s", want.what)
		}
		for _, got := range want.found {
			if got != want.is {
				t.Errorf("docs/verify.md writes the %s %s, and the release key's is %s", want.what, got, want.is)
			}
		}
	}

	for name, body := range map[string]string{"scripts/release.ps1": release, ".github/workflows/reproduce.yml": reproduce, "docs/verify.md's lines": lines} {
		if strings.Contains(body, "-n file") {
			t.Errorf("%s still signs or checks in the namespace every product shared", name)
		}
	}
}
