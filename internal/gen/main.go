// Command gen builds the Belgian postcode tables and provenance record from the
// pinned Statbel workbook and the pinned PHP conformance fixture for region names.
//
//	go run ./internal/gen -statbel /path/to/conversion_2025.xlsx
//	go run ./internal/gen -statbel /path/to/conversion_2025.xlsx -check
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	generatedGoPath = "data_gen.go"
	provenancePath  = "data/PROVENANCE.json"

	statbelTitle         = "Conversion Postal code / REFNIS code"
	statbelURL           = "https://statbel.fgov.be/sites/default/files/Over_Statbel_FR/Nomenclaturen/Conversion%20Postal%20code_Refnis%20code_va01012025.xlsx"
	statbelEffectiveDate = "2025-01-01"
	statbelLicense       = "CC-BY-4.0"
	statbelAttribution   = "Source: Statbel"
	statbelSHA256        = "4e412456b198cb928684d48c67e8cf70bd1180154227db3e79eb2001e6cf5574"

	regionFixturePath   = "testdata/conformance/regions.json"
	regionFixtureSHA256 = "312ed5151356f9aeffcd2d39930b9bd56286197f5d12f7a4ece621e5b5e2f5ad"

	maxPinnedInputBytes = 4 << 20 // 4 MiB cap before SHA-256 verification
)

var upstream = regionNamesSource{
	Package: "optiosteam/belgian-region-zip",
	Version: "1.0.0",
	Commit:  "13b21328e5a90989c5239bf7e4204609c0b51d23",
	License: "MIT",
	URL:     "https://github.com/optiosteam/belgian-region-zip",
	Path:    "src/Data/belgian_region_iso3166.json",
	Fixture: regionFixturePath,
	SHA256:  regionFixtureSHA256,
}

type isoMeta struct {
	isoConst      string
	regionConst   string
	provinceConst string
}

var isoMetadata = map[string]isoMeta{
	"BE-BRU": {isoConst: "ISORegionBrussels", regionConst: "RegionBrusselsCapital", provinceConst: `""`},
	"BE-WBR": {isoConst: "ISORegionWalloonBrabant", regionConst: "RegionWallonia", provinceConst: "ProvinceWalloonBrabant"},
	"BE-VBR": {isoConst: "ISORegionFlemishBrabant", regionConst: "RegionFlanders", provinceConst: "ProvinceFlemishBrabant"},
	"BE-VAN": {isoConst: "ISORegionAntwerp", regionConst: "RegionFlanders", provinceConst: "ProvinceAntwerp"},
	"BE-VLI": {isoConst: "ISORegionLimburg", regionConst: "RegionFlanders", provinceConst: "ProvinceLimburg"},
	"BE-WLG": {isoConst: "ISORegionLiege", regionConst: "RegionWallonia", provinceConst: "ProvinceLiege"},
	"BE-WNA": {isoConst: "ISORegionNamur", regionConst: "RegionWallonia", provinceConst: "ProvinceNamur"},
	"BE-WHT": {isoConst: "ISORegionHainaut", regionConst: "RegionWallonia", provinceConst: "ProvinceHainaut"},
	"BE-WLX": {isoConst: "ISORegionLuxembourg", regionConst: "RegionWallonia", provinceConst: "ProvinceLuxembourg"},
	"BE-VWV": {isoConst: "ISORegionWestFlanders", regionConst: "RegionFlanders", provinceConst: "ProvinceWestFlanders"},
	"BE-VOV": {isoConst: "ISORegionEastFlanders", regionConst: "RegionFlanders", provinceConst: "ProvinceEastFlanders"},
}

func main() {
	workbook := flag.String("statbel", os.Getenv("BELGIAN_POSTCODES_STATBEL"), "Pinned Statbel XLSX (default: $BELGIAN_POSTCODES_STATBEL)")
	check := flag.Bool("check", false, "compare the committed files with what gen would write, and write nothing")
	flag.Parse()
	if *workbook == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*workbook, *check); err != nil {
		fmt.Fprintln(os.Stderr, "gen: "+err.Error())
		os.Exit(1)
	}
}

