package site

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These read the workflows and scripts that make a release, for what running
// them cannot show. The scripts are run by scripts/test-*.sh, which CI calls;
// a workflow runs on GitHub alone, once per release, so what holds one is
// checked in its text.

// job is one job of a workflow, by name, with its lines.
type job struct {
	name  string
	lines []string
}

// code is the job without its comments: what runs.
func (j job) code() string { return withoutComments(j.lines) }

func withoutComments(lines []string) string {
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func releaseFile(t *testing.T, path string) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
}

func workflowJobs(t *testing.T, path string) []job {
	t.Helper()
	lines := releaseFile(t, path)
	start := slices.Index(lines, "jobs:")
	if start < 0 {
		t.Fatalf("%s has no jobs", path)
	}
	top := regexp.MustCompile(`^ {2}([A-Za-z0-9_-]+):\s*$`)
	var jobs []job
	for _, line := range lines[start+1:] {
		if m := top.FindStringSubmatch(line); m != nil {
			jobs = append(jobs, job{name: m[1]})
			continue
		}
		if len(jobs) > 0 {
			jobs[len(jobs)-1].lines = append(jobs[len(jobs)-1].lines, line)
		}
	}
	if len(jobs) == 0 {
		t.Fatalf("%s has no jobs this test can read", path)
	}
	return jobs
}

func everyWorkflow(t *testing.T) []string {
	t.Helper()
	found, err := filepath.Glob("../../.github/workflows/*.y*ml")
	if err != nil || len(found) == 0 {
		t.Fatalf("no workflows were found, so this test checks nothing (%v)", err)
	}
	paths := make([]string, 0, len(found))
	for _, path := range found {
		paths = append(paths, ".github/workflows/"+filepath.Base(path))
	}
	return paths
}

var releaseWorkflows = []string{
	".github/workflows/build-release.yml",
	".github/workflows/reproduce.yml",
}

// The tag is checked before anything is built from it, by main's copy of the
// check, in a job that holds no token.
//
// Until 2026-12-22 nothing asked who had made the tag. The check is main's
// because a tag must not bring the script that decides whether it is trusted,
// and it is alone in its job because main's code run beside the build could
// change what is built, or use the build's token to stage it.
func TestTheTagIsCheckedInAJobWithNothingToTake(t *testing.T) {
	for _, path := range releaseWorkflows {
		jobs := workflowJobs(t, path)
		at := slices.IndexFunc(jobs, func(j job) bool { return j.name == "tag" })
		if at < 0 {
			t.Errorf("%s has no job that checks the tag", path)
			continue
		}
		tag := jobs[at]
		if !slices.Contains(tag.lines, "    permissions: {}") {
			t.Errorf("%s: the job that runs main's code on the tag holds a token", path)
		}
		if strings.Contains(tag.code(), "github.token") || strings.Contains(tag.code(), "secrets.") {
			t.Errorf("%s: the job that runs main's code on the tag is handed a credential", path)
		}
		if regexp.MustCompile(`(?m)^\s*(- )?(if|continue-on-error):`).MatchString(tag.code()) {
			t.Errorf("%s: the tag is checked only on a condition, or a refusal does not stop the job", path)
		}
		for _, line := range []string{
			`          git show refs/remotes/origin/main:scripts/check-release-tag.sh >"${RUNNER_TEMP}/check-release-tag.sh"`,
			`          sh "${RUNNER_TEMP}/check-release-tag.sh" "${TAG}" refs/remotes/origin/main`,
			`          printf 'commit=%s\n' "$(git rev-parse "refs/tags/${TAG}^{commit}")" >>"${GITHUB_OUTPUT}"`,
			`      commit: ${{ steps.check.outputs.commit }}`,
		} {
			if !slices.Contains(tag.lines, line) {
				t.Errorf("%s: the tag job no longer has the line\n%s", path, line)
			}
		}

		// Every other job waits for that answer, works on the commit it was
		// about, and takes nothing from main. The key file is the exception:
		// it is compared with the tag's own, and nothing runs it.
		if len(jobs) < 2 {
			t.Errorf("%s has no job but the one that checks the tag", path)
		}
		for _, j := range jobs {
			if j.name == "tag" {
				continue
			}
			if !slices.Contains(j.lines, "    needs: tag") {
				t.Errorf("%s: job %s does not wait for the tag to be checked", path, j.name)
			}
			code := strings.ReplaceAll(j.code(), "/main/.allowed_signers", "")
			if m := regexp.MustCompile(`origin/main|heads/main|/main/|origin main\b`).FindString(code); m != "" {
				t.Errorf("%s: job %s takes something from main (%q)", path, j.name, m)
			}
			if !slices.Contains(j.lines, "          CHECKED: ${{ needs.tag.outputs.commit }}") ||
				!slices.Contains(j.lines, `          if [ "$(git rev-parse HEAD)" != "${CHECKED}" ]; then`) {
				t.Errorf("%s: job %s does not hold itself to the commit whose tag was checked", path, j.name)
			}
			if regexp.MustCompile(`(?m)^ {4}(if|continue-on-error):`).MatchString(j.code()) {
				t.Errorf("%s: job %s may run when the tag was refused", path, j.name)
			}
		}
	}
}

