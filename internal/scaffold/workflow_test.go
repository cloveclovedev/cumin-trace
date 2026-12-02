package scaffold

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/cloveclovedev/cumin-trace/templates"
)

// CTR-CHK-005, CTR-CMD-004: after init with the binary of a release, the
// workflow runs on every pull request, installs the binary with the action of
// that version, and runs cumin-trace check.
func TestWritesTheWorkflowThatRunsTheCheckOnPullRequests(t *testing.T) {
	root := t.TempDir()
	runInitWithVersion(t, root, "PC", "", "v1.2.3")

	workflow := readFile(t, root, CheckWorkflow)

	for _, want := range []string{
		"on:\n  pull_request:\n\n",
		"permissions:\n  contents: read\n",
		"      - uses: cloveclovedev/cumin-trace@v1.2.3\n",
		"run: cumin-trace check\n",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the workflow has no %q:\n%s", want, workflow)
		}
	}
	if strings.Contains(workflow, "{{version}}") || strings.Contains(workflow, "setup-go") {
		t.Errorf("the workflow holds a value that is not replaced, or sets up Go:\n%s", workflow)
	}
}

// CTR-SITE-018, CTR-CMD-004: after init with the binary of a release, the
// workflow runs on every pull request with read permission only, installs the
// binary with the action of that version, writes the site template, and builds
// and checks the site. It reads no issues and publishes nothing.
func TestWritesTheWorkflowThatChecksTheSiteOnPullRequests(t *testing.T) {
	root := t.TempDir()
	runInitWithVersion(t, root, "PC", "", "v1.2.3")

	workflow := readFile(t, root, SiteCheckWorkflow)

	for _, want := range []string{
		"on:\n  pull_request:\n\npermissions:\n  contents: read\n\njobs:",
		"with:\n          persist-credentials: false\n",
		"      - uses: cloveclovedev/cumin-trace@v1.2.3\n",
		"run: cumin-trace site\n",
		"node-version-file: .cumin-trace/site/.node-version",
		"run: npm --prefix .cumin-trace/site ci\n",
		"run: npm --prefix .cumin-trace/site run check-site\n",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the workflow has no %q:\n%s", want, workflow)
		}
	}
	for _, unwanted := range []string{"{{version}}", "cumin-trace trace", "GITHUB_TOKEN", ": write", "if:", "continue-on-error"} {
		if strings.Contains(workflow, unwanted) {
			t.Errorf("the workflow has %q:\n%s", unwanted, workflow)
		}
	}
}

// CTR-SITE-018: the design document shows the same text of the workflow as
// the embedded template.
func TestTheDesignShowsTheTextOfTheEmbeddedSiteCheckWorkflow(t *testing.T) {
	designShowsEmbedded(t, "## プロダクトのサイトの検査の workflow", "workflows/cumin-trace-site-check.yml")
}

// CTR-CHK-005: the design document shows the same text of the workflow as
// the embedded template.
func TestTheDesignShowsTheTextOfTheEmbeddedWorkflow(t *testing.T) {
	designShowsEmbedded(t, "## プロダクトの check の workflow", "workflows/cumin-trace-check.yml")
}

// CTR-DASH-008: the design document shows the same text of the example
// workflow of the site as the embedded template.
func TestTheDesignShowsTheTextOfTheEmbeddedSiteWorkflow(t *testing.T) {
	designShowsEmbedded(t, "## プロダクトのサイトの workflow", "workflows/cumin-trace-site.yml")
}

// designShowsEmbedded fails the test when the YAML block of the section of
// release.md differs from the embedded file.
func designShowsEmbedded(t *testing.T, heading, source string) {
	t.Helper()
	embedded, err := templates.Files.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	designShows(t, heading, string(embedded))
}

// designShows fails the test when the YAML block of the section of
// release.md differs from the text.
func designShows(t *testing.T, heading, text string) {
	t.Helper()
	design, err := os.ReadFile(filepath.Join("..", "..", "docs", "ja", "designs", "templates", "release.md"))
	if err != nil {
		t.Fatal(err)
	}

	_, section, found := strings.Cut(string(design), "\n"+heading+"\n")
	_, block, inBlock := strings.Cut(section, "\n```yaml\n")
	shown, _, closed := strings.Cut(block, "\n```\n")
	if !found || !inBlock || !closed {
		t.Fatalf("release.md has no YAML block in the section %q", heading)
	}
	if shown+"\n" != text {
		t.Errorf("release.md shows:\n%s\nthe file is:\n%s", shown, text)
	}
}