func run(workbook string, check bool) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	if err := verifyParityPin(root); err != nil {
		return err
	}
	outputs, err := generate(root, workbook)
	if err != nil {
		return err
	}
	if check {
		if err := checkOutputs(root, outputs); err != nil {
			return err
		}
		fmt.Println("the generated files are what gen writes")
		return nil
	}
	if err := writeOutputs(root, outputs); err != nil {
		return err
	}
	for _, out := range outputs {
		fmt.Printf("wrote %s (%d bytes)\n", out.path, len(out.data))
	}
	return nil
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory; run gen from the module root")
		}
		dir = parent
	}
}

// verifyParityPin checks that parity.toml at the module root declares the exact same upstream
// package, version, commit and MIT licence as this generator.
func verifyParityPin(root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "parity.toml"))
	if err != nil {
		return fmt.Errorf("read parity.toml: %w", err)
	}
	fields := parseTOMLSection(string(raw), "upstream")
	checks := [][2]string{
		{"package", upstream.Package},
		{"version", upstream.Version},
		{"commit", upstream.Commit},
		{"license", upstream.License},
	}
	for _, pair := range checks {
		if got := fields[pair[0]]; got != pair[1] {
			return fmt.Errorf("parity.toml [upstream].%s is %q, want %q", pair[0], got, pair[1])
		}
	}
	return nil
}

func parseTOMLSection(text, section string) map[string]string {
	out := make(map[string]string)
	inSection := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inSection = line == "["+section+"]"
			continue
		}
		if !inSection {
			continue
		}
		key, rest, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		rest = strings.TrimSpace(rest)
		if len(rest) >= 2 && rest[0] == '"' {
			if end := strings.IndexByte(rest[1:], '"'); end >= 0 {
				out[key] = rest[1 : 1+end]
			}
		}
	}
	return out
}

type output struct {
	path string
	data []byte
}

type regionRow struct {
	code string
	en   string
	nl   string
	fr   string
}

type regionZipsRow struct {
	code string
	zips []int
}

type postcodeRow struct {
	zipCode int
	isoCode string
	nl      []string
	fr      []string
}

type indexRow struct {
	key     string
	indices []int
}

type dataset struct {
	regions        []regionRow
	regionZips     []regionZipsRow
	postcodes      []postcodeRow
	munIndex       []indexRow
	municipalities int
}

func generate(root, workbook string) ([]output, error) {
	raw, err := readPinned(workbook, statbelSHA256)
	if err != nil {
		return nil, err
	}
	rows, err := parseStatbelWorkbook(raw)
	if err != nil {
		return nil, err
	}
	regionFixture, err := readPinned(filepath.Join(root, regionFixturePath), regionFixtureSHA256)
	if err != nil {
		return nil, err
	}
	regions, err := parseRegions(regionFixture)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", regionFixturePath, err)
	}
	ds, err := buildDataset(regions, rows)
	if err != nil {
		return nil, err
	}
	goSrc, err := renderGo(ds)
	if err != nil {
		return nil, err
	}
	prov, err := renderProvenance(ds, goSrc)
	if err != nil {
		return nil, err
	}
	return []output{
		{path: generatedGoPath, data: goSrc},
		{path: provenancePath, data: prov},
	}, nil
}

func readPinned(path, want string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, maxPinnedInputBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxPinnedInputBytes {
		return nil, fmt.Errorf("%s exceeds %d-byte pinned input limit", path, maxPinnedInputBytes)
	}
	if got := sha256Hex(raw); got != want {
		return nil, fmt.Errorf("%s has SHA-256 %s, want %s", path, got, want)
	}
	return raw, nil
}