// A tag's characters are checked before its pattern.
//
// grep matches line by line, so a name holding a line break passes a pattern
// for the whole line on its first line alone, and the rest of it goes into
// the commands that follow.
func TestATagsCharactersAreCheckedBeforeItsPattern(t *testing.T) {
	const guard = `'' | *[!A-Za-z0-9.-]*)`
	const pattern = `grep -Eqx 'v[0-9]+`
	matched := 0
	for _, path := range everyWorkflow(t) {
		for _, j := range workflowJobs(t, path) {
			for i, before := 0, strings.Split(j.code(), pattern); i < len(before)-1; i++ {
				matched++
				if !strings.Contains(before[i], guard) {
					t.Errorf("%s: job %s matches a tag line by line without refusing other characters first", path, j.name)
				}
			}
		}
	}
	if matched < 4 {
		t.Errorf("%d places match a tag's name; both jobs of both release workflows do", matched)
	}
}

// The machine that holds the key runs the tag's files and nothing else.
//
// main is fetched there for its signers and its history. A commit landed
// after the tag is not code anybody read for this release, and running it
// beside the key would hand it the one thing the split between building and
// signing keeps apart.
func TestOnlyTheTagsOwnFilesRunWhereTheKeyIs(t *testing.T) {
	lines := releaseFile(t, "scripts/release.ps1")
	script := withoutComments(lines)

	if strings.Contains(script, "origin/main:") {
		t.Error("release.ps1 reads a file of main")
	}
	order := []string{
		"Assert-TagCheckout 'before anything runs'",
		"& $bash.Source scripts/check-release-tag.sh $Tag refs/remotes/origin/main",
		"gh release download $Tag",
		`& $bash.Source scripts/check-release-list.sh "dist/$Tag" $Tag`,
		"Assert-TagCheckout 'after the checks, before the rebuild'",
		"& $bash.Source $buildScript $Tag 'dist-local'",
		"ssh-keygen -Y sign",
	}
	last := -1
	for _, step := range order {
		if n := strings.Count(script, step); n != 1 {
			t.Errorf("release.ps1 has %q %d times; it is asked for once", step, n)
			continue
		}
		at := strings.Index(script, step)
		if at < last {
			t.Errorf("release.ps1 reaches %q too early", step)
		}
		last = at
	}

	// Files git does not track are built as readily as those it does, and
	// `git diff` does not see them. Nor does `git status` say anything of one
	// .gitignore hides, unless it is asked to.
	if !strings.Contains(script, "git -c core.fsmonitor=false status --porcelain --untracked-files=all --ignored=matching)") {
		t.Error("release.ps1 does not see every file added to the checkout")
	}
	// Nor of a changed file the checkout's index says not to look at. So the
	// question is asked with an index of its own, out of the commit, and the
	// checkout's is back before anything else runs.
	own, read, asked, back := strings.Index(script, "$env:GIT_INDEX_FILE = $index"), strings.Index(script, "git read-tree HEAD"),
		strings.Index(script, "status --porcelain"), strings.Index(script, "Remove-Item Env:GIT_INDEX_FILE")
	if own < 0 || read < own || asked < read || back < asked {
		t.Error("release.ps1 asks git for changes with the checkout's own index, which can hide one")
	}
	if !strings.Contains(script, `-cnotmatch '^!! (dist/|dist-local/|NOTES\.md|\.vscode/|\.idea/)$'`) {
		t.Error("release.ps1 passes over other files than the five it may")
	}

	// Each stop was taken out once to see that a case in the test fails. A new
	// one is tried the same way, and the number in the test's header with it: on
	// 26 December 2026, 23 of the 26 could go and nothing noticed.
	stops := regexp.MustCompile(`\bthrow `).FindAllString(withoutComments(releaseFile(t, "scripts/release.ps1")), -1)
	tried := strings.Join(releaseFile(t, "scripts/test-release-script.sh"), "\n")
	if want := fmt.Sprintf("# Each of the %d stops of release.ps1 was taken out once", len(stops)); !strings.Contains(tried, want) {
		t.Errorf("release.ps1 has %d stops, and scripts/test-release-script.sh does not say that it tried so many", len(stops))
	}

	// The comparison is not an option. The word is accepted because notes
	// written before 2026-12-22 still have it, and read by nothing.
	if n := strings.Count(script, "$Compare"); n != 1 || !strings.Contains(script, "[switch]$Compare") {
		t.Errorf("release.ps1 names $Compare %d times; it is declared and never asked about", n)
	}
}

