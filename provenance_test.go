package belgianpostcodes_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"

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
			Package string            `json:"package"`
			Version string            `json:"version"`
			Commit  string            `json:"commit"`
			License string            `json:"license"`
			Files   map[string]string `json:"files"`
		} `json:"source"`
		Output struct {
			Path                  string `json:"path"`
			SHA256                string `json:"sha256"`
			Regions               int    `json:"regions"`
			Postcodes             int    `json:"postcodes"`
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
	if prov.Source.Package != "optiosteam/belgian-region-zip" {
		t.Errorf("source.package = %q", prov.Source.Package)
	}
	if prov.Source.License != "MIT" {
		t.Errorf("source.license = %q, want MIT", prov.Source.License)
	}
	if len(prov.Source.Files) != 4 {
		t.Errorf("source.files count = %d, want 4", len(prov.Source.Files))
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
	for _, p := range all {
		nlTotal += len(p.NL)
		frTotal += len(p.FR)
	}
	if len(belgianpostcodes.Regions()) != prov.Output.Regions || prov.Output.Regions != 11 {
		t.Errorf("regions count mismatch: runtime=%d provenance=%d", len(belgianpostcodes.Regions()), prov.Output.Regions)
	}
	if len(all) != prov.Output.Postcodes || prov.Output.Postcodes != 1146 {
		t.Errorf("postcodes count mismatch: runtime=%d provenance=%d", len(all), prov.Output.Postcodes)
	}
	if nlTotal != prov.Output.NLMunicipalities || frTotal != prov.Output.FRMunicipalities || nlTotal != 2721 || frTotal != 2721 {
		t.Errorf("municipality totals mismatch: nl=%d/%d fr=%d/%d", nlTotal, prov.Output.NLMunicipalities, frTotal, prov.Output.FRMunicipalities)
	}
	if prov.Output.MunicipalityIndexKeys <= 0 {
		t.Errorf("municipality_index_keys = %d, want > 0", prov.Output.MunicipalityIndexKeys)
	}

	var manifest struct {
		Packages       map[string]string `json:"packages"`
		UpstreamCommit string            `json:"upstream_commit"`
	}
	readFixtureJSON(t, "manifest.json", &manifest)
	if manifest.Packages[prov.Source.Package] != prov.Source.Version {
		t.Errorf("manifest version = %q, provenance = %q", manifest.Packages[prov.Source.Package], prov.Source.Version)
	}
	if manifest.UpstreamCommit != prov.Source.Commit {
		t.Errorf("manifest commit = %q, provenance = %q", manifest.UpstreamCommit, prov.Source.Commit)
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
