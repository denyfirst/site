# Verifying a release

Two questions are worth asking about the binary that serves denyfirst.dev, and
they are different questions.

**Did this come from the maintainer?** Answered by the signature.

**Does it correspond to the source you can read?** Answered by rebuilding it,
or by the workflow in this repository that rebuilds every release on a machine
the maintainer does not control.

Neither is answered by downloading over HTTPS. TLS tells you the file came
from GitHub, and GitHub is not the party you need to trust.

---

## Check the signature and the binary

Every release carries `SHA256SUMS`, the SHA-256 of each file, and
`SHA256SUMS.sig`, an OpenSSH signature over that list. One verification covers
every file, and the list is the record of what was released.

Paste these lines in an empty folder. Set `V` to the release you are checking,
as its tag:

<!-- scripts/verify-lines-test.sh runs these lines as they are here. -->
```sh
V=vX.Y.Z
for f in "denyfirstd_${V}_linux_amd64" SHA256SUMS SHA256SUMS.sig; do curl -fsSLO "https://github.com/denyfirst/site/releases/download/${V}/${f}"; done
echo 'releases@denyfirst.dev namespaces="site-release@denyfirst.dev" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDD7Ie9zRf76RynH052/Abkv5k2nzosQd2DihyQMixVR' > allowed_signers
ssh-keygen -Y verify -f allowed_signers -I releases@denyfirst.dev -n site-release@denyfirst.dev -s SHA256SUMS.sig < SHA256SUMS && awk -v f="denyfirstd_${V}_linux_amd64" 'NF == 2 && $2 == f && length($1) == 64 && $1 !~ /[^0-9a-f]/ { n++ } END { exit n != 1 }' SHA256SUMS && sha256sum --ignore-missing -c SHA256SUMS && echo "VERIFIED: denyfirstd_${V}_linux_amd64" || { rm -f "denyfirstd_${V}_linux_amd64"; echo 'STOP: the release did not verify, and the binary was removed'; }
```

A pass prints:

```
Good "site-release@denyfirst.dev" signature for releases@denyfirst.dev with ED25519 key SHA256:ut6bginhZ4lZINMSXNDv3vJ6fyvmDHhtnoBJH0/Nr9Y
denyfirstd_vX.Y.Z_linux_amd64: OK
VERIFIED: denyfirstd_vX.Y.Z_linux_amd64
```

Anything else prints `STOP` and removes the binary. What each part asks:

- **The key is written out** rather than fetched: a key fetched from GitHub
  comes from the same place as the release, and whoever could replace one
  could replace the other. It is the key in
  [.allowed_signers](../.allowed_signers), and the same key signs every
  denyfirst release; Porch's and Mohur's documents write out the same one,
  which is a check that does not rest on this repository.
- **The namespace is this site's own,** `site-release@denyfirst.dev`. The same
  key signs every denyfirst product's list, so a list Porch or Mohur signed
  does not verify as this site's, and a list signed in another namespace is
  refused.
- **The list names this release's binary exactly once, as a whole line.**
  `sha256sum --ignore-missing` passes over any file a list does not name, so
  on its own it cannot say that the list is this release's.

### Releases up to v0.2.8

Those were signed in the namespace `file`, which every denyfirst product
shared until then. Check one with the same lines, the key without its
namespace, and `-n file`:

```sh
echo 'releases@denyfirst.dev ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDD7Ie9zRf76RynH052/Abkv5k2nzosQd2DihyQMixVR' > allowed_signers
```

and `-n file` in place of `-n site-release@denyfirst.dev`. The exact-line
check still says the list is this release's, since only this site's lists
name `denyfirstd_${V}_linux_amd64`.

## Rebuild it yourself

You need git, bash and Go; the `go` line in `go.mod` names the version, and Go
fetches it.

```sh
git clone https://github.com/denyfirst/site && cd site
git checkout "${V}"

# BUILD, from the release, records the Go version and the SHA-256 of the build
# script that ran. A different compiler or script gives different bytes from
# the same source: check both before concluding anything from a mismatch.
curl -fsSLO "https://github.com/denyfirst/site/releases/download/${V}/BUILD"
cat BUILD
sha256sum scripts/build.sh      # must match the buildscript line

bash scripts/build.sh "${V}" dist
sha256sum "dist/denyfirstd_${V}_linux_amd64"
```

The hash should be the one `SHA256SUMS` lists.

## Ask the binary what it is

```sh
./denyfirstd_${V}_linux_amd64 -version
```

It prints the tag it was built from.

## What this does not cover

Verification says the binary is the maintainer's and what its source builds. It
does not say the source is right, and it cannot say the maintainer's own
machine was theirs that day: whoever controls it while the release key is used
can sign what they like. The source would still be public, so reading it is
what is left.