// A build uses the Go and the modules go.mod names, whatever is installed and
// however the machine is set.
//
// Left to itself a newer Go builds with itself, and a go.work file, which
// .gitignore hides from git status, points the build at other copies of the
// modules. Either changes every byte. scripts/test-build.sh builds with these
// and the machine's other settings in the way.
func TestABuildUsesOnlyWhatGoModNames(t *testing.T) {
	script := withoutComments(releaseFile(t, "scripts/build.sh"))
	const toolchain = `GOTOOLCHAIN="go$(sed -n 's/^go //p' go.mod)"`
	const export = "export GOTOOLCHAIN GOENV=off GOWORK=off"
	set, exported, first := strings.Index(script, toolchain), strings.Index(script, export), strings.Index(script, "go build")
	if set < 0 || exported < set || first < exported {
		t.Error("build.sh builds before it settles which Go and which modules it builds with")
	}
	// And that what go fetches is checked, whatever the machine is set to.
	const checked = "export GOSUMDB=sum.golang.org GONOSUMDB='' GOPRIVATE='' GONOPROXY='' GOINSECURE=''"
	if at := strings.Index(script, checked); at < 0 || first < at {
		t.Error("build.sh leaves it to the machine whether Go's checksum database is asked")
	}
	for _, path := range releaseWorkflows {
		if !strings.Contains(strings.Join(releaseFile(t, path), "\n"),
			`echo "GOTOOLCHAIN=go$(sed -n 's/^go //p' go.mod)" >> "$GITHUB_ENV"`) {
			t.Errorf("%s does not hold its other Go commands to go.mod's version", path)
		}
	}
}

// Every published file is looked at, not only those the list names.
func TestTheReproductionReadsEveryPublishedFile(t *testing.T) {
	jobs := workflowJobs(t, ".github/workflows/reproduce.yml")
	at := slices.IndexFunc(jobs, func(j job) bool { return j.name == "reproduce" })
	if at < 0 {
		t.Fatal("reproduce.yml has no job called reproduce")
	}
	code := jobs[at].code()
	download := strings.Index(code, `gh release download "${TAG}" --dir published --clobber`)
	list := strings.Index(code, `sh scripts/check-release-list.sh published "${TAG}"`)
	build := strings.Index(code, `bash scripts/build.sh "${TAG}" rebuilt`)
	if download < 0 || list < download || build < list {
		t.Error("the reproduction does not hold everything it downloads to the list before it builds")
	}
	if strings.Contains(code, "--pattern") {
		t.Error("the reproduction downloads only the files it already knows, so one added to a release is never seen")
	}
}

