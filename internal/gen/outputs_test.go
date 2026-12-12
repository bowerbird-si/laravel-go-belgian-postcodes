package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOutputsRejectPathEscape(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "module")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(parent, "outside.txt")
	for _, path := range []string{"../outside.txt", "nested/../../outside.txt", filepath.ToSlash(outside), "."} {
		t.Run(path, func(t *testing.T) {
			outputs := []output{{path: path, data: []byte("generated")}}
			if err := writeOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), "invalid output path") {
				t.Fatalf("writeOutputs got %v, want an invalid output path error", err)
			}
			if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), "invalid output path") {
				t.Fatalf("checkOutputs got %v, want an invalid output path error", err)
			}
		})
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatalf("outside path should remain absent, got %v", err)
	}
}

func TestOutputsRejectSymlinks(t *testing.T) {
	cases := []struct {
		name   string
		link   string
		target string
		path   string
	}{
		{"external parent", "data", "external directory", "data/nested/out.txt"},
		{"internal parent", "data", "real", "data/nested/out.txt"},
		{"external file", "out.txt", "external file", "out.txt"},
		{"internal file", "out.txt", "real/original.txt", "out.txt"},
		{"dangling file", "out.txt", "missing.txt", "out.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			outside := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, "real"), 0o755); err != nil {
				t.Fatal(err)
			}
			const original = "original"
			externalFile := filepath.Join(outside, "original.txt")
			internalFile := filepath.Join(root, "real", "original.txt")
			for _, name := range []string{externalFile, internalFile} {
				if err := os.WriteFile(name, []byte(original), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			target := tc.target
			switch target {
			case "external directory":
				target = outside
			case "external file":
				target = externalFile
			default:
				target = filepath.FromSlash(target)
			}
			link := filepath.Join(root, tc.link)
			if err := os.Symlink(target, link); err != nil {
				if runtime.GOOS == "windows" {
					t.Skipf("symlinks unavailable: %v", err)
				}
				t.Fatal(err)
			}
			outputs := []output{
				{path: generatedGoPath, data: []byte("generated")},
				{path: tc.path, data: []byte("changed")},
			}
			if err := writeOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), "without symlinks") {
				t.Fatalf("writeOutputs got %v, want symlink rejection", err)
			}
			if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), "without symlinks") {
				t.Fatalf("checkOutputs got %v, want symlink rejection", err)
			}
			if got, err := os.Readlink(link); err != nil || got != target {
				t.Fatalf("link changed: got %q, %v, want %q", got, err, target)
			}
			for _, name := range []string{externalFile, internalFile} {
				if got, err := os.ReadFile(name); err != nil || string(got) != original {
					t.Errorf("%s changed: got %q, %v", name, got, err)
				}
			}
			for _, absent := range []string{
				filepath.Join(root, generatedGoPath),
				filepath.Join(root, "missing.txt"),
				filepath.Join(root, "real", "nested"),
				filepath.Join(outside, "nested"),
			} {
				if _, err := os.Lstat(absent); !os.IsNotExist(err) {
					t.Errorf("%s should remain absent, got %v", absent, err)
				}
			}
		})
	}
}

func TestWriteOutputsReplacesFileAtomically(t *testing.T) {
	root := t.TempDir()
	outputs := []output{{path: "nested/data/generated.txt", data: []byte("original")}}
	if err := writeOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(outputs[0].path))
	previous := filepath.Join(root, "previous.txt")
	if err := os.Link(path, previous); err != nil {
		t.Fatal(err)
	}

	outputs[0].data = []byte("replacement")
	if err := writeOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(previous); err != nil || string(got) != "original" {
		t.Fatalf("previous file got %q, %v, want original content", got, err)
	}
	if err := checkOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 {
		t.Errorf("output mode = %o, want 644", info.Mode().Perm())
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 {
		t.Fatalf("destination directory entries = %v, error %v, want only the generated file", entries, err)
	}
}

func TestWriteAtomicRemovesTempOnRenameFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "destination"), 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// A directory at the destination makes rename fail after the temporary file is written.
	if err := writeAtomic(root, "destination", []byte("replacement")); err == nil {
		t.Fatal("writeAtomic succeeded with a directory at the destination")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "destination" || !entries[0].IsDir() {
		t.Fatalf("destination directory entries = %v, error %v, want only the original directory", entries, err)
	}
}
