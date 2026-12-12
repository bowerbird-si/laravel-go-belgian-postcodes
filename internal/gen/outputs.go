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
	root       *os.Root
	dir        string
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
		if err := writeAtomic(prepared[i], out.data); err != nil {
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
		if err == nil {
			err = verifyAnchoredParent(p)
		}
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
// returns an os.Root anchored to the validated parent directory together with the final file
// name. This generator runs on a maintainer-controlled checkout: os.Root confines path
// traversal and out-of-root symlinks to the module root, while pre/post Lstat and os.SameFile
// checks reject in-module symlinks and parent directory moves before file creation and rename.
// As documented by os.Root, a concurrent local process moving an already-open directory outside
// the module after verification cannot be prevented from userspace.
func openOutput(root *os.Root, name string, createParents bool) (preparedOutput, error) {
	return openOutputWithHook(root, name, createParents, nil)
}

func openOutputWithHook(root *os.Root, name string, createParents bool, beforeOpen func(part string)) (preparedOutput, error) {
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
			if beforeOpen != nil {
				beforeOpen(parentLabel)
			}
			next, err := cur.OpenRoot(part)
			if err != nil {
				closeCur()
				return preparedOutput{}, err
			}
			openedInfo, err := next.Stat(".")
			afterInfo, afterErr := cur.Lstat(part)
			if err != nil || afterErr != nil || !afterInfo.IsDir() || !os.SameFile(info, openedInfo) || !os.SameFile(info, afterInfo) {
				_ = next.Close()
				closeCur()
				if err != nil {
					return preparedOutput{}, err
				}
				if afterErr != nil {
					return preparedOutput{}, afterErr
				}
				return preparedOutput{}, fmt.Errorf("output parent %q changed during open (must be a directory without symlinks)", parentLabel)
			}
			closeCur()
			cur = next
			ownsCur = true
		}
	}

	base := filepath.Base(path)
	info, err := cur.Lstat(base)
	switch {
	case errors.Is(err, fs.ErrNotExist) && createParents:
		return preparedOutput{root: root, dir: dirPart, parent: cur, ownsParent: ownsCur, name: base}, nil
	case err != nil:
		closeCur()
		return preparedOutput{}, err
	case !info.Mode().IsRegular():
		closeCur()
		return preparedOutput{}, fmt.Errorf("output target %q must be a regular file without symlinks", path)
	default:
		return preparedOutput{root: root, dir: dirPart, parent: cur, ownsParent: ownsCur, name: base}, nil
	}
}

// verifyAnchoredParent confirms that p.dir inside p.root still resolves without symlinks to the
// exact directory currently open as p.parent, rejecting both in-module symlink swaps and moves
// out of the module directory.
func verifyAnchoredParent(p preparedOutput) error {
	if p.dir == "." {
		return nil
	}
	parentInfo, err := p.parent.Stat(".")
	if err != nil {
		return err
	}
	cur := p.root
	ownsCur := false
	closeCur := func() {
		if ownsCur && cur != nil {
			_ = cur.Close()
		}
	}
	defer closeCur()

	parentLabel := "."
	for part := range strings.SplitSeq(p.dir, string(filepath.Separator)) {
		parentLabel = filepath.Join(parentLabel, part)
		info, err := cur.Lstat(part)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("output parent %q must be a directory without symlinks", parentLabel)
		}
		next, err := cur.OpenRoot(part)
		if err != nil {
			return err
		}
		openedInfo, err := next.Stat(".")
		afterInfo, afterErr := cur.Lstat(part)
		if err != nil || afterErr != nil || !afterInfo.IsDir() || !os.SameFile(info, openedInfo) || !os.SameFile(info, afterInfo) {
			_ = next.Close()
			if err != nil {
				return err
			}
			if afterErr != nil {
				return afterErr
			}
			return fmt.Errorf("output parent %q changed during verification (must be a directory without symlinks)", parentLabel)
		}
		closeCur()
		cur = next
		ownsCur = true
	}
	curInfo, err := cur.Stat(".")
	if err != nil {
		return err
	}
	if !os.SameFile(parentInfo, curInfo) {
		return fmt.Errorf("output parent %q no longer matches the validated module directory", p.dir)
	}
	return nil
}

// writeAtomic writes data to a temporary file inside p.parent and renames it to p.name.
// Rename is atomic on Unix platforms; the parent path is re-verified against p.root before
// creating the temp file and before renaming, and cleanup stays anchored to p.parent.
func writeAtomic(p preparedOutput, data []byte) error {
	return writeAtomicWithHook(p, data, nil)
}

func writeAtomicWithHook(p preparedOutput, data []byte, beforeRename func()) (err error) {
	if err := verifyAnchoredParent(p); err != nil {
		return err
	}
	temp := ".gen-" + rand.Text()
	f, err := p.parent.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if cleanupErr := p.parent.Remove(temp); cleanupErr != nil && !errors.Is(cleanupErr, fs.ErrNotExist) {
				err = errors.Join(err, cleanupErr)
			}
		}
	}()

	writeErr := writeGeneratedFile(f, data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	if beforeRename != nil {
		beforeRename()
	}
	if err := verifyAnchoredParent(p); err != nil {
		return err
	}
	return p.parent.Rename(temp, p.name)
}

func writeGeneratedFile(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Chmod(0o644)
}