// No workflow runs on whatever GitHub calls latest today.
//
// The name is moved without a commit here, and a release with it.
func TestEveryRunnerIsNamedByItsVersion(t *testing.T) {
	runner := regexp.MustCompile(`(?m)^\s*(?:-\s+)?runs-on:\s*(\S.*)$`)
	for _, path := range everyWorkflow(t) {
		code := withoutComments(releaseFile(t, path))
		if strings.Contains(code, "-latest") {
			t.Errorf("%s names a machine by \"latest\"", path)
		}
		found := runner.FindAllStringSubmatch(code, -1)
		if len(found) != len(workflowJobs(t, path)) {
			t.Errorf("%s has %d jobs and names %d machines", path, len(workflowJobs(t, path)), len(found))
		}
		for _, m := range found {
			if !regexp.MustCompile(`^[a-z]+-\d+(\.\d+)?$`).MatchString(m[1]) {
				t.Errorf("%s runs on %q, which is not a version", path, m[1])
			}
		}
	}
}

// A workflow starts with no permission, and each job asks for its own.
func TestEveryWorkflowStartsWithNoPermission(t *testing.T) {
	for _, path := range everyWorkflow(t) {
		if !slices.Contains(releaseFile(t, path), "permissions: {}") {
			t.Errorf("%s does not begin with no permission", path)
		}
		for _, j := range workflowJobs(t, path) {
			if !regexp.MustCompile(`(?m)^ {4}permissions:`).MatchString(j.code()) {
				t.Errorf("%s: job %s does not say what it may do", path, j.name)
			}
		}
	}
}

// A pull request's commits are checked against the keys main lists.
//
// Read from the pull request, the list passed a commit signed by a key that
// the same pull request had added to it.
func TestAPullRequestCannotBringItsOwnSigner(t *testing.T) {
	jobs := workflowJobs(t, ".github/workflows/ci.yml")
	at := slices.IndexFunc(jobs, func(j job) bool { return j.name == "commit-signatures" })
	if at < 0 {
		t.Fatal("ci.yml has no job that checks a pull request's signatures")
	}
	code := jobs[at].code()
	for _, part := range []string{
		`git update-ref refs/base "${parents[1]}"`,
		`git show refs/base:.github/commit-signers > "${signers}"`,
		`git config gpg.ssh.allowedSignersFile "${signers}"`,
		`git rev-list refs/base..refs/head`,
		`if [ "${checked}" -eq 0 ]; then`,
	} {
		if !strings.Contains(code, part) {
			t.Errorf("the job that checks signatures no longer has %q", part)
		}
	}
	if strings.Contains(code, "git checkout") {
		t.Error("the job that checks signatures checks the pull request out, and could read its list")
	}
}

// Every script that tests a release script is run by CI.
func TestTheReleaseChecksAreRunByCI(t *testing.T) {
	found, err := filepath.Glob("../../scripts/test-*.sh")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) < 7 {
		t.Fatalf("%d scripts test the release; there are seven", len(found))
	}
	code := ciJob(t, "build-command").code()
	for _, path := range found {
		if !runsScript(code, filepath.Base(path)) {
			t.Errorf("CI does not run %s", filepath.Base(path))
		}
	}
}

func ciJob(t *testing.T, name string) job {
	t.Helper()
	jobs := workflowJobs(t, ".github/workflows/ci.yml")
	at := slices.IndexFunc(jobs, func(j job) bool { return j.name == name })
	if at < 0 {
		t.Fatalf("ci.yml has no job %s", name)
	}
	return jobs[at]
}

// runsScript says whether a job runs a script as a command of its own, whose
// failure ends the step.
func runsScript(code, name string) bool {
	return regexp.MustCompile(`(?m)^ {10}sh scripts/` + regexp.QuoteMeta(name) + `( "\$\{RUNNER_TEMP\}/sums")?$`).MatchString(code)
}

