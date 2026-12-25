# Cutting a release

A release is a signed list of hashes over a binary the signing machine did not
build. Two parties make it, a workflow that cannot sign and the maintainer:

| Step | Who | What it establishes |
|---|---|---|
| Signed tag | Maintainer | Which commit is released, and by whom |
| `build-release.yml` | A workflow that cannot sign | The tag is the maintainer's and on `main`; the binary is built from its commit in a public log, passes its tests and carries no known vulnerability |
| `release.ps1` | Maintainer | The tag, again; the draft holds what its list names and nothing else; the binary rebuilt on the signing machine is the same, byte for byte. Only then is the list signed |
| The publish block | Maintainer | What is published is what was checked and signed |
| `reproduce.yml` | Another workflow | A machine that is not the maintainer's rebuilds the same bytes, and the release is signed and holds only what its list names |

`scripts/build.sh` is the only build command. Every step above runs it, and CI
fails if its flags appear anywhere else.

Taking over the workflow is not enough to make a release. The maintainer's
machine is the one to keep: it holds the key that signs commits and tags, a
login that can administer this repository, and the release key behind its
passphrase. Whoever controls it while the passphrase is typed can release what
they like. The source would still be public and would still rebuild, so it
could be seen. Nothing here would stop it.

The release key has a passphrase, is never a GitHub secret, and is never added
to `ssh-agent`: any program that runs as the same user can sign with a key
loaded there.

---

## The dry run

After any change to `release.ps1`, `build.sh`, the `check-release-*.sh`
scripts or the two release workflows, before the next release: the whole
procedure on a tag that is not one. The step that runs `govulncheck` is no
such change: CI runs the same line on every pull request, and a test holds it.

```powershell
git switch main
git pull
git tag -s v0.1.0-rc1 -m "Dry run of the release procedure. Not a release."
if ("$(git remote get-url --push --all origin)" -notmatch '^(https://github\.com/|git@github\.com:|ssh://git@github\.com/)denyfirst/site(\.git)?$') {
Write-Host "STOP: this is not site's repository; nothing was pushed. Take the tag away here: git tag -d v0.1.0-rc1"
} elseif ("$(git ls-remote origin refs/heads/main)" -cne "$(git rev-parse 'v0.1.0-rc1^{commit}')`trefs/heads/main") {
Write-Host "STOP: v0.1.0-rc1 is not on the commit GitHub's main is on; nothing was pushed. Take the tag away here: git tag -d v0.1.0-rc1"
} else { git push origin v0.1.0-rc1 }
do { Start-Sleep 5; $id = gh run list --workflow=build-release.yml --limit 1 --branch v0.1.0-rc1 --json databaseId --jq '.[].databaseId' } until ($id)
gh run watch $id
git worktree add --detach ..\site-release v0.1.0-rc1
Set-Location ..\site-release
powershell.exe -ExecutionPolicy Bypass -File .\scripts\release.ps1 -Tag v0.1.0-rc1
```

Stop there: do not upload or publish. Delete the draft, without
`--cleanup-tag`, and the folder. The tag stays for ever, which is the rule
working:

```powershell
Set-Location ..\site
gh release delete v0.1.0-rc1 --yes
git worktree remove ..\site-release
```

---

## The release

```powershell
git switch main
git pull

# The scheduled look for known vulnerabilities, now and on this commit.
gh workflow run security-watch.yml

# Nothing may be waiting. Any output here is a stop: the build workflow
# refuses such a tag too, but by then the tag exists for ever.
gh pr list --state open

git log --oneline -1              # the commit this will release

# No tag while a check on this commit is not green: CI and CodeQL after the
# merge, and the look started above. It waits for the ones still running, up to
# forty minutes, and says which is red.
if ("$(git -c 'alias.checks=!sh scripts/main-checks.sh' checks HEAD)" -ceq 'green') {
git tag -s v0.1.0 -m "denyfirst.dev v0.1.0"
} else { Write-Host 'STOP: a check on main is not green, or gave no answer; no tag was made' }

