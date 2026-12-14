package belgianpostcodes_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

const fixturesDir = "testdata/conformance"

func readFixtureJSON(t *testing.T, name string, dst any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixturesDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
}

func TestRegionsListMatchesPHPFixture(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID    string            `json:"id"`
			Value []json.RawMessage `json:"value"`
		} `json:"cases"`
	}
	readFixtureJSON(t, "regions.json", &doc)

	if len(doc.Cases) != 1 || doc.Cases[0].ID != "regions:list" {
		t.Fatalf("unexpected regions.json cases: %d", len(doc.Cases))
	}

	expected := doc.Cases[0].Value
	actual := belgianpostcodes.Regions()
	if len(actual) != len(expected) {
		t.Fatalf("Regions() len = %d, want %d", len(actual), len(expected))
	}

	for i, rawPair := range expected {
		var pair [2]json.RawMessage
		if err := json.Unmarshal(rawPair, &pair); err != nil {
			t.Fatalf("pair %d: %v", i, err)
		}
		var code string
		if err := json.Unmarshal(pair[0], &code); err != nil {
			t.Fatalf("pair %d code: %v", i, err)
		}
		var names struct {
			En string `json:"en"`
			Nl string `json:"nl"`
			Fr string `json:"fr"`
		}
		if err := json.Unmarshal(pair[1], &names); err != nil {
			t.Fatalf("pair %d names: %v", i, err)
		}

		got := actual[i]
		if got.ISOCode != code || got.Code.ISOCode() != code {
			t.Errorf("row %d: iso code = %q (%q), want %q", i, got.ISOCode, got.Code, code)
		}
		if got.En != names.En || got.Nl != names.Nl || got.Fr != names.Fr {
			t.Errorf("row %d (%s): names = {%q, %q, %q}, want {%q, %q, %q}",
				i, code, got.En, got.Nl, got.Fr, names.En, names.Nl, names.Fr)
		}
		if got.Name(belgianpostcodes.LanguageEn) != names.En ||
			got.Name(belgianpostcodes.LanguageNl) != names.Nl ||
			got.Name(belgianpostcodes.LanguageFr) != names.Fr {
			t.Errorf("row %d (%s): Name() mismatch", i, code)
		}
		info, ok := got.Code.Info()
		if !ok || info != got {
			t.Errorf("row %d (%s): Info() = (%+v, %v), want (%+v, true)", i, code, info, ok, got)
		}
	}
}

func TestZipCodesByRegionMatchPHPFixtures(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID      string `json:"id"`
			Input   string `json:"input"`
			Outcome struct {
				OK        bool   `json:"ok"`
				Value     []int  `json:"value"`
				Exception string `json:"exception"`
				Message   string `json:"message"`
			} `json:"outcome"`
		} `json:"cases"`
	}
	readFixtureJSON(t, "zipcodes.json", &doc)

	if len(doc.Cases) == 0 {
		t.Fatal("zipcodes.json has no cases")
	}

	for _, tc := range doc.Cases {
		got, err := belgianpostcodes.ZipCodesByRegionISOCode(tc.Input)
		if tc.Outcome.OK {
			if err != nil {
				t.Errorf("%s: unexpected error: %v", tc.ID, err)
				continue
			}
			// Apply the 2025 membership changes to the pinned PHP result.
			want := tc.Outcome.Value
			switch strings.ToUpper(tc.Input) {
			case "BE-VBR":
				want = append(want, 1804, 1931)
			case "BE-VAN":
				want = slices.DeleteFunc(want, func(zip int) bool { return zip == 2070 })
			case "BE-VOV":
				want = append(want, 2070)
			case "BE-WHT":
				want = append(want, 7010)
			}
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s: got %d zip codes, want the Statbel membership of %d zip codes", tc.ID, len(got), len(want))
			}
		} else {
			if tc.Outcome.Exception != `Optios\BelgianRegionZip\Exception\InvalidIso3166RegionCodeException` {
				t.Fatalf("%s: unexpected PHP exception class %q", tc.ID, tc.Outcome.Exception)
			}
			if err == nil {
				t.Errorf("%s: expected error, got nil", tc.ID)
				continue
			}
			if !errors.Is(err, belgianpostcodes.ErrInvalidISO3166RegionCode) {
				t.Errorf("%s: error %v does not match ErrInvalidISO3166RegionCode", tc.ID, err)
			}
			var typed *belgianpostcodes.InvalidISO3166RegionCodeError
			if !errors.As(err, &typed) {
				t.Errorf("%s: error %T is not *InvalidISO3166RegionCodeError", tc.ID, err)
			}
			if err.Error() != tc.Outcome.Message {
				t.Errorf("%s: message = %q, want %q", tc.ID, err.Error(), tc.Outcome.Message)
			}
		}
	}
}

func TestAllPostcodesMunicipalityLookupContract(t *testing.T) {
	for _, entry := range belgianpostcodes.AllPostcodes() {
		got, found, err := belgianpostcodes.MunicipalitiesByZipCode(entry.ZipCode, "", "")
		both, bilingual := got.Bilingual()
		if err != nil || !found || !bilingual || !slices.Equal(both.NL, entry.NL) || !slices.Equal(both.FR, entry.FR) {
			t.Errorf("%d: bilingual = (%+v, %v, %v), want %+v", entry.ZipCode, both, found, err, entry.Bilingual())
		}
		for _, lang := range []struct {
			code string
			want []string
		}{{"nl", entry.NL}, {"fr", entry.FR}} {
			got, found, err := belgianpostcodes.MunicipalitiesByZipCode(entry.ZipCode, entry.ISORegion.ISOCode(), lang.code)
			names, single := got.Single()
			if err != nil || !found || !single || !slices.Equal(names, lang.want) {
				t.Errorf("%d: %s = (%q, %v, %v), want %q", entry.ZipCode, lang.code, names, found, err, lang.want)
			}
		}
	}
}