// What signs a release is tried on Windows, where it is signed, and Windows
// has to build the files Linux built.
//
// The maintainer signs only if a rebuild on Windows matches the workflow's
// build on Linux, so a change that breaks either is one nobody can release.
func TestAReleaseIsTriedWhereItIsSigned(t *testing.T) {
	windows := ciJob(t, "release-windows")
	code := windows.code()
	if !regexp.MustCompile(`(?m)^ {4}runs-on: windows-\d+$`).MatchString(code) {
		t.Error("the job that tries a release on Windows does not run there")
	}
	for _, script := range []string{"test-release-list.sh", "test-release-script.sh", "test-publish-block.sh", "test-tag-push.sh", "test-main-checks.sh", "test-build.sh"} {
		if !runsScript(code, script) {
			t.Errorf("%s is not run on Windows", script)
		}
	}
	if !slices.Contains(windows.lines, "    needs: build-command") ||
		!strings.Contains(code, "LINUX: ${{ needs.build-command.outputs.sums }}") ||
		!strings.Contains(code, `if [ "${have}" != "${LINUX}" ]; then`) {
		t.Error("what Windows builds is not compared with what Linux built")
	}
	if !strings.Contains(ciJob(t, "build-command").code(), `echo "sums=$(sha256sum < "${RUNNER_TEMP}/sums" | cut -d' ' -f1)" >> "${GITHUB_OUTPUT}"`) {
		t.Error("the Linux build does not hand its list to the Windows one")
	}
	if regexp.MustCompile(`(?m)^\s*(- )?(if|continue-on-error):`).MatchString(code) {
		t.Error("the Windows job runs only on a condition, or may fail without failing")
	}
}

// The block that publishes is one statement, and publishes in one place.
//
// It is pasted into a PowerShell window, which runs an if as soon as its brace
// closes at the end of a line: an elseif or else that begins the next line is
// then a command of its own, and the block stops there having done nothing.
// scripts/test-publish-block.sh runs the block from a file, which does not
// show that.
func TestThePublishBlockIsOneStatement(t *testing.T) {
	page := strings.Join(releaseFile(t, "docs/releasing.md"), "\n")
	for _, block := range regexp.MustCompile("(?s)```powershell\n(.*?)```").FindAllStringSubmatch(page, -1) {
		for _, line := range strings.Split(block[1], "\n") {
			if regexp.MustCompile(`^\s*(elseif|else)\b`).MatchString(line) {
				t.Errorf("docs/releasing.md begins a line with %q, which a PowerShell window runs as a command of its own", strings.TrimSpace(line))
			}
		}
		for _, m := range regexp.MustCompile(`--jq '([^']*)'`).FindAllStringSubmatch(block[1], -1) {
			if strings.Contains(m[1], `"`) || strings.Contains(m[1], ".[0]") {
				t.Errorf("docs/releasing.md hands jq %q, which Windows PowerShell breaks or which prints null before a run exists", m[1])
			}
		}
	}
	if n := strings.Count(page, "--draft=false"); n != 1 {
		t.Errorf("docs/releasing.md publishes in %d places; the one inside the check is the only one there should be", n)
	}
	if !strings.Contains(page, `$ok = ($mine -match 'SHA256SUMS\.sig ') -and ($theirs -ceq $mine)`) {
		t.Error("docs/releasing.md publishes without comparing the whole draft with what was signed")
	}
	script := withoutComments(releaseFile(t, "scripts/release.ps1"))
	for _, command := range []string{"gh release upload", "gh release edit"} {
		if strings.Contains(script, command) {
			t.Errorf("release.ps1 gives its own %q; docs/releasing.md has the one that compares first", command)
		}
	}
	for _, path := range []string{"docs/releasing.md", "scripts/release.ps1", ".github/workflows/build-release.yml"} {
		for _, line := range releaseFile(t, path) {
			if strings.Contains(line, "release.ps1 -Tag") && !strings.Contains(line, "-ExecutionPolicy Bypass") {
				t.Errorf("%s hands release.ps1 a tag without a way to run it: %s", path, strings.TrimSpace(line))
			}
		}
	}
}

