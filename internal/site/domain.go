// Package site writes the site template of the binary into a product
// repository (cumin-trace site).
package site

import "strings"

const (
	// StateDir is the directory of what cumin-trace generates in a
	// repository. git ignores all of it.
	StateDir = ".cumin-trace"
	// Dir is the directory that the site template is written to
	// (CTR-SITE-001).
	Dir = StateDir + "/site"
	// Marker is the file in Dir that says that cumin-trace wrote the
	// directory. Without it, the directory is not removed.
	Marker = ".generated-by-cumin-trace"
)

const markerText = "cumin-trace site wrote this directory, and writes all of it again on the next run.\n" +
	"Put the changes of the product in site/custom.css and site/config.mjs.\n"

// ignoreText keeps StateDir out of git with no change of the .gitignore of
// the product.
const ignoreText = "*\n"

// kept names the entries of Dir that a run does not remove.
var kept = map[string]bool{Marker: true, "node_modules": true}

// Files names the files of the site template, in the order that they are
// written (docs/ja/designs/site/files.md).
var Files = []string{
	"package.json",
	"package-lock.json",
	".node-version",
	"src/product.mjs",
	"astro.config.mjs",
	"src/settings.mjs",
	"src/content.config.mjs",
	"src/requirements.mjs",
	"src/requirements.css",
	"src/dashboard.mjs",
	"src/pages/dashboard.astro",
	"scripts/check-site.mjs",
}

// Source returns the embedded path of a file of the site template. The
// embedded name has no leading ".", because go:embed skips such a file in a
// directory.
func Source(name string) string {
	return "site/" + strings.TrimPrefix(name, ".")
}
