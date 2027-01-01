# Contributing to denyfirst.dev

These are the rules the code does not show. The reasons for each guard are in
the comments of the tests that hold it.

---

## What this is

The organisation's site and its mail policy host, served by one small program
built from Go's standard library alone. **No third-party dependencies:**
`go.mod` has no `require` block, and it stays that way.

The map, which CI holds to the tree:

| Package | What it is for |
|---|---|
| `internal/site` | The pages, redirects, mail policy and crawler files, embedded and served from a table |
| `internal/promises` | The organisation's undertakings, and the products this site links to |

`cmd/denyfirstd` is the server: TLS, the certificate's names, the timeouts and
the connection limit.

---

## The three priorities, in order

Security, privacy, anonymity: of this site and of whoever reads it. A change
that improves one at the cost of another is argued before it is written.

- **Record nothing.** No log of visits, no address, no time.
- **Load nothing from elsewhere.** Every byte a page needs is served from here,
  and the Content-Security-Policy says so where a browser enforces it.
- **Say only what can be checked.** A sentence on a page that states a fact
  has a test that holds it to the thing it describes.
- **Keep nothing that is not used.** A file, a rule or a line of style nothing
  needs is weight nobody reviews; the tests refuse an embedded file nothing
  serves and a style for something no page has.

---

## Rules for a change

- **Sabotage what you wrote, in both directions.** Break the new behaviour and
  check a test fails; break it the other way and check again.
- **A page's address does not move.** If one must, the old address answers with
  a permanent redirect, and a test names it.
- **The redirects to Porch stay.** Every address of Porch's that denyfirst.dev
  ever answered is in a link somebody kept.

---

## Rules for git

- **Commit messages carry the reason for the change and nothing else.** No
  attribution trailers, no session, tool or account identifiers, no link a
  reader of this repository cannot follow.
- **Every commit is signed** by a key in `.github/commit-signers`. CI checks
  each commit of a pull request.
- **Stage by name, never `git add -A`,** and read the index before and after.
- **Merge commits only.** A rebase cannot keep a commit signature.
- **One build command.** `scripts/build.sh` decides a release's bytes, and
  CI fails if its flags appear anywhere else. Cutting a release is
  `docs/releasing.md`.
- **Nothing that describes the server** — paths, accounts, unit names,
  monitoring, hardening — is written here. It lives in the private operations
  repository.

---

## Running the gates

```sh
go mod tidy && git status --porcelain   # nothing
go vet ./...
gofmt -l .                              # nothing
go test -race -shuffle=on ./...
```

The front page states facts about Porch and its repository — its key, its
licence, its release steps, what it checks and what its report says — and one
test reads them there:

```sh
git clone --depth 1 https://github.com/denyfirst/porch ../porch
PORCH_CHECKOUT=../porch go test -run FactsAboutPorch -v ./internal/site/
```

Rootwell's page is held to Rootwell's public repository in the same way:

```sh
git clone --depth 1 https://github.com/denyfirst/rootwell ../rootwell
ROOTWELL_CHECKOUT=../rootwell go test -run FactsAboutRootwell -v ./internal/site/
```

It also gives the lines that install Rootwell, for the release `RootwellRelease`
names in `internal/site/site.go`. They are those of Rootwell's own guide at that
release, to the letter, and CI runs them against what is published, all but the
last. A new release of Rootwell changes that one name:

```sh
release=$(sed -n 's/^const RootwellRelease = "\(.*\)"$/\1/p' internal/site/site.go)
git clone --depth 1 --branch "$release" https://github.com/denyfirst/rootwell ../rootwell-release
ROOTWELL_RELEASE_CHECKOUT=../rootwell-release go test -run 'RootwellsInstallLines|RootwellWindowsMenu' -v ./internal/site/
sh scripts/try-rootwell-lines.sh ../rootwell-release/docs/install.md "$release"
```

Keybash's page is held to Keybash's public repository in the same way:

```sh
git clone --depth 1 https://github.com/denyfirst/keybash ../keybash
KEYBASH_CHECKOUT=../keybash go test -run FactsAboutKeybash -v ./internal/site/
```

And Mohur's page to Mohur's. Its privacy page and its terms are Mohur's own two
files, `internal/site/assets/mohur-privacy.md` and `mohur-terms.md`: when they
change there, copy them here as they are.

```sh
git clone --depth 1 https://github.com/denyfirst/mohur ../mohur
MOHUR_CHECKOUT=../mohur go test -run 'FactsAboutMohur|WhatMohurDoes|MohursPolicies' -v ./internal/site/
```

Borte's page quotes Borte's own files — its promises, the tests that hold
them, its port and its licence — and one test reads them there. Borte's
repository opens on the day Borte is released; until then a change to that
page is checked against a maintainer's checkout of it, and on that day CI
clones it as it clones Porch:

```sh
BORTE_CHECKOUT=../borte go test -run BortePagesFacts -v ./internal/site/
```
