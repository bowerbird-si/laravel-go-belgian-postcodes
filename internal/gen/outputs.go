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

func writeOutputs(dir string, outputs []output) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	paths := make([]string, len(outputs))
	for i, out := range outputs {
		paths[i], err = outputPath(root, out.path, true)
		if err != nil {
			return fmt.Errorf("prepare %s: %w", out.path, err)
		}
	}
	for i, out := range outputs {
		if err := writeAtomic(root, paths[i], out.data); err != nil {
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
		path, err := outputPath(root, out.path, false)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", out.path, err))
			continue
		}
		committed, err := root.ReadFile(path)
		switch {
		case err != nil:
			problems = append(problems, err)
		case !bytes.Equal(committed, out.data):
			problems = append(problems, fmt.Errorf("%s differs from what gen would write", out.path))
		}
	}
	return errors.Join(problems...)
}

// outputPath rejects non-local paths and symlinks, including links inside the module.
// All filesystem operations also use os.Root to prevent a path swap from following a link outside it.
func outputPath(root *os.Root, name string, createParents bool) (string, error) {
	path, err := filepath.Localize(name)
	if err != nil || path == "." {
		return "", fmt.Errorf("invalid output path %q", name)
	}

	parent := "."
	for part := range strings.SplitSeq(filepath.Dir(path), string(filepath.Separator)) {
		parent = filepath.Join(parent, part)
		info, err := root.Lstat(parent)
		if errors.Is(err, fs.ErrNotExist) && createParents {
			if err := root.Mkdir(parent, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return "", err
			}
			info, err = root.Lstat(parent)
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("output parent %q must be a directory without symlinks", parent)
		}
	}

	info, err := root.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist) && createParents:
		return path, nil
	case err != nil:
		return "", err
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("output target %q must be a regular file without symlinks", path)
	default:
		return path, nil
	}
}

func writeAtomic(root *os.Root, path string, data []byte) (err error) {
	temp := filepath.Join(filepath.Dir(path), ".gen-"+rand.Text())
	f, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if cleanupErr := root.Remove(temp); cleanupErr != nil && !errors.Is(cleanupErr, fs.ErrNotExist) {
				err = errors.Join(err, cleanupErr)
			}
		}
	}()

	writeErr := writeGeneratedFile(f, data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return root.Rename(temp, path)
}

func writeGeneratedFile(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Chmod(0o644)
}
