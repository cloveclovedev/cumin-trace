package site

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/cloveclovedev/cumin-trace/internal/core"
)

// output is Dir in a repository. Every path goes through the os.Root of the
// repository, so that no link leads outside it.
type output struct {
	root *os.Root
}

// open opens the repository and makes sure that Dir may be written: the
// repository has the settings file at its top, each of
// StateDir and Dir is missing or a directory, and Dir is empty or has the
// marker of an earlier run.
func open(root string) (*output, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	// The site template reads the settings and the documents from the
	// directory above StateDir, so the run must be at the top of the
	// repository.
	info, err := r.Stat(core.SettingsFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		err = fmt.Errorf("no %s here; run the command at the top of the repository", core.SettingsFile)
	case err == nil && !info.Mode().IsRegular():
		err = fmt.Errorf("%s is not a file", core.SettingsFile)
	}
	if err != nil {
		r.Close()
		return nil, err
	}
	out := &output{root: r}
	if err := out.prepare(); err != nil {
		r.Close()
		return nil, err
	}
	return out, nil
}

func (o *output) close() { o.root.Close() }

func (o *output) prepare() error {
	for _, dir := range []string{StateDir, Dir} {
		// A link is refused too: the run would remove what it points at.
		info, err := o.root.Lstat(dir)
		if err == nil && !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := o.root.MkdirAll(Dir, 0o755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(o.root.FS(), Dir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		info, err := o.root.Lstat(path.Join(Dir, Marker))
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("%s holds files that cumin-trace did not write; move them, then run the command again", Dir)
		}
	}
	// The marker comes first, so that a run that stops in the middle does
	// not block the next one.
	if err := o.write(Marker, []byte(markerText)); err != nil {
		return err
	}
	return o.root.WriteFile(path.Join(StateDir, ".gitignore"), []byte(ignoreText), 0o644)
}

// clear removes what an earlier run, a build, or a person put into Dir. It
// keeps the dependencies, and removes the cache of Astro in them: Astro
// reuses the rendered documents of an older template.
func (o *output) clear() error {
	entries, err := fs.ReadDir(o.root.FS(), Dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if kept[entry.Name()] {
			continue
		}
		if err := o.root.RemoveAll(path.Join(Dir, entry.Name())); err != nil {
			return err
		}
	}
	info, err := o.root.Lstat(path.Join(Dir, "node_modules"))
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil
	}
	if err != nil {
		return err
	}
	return o.root.RemoveAll(path.Join(Dir, "node_modules", ".astro"))
}

// write writes one file of Dir, and the directories above it.
func (o *output) write(name string, text []byte) error {
	file := path.Join(Dir, name)
	if err := o.root.MkdirAll(path.Dir(file), 0o755); err != nil {
		return err
	}
	return o.root.WriteFile(file, text, 0o644)
}
