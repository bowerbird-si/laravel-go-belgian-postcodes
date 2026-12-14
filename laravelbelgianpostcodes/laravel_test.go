package laravelbelgianpostcodes_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	belgianpostcodes "github.com/bowerbird-si/laravel-go-belgian-postcodes"
	"github.com/bowerbird-si/laravel-go-belgian-postcodes/laravelbelgianpostcodes"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

const fixturesDir = "../testdata/conformance"

func newTestApp(t *testing.T, pkg laravel.Package) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
	})
}

func TestProviderRegistersTheService(t *testing.T) {
	// Both New() and the zero-value Package{} install the service cleanly, and one Package value
	// can register on multiple applications.
	pkg := laravelbelgianpostcodes.New()
	app1 := newTestApp(t, pkg)
	app2 := newTestApp(t, pkg)
	app3 := newTestApp(t, laravelbelgianpostcodes.Package{})

	for i, ctx := range []context.Context{app1.Context(), app2.Context(), app3.Context()} {
		svc := laravelbelgianpostcodes.From(ctx)
		if svc == nil {
			t.Fatalf("app %d: From(ctx) returned nil", i)
		}
		if len(svc.Regions()) != 11 {
			t.Errorf("app %d: Regions() len = %d, want 11", i, len(svc.Regions()))
		}
	}

	if err := (laravelbelgianpostcodes.Package{}).Register(nil); err == nil {
		t.Error("Register(nil) returned nil, want error")
	}
}

func TestFromPanicsWithoutRegisteredPackage(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected From(context.Background()) to panic")
		}
	}()
	_ = laravelbelgianpostcodes.From(context.Background())
}