func parseRegions(raw []byte) ([]regionRow, error) {
	var fixture struct {
		Cases []struct {
			ID    string              `json:"id"`
			Value [][]json.RawMessage `json:"value"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		return nil, err
	}
	if len(fixture.Cases) != 1 || fixture.Cases[0].ID != "regions:list" {
		return nil, fmt.Errorf("expected exactly one regions:list case")
	}
	pairs := fixture.Cases[0].Value
	if len(pairs) != len(isoMetadata) {
		return nil, fmt.Errorf("got %d ISO subdivisions, want %d", len(pairs), len(isoMetadata))
	}
	regions := make([]regionRow, 0, len(pairs))
	seen := make(map[string]bool)
	for _, pair := range pairs {
		var code string
		var names struct{ En, Nl, Fr string }
		if len(pair) != 2 || json.Unmarshal(pair[0], &code) != nil ||
			json.Unmarshal(pair[1], &names) != nil || names.En == "" || names.Nl == "" || names.Fr == "" {
			return nil, fmt.Errorf("invalid region fixture entry: %s", pair)
		}
		if _, ok := isoMetadata[code]; !ok || seen[code] {
			return nil, fmt.Errorf("unexpected or repeated ISO subdivision %q", code)
		}
		seen[code] = true
		regions = append(regions, regionRow{code: code, en: names.En, nl: names.Nl, fr: names.Fr})
	}
	return regions, nil
}

func buildDataset(regions []regionRow, rows []statbelRow) (dataset, error) {
	slices.SortFunc(rows, func(a, b statbelRow) int {
		if a.postcode != b.postcode {
			return a.postcode - b.postcode
		}
		return a.refnis - b.refnis
	})

	var postcodes []postcodeRow
	zipsByRegion := make(map[string][]int)
	municipalities := make(map[int][2]string)
	for i, row := range rows {
		iso, err := isoForREFNIS(row.refnis)
		if err != nil {
			return dataset{}, err
		}
		names := [2]string{row.nl, row.fr}
		if previous, ok := municipalities[row.refnis]; ok && previous != names {
			return dataset{}, fmt.Errorf("conflicting names for REFNIS %d", row.refnis)
		}
		municipalities[row.refnis] = names

		if i == 0 || row.postcode != rows[i-1].postcode {
			postcodes = append(postcodes, postcodeRow{zipCode: row.postcode, isoCode: iso})
			zipsByRegion[iso] = append(zipsByRegion[iso], row.postcode)
		} else if row.refnis == rows[i-1].refnis {
			return dataset{}, fmt.Errorf("duplicate postcode %d and REFNIS %d", row.postcode, row.refnis)
		}
		pc := &postcodes[len(postcodes)-1]
		if pc.isoCode != iso {
			return dataset{}, fmt.Errorf("postcode %d spans subdivisions %s and %s", row.postcode, pc.isoCode, iso)
		}
		pc.nl = append(pc.nl, row.nl)
		pc.fr = append(pc.fr, row.fr)
	}

	regionZips := make([]regionZipsRow, 0, len(regions))
	for _, region := range regions {
		regionZips = append(regionZips, regionZipsRow{code: region.code, zips: zipsByRegion[region.code]})
	}

	// Index both languages once per postcode, in ascending postcode order.
	byNorm := make(map[string][]int)
	for idx, pc := range postcodes {
		seenForPostcode := make(map[string]struct{})
		for _, list := range [][]string{pc.nl, pc.fr} {
			for _, name := range list {
				norm := strings.ToLower(strings.TrimSpace(name))
				if _, already := seenForPostcode[norm]; already {
					continue
				}
				seenForPostcode[norm] = struct{}{}
				byNorm[norm] = append(byNorm[norm], idx)
			}
		}
	}
	munIndex := make([]indexRow, 0, len(byNorm))
	for key, indices := range byNorm {
		munIndex = append(munIndex, indexRow{key: key, indices: indices})
	}
	slices.SortFunc(munIndex, func(a, b indexRow) int {
		return strings.Compare(a.key, b.key)
	})

	return dataset{
		regions:        regions,
		regionZips:     regionZips,
		postcodes:      postcodes,
		munIndex:       munIndex,
		municipalities: len(municipalities),
	}, nil
}

func renderGo(ds dataset) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated by internal/gen; DO NOT EDIT.\n")
	fmt.Fprintf(&b, "// %s (%s, effective %s).\n", statbelAttribution, statbelLicense, statbelEffectiveDate)
	fmt.Fprintf(&b, "// ISO subdivision names: %s %s (%s), commit %s.\n", upstream.Package, upstream.Version, upstream.License, upstream.Commit)
	b.WriteString("// Regenerate with: go run ./internal/gen -statbel /path/to/conversion_2025.xlsx\n\n")
	b.WriteString("package belgianpostcodes\n\n")

	fmt.Fprintf(&b, "var regionsData = [%d]RegionInfo{\n", len(ds.regions))
	for _, r := range ds.regions {
		meta := isoMetadata[r.code]
		fmt.Fprintf(&b, "\t{\n\t\tISOCode: %s,\n\t\tCode: %s,\n\t\tRegion: %s,\n\t\tProvince: %s,\n\t\tEn: %s,\n\t\tNl: %s,\n\t\tFr: %s,\n\t},\n",
			strconv.Quote(r.code), meta.isoConst, meta.regionConst, meta.provinceConst,
			strconv.Quote(r.en), strconv.Quote(r.nl), strconv.Quote(r.fr))
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "var regionZipCodesData = [%d][]int{\n", len(ds.regionZips))
	for _, rz := range ds.regionZips {
		fmt.Fprintf(&b, "\t// %s\n\t{", rz.code)
		for i, z := range rz.zips {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Itoa(z))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "var postcodesData = [%d]postcodeRecord{\n", len(ds.postcodes))
	for _, pc := range ds.postcodes {
		meta := isoMetadata[pc.isoCode]
		fmt.Fprintf(&b, "\t{\n\t\tzipCode: %d,\n\t\tisoRegion: %s,\n\t\tregion: %s,\n\t\tprovince: %s,\n\t\tnl: []string{",
			pc.zipCode, meta.isoConst, meta.regionConst, meta.provinceConst)
		for i, s := range pc.nl {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Quote(s))
		}
		b.WriteString("},\n\t\tfr: []string{")
		for i, s := range pc.fr {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Quote(s))
		}
		b.WriteString("},\n\t},\n")
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "var municipalityIndexData = [%d]municipalityIndexEntry{\n", len(ds.munIndex))
	for _, entry := range ds.munIndex {
		fmt.Fprintf(&b, "\t{key: %s, indices: []int{", strconv.Quote(entry.key))
		for i, idx := range entry.indices {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Itoa(idx))
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n")

	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt generated source: %w", err)
	}
	return formatted, nil
}

type regionNamesSource struct {
	Package string `json:"package"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	License string `json:"license"`
	URL     string `json:"url"`
	Path    string `json:"path"`
	Fixture string `json:"fixture"`
	SHA256  string `json:"fixture_sha256"`
}

type provenanceDoc struct {
	Generator string `json:"generator"`
	Source    struct {
		Title         string `json:"title"`
		URL           string `json:"url"`
		EffectiveDate string `json:"effective_date"`
		License       string `json:"license"`
		Attribution   string `json:"attribution"`
		SHA256        string `json:"sha256"`
	} `json:"source"`
	RegionNames regionNamesSource `json:"region_names_source"`
	Output      struct {
		Path                  string `json:"path"`
		SHA256                string `json:"sha256"`
		Regions               int    `json:"regions"`
		Postcodes             int    `json:"postcodes"`
		Municipalities        int    `json:"municipalities"`
		NLMunicipalities      int    `json:"nl_municipalities"`
		FRMunicipalities      int    `json:"fr_municipalities"`
		MunicipalityIndexKeys int    `json:"municipality_index_keys"`
	} `json:"output"`
}

func renderProvenance(ds dataset, goSrc []byte) ([]byte, error) {
	var doc provenanceDoc
	doc.Generator = "internal/gen"
	doc.RegionNames = upstream
	doc.Source.Title = statbelTitle
	doc.Source.URL = statbelURL
	doc.Source.EffectiveDate = statbelEffectiveDate
	doc.Source.License = statbelLicense
	doc.Source.Attribution = statbelAttribution
	doc.Source.SHA256 = statbelSHA256

	nlCount, frCount := 0, 0
	for _, pc := range ds.postcodes {
		nlCount += len(pc.nl)
		frCount += len(pc.fr)
	}
	doc.Output.Path = generatedGoPath
	doc.Output.SHA256 = sha256Hex(goSrc)
	doc.Output.Regions = len(ds.regions)
	doc.Output.Postcodes = len(ds.postcodes)
	doc.Output.Municipalities = ds.municipalities
	doc.Output.NLMunicipalities = nlCount
	doc.Output.FRMunicipalities = frCount
	doc.Output.MunicipalityIndexKeys = len(ds.munIndex)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