# Pushed only to this repository, and only on the commit GitHub's main is on
# at that moment. A tag that was there already is a stop: cut the next number.
if ("$(git remote get-url --push --all origin)" -notmatch '^(https://github\.com/|git@github\.com:|ssh://git@github\.com/)denyfirst/site(\.git)?$') {
Write-Host "STOP: this is not site's repository; nothing was pushed. Take the tag away here: git tag -d v0.1.0"
} elseif ("$(git ls-remote origin refs/heads/main)" -cne "$(git rev-parse 'v0.1.0^{commit}')`trefs/heads/main") {
Write-Host "STOP: v0.1.0 is not on the commit GitHub's main is on; nothing was pushed. Take the tag away here: git tag -d v0.1.0"
} else { git push origin v0.1.0 }
do { Start-Sleep 5; $id = gh run list --workflow=build-release.yml --limit 1 --branch v0.1.0 --json databaseId --jq '.[].databaseId' } until ($id)
gh run watch $id
```

The tag looks at the checks itself. A pull request is merged on its own green
checks, and what runs on `main` afterwards nobody waits for: a release of
Porch's went out on 2026-12-22 while a scheduled check of its had been red for
four nights. After that `STOP`, open what it names. A fault is fixed first. A
run that failed for a reason that is not this code, such as a download that
never came, is run again, and then the statement is pasted again: the newest
answer is the one that counts. Two never stop a tag, because the release about
to be cut may be their cure: `Known vulnerabilities in the newest release`, and
Porch's weekly look at the live site. `Pinned versions` does not either: it says
that a tool CI runs is behind. Git runs the script with a shell of its own, so
`bash` need not be on the PATH.

The push looks at the repository and the commit itself: a tag pushed from
another product's folder is that product's, and its rules keep it for ever. It
names GitHub, and reads every address the remote has, because a push goes to
each. It asks GitHub for `main` and not this folder: a
commit made on the `main` here by mistake is on no branch of GitHub, and `git
pull` does not say so. After a `STOP`, end the wait for a build with Ctrl+C.
The quotes around `"$(...)"` stay: without them a folder with no address gives
PowerShell nothing to compare, and the push goes on. The `` `t `` is the tab
`git ls-remote` prints between a commit and its name. CI runs both statements
(`scripts/test-tag-push.sh`).

A run that lists its job and no steps is waiting in GitHub's queue, sometimes
for minutes. Leave it: a tag pushed again changes nothing.

The workflow first checks the tag, in a job that holds no token: signed by a
key in `main`'s `.github/commit-signers`, carrying its own name, and on
`main`. Then it builds, runs `go vet`, `go test` and `govulncheck` against the
tagged source, writes `SHA256SUMS` and `BUILD`, and leaves a **draft** release
nobody else can see.

### Sign

In a folder of its own, beside the one you work in:

```powershell
git worktree add --detach ..\site-release v0.1.0
Set-Location ..\site-release
powershell.exe -ExecutionPolicy Bypass -File .\scripts\release.ps1 -Tag v0.1.0
```

It needs the tag checked out with nothing changed and nothing added, and it
looks for the files `.gitignore` hides too, because the build reads them. A
folder somebody works in gathers such files; the new one holds the tag and
nothing else, so there is nothing to move aside. What the release itself
leaves there is allowed, and two editors' folders: `dist`, `dist-local`,
`NOTES.md`, `.vscode` and `.idea`. `!!` in what it prints marks a hidden file.
Then, every time and in this order:

1. it checks the tag, with the tag's own copy of
   `scripts/check-release-tag.sh`. `main`'s signers and history are read as
   data, and nothing of `main` runs on the machine that holds the key;
2. it downloads the draft and reads `SHA256SUMS` line by line against it;
3. it rebuilds the binary from the tag and compares.