func TestAdapterHelpersMatchPHPFixtures(t *testing.T) {
	ctx := newTestApp(t, laravelbelgianpostcodes.New()).Context()

	// Regions fixture
	rawRegions, err := os.ReadFile(filepath.Join(fixturesDir, "regions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var regDoc struct {
		Cases []struct {
			ID    string            `json:"id"`
			Value []json.RawMessage `json:"value"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(rawRegions, &regDoc); err != nil {
		t.Fatal(err)
	}
	gotRegions := laravelbelgianpostcodes.Regions(ctx)
	if len(gotRegions) != len(regDoc.Cases[0].Value) {
		t.Fatalf("Regions(ctx) len = %d, want %d", len(gotRegions), len(regDoc.Cases[0].Value))
	}
	for i, rawPair := range regDoc.Cases[0].Value {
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
		got := gotRegions[i]
		if got.ISOCode != code || got.En != names.En || got.Nl != names.Nl || got.Fr != names.Fr {
			t.Errorf("row %d: got %+v, want %s (%+v)", i, got, code, names)
		}
	}

	// Zipcodes fixture
	rawZips, err := os.ReadFile(filepath.Join(fixturesDir, "zipcodes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var zipDoc struct {
		Cases []struct {
			ID      string `json:"id"`
			Input   string `json:"input"`
			Outcome struct {
				OK      bool   `json:"ok"`
				Message string `json:"message"`
			} `json:"outcome"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(rawZips, &zipDoc); err != nil {
		t.Fatal(err)
	}
	for _, tc := range zipDoc.Cases {
		got, err := laravelbelgianpostcodes.ZipCodesByRegionISOCode(ctx, tc.Input)
		if tc.Outcome.OK {
			want, coreErr := belgianpostcodes.ZipCodesByRegionISOCode(tc.Input)
			if err != nil || coreErr != nil || !slices.Equal(got, want) {
				t.Errorf("%s: adapter (%d items, %v), core (%d items, %v)", tc.ID, len(got), err, len(want), coreErr)
			}
		} else {
			if !errors.Is(err, belgianpostcodes.ErrInvalidISO3166RegionCode) || err.Error() != tc.Outcome.Message {
				t.Errorf("%s: got err=%v, want message %q", tc.ID, err, tc.Outcome.Message)
			}
		}
	}

	// Municipalities edge cases
	m, ok, err := laravelbelgianpostcodes.MunicipalitiesByZipCode(ctx, 8000, "BE-Vwv", "nl")
	if err != nil || !ok {
		t.Fatalf("MunicipalitiesByZipCode(8000, BE-Vwv, nl) failed: ok=%v err=%v", ok, err)
	}
	single, isSingle := m.Single()
	if !isSingle || !slices.Equal(single, []string{"Brugge"}) {
		t.Errorf("8000 nl = %v (single=%v)", single, isSingle)
	}

	both, ok, err := laravelbelgianpostcodes.MunicipalitiesByZipCode(ctx, 1000, "", "")
	if err != nil || !ok {
		t.Fatalf("MunicipalitiesByZipCode(1000) failed: ok=%v err=%v", ok, err)
	}
	bi, isBi := both.Bilingual()
	if !isBi || !slices.Equal(bi.NL, []string{"Brussel"}) || !slices.Equal(bi.FR, []string{"Bruxelles"}) {
		t.Errorf("1000 bilingual = %+v (bi=%v)", bi, isBi)
	}

	if _, found, err := laravelbelgianpostcodes.MunicipalitiesByZipCode(ctx, 8000, "BE-BRU", ""); found || !errors.Is(err, belgianpostcodes.ErrZipcodeDoesNotBelongToRegion) {
		t.Errorf("8000 in BE-BRU = (found=%v, err=%v), want ErrZipcodeDoesNotBelongToRegion", found, err)
	}
	if _, found, err := laravelbelgianpostcodes.MunicipalitiesByZipCode(ctx, 9999, "", ""); err != nil || found {
		t.Errorf("9999 = (found=%v, err=%v), want (false, nil)", found, err)
	}
}

func TestAdapterBidirectionalHelpers(t *testing.T) {
	ctx := newTestApp(t, laravelbelgianpostcodes.New()).Context()

	moved, ok := laravelbelgianpostcodes.Lookup(ctx, 2070)
	if !ok || moved.ISORegion != belgianpostcodes.ISORegionEastFlanders ||
		!slices.Equal(moved.NL, []string{"Beveren-Kruibeke-Zwijndrecht"}) {
		t.Errorf("Lookup(2070) = (%+v, %v)", moved, ok)
	}
	entry, ok := laravelbelgianpostcodes.Lookup(ctx, 8000)
	if !ok || entry.Region != belgianpostcodes.RegionFlanders || entry.Province != belgianpostcodes.ProvinceWestFlanders {
		t.Fatalf("Lookup(8000) = (%+v, %v)", entry, ok)
	}
	if !laravelbelgianpostcodes.IsValidPostcode(ctx, 1000) || laravelbelgianpostcodes.IsValidPostcode(ctx, 9999) {
		t.Error("IsValidPostcode mismatch")
	}
	if r, ok := laravelbelgianpostcodes.RegionForPostcode(ctx, 4000); !ok || r != belgianpostcodes.RegionWallonia {
		t.Errorf("RegionForPostcode(4000) = (%q, %v)", r, ok)
	}
	if p, ok := laravelbelgianpostcodes.ProvinceForPostcode(ctx, 1000); ok || p != "" {
		t.Errorf("ProvinceForPostcode(1000) = (%q, %v)", p, ok)
	}
	if p, ok := laravelbelgianpostcodes.ProvinceForPostcode(ctx, 4000); !ok || p != belgianpostcodes.ProvinceLiege {
		t.Errorf("ProvinceForPostcode(4000) = (%q, %v)", p, ok)
	}
	if iso, ok := laravelbelgianpostcodes.ISORegionForPostcode(ctx, 2000); !ok || iso != belgianpostcodes.ISORegionAntwerp {
		t.Errorf("ISORegionForPostcode(2000) = (%q, %v)", iso, ok)
	}
	if got := laravelbelgianpostcodes.PostcodesInISORegion(ctx, belgianpostcodes.ISORegionBrussels); len(got) != 22 {
		t.Errorf("PostcodesInISORegion(Brussels) len = %d, want 22", len(got))
	}
	if got := laravelbelgianpostcodes.PostcodesInProvince(ctx, belgianpostcodes.ProvinceWestFlanders); len(got) != 104 {
		t.Errorf("PostcodesInProvince(WestFlanders) len = %d, want 104", len(got))
	}
	if got := laravelbelgianpostcodes.PostcodesInRegion(ctx, belgianpostcodes.RegionFlanders); len(got) != 521 {
		t.Errorf("PostcodesInRegion(Flanders) len = %d, want 521", len(got))
	}
	if matches := laravelbelgianpostcodes.PostcodesByMunicipality(ctx, "Bruxelles"); len(matches) != 6 || matches[0].ZipCode != 1000 {
		t.Errorf("PostcodesByMunicipality(Bruxelles) = %+v", matches)
	}
	if all := laravelbelgianpostcodes.AllPostcodes(ctx); len(all) != 1149 {
		t.Errorf("AllPostcodes() len = %d, want 1149", len(all))
	}
}
