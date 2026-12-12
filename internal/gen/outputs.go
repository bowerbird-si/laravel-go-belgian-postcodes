package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type preparedOutput struct {
	parent     *os.Root
	ownsParent bool
	name       string
}

func (p preparedOutput) close() {
	if p.ownsParent && p.parent != nil {
		_ = p.parent.Close()
	}
}

func writeOutputs(dir string, outputs []output) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	prepared := make([]preparedOutput, 0, len(outputs))
	defer func() {
		for _, p := range prepared {
			p.close()
		}
	}()
	for _, out := range outputs {
		p, err := openOutput(root, out.path, true)
		if err != nil {
			return fmt.Errorf("prepare %s: %w", out.path, err)
		}
		prepared = append(prepared, p)
	}
	for i, out := range outputs {
		if err := writeAtomic(prepared[i].parent, prepared[i].name, out.data); err != nil {
			return fmt.Errorf("write %s: %w", out.path, err)
		}
	}
	return nil
}

func checkOutputs(dir string, outputs []output) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	var problems []error
	for _, out := range outputs {
		p, err := openOutput(root, out.path, false)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", out.path, err))
			continue
		}
		committed, err := p.parent.ReadFile(p.name)
		p.close()
		switch {
		case err != nil:
			problems = append(problems, err)
		case !bytes.Equal(committed, out.data):
			problems = append(problems, fmt.Errorf("%s differs from what gen would write", out.path))
		}
	}
	return errors.Join(problems...)
}

// openOutput rejects non-local paths and symlinks, including links inside the module, and
// returns an os.Root anchored directly to the validated parent directory together with the
// final file name so later writes, renames, and cleanups do not re-resolve parent directories.
func openOutput(root *os.Root, name string, createParents bool) (preparedOutput, error) {
	path, err := filepath.Localize(name)
	if err != nil || path == "." {
		return preparedOutput{}, fmt.Errorf("invalid output path %q", name)
	}

	cur := root
	ownsCur := false
	closeCur := func() {
		if ownsCur && cur != nil {
			_ = cur.Close()
		}
	}

	dirPart := filepath.Dir(path)
	if dirPart != "." {
		parentLabel := "."
		for part := range strings.SplitSeq(dirPart, string(filepath.Separator)) {
			parentLabel = filepath.Join(parentLabel, part)
			info, err := cur.Lstat(part)
			if errors.Is(err, fs.ErrNotExist) && createParents {
				if err := cur.Mkdir(part, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
					closeCur()
					return preparedOutput{}, err
				}
				info, err = cur.Lstat(part)
			}
			if err != nil {
				closeCur()
				return preparedOutput{}, err
			}
			if !info.IsDir() {
				closeCur()
				return preparedOutput{}, fmt.Errorf("output parent %q must be a directory without symlinks", parentLabel)
			}
			next, err := cur.OpenRoot(part)
			closeCur()
			if err != nil {
				return preparedOutput{}, err
			}
			cur = next
			ownsCur = true
		}
	}

	base := filepath.Base(path)
	info, err := cur.Lstat(base)
	switch {
	case errors.Is(err, fs.ErrNotExist) && createParents:
		return preparedOutput{parent: cur, ownsParent: ownsCur, name: base}, nil
	case err != nil:
		closeCur()
		return preparedOutput{}, err
	case !info.Mode().IsRegular():
		closeCur()
		return preparedOutput{}, fmt.Errorf("output target %q must be a regular file without symlinks", path)
	default:
		return preparedOutput{parent: cur, ownsParent: ownsCur, name: base}, nil
	}
}

// writeAtomic writes data to a temporary file inside parent and renames it to name.
// Rename is atomic on Unix platforms; callers must pass a single-component base name.
func writeAtomic(parent *os.Root, name string, data []byte) (err error) {
	temp := ".gen-" + rand.Text()
	f, err := parent.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if cleanupErr := parent.Remove(temp); cleanupErr != nil && !errors.Is(cleanupErr, fs.ErrNotExist) {
				err = errors.Join(err, cleanupErr)
			}
		}
	}()

	writeErr := writeGeneratedFile(f, data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return parent.Rename(temp, name)
}

func writeGeneratedFile(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Chmod(0o644)
}
