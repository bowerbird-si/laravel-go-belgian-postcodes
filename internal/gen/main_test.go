package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func initSyntheticRepo(t *testing.T, license string, files map[string]string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte(license), 0o644); err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(dir, "src", "Data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dataDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "fixture")
	head := runGit(t, dir, "rev-parse", "HEAD")
	return dir, head
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(gitEnv(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.invalid",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func reviewedLicence(t *testing.T) string {
	t.Helper()
	notice, err := os.ReadFile("../../NOTICE")
	if err != nil {
		t.Fatal(err)
	}
	_, licence, found := strings.Cut(strings.ReplaceAll(string(notice), "\r\n", "\n"), "Licence: MIT\n\n")
	if !found {
		t.Fatal("NOTICE is missing the upstream licence")
	}
	return licence
}

func pinSyntheticCommit(t *testing.T, head string) {
	t.Helper()
	original := upstream.commit
	t.Cleanup(func() { upstream.commit = original })
	upstream.commit = head
}

func validSyntheticFiles() map[string]string {
	iso := `{
		"BE-BRU": {"en": "Brussels", "nl": "Brussel", "fr": "Bruxelles"},
		"BE-WBR": {"en": "Walloon Brabant", "nl": "Waals-Brabant", "fr": "Brabant wallon"},
		"BE-VBR": {"en": "Flemish Brabant", "nl": "Vlaams-Brabant", "fr": "Brabant flamand"},
		"BE-VAN": {"en": "Antwerp", "nl": "Antwerpen", "fr": "Anvers"},
		"BE-VLI": {"en": "Limburg", "nl": "Limburg", "fr": "Limbourg"},
		"BE-WLG": {"en": "Liège", "nl": "Luik", "fr": "Liège"},
		"BE-WNA": {"en": "Namur", "nl": "Namen", "fr": "Namur"},
		"BE-WHT": {"en": "Hainaut", "nl": "Henegouwen", "fr": "Hainaut"},
		"BE-WLX": {"en": "Luxembourg", "nl": "Luxemburg", "fr": "Luxembourg"},
		"BE-VWV": {"en": "West Flanders", "nl": "West-Vlaanderen", "fr": "Flandre occidentale"},
		"BE-VOV": {"en": "East Flanders", "nl": "Oost-Vlaanderen", "fr": "Flandre orientale"}
	}`
	nl := `{
		"BE-BRU": {"1000": ["Brussel"]},
		"BE-WBR": {"1300": ["Wavre"]},
		"BE-VBR": {"3000": ["Leuven"]},
		"BE-VAN": {"2000": ["Antwerpen"]},
		"BE-VLI": {"3500": ["Hasselt"]},
		"BE-WLG": {"4000": ["Liège"]},
		"BE-WNA": {"5000": ["Namur"]},
		"BE-WHT": {"6000": ["Charleroi"]},
		"BE-WLX": {"6700": ["Arlon"]},
		"BE-VWV": {"8000": ["Brugge", "Koolkerke"]},
		"BE-VOV": {"9000": ["Gent"]}
	}`
	fr := `{
		"BE-BRU": {"1000": ["Bruxelles"]},
		"BE-WBR": {"1300": ["Wavre"]},
		"BE-VBR": {"3000": ["Leuven"]},
		"BE-VAN": {"2000": ["Antwerpen"]},
		"BE-VLI": {"3500": ["Hasselt"]},
		"BE-WLG": {"4000": ["Liège"]},
		"BE-WNA": {"5000": ["Namur"]},
		"BE-WHT": {"6000": ["Charleroi"]},
		"BE-WLX": {"6700": ["Arlon"]},
		"BE-VWV": {"8000": ["Brugge", "Koolkerke"]},
		"BE-VOV": {"9000": ["Gent"]}
	}`
	both := `{
		"BE-BRU": {"1000": {"nl": ["Brussel"], "fr": ["Bruxelles"]}},
		"BE-WBR": {"1300": {"nl": ["Wavre"], "fr": ["Wavre"]}},
		"BE-VBR": {"3000": {"nl": ["Leuven"], "fr": ["Leuven"]}},
		"BE-VAN": {"2000": {"nl": ["Antwerpen"], "fr": ["Antwerpen"]}},
		"BE-VLI": {"3500": {"nl": ["Hasselt"], "fr": ["Hasselt"]}},
		"BE-WLG": {"4000": {"nl": ["Liège"], "fr": ["Liège"]}},
		"BE-WNA": {"5000": {"nl": ["Namur"], "fr": ["Namur"]}},
		"BE-WHT": {"6000": {"nl": ["Charleroi"], "fr": ["Charleroi"]}},
		"BE-WLX": {"6700": {"nl": ["Arlon"], "fr": ["Arlon"]}},
		"BE-VWV": {"8000": {"nl": ["Brugge", "Koolkerke"], "fr": ["Brugge", "Koolkerke"]}},
		"BE-VOV": {"9000": {"nl": ["Gent"], "fr": ["Gent"]}}
	}`
	return map[string]string{
		"belgian_region_iso3166.json":            iso,
		"belgian_region_zipcode_mapping_nl.json": nl,
		"belgian_region_zipcode_mapping_fr.json": fr,
		"belgian_region_zipcode_mapping.json":    both,
	}
}

func TestVerifyRejectsWrongCommit(t *testing.T) {
	dir, _ := initSyntheticRepo(t, reviewedLicence(t), nil)
	if _, err := verify(dir); err == nil || !strings.Contains(err.Error(), "pinned") {
		t.Fatalf("verify got %v, want a pin mismatch", err)
	}
}

func TestGenerateRejectsLicenceDigestMismatch(t *testing.T) {
	licence := reviewedLicence(t)
	t.Run("changed body with MIT heading", func(t *testing.T) {
		changed := licence + "Additional terms.\n"
		dir, head := initSyntheticRepo(t, changed, nil)
		pinSyntheticCommit(t, head)

		outputs, err := generate(dir)
		digests := "has SHA-256 " + sha256Hex([]byte(changed)) + ", want " + upstream.licenceSHA256
		if err == nil || !strings.Contains(err.Error(), digests) || outputs != nil {
			t.Fatalf("generate got %d outputs and error %v, want licence review error", len(outputs), err)
		}
	})
	t.Run("missing blob", func(t *testing.T) {
		dir, head := initSyntheticRepo(t, licence, nil)
		pinSyntheticCommit(t, head)
		blob := runGit(t, dir, "rev-parse", "HEAD:LICENSE")
		if err := os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
			t.Fatal(err)
		}

		_, err := generate(dir)
		if err == nil || !strings.Contains(err.Error(), "read Git blob") {
			t.Fatalf("generate got %v, want a missing blob error despite LICENSE in the worktree", err)
		}
	})
}

func TestVerifyRejectsIncompleteClone(t *testing.T) {
	for _, key := range []string{"extensions.partialClone", "remote.cache.promisor", "remote.cache.partialCloneFilter"} {
		t.Run(key, func(t *testing.T) {
			dir, head := initSyntheticRepo(t, reviewedLicence(t), nil)
			pinSyntheticCommit(t, head)
			runGit(t, dir, "config", key, "true")

			if _, err := verify(dir); err == nil || !strings.Contains(err.Error(), "partial-clone or promisor") {
				t.Fatalf("verify got %v, want a partial-clone error", err)
			}
		})
	}
	t.Run("shallow", func(t *testing.T) {
		dir, head := initSyntheticRepo(t, reviewedLicence(t), nil)
		pinSyntheticCommit(t, head)
		if err := os.WriteFile(filepath.Join(dir, ".git", "shallow"), []byte(head+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		if _, err := verify(dir); err == nil || !strings.Contains(err.Error(), "is shallow") {
			t.Fatalf("verify got %v, want a shallow-clone error", err)
		}
	})
}

func TestGitEnvDisablesFetching(t *testing.T) {
	t.Setenv("GIT_NO_LAZY_FETCH", "0")
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	env := gitEnv()
	for _, kv := range env {
		if kv == "GIT_NO_LAZY_FETCH=0" || kv == "GIT_ALLOW_PROTOCOL=file" {
			t.Errorf("gitEnv retained %s", kv)
		}
	}
	for _, want := range []string{"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL="} {
		if !slices.Contains(env, want) {
			t.Errorf("gitEnv missing %s", want)
		}
	}
}

func TestGenerateAndCheckOutputsRoundTrip(t *testing.T) {
	dir, head := initSyntheticRepo(t, reviewedLicence(t), validSyntheticFiles())
	pinSyntheticCommit(t, head)

	outputs, err := generate(dir)
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	if len(outputs) != 2 {
		t.Fatalf("got %d outputs, want 2", len(outputs))
	}

	outDir := t.TempDir()
	if err := writeOutputs(outDir, outputs); err != nil {
		t.Fatalf("writeOutputs failed: %v", err)
	}
	if err := checkOutputs(outDir, outputs); err != nil {
		t.Fatalf("checkOutputs failed on freshly written files: %v", err)
	}

	// Mutating a generated file must be caught by checkOutputs.
	if err := os.WriteFile(filepath.Join(outDir, generatedGoPath), []byte("package belgianpostcodes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(outDir, outputs); err == nil {
		t.Fatal("expected checkOutputs to detect drifted data_gen.go")
	}
}

func TestLoadDatasetRejectsCombinedMismatch(t *testing.T) {
	files := validSyntheticFiles()
	files["belgian_region_zipcode_mapping_fr.json"] = strings.Replace(
		files["belgian_region_zipcode_mapping_fr.json"],
		`"Bruxelles"`,
		`"Different"`,
		1,
	)
	dir, head := initSyntheticRepo(t, reviewedLicence(t), files)
	pinSyntheticCommit(t, head)

	if _, err := generate(dir); err == nil || !strings.Contains(err.Error(), "combined mapping mismatch") {
		t.Fatalf("generate got %v, want a combined mapping mismatch", err)
	}
}

func TestVerifyParityPinMatchesModuleRoot(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("moduleRoot: %v", err)
	}
	if err := verifyParityPin(root); err != nil {
		t.Fatalf("verifyParityPin: %v", err)
	}
}
