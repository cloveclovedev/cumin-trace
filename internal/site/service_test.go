package site

import (
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/cloveclovedev/cumin-trace/templates"
)

func run(t *testing.T, root string) string {
	t.Helper()
	var stdout strings.Builder
	if err := Run(root, &stdout); err != nil {
		t.Fatal(err)
	}
	return stdout.String()
}

// repository returns a new directory with the settings file at its top.
func repository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, ".cumin-trace.toml", "prefix = \"PC\"\n")
	return root
}

func put(t *testing.T, root, name, text string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, root, name string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func missing(root, name string) bool {
	_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name)))
	return os.IsNotExist(err)
}

// CTR-SITE-001: the command writes every file of the embedded site template,
// byte for byte, with a leading "." on the names that go:embed cannot hold.
func TestWritesTheSiteTemplateWithTheEmbeddedBytes(t *testing.T) {
	root := repository(t)

	if got, want := run(t, root), "written .cumin-trace/site\n"; got != want {
		t.Errorf("got output %q, want %q", got, want)
	}

	embedded := map[string]bool{}
	err := fs.WalkDir(templates.Files, "site", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			embedded[name] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range Files {
		want, err := templates.Files.ReadFile(Source(name))
		if err != nil {
			t.Fatal(err)
		}
		if got := get(t, root, path.Join(Dir, name)); got != string(want) {
			t.Errorf("%s does not hold the embedded bytes", name)
		}
		delete(embedded, Source(name))
	}
	for name := range embedded {
		t.Errorf("the command does not write the embedded file %s", name)
	}
}

// CTR-SITE-001: git sees no file that the command writes, also with no
// .gitignore at the top of the repository.
func TestGitSeesNoFileOfTheSiteTemplate(t *testing.T) {
	root := repository(t)
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	// The settings file of the test is committed to git's index, so that
	// the status shows only what the command writes.
	if out, err := exec.Command("git", "-C", root, "add", "--", ".cumin-trace.toml").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}

	run(t, root)

	out, err := exec.Command("git", "-C", root, "status", "--porcelain", "--untracked-files=all").Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "A  .cumin-trace.toml\n" {
		t.Errorf("git sees:\n%s\nwant only the settings file that the test added", out)
	}
}

// CTR-SITE-001: a second run leaves the template of this binary only: it
// removes a file of an older template, the output and the cache of a build,
// and an edit by hand. The dependencies and the trace result stay.
func TestASecondRunLeavesOnlyTheTemplateOfThisBinary(t *testing.T) {
	root := repository(t)
	run(t, root)
	put(t, root, Dir+"/src/old.mjs", "old")
	put(t, root, Dir+"/dist/index.html", "old")
	put(t, root, Dir+"/.astro/data.json", "old")
	put(t, root, Dir+"/node_modules/.astro/data.json", "old")
	put(t, root, Dir+"/node_modules/astro/package.json", "{}")
	put(t, root, Dir+"/src/requirements.css", "edited")
	put(t, root, StateDir+"/trace.json", "{}")

	run(t, root)

	for _, name := range []string{"src/old.mjs", "dist", ".astro", "node_modules/.astro"} {
		if !missing(root, path.Join(Dir, name)) {
			t.Errorf("%s is still there", name)
		}
	}
	if got := get(t, root, Dir+"/src/requirements.css"); got == "edited" {
		t.Error("the edit by hand is still there")
	}
	if got := get(t, root, Dir+"/node_modules/astro/package.json"); got != "{}" {
		t.Error("the dependencies changed")
	}
	if got := get(t, root, StateDir+"/trace.json"); got != "{}" {
		t.Error("the trace result changed")
	}
}

// CTR-SITE-017: the command leaves every file outside .cumin-trace/ as it is.
func TestLeavesTheFilesOfTheProductAsTheyAre(t *testing.T) {
	root := repository(t)
	files := map[string]string{
		"site/custom.css":   "a{}",
		"site/config.mjs":   "export default {};",
		"site/other.txt":    "other",
		".cumin-trace.toml": "prefix = \"PC\"",
		".gitignore":        "dist/",
	}
	for name, text := range files {
		put(t, root, name, text)
	}

	run(t, root)
	run(t, root)

	for name, text := range files {
		if got := get(t, root, name); got != text {
			t.Errorf("%s holds %q, want %q", name, got, text)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Errorf("got the entries %v at the top, want site, .cumin-trace.toml, .gitignore, and .cumin-trace", entries)
	}
}

// CTR-SITE-001: the command removes nothing from a directory that
// cumin-trace did not write, and says so.
func TestRefusesADirectoryThatCuminTraceDidNotWrite(t *testing.T) {
	root := repository(t)
	put(t, root, Dir+"/mine.txt", "mine")

	err := Run(root, io.Discard)

	if err == nil || !strings.Contains(err.Error(), "did not write") {
		t.Errorf("got error %v, want a refusal", err)
	}
	if got := get(t, root, Dir+"/mine.txt"); got != "mine" {
		t.Errorf("mine.txt holds %q", got)
	}
	if !missing(root, Dir+"/package.json") {
		t.Error("the template was written")
	}
}

// CTR-SITE-001: the command follows no link in place of its directories, so
// that it removes nothing behind one.
func TestRefusesALinkInPlaceOfItsDirectories(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a link needs a privilege on Windows")
	}
	for _, link := range []string{StateDir, Dir} {
		root := repository(t)
		put(t, root, "docs/page.md", "page")
		put(t, root, "docs/site/page.md", "page")
		put(t, root, "docs/"+Marker, "")
		put(t, root, "docs/site/"+Marker, "")
		target := filepath.Join(root, "docs")
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, link)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}

		if err := Run(root, io.Discard); err == nil {
			t.Errorf("with a link at %s: got no error", link)
		}
		for _, name := range []string{"docs/page.md", "docs/site/page.md"} {
			if get(t, root, name) != "page" {
				t.Errorf("with a link at %s: %s changed", link, name)
			}
		}
	}
}

// CTR-SITE-001: a run that stopped in the middle does not block the next one.
func TestWritesTheTemplateAfterARunThatStopped(t *testing.T) {
	root := repository(t)
	run(t, root)
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(Dir), "package.json")); err != nil {
		t.Fatal(err)
	}

	run(t, root)

	if missing(root, Dir+"/package.json") {
		t.Error("package.json is missing")
	}
}

// CTR-SITE-001: a directory without the settings file is not the top of a
// repository. The command refuses it and writes nothing, so that a run in a
// subdirectory does not leave a site that reads the wrong place.
func TestRefusesADirectoryWithoutTheSettings(t *testing.T) {
	root := t.TempDir()

	err := Run(root, io.Discard)

	if err == nil || err.Error() != "no .cumin-trace.toml here; run the command at the top of the repository" {
		t.Errorf("got error %v, want the missing settings", err)
	}
	if !missing(root, StateDir) {
		t.Errorf("the command wrote %s", StateDir)
	}
}

// CTR-SITE-001: a settings path that is no file stops the command with its
// own message, not with the advice to move to the top of the repository.
func TestRefusesSettingsThatAreNoFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".cumin-trace.toml"), 0o755); err != nil {
		t.Fatal(err)
	}

	err := Run(root, io.Discard)

	if err == nil || err.Error() != ".cumin-trace.toml is not a file" {
		t.Errorf("got error %v, want the settings that are no file", err)
	}
}