// CTR-CHK-005, CTR-DASH-008: a binary without the version of a release
// writes no workflow, and says so with one line for each workflow. A
// workflow that exists is reported as such.
func TestSkipsTheWorkflowWithoutTheVersionOfARelease(t *testing.T) {
	const noVersion = "skipped .github/workflows/cumin-trace-check.yml: this cumin-trace has no version; use a release binary\n" +
		"skipped .github/workflows/cumin-trace-site.yml: this cumin-trace has no version; use a release binary\n" +
		"skipped .github/workflows/cumin-trace-site-check.yml: this cumin-trace has no version; use a release binary\n"
	for _, version := range []string{"", "(devel)", "v0.1.1-0.20261014120000-2c029c5abcde", "v0.1.0+dirty"} {
		root := t.TempDir()

		output := runInitWithVersion(t, root, "PC", "", version)

		if !strings.HasSuffix(output, "\n"+noVersion) {
			t.Errorf("with version %q: got output:\n%s\nwant the last lines %q", version, output, noVersion)
		}
		for _, workflow := range []string{CheckWorkflow, SiteWorkflow, SiteCheckWorkflow} {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(workflow))); !os.IsNotExist(err) {
				t.Errorf("with version %q: got error %v for %s, want no file", version, err, workflow)
			}
		}
	}

	root := t.TempDir()
	runInit(t, root, "PC", "")

	output := runInitWithVersion(t, root, "PC", "", "")

	const exists = "skipped .github/workflows/cumin-trace-check.yml: already exists\n" +
		"skipped .github/workflows/cumin-trace-site.yml: already exists\n" +
		"skipped .github/workflows/cumin-trace-site-check.yml: already exists\n"
	if !strings.HasSuffix(output, exists) {
		t.Errorf("got output:\n%s\nwant the workflows skipped as files that exist", output)
	}
}

// CTR-DASH-008, CTR-CMD-004: after init with the binary of a release, the
// example workflow runs on a push to main and on a schedule, with read
// permissions only. It installs the binary with the action of that version,
// writes the trace
// to .cumin-trace/trace.json, and then builds the site that cumin-trace site
// wrote. It publishes nothing.
// CTR-TRC-010: the checkout fetches the whole git history, which the trace
// reads, and keeps the token out of .git/config.
func TestWritesTheWorkflowThatRebuildsTheSiteWithTheTrace(t *testing.T) {
	root := t.TempDir()
	runInitWithVersion(t, root, "PC", "", "v1.2.3")

	workflow := readFile(t, root, SiteWorkflow)

	for _, want := range []string{
		"on:\n  push:\n    branches:\n      - main\n  schedule:\n    - cron: ",
		"permissions:\n  contents: read\n  issues: read\n  pull-requests: read\n\njobs:",
		"      - uses: cloveclovedev/cumin-trace@v1.2.3\n",
		"GITHUB_TOKEN: ${{ github.token }}",
		"run: cumin-trace site\n",
		"run: cumin-trace trace > .cumin-trace/trace.json\n",
		"node-version-file: .cumin-trace/site/.node-version",
		"run: npm --prefix .cumin-trace/site ci\n",
		"run: npm --prefix .cumin-trace/site run build\n",
		"with:\n          persist-credentials: false\n",
		"          fetch-depth: 0\n",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the workflow has no %q:\n%s", want, workflow)
		}
	}
	for _, unwanted := range []string{"{{version}}", ": write", "uses: actions/upload-", "uses: actions/deploy-"} {
		if strings.Contains(workflow, unwanted) {
			t.Errorf("the workflow has %q:\n%s", unwanted, workflow)
		}
	}
}

