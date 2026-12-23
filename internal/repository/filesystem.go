package repository

import (
	"dtemplate/internal/project"
	"dtemplate/internal/textfile"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Require the exact spelling even on case-insensitive filesystems.
func checkEntry(root *os.Root, dir, name string) error {
	d, err := root.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		return err
	}
	for _, n := range names {
		if n != name && strings.EqualFold(n, name) {
			return fmt.Errorf("case collision %s and %s in %s", n, name, dir)
		}
	}
	return nil
}

func managed(root *os.Root, p string) (os.FileInfo, error) {
	dir := "."
	for _, name := range strings.Split(p, "/") {
		if err := checkEntry(root, dir, name); err != nil {
			return nil, err
		}
		dir = filepath.Join(dir, name)
		st, err := root.Lstat(dir)
		if os.IsNotExist(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("refusing linked path %s", dir)
		}
		if dir == p {
			return st, nil
		}
		if !st.IsDir() {
			return nil, fmt.Errorf("expected directory %s", dir)
		}
	}
	return nil, fmt.Errorf("invalid path %s", p)
}

func readManaged(root *os.Root, p string) (string, bool, error) {
	st, err := managed(root, p)
	if err != nil || st == nil {
		return "", false, err
	}
	if !st.Mode().IsRegular() {
		return "", false, fmt.Errorf("expected regular file %s", p)
	}
	f, err := root.Open(p)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	s, err := textfile.Read(f)
	if err != nil {
		return "", false, fmt.Errorf("%s: %w", p, err)
	}
	return s, true, nil
}

func openDirectory(dir string) (*os.Root, error) {
	st, err := os.Lstat(filepath.Clean(dir))
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("expected real directory %s", dir)
	}
	clean := filepath.Clean(dir)
	if clean != dir {
		actual, err := os.Stat(dir)
		if err != nil {
			return nil, err
		}
		if !os.SameFile(st, actual) {
			return nil, fmt.Errorf("ambiguous directory %s", dir)
		}
	}
	return os.OpenRoot(clean)
}

func openParent(parent string) (*os.Root, error) {
	root, err := openDirectory(parent)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("No parent folder %q. Choose an existing folder or use . for the current directory.", parent)
	}
	return root, err
}

func CheckParent(parent string) error {
	root, err := openParent(parent)
	if err != nil {
		return err
	}
	return root.Close()
}

func Preflight(parent, base string) error {
	if parent == "" {
		parent = "."
	}
	root, err := openParent(parent)
	if err != nil {
		return err
	}
	defer root.Close()
	st, err := managed(root, base)
	if err != nil {
		return err
	}
	if st != nil {
		return fmt.Errorf("destination already exists: %s", filepath.Join(parent, base))
	}
	return nil
}

func writeNew(root *os.Root, p, s string) error {
	if dir := filepath.Dir(p); dir != "." {
		if e := root.MkdirAll(dir, 0755); e != nil {
			return e
		}
	}
	file, e := root.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	_, e = file.WriteString(s)
	closeErr := file.Close()
	if e != nil {
		return e
	}
	return closeErr
}

func Create(dest string, f project.Files) error {
	if e := os.Mkdir(dest, 0700); e != nil {
		return e
	}
	root, e := os.OpenRoot(dest)
	if e != nil {
		return e
	}
	defer root.Close()
	for _, p := range project.Keys(f) {
		if e = writeNew(root, p, f[p]); e != nil {
			return fmt.Errorf("partial project at %s: %w", dest, e)
		}
	}
	return nil
}
