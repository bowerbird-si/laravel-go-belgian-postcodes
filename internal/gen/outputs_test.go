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
	if err := writeAtomic(preparedOutput{root: root, dir: ".", parent: root, name: "destination"}, []byte("replacement")); err == nil {
		t.Fatal("writeAtomic succeeded with a directory at the destination")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "destination" || !entries[0].IsDir() {
		t.Fatalf("destination directory entries = %v, error %v, want only the original directory", entries, err)
	}
}

func TestOpenOutputRejectsParentSwapBetweenLstatAndOpenRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX symlinks and directory rename")
	}
	for _, tc := range []struct {
		name       string
		linkTarget string
	}{
		{"symlink to different directory", "decoy"},
		{"symlink to same moved directory", "moved_data"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			moduleDir := t.TempDir()
			if err := os.Mkdir(filepath.Join(moduleDir, "decoy"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(moduleDir, "data"), 0o755); err != nil {
				t.Fatal(err)
			}

			root, err := os.OpenRoot(moduleDir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()

			// Replace data with an in-module symlink between Lstat and OpenRoot.
			p, err := openOutputWithHook(root, "data/generated.txt", true, func(string) {
				if err := os.Rename(filepath.Join(moduleDir, "data"), filepath.Join(moduleDir, "moved_data")); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(tc.linkTarget, filepath.Join(moduleDir, "data")); err != nil {
					t.Fatal(err)
				}
			})
			if err == nil || !strings.Contains(err.Error(), "without symlinks") {
				p.close()
				t.Fatalf("openOutputWithHook got (%+v, %v), want symlink/identity rejection", p, err)
			}
		})
	}
}

func TestWriteRejectsParentSwapAndMoveOutsideModuleAndCleansUpTemp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory rename while handle open and symlinks")
	}
	t.Run("parent swapped to in-module symlink before write", func(t *testing.T) {
		moduleDir := t.TempDir()
		decoyDir := filepath.Join(moduleDir, "decoy")
		if err := os.Mkdir(decoyDir, 0o755); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(moduleDir)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()

		prepared, err := openOutput(root, "data/generated.txt", true)
		if err != nil {
			t.Fatal(err)
		}
		defer prepared.close()

		origMoved := filepath.Join(moduleDir, "moved_data")
		if err := os.Rename(filepath.Join(moduleDir, "data"), origMoved); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("decoy", filepath.Join(moduleDir, "data")); err != nil {
			t.Fatal(err)
		}
		if err := writeAtomic(prepared, []byte("blocked")); err == nil {
			t.Fatal("writeAtomic succeeded after parent was replaced by an in-module symlink")
		}
		for _, checkDir := range []string{origMoved, decoyDir} {
			entries, err := os.ReadDir(checkDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Errorf("unexpected files in %s: %v", checkDir, entries)
			}
		}
	})

	t.Run("parent moved outside module between temp creation and rename", func(t *testing.T) {
		parent := t.TempDir()
		moduleDir := filepath.Join(parent, "module")
		if err := os.Mkdir(moduleDir, 0o755); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(moduleDir)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()

		prepared, err := openOutput(root, "data/generated.txt", true)
		if err != nil {
			t.Fatal(err)
		}
		defer prepared.close()

		outsideMoved := filepath.Join(parent, "outside_data")
		err = writeAtomicWithHook(prepared, []byte("escaped"), func() {
			if err := os.Rename(filepath.Join(moduleDir, "data"), outsideMoved); err != nil {
				t.Fatal(err)
			}
		})
		if err == nil {
			t.Fatal("writeAtomicWithHook succeeded after parent was moved outside the module")
		}
		entries, err := os.ReadDir(outsideMoved)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected zero files (including temp files) in %s after rejected rename, got %v", outsideMoved, entries)
		}
	})
}
