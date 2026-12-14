package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func syntheticWorkbook(t *testing.T, invalidRef bool) []byte {
	t.Helper()
	rawRows := [][4]string{
		{"Postal code", "Refnis code", "Gemeentenaam", "Nom commune"},
		{"1804", "23096", "Zemst", "Zemst"},
		{"4000", "62063", "Luik", "Liège"},
		{"1804", "23088", "Vilvoorde", "Vilvorde"},
	}
	var shared, sheet strings.Builder
	shared.WriteString("<sst>")
	sheet.WriteString("<worksheet><sheetData>")
	for i, row := range rawRows {
		sheet.WriteString("<row>")
		for j, val := range row {
			fmt.Fprintf(&shared, "<si><t>%s</t></si>", val)
			index := 4*i + j
			if invalidRef && i == 1 && j == 0 {
				index = 99
			}
			fmt.Fprintf(&sheet, `<c r="%c%d" t="s"><v>%d</v></c>`, 'A'+j, i+1, index)
		}
		sheet.WriteString("</row>")
	}
	shared.WriteString("</sst>")
	sheet.WriteString("</sheetData></worksheet>")

	var buf bytes.Buffer
	book := zip.NewWriter(&buf)
	for path, content := range map[string]string{
		"xl/sharedStrings.xml":     shared.String(),
		"xl/worksheets/sheet1.xml": sheet.String(),
	} {
		file, err := book.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := book.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWorkbookAndOutputsRoundTrip(t *testing.T) {
	rows, err := parseStatbelWorkbook(syntheticWorkbook(t, false))
	if err != nil {
		t.Fatal(err)
	}
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := readPinned(filepath.Join(root, regionFixturePath), regionFixtureSHA256)
	if err != nil {
		t.Fatal(err)
	}
	regions, err := parseRegions(fixture)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := buildDataset(regions, rows)
	if err != nil {
		t.Fatal(err)
	}
	want := []postcodeRow{
		{zipCode: 1804, isoCode: "BE-VBR", nl: []string{"Vilvoorde", "Zemst"}, fr: []string{"Vilvorde", "Zemst"}},
		{zipCode: 4000, isoCode: "BE-WLG", nl: []string{"Luik"}, fr: []string{"Liège"}},
	}
	if !reflect.DeepEqual(ds.postcodes, want) {
		t.Fatalf("postcodes = %+v, want %+v", ds.postcodes, want)
	}
	if ds.municipalities != 3 || len(ds.munIndex) != 5 {
		t.Fatalf("got %d municipalities and %d index keys, want 3 and 5", ds.municipalities, len(ds.munIndex))
	}

	goSrc, err := renderGo(ds)
	if err != nil {
		t.Fatal(err)
	}
	prov, err := renderProvenance(ds, goSrc)
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	outputs := []output{{path: generatedGoPath, data: goSrc}, {path: provenancePath, data: prov}}
	if err := writeOutputs(outDir, outputs); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(outDir, outputs); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, generatedGoPath), []byte("package belgianpostcodes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(outDir, outputs); err == nil {
		t.Fatal("expected checkOutputs to detect changed data_gen.go")
	}
}

func TestGenerateRejectsUnpinnedWorkbook(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conversion_2025.xlsx")
	if err := os.WriteFile(path, syntheticWorkbook(t, false), 0o644); err != nil {
		t.Fatal(err)
	}
	if outputs, err := generate(t.TempDir(), path); outputs != nil || err == nil || !strings.Contains(err.Error(), statbelSHA256) {
		t.Fatalf("generate got %d outputs and error %v, want workbook digest mismatch", len(outputs), err)
	}
}

func TestParseStatbelRejectsInvalidSharedStringReference(t *testing.T) {
	if _, err := parseStatbelWorkbook(syntheticWorkbook(t, true)); err == nil || !strings.Contains(err.Error(), "cell A2") {
		t.Fatalf("parseStatbelWorkbook error = %v, want invalid cell A2", err)
	}
}

func TestBuildDatasetRejectsInvalidMappings(t *testing.T) {
	valid := statbelRow{postcode: 1000, refnis: 21004, nl: "Brussel", fr: "Bruxelles"}
	for _, tc := range []struct {
		row  statbelRow
		want string
	}{
		{statbelRow{postcode: 1000, refnis: 22001}, "unknown REFNIS prefix"},
		{statbelRow{postcode: 1000, refnis: 11002}, "spans subdivisions"},
		{valid, "duplicate postcode"},
		{statbelRow{postcode: 1001, refnis: 21004, nl: "Another name", fr: "Bruxelles"}, "conflicting names"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			if _, err := buildDataset(nil, []statbelRow{valid, tc.row}); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("buildDataset error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestREFNISPrefixes(t *testing.T) {
	codes := []int{11001, 21001, 23001, 24001, 25001, 31001, 41001, 51001, 61001, 71001, 81001, 91001}
	want := []string{"BE-VAN", "BE-BRU", "BE-VBR", "BE-VBR", "BE-WBR", "BE-VWV", "BE-VOV", "BE-WHT", "BE-WLG", "BE-VLI", "BE-WLX", "BE-WNA"}
	var got []string
	for _, code := range codes {
		iso, err := isoForREFNIS(code)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, iso)
	}
	if !slices.Equal(got, want) {
		t.Errorf("REFNIS subdivisions = %v, want %v", got, want)
	}
}

func TestVerifyParityPinMatchesModuleRoot(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyParityPin(root); err != nil {
		t.Fatal(err)
	}
}