// CTR-DASH-008: when the trace fails, the build does not run. The trace
// step comes before the build steps, and no step overrides the default
// status check success() or lets the job pass with a failed step.
func TestTheSiteWorkflowBuildsOnlyAfterTheTrace(t *testing.T) {
	workflow, err := templates.Files.ReadFile("workflows/cumin-trace-site.yml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(workflow)

	trace := strings.Index(text, "- name: cumin-trace trace\n")
	for _, step := range []string{"- uses: actions/setup-node@", "- name: npm ci\n", "- name: Build the site\n"} {
		if at := strings.Index(text, step); trace < 0 || at < trace {
			t.Errorf("the step %q comes before the trace, or the trace is missing:\n%s", step, text)
		}
	}
	for _, unwanted := range []string{"if:", "continue-on-error", "|| true"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the workflow has %q, which can run a step after a failed trace:\n%s", unwanted, text)
		}
	}
}

// readRepositoryFile returns a file of this repository by its path from the
// root.
func readRepositoryFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// actionVersion matches the line of action.yml that names the version of the
// binary that the action installs.
var actionVersion = regexp.MustCompile(`(?m)^        VERSION: (.*)$`)

// CTR-CMD-004: the action names one release version, downloads the binary of
// the runner and checksums.txt of that release, checks the checksum, and puts
// the binary on the PATH. The release workflow stops a tag that differs from
// the version, so that the action of a tag installs the binary of that tag.
func TestTheActionInstallsTheBinaryOfItsVersion(t *testing.T) {
	action := readRepositoryFile(t, "action.yml")

	versions := actionVersion.FindAllStringSubmatch(action, -1)
	if len(versions) != 1 || ReleaseVersion(versions[0][1]) == "" {
		t.Errorf("action.yml: got the version lines %q, want one line with a release version", versions)
	}
	for _, want := range []string{
		"using: composite",
		"https://github.com/cloveclovedev/cumin-trace/releases/download/$VERSION",
		`"$url/$file"`,
		`"$url/checksums.txt"`,
		`grep " $file\$" checksums.txt | sha256sum --check -`,
		`grep " $file\$" checksums.txt | shasum -a 256 --check -`,
		`echo "$dir/bin" >> "$GITHUB_PATH"`,
	} {
		if !strings.Contains(action, want) {
			t.Errorf("action.yml has no %q:\n%s", want, action)
		}
	}
	for _, target := range []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64"} {
		if !strings.Contains(action, "file=cumin-trace-"+target+" ;;") {
			t.Errorf("action.yml installs no binary for %s", target)
		}
	}

	release := readRepositoryFile(t, ".github/workflows/release.yml")
	check := strings.Index(release, "- name: Check the version of the action\n")
	publish := strings.Index(release, "- name: Publish the release\n")
	if check < 0 || publish < check {
		t.Errorf("release.yml checks the version of the action after the publish, or not at all:\n%s", release)
	}
}

// CTR-CMD-004: the design document shows the same text of the action and of
// the release workflow as the repository.
func TestTheDesignShowsTheTextOfTheActionAndTheRelease(t *testing.T) {
	designShows(t, "## Action", readRepositoryFile(t, "action.yml"))
	designShows(t, "## このリポジトリのリリース", readRepositoryFile(t, ".github/workflows/release.yml"))
}

// CTR-CMD-004: every workflow that init writes installs the binary with the
// action right after the checkout, before any step runs cumin-trace.
func TestTheWorkflowsInstallTheBinaryBeforeTheyRunIt(t *testing.T) {
	for _, source := range []string{"workflows/cumin-trace-check.yml", "workflows/cumin-trace-site.yml", "workflows/cumin-trace-site-check.yml"} {
		workflow, err := templates.Files.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		text := string(workflow)
		checkout := strings.Index(text, "\n      - uses: actions/checkout@")
		install := strings.Index(text, "\n      - uses: cloveclovedev/cumin-trace@{{version}}\n")
		if checkout < 0 || install < checkout {
			t.Errorf("%s: no checkout, or no install after it:\n%s", source, text)
			continue
		}
		if next := checkout + 1 + strings.Index(text[checkout+1:], "\n      - "); next != install {
			t.Errorf("%s: the step after the checkout is not the install:\n%s", source, text)
		}
		if run := strings.Index(text, "run: cumin-trace "); run < 0 || run < install {
			t.Errorf("%s: a step runs cumin-trace before the install, or none runs it:\n%s", source, text)
		}
	}
}