func TestMunicipalityEdgeCasesMatchPHPFixtures(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID       string  `json:"id"`
			Zip      int     `json:"zip"`
			Region   *string `json:"region"`
			Language *string `json:"language"`
			Outcome  struct {
				OK        bool            `json:"ok"`
				Value     json.RawMessage `json:"value"`
				Exception string          `json:"exception"`
				Message   string          `json:"message"`
			} `json:"outcome"`
		} `json:"cases"`
	}
	readFixtureJSON(t, "municipalities_edges.json", &doc)

	if len(doc.Cases) == 0 {
		t.Fatal("municipalities_edges.json has no cases")
	}

	for _, tc := range doc.Cases {
		region := ""
		if tc.Region != nil {
			region = *tc.Region
		}
		lang := ""
		if tc.Language != nil {
			lang = *tc.Language
		}

		got, found, err := belgianpostcodes.MunicipalitiesByZipCode(tc.Zip, region, lang)
		if tc.Outcome.OK {
			if err != nil {
				t.Errorf("%s: unexpected error: %v", tc.ID, err)
				continue
			}
			val := strings.TrimSpace(string(tc.Outcome.Value))
			switch {
			case val == "null":
				if found {
					t.Errorf("%s: expected found=false, got found=true (%+v)", tc.ID, got)
				}
			case strings.HasPrefix(val, "["):
				var want []string
				if err := json.Unmarshal(tc.Outcome.Value, &want); err != nil {
					t.Fatalf("%s: unmarshal single: %v", tc.ID, err)
				}
				// These fixture inputs now select administrative municipalities.
				switch tc.Zip {
				case 8000:
					want = []string{"Brugge"}
				case 1050:
					want = []string{"Bruxelles", "Ixelles"}
				case 1341, 1348:
					want = []string{"Ottignies-Louvain-la-Neuve"}
				}
				single, ok := got.Single()
				if !found || !ok || !slices.Equal(single, want) {
					t.Errorf("%s: got (%v, found=%v, single=%v), want %v", tc.ID, single, found, ok, want)
				}
			case strings.HasPrefix(val, "{"):
				var want belgianpostcodes.BilingualMunicipalities
				if err := json.Unmarshal(tc.Outcome.Value, &want); err != nil {
					t.Fatalf("%s: unmarshal bilingual: %v", tc.ID, err)
				}
				bi, ok := got.Bilingual()
				if !found || !ok || !slices.Equal(bi.NL, want.NL) || !slices.Equal(bi.FR, want.FR) {
					t.Errorf("%s: got (%+v, found=%v, bi=%v), want %+v", tc.ID, bi, found, ok, want)
				}
			default:
				t.Fatalf("%s: unexpected fixture value %s", tc.ID, val)
			}
		} else {
			if tc.Outcome.Exception != `Optios\BelgianRegionZip\Exception\ZipcodeDoesNotBelongToRegionException` {
				t.Fatalf("%s: unexpected PHP exception class %q", tc.ID, tc.Outcome.Exception)
			}
			if err == nil {
				t.Errorf("%s: expected error, got nil (found=%v)", tc.ID, found)
				continue
			}
			if found {
				t.Errorf("%s: expected found=false on error", tc.ID)
			}
			if !errors.Is(err, belgianpostcodes.ErrZipcodeDoesNotBelongToRegion) {
				t.Errorf("%s: error %v does not match ErrZipcodeDoesNotBelongToRegion", tc.ID, err)
			}
			var typed *belgianpostcodes.ZipcodeDoesNotBelongToRegionError
			if !errors.As(err, &typed) {
				t.Errorf("%s: error %T is not *ZipcodeDoesNotBelongToRegionError", tc.ID, err)
			} else if typed.ZipCode != tc.Zip {
				t.Errorf("%s: typed.ZipCode = %d, want %d", tc.ID, typed.ZipCode, tc.Zip)
			}
			if err.Error() != tc.Outcome.Message {
				t.Errorf("%s: message = %q, want %q", tc.ID, err.Error(), tc.Outcome.Message)
			}
		}
	}
}

func TestFixtureCaseCountMatchesManifest(t *testing.T) {
	var manifest struct {
		Cases int `json:"cases"`
	}
	readFixtureJSON(t, "manifest.json", &manifest)

	var regionsDoc struct {
		Cases []json.RawMessage `json:"cases"`
	}
	readFixtureJSON(t, "regions.json", &regionsDoc)

	var zipDoc struct {
		Cases []json.RawMessage `json:"cases"`
	}
	readFixtureJSON(t, "zipcodes.json", &zipDoc)

	var edgesDoc struct {
		Cases []json.RawMessage `json:"cases"`
	}
	readFixtureJSON(t, "municipalities_edges.json", &edgesDoc)

	rawJSONL, err := os.ReadFile(filepath.Join(fixturesDir, "municipalities.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	jsonlCount := 0
	for _, line := range strings.Split(string(rawJSONL), "\n") {
		if strings.TrimSpace(line) != "" {
			jsonlCount++
		}
	}

	total := len(regionsDoc.Cases) + len(zipDoc.Cases) + len(edgesDoc.Cases) + jsonlCount
	if total != manifest.Cases {
		t.Fatalf("counted %d fixture cases (regions=%d zipcodes=%d edges=%d sweep=%d), manifest declares %d",
			total, len(regionsDoc.Cases), len(zipDoc.Cases), len(edgesDoc.Cases), jsonlCount, manifest.Cases)
	}
}