// A tag is pushed only by the statement that looks where it goes, which
// scripts/test-tag-push.sh runs, and signed for only in a folder that holds it
// and nothing else.
//
// On 2026-12-22 the first candidate cut by Porch's page was pushed to another
// product, whose window it was pasted in, and the second was refused for the
// old builds the maintainer's own folder had gathered.
func TestAReleaseIsPushedHereAndSignedInAFolderOfItsOwn(t *testing.T) {
	page := strings.Join(releaseFile(t, "docs/releasing.md"), "\n")
	tagged, signed := 0, 0
	for _, block := range regexp.MustCompile("(?s)```powershell\n(.*?)```").FindAllStringSubmatch(page, -1) {
		for _, m := range regexp.MustCompile(`(?m)^\s*git tag -s (\S+)`).FindAllStringSubmatchIndex(block[1], -1) {
			tagged++
			tag := block[1][m[2]:m[3]]
			looks := "\nif (\"$(git -c 'alias.checks=!sh scripts/main-checks.sh' checks HEAD)\" -ceq 'green') {\n"
			if !strings.HasSuffix(tag, "-rc1") && !strings.HasSuffix(block[1][:m[0]], looks) {
				t.Errorf("docs/releasing.md makes %s without asking how the checks on that commit ended", tag)
			}
			if !strings.Contains(block[1][m[1]:], "\nif (\"$(git remote get-url --push --all origin)\" -notmatch '^(https://github\\.com/|git@github\\.com:|ssh://git@github\\.com/)denyfirst/site(\\.git)?$') {\n") ||
				!strings.Contains(block[1][m[1]:], "\n} elseif (\"$(git ls-remote origin refs/heads/main)\" -cne \"$(git rev-parse '"+tag+"^{commit}')`trefs/heads/main\") {\n") ||
				!strings.Contains(block[1][m[1]:], "\n} else { git push origin "+tag+" }\n") {
				t.Errorf("docs/releasing.md pushes %s without asking where to, or what GitHub's main is on", tag)
			}
		}
		for _, m := range regexp.MustCompile(`(?m)^powershell\.exe .*release\.ps1 -Tag (\S+)$`).FindAllStringSubmatchIndex(block[1], -1) {
			signed++
			tag := block[1][m[2]:m[3]]
			own := "git worktree add --detach ..\\site-release " + tag + "\nSet-Location ..\\site-release\n"
			if !strings.HasSuffix(block[1][:m[0]], own) {
				t.Errorf("docs/releasing.md signs %s outside a folder of its own", tag)
			}
		}
	}
	if n := strings.Count(page, "git push"); n != 2 {
		t.Errorf("docs/releasing.md pushes in %d places; the two that look first are the only ones there should be", n)
	}
	if tagged != 2 || signed != 2 {
		t.Errorf("docs/releasing.md makes %d tags and signs %d times, for the dry run and for the release", tagged, signed)
	}
	if n := strings.Count(page, "git worktree remove ..\\site-release"); n != 2 {
		t.Errorf("docs/releasing.md removes the folder it signs in %d times, once for each it makes", n)
	}
}

