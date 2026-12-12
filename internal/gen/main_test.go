package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initSyntheticRepo(t *testing.T, license string, files map[string]string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit := func(args ...string) string {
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
	runGit("init", "-q")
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
	runGit("add", "-A")
	runGit("commit", "-q", "-m", "fixture")
	head := runGit("rev-parse", "HEAD")
	return dir, head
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

func TestVerifyRejectsWrongCommitAndNonMITLicence(t *testing.T) {
	dir, head := initSyntheticRepo(t, "MIT License\n", validSyntheticFiles())
	if _, err := verify(dir); err == nil {
		t.Fatal("expected verify to reject mismatched commit SHA")
	}

	orig := upstream
	t.Cleanup(func() { upstream = orig })
	upstream.commit = head

	src, err := verify(dir)
	if err != nil {
		t.Fatalf("verify failed: %v", err)
	}
	if err := checkLicence(src); err != nil {
		t.Fatalf("checkLicence failed on MIT: %v", err)
	}

	nonMITDir, nonMITHead := initSyntheticRepo(t, "GNU GENERAL PUBLIC LICENSE\n", validSyntheticFiles())
	upstream.commit = nonMITHead
	src2, err := verify(nonMITDir)
	if err != nil {
		t.Fatalf("verify non-MIT repo: %v", err)
	}
	if err := checkLicence(src2); err == nil {
		t.Fatal("expected checkLicence to reject non-MIT licence")
	}
}

func TestGenerateAndCheckOutputsRoundTrip(t *testing.T) {
	dir, head := initSyntheticRepo(t, "MIT License\n", validSyntheticFiles())
	orig := upstream
	t.Cleanup(func() { upstream = orig })
	upstream.commit = head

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
	dir, head := initSyntheticRepo(t, "MIT License\n", files)
	orig := upstream
	t.Cleanup(func() { upstream = orig })
	upstream.commit = head

	if _, err := generate(dir); err == nil {
		t.Fatal("expected generate to reject mismatch between combined and fr mapping")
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
