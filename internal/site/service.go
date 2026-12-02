package site

import (
	"fmt"
	"io"

	"github.com/cloveclovedev/cumin-trace/templates"
)

// Run writes the site template into Dir of the repository at root, and one
// line to stdout (CTR-SITE-001). It removes what an earlier run wrote first,
// so that Dir holds no file of an older version. It writes nothing outside
// StateDir, so that site/ and the trace result stay (CTR-SITE-017). The
// returned error says why the template cannot be written.
func Run(root string, stdout io.Writer) error {
	out, err := open(root)
	if err != nil {
		return err
	}
	defer out.close()
	if err := out.clear(); err != nil {
		return err
	}
	for _, name := range Files {
		text, err := templates.Files.ReadFile(Source(name))
		if err != nil {
			return err
		}
		if err := out.write(name, text); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(stdout, "written "+Dir)
	return err
}
