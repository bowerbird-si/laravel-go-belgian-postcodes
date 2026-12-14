package belgianpostcodes_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

func TestProvenanceMatchesGeneratedDataAndManifest(t *testing.T) {
	recordBytes, err := os.ReadFile("data/PROVENANCE.json")
	if err != nil {
		t.Fatalf("read data/PROVENANCE.json: %v", err)
	}
	if belgianpostcodes.Provenance() != string(recordBytes) {
		t.Error("Provenance() differs from data/PROVENANCE.json on disk")
	}

	var prov struct {
		Generator string `json:"generator"`
		Source    struct {
			Title         string `json:"title"`
			URL           string `json:"url"`
			EffectiveDate string `json:"effective_date"`
			License       string `json:"license"`
			Attribution   string `json:"attribution"`
			SHA256        string `json:"sha256"`
		} `json:"source"`
		RegionNames struct {
			Package string `json:"package"`
			Version string `json:"version"`
			Commit  string `json:"commit"`
			License string `json:"license"`
			URL     string `json:"url"`
			Path    string `json:"path"`
			Fixture string `json:"fixture"`
			SHA256  string `json:"fixture_sha256"`
		} `json:"region_names_source"`
		Output struct {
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
	if err := json.Unmarshal(recordBytes, &prov); err != nil {
		t.Fatalf("unmarshal PROVENANCE.json: %v", err)
	}

	if prov.Generator != "internal/gen" {
		t.Errorf("generator = %q, want internal/gen", prov.Generator)
	}
	const sourceURL = "https://statbel.fgov.be/sites/default/files/Over_Statbel_FR/Nomenclaturen/Conversion%20Postal%20code_Refnis%20code_va01012025.xlsx"
	if prov.Source.Title != "Conversion Postal code / REFNIS code" || prov.Source.URL != sourceURL ||
		prov.Source.EffectiveDate != "2025-01-01" || prov.Source.License != "CC-BY-4.0" ||
		prov.Source.Attribution != "Source: Statbel" ||
		prov.Source.SHA256 != "4e412456b198cb928684d48c67e8cf70bd1180154227db3e79eb2001e6cf5574" {
		t.Errorf("unexpected Statbel metadata: %+v", prov.Source)
	}
	regions := prov.RegionNames
	if regions.Package != "optiosteam/belgian-region-zip" || regions.Version != "1.0.0" ||
		regions.Commit != "13b21328e5a90989c5239bf7e4204609c0b51d23" || regions.License != "MIT" ||
		regions.URL != "https://github.com/optiosteam/belgian-region-zip" ||
		regions.Path != "src/Data/belgian_region_iso3166.json" ||
		regions.Fixture != filepath.Join(fixturesDir, "regions.json") {
		t.Fatalf("unexpected region name metadata: %+v", regions)
	}
	fixture, err := os.ReadFile(regions.Fixture)
	if err != nil {
		t.Fatal(err)
	}
	fixtureSum := sha256.Sum256(fixture)
	if got := hex.EncodeToString(fixtureSum[:]); got != regions.SHA256 {
		t.Errorf("regions fixture SHA-256 = %s, provenance records %s", got, regions.SHA256)
	}

	if prov.Output.Path != "data_gen.go" {
		t.Fatalf("output.path = %q, want data_gen.go", prov.Output.Path)
	}
	genBytes, err := os.ReadFile(prov.Output.Path)
	if err != nil {
		t.Fatalf("read %s: %v", prov.Output.Path, err)
	}
	sum := sha256.Sum256(genBytes)
	if got := hex.EncodeToString(sum[:]); got != prov.Output.SHA256 {
		t.Errorf("data_gen.go sha256 = %s, PROVENANCE.json records %s; regenerate with internal/gen", got, prov.Output.SHA256)
	}

	all := belgianpostcodes.AllPostcodes()
	nlTotal, frTotal := 0, 0
	municipalities := make(map[[2]string]struct{})
	keys := make(map[string]struct{})
	for _, p := range all {
		nlTotal += len(p.NL)
		frTotal += len(p.FR)
		if len(p.NL) == 0 || len(p.NL) != len(p.FR) {
			t.Fatalf("postcode %d has unaligned names: NL %q, FR %q", p.ZipCode, p.NL, p.FR)
		}
		for i, nl := range p.NL {
			fr := p.FR[i]
			municipalities[[2]string{nl, fr}] = struct{}{}
			for _, name := range []string{nl, fr} {
				if !utf8.ValidString(name) || strings.ContainsAny(name, "�ÃÂ") || strings.Contains(name, "â€") ||
					name == "" || name != strings.TrimSpace(name) {
					t.Errorf("postcode %d: unexpected municipality name %q", p.ZipCode, name)
				}
				keys[strings.ToLower(name)] = struct{}{}
			}
		}
	}
	if len(belgianpostcodes.Regions()) != prov.Output.Regions || prov.Output.Regions != 11 {
		t.Errorf("regions count mismatch: runtime=%d provenance=%d", len(belgianpostcodes.Regions()), prov.Output.Regions)
	}
	if len(all) != prov.Output.Postcodes || prov.Output.Postcodes != 1149 {
		t.Errorf("postcodes count mismatch: runtime=%d provenance=%d", len(all), prov.Output.Postcodes)
	}
	if len(municipalities) != prov.Output.Municipalities || len(municipalities) != 565 {
		t.Errorf("distinct municipality pairs mismatch: runtime=%d provenance=%d", len(municipalities), prov.Output.Municipalities)
	}
	if nlTotal != prov.Output.NLMunicipalities || frTotal != prov.Output.FRMunicipalities || nlTotal != 1152 || frTotal != 1152 {
		t.Errorf("municipality totals mismatch: nl=%d/%d fr=%d/%d", nlTotal, prov.Output.NLMunicipalities, frTotal, prov.Output.FRMunicipalities)
	}
	if len(keys) != prov.Output.MunicipalityIndexKeys || len(keys) != 657 {
		t.Errorf("municipality index keys mismatch: runtime=%d provenance=%d", len(keys), prov.Output.MunicipalityIndexKeys)
	}

	var manifest struct {
		Packages       map[string]string `json:"packages"`
		UpstreamCommit string            `json:"upstream_commit"`
	}
	readFixtureJSON(t, "manifest.json", &manifest)
	if manifest.Packages[regions.Package] != regions.Version {
		t.Errorf("manifest version = %q, provenance = %q", manifest.Packages[regions.Package], regions.Version)
	}
	if manifest.UpstreamCommit != regions.Commit {
		t.Errorf("manifest commit = %q, provenance = %q", manifest.UpstreamCommit, regions.Commit)
	}

	var inventory struct {
		Methods    []string `json:"methods"`
		Properties []string `json:"properties"`
	}
	readFixtureJSON(t, "inventory.json", &inventory)
	wantMethods := []string{
		`Optios\BelgianRegionZip\BelgianRegionZipHelper::getMunicipalitiesByZipCode`,
		`Optios\BelgianRegionZip\BelgianRegionZipHelper::getRegions`,
		`Optios\BelgianRegionZip\BelgianRegionZipHelper::getZipCodesByRegionIsoCode`,
		`Optios\BelgianRegionZip\Exception\InvalidIso3166RegionCodeException::__construct`,
		`Optios\BelgianRegionZip\Exception\ZipcodeDoesNotBelongToRegionException::__construct`,
	}
	if !slices.Equal(inventory.Methods, wantMethods) {
		t.Errorf("inventory methods = %v, want %v", inventory.Methods, wantMethods)
	}
	if len(inventory.Properties) != 0 {
		t.Errorf("inventory properties = %v, want empty", inventory.Properties)
	}
}