Expect the binary to match, on Windows too: CI builds it on both for every
change. Any difference refuses the signature, and so does anything else the
script does not accept: it says why and signs nothing. Do not work around it.
The comparison was once an option, `-Compare`; the word is still accepted and
changes nothing.

### Publish

Still in `..\site-release`, write the notes to `NOTES.md` first, or the
draft's "no signature yet" text goes public. Then, as one block:

```powershell
$dir = 'dist\v0.1.0'; $sig = 'dist\v0.1.0\SHA256SUMS.sig'; $got = Join-Path $env:TEMP ('release-' + [guid]::NewGuid())
if (-not (Test-Path NOTES.md)) { Write-Host 'STOP: NOTES.md does not exist; nothing was uploaded' } elseif (Test-Path $sig) {
gh release upload v0.1.0 dist\v0.1.0\SHA256SUMS.sig --clobber
gh release edit v0.1.0 --notes-file NOTES.md
$body = (gh release view v0.1.0 --json body --jq .body) -join "`n"
$noted = ($body.Length -gt 0) -and ($body -notmatch 'no signature yet')
gh release download v0.1.0 --dir $got
$mine = @(Get-ChildItem -Force -File $dir | ForEach-Object { $_.Name + ' ' + (Get-FileHash $_.FullName).Hash } | Sort-Object) -join "`n"
$theirs = @(Get-ChildItem -Force -File $got -ErrorAction SilentlyContinue | ForEach-Object { $_.Name + ' ' + (Get-FileHash $_.FullName).Hash } | Sort-Object) -join "`n"
$ok = ($mine -match 'SHA256SUMS\.sig ') -and ($theirs -ceq $mine)
Remove-Item -Recurse -Force $got -ErrorAction SilentlyContinue
if ($ok -and $noted) {
gh release edit v0.1.0 --draft=false
Remove-Item NOTES.md
} elseif (-not $noted) { Write-Host 'STOP: the notes are not on the release; it stays a draft' } else { Write-Host 'STOP: the draft does not hold exactly the files release.ps1 checked and signed; it stays a draft' }
} else { Write-Host "STOP: $sig does not exist, so release.ps1 signed nothing; nothing was uploaded" }
```

The block is one statement, so no failing step can be followed by the
publish. The release is published only once everything downloaded back from it
is, by name and hash, exactly what `release.ps1` left in `dist\v0.1.0`, and the
notes are not the draft's. Until it is published a draft can still change, and
until 2026-12-22 the signature alone was compared. Every
`elseif` and `else` stays on the line its brace closes: pasted into a
PowerShell window, an `elseif` on a line of its own is a command that does not
exist.

Publication starts `reproduce.yml`. Watch the run for this tag:

```powershell
do { Start-Sleep 5; $id = gh run list --workflow=reproduce.yml --limit 1 --branch v0.1.0 --json databaseId --jq '.[].databaseId' } until ($id)
gh run watch $id
```

Then check the release from outside: download every published file into an
empty folder, follow [verify.md](verify.md), read the notes on the page, and
delete the folder. Nothing is deployed that was not reproduced. The folder the
release was signed in goes too:

```powershell
Set-Location ..\site
git worktree remove ..\site-release
```

---

## Repository settings this depends on

- **Merge commits only**, and signed commits on `main`: a rebase cannot keep a
  commit signature.
- **Tags cannot be deleted or moved**, and nobody can bypass that. Otherwise a
  signature over a tag says nothing about what was released.
- **Only an administrator can create a `v*` tag.** On a pushed tag GitHub runs
  the tag's own workflow file, so whoever could push one could bring a
  workflow without the check. It is a ruleset of its own, because it needs a
  bypass and the one above must have none.
- **Releases are immutable.** Once a release is published its files cannot be
  added to, replaced or removed, and its tag cannot be moved.
- **`main` takes pull requests only**, with signed commits and the CI jobs
  required. A job that is renamed or added is not required until the ruleset
  names it.