// The site is looked at for known vulnerabilities every night, and its
// toolchain every week, by the same govulncheck a change and a release are. CI
// asks only when something changes, and a report about code nobody touched
// found nobody until 2026-12-22. Each job names the schedule it does not run
// on, by the same text the schedule is written in: a time changed in one place
// alone would leave a job that runs on both, or on neither.
func TestTheWatchLooksEveryNight(t *testing.T) {
	watch := strings.Join(releaseFile(t, ".github/workflows/security-watch.yml"), "\n")
	times := regexp.MustCompile(`(?m)^    - cron: "(\d+ \d+) \* \* (\*|\d)"$`).FindAllStringSubmatch(watch, -1)
	if len(times) != 2 || times[0][2] != "*" || times[1][2] == "*" {
		t.Fatalf("security-watch.yml runs on %v, and not every night and once a week", times)
	}
	night, week := times[0][1]+" * * *", times[1][1]+" * * "+times[1][2]
	for job, not := range map[string]string{"vulnerabilities:\n    name: Known vulnerabilities": week, "toolchain:\n    name: The toolchain is current": night} {
		if !strings.Contains(watch, "\n  "+job+"\n    if: github.event.schedule != '"+not+"'\n") {
			t.Errorf("the job %q does not say it leaves %q to the other", strings.Fields(job)[0], not)
		}
	}
	for _, want := range []string{
		`govulncheck" ./... || status=$?`,
		`if [ "${status}" -eq 3 ]; then`,
		`exit "${status}"`,
		"https://proxy.golang.org/golang.org/toolchain/@v/list",
		"is no longer supported",
		"is out.",
	} {
		if !strings.Contains(watch, want) {
			t.Errorf("security-watch.yml no longer has %q", want)
		}
	}
	if strings.Contains(watch, "continue-on-error") {
		t.Error("the watch is allowed to fail without anybody seeing it")
	}

	pin := regexp.MustCompile(`golang\.org/x/vuln/cmd/govulncheck@(v[0-9.]+)`)
	pins := map[string]bool{}
	for _, path := range []string{".github/workflows/ci.yml", ".github/workflows/build-release.yml", ".github/workflows/security-watch.yml"} {
		found := pin.FindAllStringSubmatch(strings.Join(releaseFile(t, path), "\n"), -1)
		if len(found) == 0 {
			t.Errorf("%s runs no pinned govulncheck", path)
		}
		for _, m := range found {
			pins[m[1]] = true
		}
		// And runs it one way, with go.mod's own go first on the PATH: what
		// builds a release is not the first to try a new version of it.
		if n := strings.Count(strings.Join(releaseFile(t, path), "\n"), "\n          PATH=\"$(go env GOROOT)/bin:${PATH}\" \"$(go env GOPATH)/bin/govulncheck\" ./..."); n != len(found) {
			t.Errorf("%s installs govulncheck %d times and runs it as the others do %d times", path, len(found), n)
		}
	}
	if len(pins) != 1 {
		t.Errorf("the workflows pin different govulncheck versions: %v", pins)
	}
}

// The watch reads the newest release too, which is what people run. Main is
// green once a fixed module or a fixed Go is on it, and until a release follows
// everybody who runs one still has the fault. It is read by its tag, with the Go
// it was built with, every night, and a finding says that a release has to
// follow (asked for by Rootwell's review of 2026-12-22).
func TestTheWatchReadsTheNewestReleaseToo(t *testing.T) {
	watch := strings.Join(releaseFile(t, ".github/workflows/security-watch.yml"), "\n")
	at := strings.Index(watch, "\n  release:\n    name: Known vulnerabilities in the newest release\n")
	next := strings.Index(watch, "\n  toolchain:\n")
	if at < 0 || next < at {
		t.Fatal("security-watch.yml has no job that reads the newest release")
	}
	job := watch[at:next]
	night := regexp.MustCompile(`(?m)^    if: github\.event\.schedule != '([^']+)'$`)
	mains := strings.Index(watch, "\n  vulnerabilities:\n")
	if mains < 0 || mains > at {
		t.Fatal("security-watch.yml has no job that reads main before the one that reads the release")
	}
	of, release := night.FindString(watch[mains:at]), night.FindString(job)
	if of == "" || of != release {
		t.Errorf("the release is read on another schedule than main: %q and %q", release, of)
	}
	for _, step := range []struct{ text, why string }{
		{`releases/latest" --jq .tag_name)"`, "the newest release is the one GitHub names, not a draft and not a candidate"},
		{`grep -Eqx 'v[0-9]+\.[0-9]+\.[0-9]+'; then`, "only a release's name is taken, and never a candidate's"},
		{`git checkout -q --detach "refs/tags/${tag}"`, "what is read is the release's own source"},
		{`toolchain="$(go env GOVERSION)"`, "it is read with the Go the release was built with"},
		{`govulncheck" ./... || status=$?`, "the job keeps govulncheck's exit code"},
		{`if [ "${status}" -eq 3 ]; then`, "exit code 3 is the one that means a finding"},
		{`exit "${status}"`, "the job fails either way"},
		{"release has to follow", "a finding says what is owed"},
	} {
		if !strings.Contains(job, step.text) {
			t.Errorf("the job that reads the newest release no longer has %q: %s", step.text, step.why)
		}
	}
	if strings.Contains(job, "GITHUB_REF_NAME") || strings.Contains(job, "continue-on-error") {
		t.Error("the job that reads the newest release reads something else, or may fail without anybody seeing it")
	}
}
