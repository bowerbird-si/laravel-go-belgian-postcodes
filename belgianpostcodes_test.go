package belgianpostcodes_test

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

func TestBidirectionalRegionProvinceAndMunicipalityLookups(t *testing.T) {
	// Regions partition all 1,149 postcodes disjointly and in ascending order.
	seen := make(map[int]struct{}, 1149)
	for _, r := range belgianpostcodes.AllRegions() {
		zips := belgianpostcodes.PostcodesInRegion(r)
		if len(zips) == 0 {
			t.Fatalf("PostcodesInRegion(%s) returned empty", r)
		}
		if !slices.Equal(zips, r.ZipCodes()) {
			t.Errorf("Region(%s).ZipCodes() differs from PostcodesInRegion", r)
		}
		for i := 1; i < len(zips); i++ {
			if zips[i-1] >= zips[i] {
				t.Fatalf("PostcodesInRegion(%s) not strictly ascending at %d, %d", r, zips[i-1], zips[i])
			}
		}
		for _, zip := range zips {
			if _, dup := seen[zip]; dup {
				t.Fatalf("duplicate postcode %d across regions", zip)
			}
			seen[zip] = struct{}{}
			gotRegion, ok := belgianpostcodes.RegionForPostcode(zip)
			if !ok || gotRegion != r {
				t.Errorf("RegionForPostcode(%d) = (%s, %v), want (%s, true)", zip, gotRegion, ok, r)
			}
		}
	}
	if len(seen) != 1149 {
		t.Fatalf("regions cover %d postcodes, want 1149", len(seen))
	}

	// Brussels-Capital has no province; the 10 provinces cover the remaining 1,127 postcodes.
	if len(belgianpostcodes.RegionBrusselsCapital.Provinces()) != 0 {
		t.Errorf("Brussels-Capital should have no provinces")
	}
	if p, ok := belgianpostcodes.ProvinceForPostcode(1000); ok || p != "" {
		t.Errorf("ProvinceForPostcode(1000) = (%q, %v), want (\"\", false)", p, ok)
	}
	if r, ok := belgianpostcodes.RegionForPostcode(1000); !ok || r != belgianpostcodes.RegionBrusselsCapital {
		t.Errorf("RegionForPostcode(1000) = (%q, %v)", r, ok)
	}
	if iso, ok := belgianpostcodes.ISORegionForPostcode(1000); !ok || iso != belgianpostcodes.ISORegionBrussels {
		t.Errorf("ISORegionForPostcode(1000) = (%q, %v)", iso, ok)
	}

	provinceTotal := 0
	for _, p := range belgianpostcodes.AllProvinces() {
		zips := belgianpostcodes.PostcodesInProvince(p)
		if !slices.Equal(zips, p.ZipCodes()) {
			t.Errorf("Province(%s).ZipCodes() mismatch", p)
		}
		provinceTotal += len(zips)
	}
	if got := provinceTotal + len(belgianpostcodes.PostcodesInISORegion(belgianpostcodes.ISORegionBrussels)); got != 1149 {
		t.Errorf("provinces + Brussels = %d, want 1149", got)
	}

	// Spot checks across all three regions.
	if p, ok := belgianpostcodes.ProvinceForPostcode(8000); !ok || p != belgianpostcodes.ProvinceWestFlanders {
		t.Errorf("ProvinceForPostcode(8000) = (%q, %v)", p, ok)
	}
	if r, ok := belgianpostcodes.RegionForPostcode(8000); !ok || r != belgianpostcodes.RegionFlanders {
		t.Errorf("RegionForPostcode(8000) = (%q, %v)", r, ok)
	}
	if p, ok := belgianpostcodes.ProvinceForPostcode(4000); !ok || p != belgianpostcodes.ProvinceLiege {
		t.Errorf("ProvinceForPostcode(4000) = (%q, %v)", p, ok)
	}
	if r, ok := belgianpostcodes.RegionForPostcode(4000); !ok || r != belgianpostcodes.RegionWallonia {
		t.Errorf("RegionForPostcode(4000) = (%q, %v)", r, ok)
	}
	if !belgianpostcodes.IsValidPostcode(1000) || belgianpostcodes.IsValidPostcode(9999) {
		t.Errorf("IsValidPostcode check failed")
	}
}

func TestPostcodesByMunicipalityRoundTripsAllStoredNames(t *testing.T) {
	nl := belgianpostcodes.PostcodesByMunicipality("  brussel ")
	fr := belgianpostcodes.PostcodesByMunicipality("BRUXELLES")
	if len(nl) != 6 || nl[0].ZipCode != 1000 || len(fr) != 6 || fr[0].ZipCode != 1000 {
		t.Fatalf("unexpected Brussels reverse lookup: nl=%+v fr=%+v", nl, fr)
	}

	brugge := belgianpostcodes.PostcodesByMunicipality("Brugge")
	if len(brugge) != 4 || brugge[0].ZipCode != 8000 {
		t.Fatalf("unexpected Brugge reverse lookup: %+v", brugge)
	}

	if got := belgianpostcodes.PostcodesByMunicipality(""); got != nil {
		t.Errorf("empty lookup = %+v, want nil", got)
	}
	if got := belgianpostcodes.PostcodesByMunicipality("   \t\u00a0 "); got != nil {
		t.Errorf("whitespace lookup = %+v, want nil", got)
	}
	if got := belgianpostcodes.PostcodesByMunicipality("NoSuchCity"); got != nil {
		t.Errorf("unknown city lookup = %+v, want nil", got)
	}

	// Reverse lookup folds Unicode case and trims Unicode whitespace.
	matches := belgianpostcodes.PostcodesByMunicipality("\u00a0HASTIÈRE ")
	if !slices.ContainsFunc(matches, func(p belgianpostcodes.Postcode) bool { return p.ZipCode == 5541 }) {
		t.Errorf("Hastière reverse lookup omitted postcode 5541: %+v", matches)
	}

	// Every stored NL and FR municipality across all 1,149 postcodes must round-trip.
	for _, entry := range belgianpostcodes.AllPostcodes() {
		for _, name := range append(slices.Clone(entry.NL), entry.FR...) {
			matches := belgianpostcodes.PostcodesByMunicipality(name)
			if !slices.ContainsFunc(matches, func(p belgianpostcodes.Postcode) bool { return p.ZipCode == entry.ZipCode }) {
				t.Fatalf("postcode %d municipality %q failed reverse lookup round-trip", entry.ZipCode, name)
			}
			for i := 1; i < len(matches); i++ {
				if matches[i-1].ZipCode >= matches[i].ZipCode {
					t.Fatalf("reverse lookup for %q not strictly ascending", name)
				}
			}
		}
	}
}

func TestReturnedSlicesAreImmutableCopies(t *testing.T) {
	regs := belgianpostcodes.Regions()
	regs[0].En = "MUTATED"
	if belgianpostcodes.Regions()[0].En != "Brussels" {
		t.Fatal("mutating Regions() corrupted package state")
	}

	zips, err := belgianpostcodes.ZipCodesByRegionISOCode("BE-BRU")
	if err != nil {
		t.Fatal(err)
	}
	zips[0] = 9999
	zips2, _ := belgianpostcodes.ZipCodesByRegionISOCode("BE-BRU")
	if zips2[0] != 1000 {
		t.Fatal("mutating ZipCodesByRegionISOCode() corrupted package state")
	}

	entry, _ := belgianpostcodes.Lookup(8000)
	entry.NL[0] = "MUTATED"
	entry.FR[0] = "MUTATED"
	entry2, _ := belgianpostcodes.Lookup(8000)
	if entry2.NL[0] != "Brugge" || entry2.FR[0] != "Bruges" {
		t.Fatal("mutating Lookup() slices corrupted package state")
	}

	m, _, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "", "nl")
	if err != nil {
		t.Fatal(err)
	}
	s1, _ := m.Single()
	s1[0] = "MUTATED"
	s2, _ := m.Single()
	if s2[0] != "Brugge" {
		t.Fatal("mutating Municipalities.Single() slice corrupted value")
	}

	mb, _, err := belgianpostcodes.MunicipalitiesByZipCode(1000, "", "")
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := mb.Bilingual()
	b1.NL[0] = "MUTATED"
	b2, _ := mb.Bilingual()
	if b2.NL[0] != "Brussel" {
		t.Fatal("mutating Municipalities.Bilingual() slice corrupted value")
	}
}

func TestNegativeAndOutOfRangeZipCodesAndASCIICaseFolding(t *testing.T) {
	for _, zip := range []int{-1, -1000, 0, 999, 10000, math.MaxInt32} {
		if belgianpostcodes.IsValidPostcode(zip) {
			t.Errorf("IsValidPostcode(%d) = true, want false", zip)
		}
		if _, found, err := belgianpostcodes.MunicipalitiesByZipCode(zip, "", ""); err != nil || found {
			t.Errorf("MunicipalitiesByZipCode(%d, \"\", \"\") = (found=%v, err=%v), want (false, nil)", zip, found, err)
		}
		_, found, err := belgianpostcodes.MunicipalitiesByZipCode(zip, "be-bru", "")
		if found || !errors.Is(err, belgianpostcodes.ErrZipcodeDoesNotBelongToRegion) {
			t.Errorf("MunicipalitiesByZipCode(%d, be-bru, \"\") = (found=%v, err=%v)", zip, found, err)
		}
	}

	// ASCII-only case folding (matching PHP strtoupper/strtolower): non-ASCII characters are not folded.
	_, err := belgianpostcodes.ZipCodesByRegionISOCode("be-é")
	var invalidErr *belgianpostcodes.InvalidISO3166RegionCodeError
	if !errors.As(err, &invalidErr) || invalidErr.Code != "BE-é" {
		t.Errorf("non-ASCII case folding: got %v, want Code=\"BE-é\"", err)
	}
	// U+017F (Latin small letter long s) must not fold to ASCII 's' or 'S'.
	_, err = belgianpostcodes.ZipCodesByRegionISOCode("be-\u017f")
	if !errors.As(err, &invalidErr) || invalidErr.Code != "BE-\u017f" {
		t.Errorf("long-s folding: got %v, want Code=\"BE-\\u017f\"", err)
	}
}

func TestEnumParsingValidityAndJSON(t *testing.T) {
	if r, err := belgianpostcodes.ParseRegion("be-vlg"); err != nil || r != belgianpostcodes.RegionFlanders {
		t.Errorf("ParseRegion(be-vlg) = (%q, %v)", r, err)
	}
	if _, err := belgianpostcodes.ParseRegion("BE-VAN"); !errors.Is(err, belgianpostcodes.ErrInvalidISO3166RegionCode) {
		t.Errorf("ParseRegion(BE-VAN) expected error, got %v", err)
	}
	if p, err := belgianpostcodes.ParseProvince("be-vwv"); err != nil || p != belgianpostcodes.ProvinceWestFlanders {
		t.Errorf("ParseProvince(be-vwv) = (%q, %v)", p, err)
	}
	if _, err := belgianpostcodes.ParseProvince("BE-BRU"); !errors.Is(err, belgianpostcodes.ErrInvalidISO3166RegionCode) {
		t.Errorf("ParseProvince(BE-BRU) expected error, got %v", err)
	}
	if iso, err := belgianpostcodes.ParseISORegion("be-wlg"); err != nil || iso != belgianpostcodes.ISORegionLiege {
		t.Errorf("ParseISORegion(be-wlg) = (%q, %v)", iso, err)
	}

	// Zero and invalid enum values behave safely without panicking.
	if belgianpostcodes.Region("INVALID").IsValid() || belgianpostcodes.Region("").ISOCode() != "" ||
		belgianpostcodes.Region("INVALID").Name(belgianpostcodes.LanguageEn) != "" ||
		belgianpostcodes.Region("INVALID").Provinces() != nil ||
		belgianpostcodes.Region("INVALID").ISORegions() != nil ||
		belgianpostcodes.Region("INVALID").ZipCodes() != nil {
		t.Error("invalid Region returned non-empty result")
	}
	if belgianpostcodes.Province("BE-BRU").IsValid() || belgianpostcodes.Province("").ISOCode() != "" ||
		belgianpostcodes.Province("BE-BRU").Region() != "" ||
		belgianpostcodes.Province("BE-BRU").Name(belgianpostcodes.LanguageNl) != "" ||
		belgianpostcodes.Province("BE-BRU").ZipCodes() != nil {
		t.Error("invalid Province returned non-empty result")
	}
	if belgianpostcodes.ISORegion("BE-XXX").IsValid() || belgianpostcodes.ISORegion("").ISOCode() != "" ||
		belgianpostcodes.ISORegion("BE-XXX").Name(belgianpostcodes.LanguageFr) != "" ||
		belgianpostcodes.ISORegion("BE-XXX").ZipCodes() != nil {
		t.Error("invalid ISORegion returned non-empty result")
	}
	if belgianpostcodes.Language("de").IsValid() || belgianpostcodes.Language("de").Code() != "" ||
		len(belgianpostcodes.Languages()) != 3 {
		t.Error("Language validation mismatch")
	}

	// JSON marshaling of Municipalities (single, bilingual, zero) and Postcode.
	var zero belgianpostcodes.Municipalities
	if zero.IsSingle() {
		t.Error("zero Municipalities should not be single")
	}
	if _, ok := zero.Single(); ok {
		t.Error("zero Municipalities.Single() should return false")
	}
	if _, ok := zero.Bilingual(); ok {
		t.Error("zero Municipalities.Bilingual() should return false")
	}
	zeroJSON, err := json.Marshal(zero)
	if err != nil || string(zeroJSON) != "null" {
		t.Errorf("zero Municipalities JSON = %s, %v", zeroJSON, err)
	}

	single, _, _ := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-VWV", "nl")
	singleJSON, err := json.Marshal(single)
	if err != nil || string(singleJSON) != `["Brugge"]` {
		t.Errorf("single JSON = %s, %v", singleJSON, err)
	}

	bilingual, _, _ := belgianpostcodes.MunicipalitiesByZipCode(1000, "", "")
	biJSON, err := json.Marshal(bilingual)
	if err != nil || string(biJSON) != `{"nl":["Brussel"],"fr":["Bruxelles"]}` {
		t.Errorf("bilingual JSON = %s, %v", biJSON, err)
	}

	pBru, _ := belgianpostcodes.Lookup(1000)
	if pBru.HasProvince() {
		t.Error("1000 should not have a province")
	}
	bruJSON, err := json.Marshal(pBru)
	if err != nil || strings.Contains(string(bruJSON), `"province"`) {
		t.Errorf("Brussels postcode JSON should omit province: %s (%v)", bruJSON, err)
	}

	pBrugge, _ := belgianpostcodes.Lookup(8000)
	if !pBrugge.HasProvince() || !slices.Equal(pBrugge.Bilingual().NL, []string{"Brugge"}) {
		t.Error("8000 province/bilingual mismatch")
	}
}

func TestStatbelAdministrativeMunicipalities(t *testing.T) {
	tests := []struct {
		zips   []int
		region string
		nl, fr []string
	}{
		{[]int{2070}, "BE-VOV", []string{"Beveren-Kruibeke-Zwijndrecht"}, []string{"Beveren-Kruibeke-Zwijndrecht"}},
		{[]int{2150}, "BE-VAN", []string{"Antwerpen"}, []string{"Anvers"}},
		{[]int{3980, 3945}, "BE-VLI", []string{"Tessenderlo-Ham"}, []string{"Tessenderlo-Ham"}},
		{[]int{3740, 3730}, "BE-VLI", []string{"Bilzen-Hoeselt"}, []string{"Bilzen-Hoeselt"}},
		{[]int{3700, 3840}, "BE-VLI", []string{"Tongeren-Borgloon"}, []string{"Tongeren-Borgloon"}},
		{[]int{9820, 9090}, "BE-VOV", []string{"Merelbeke-Melle"}, []string{"Merelbeke-Melle"}},
		{[]int{9810, 9840}, "BE-VOV", []string{"Nazareth-De Pinte"}, []string{"Nazareth-De Pinte"}},
		{[]int{1755, 1570, 1540}, "BE-VBR", []string{"Pajottegem"}, []string{"Pajottegem"}},
		{[]int{6687}, "BE-WLX", []string{"Bastenaken"}, []string{"Bastogne"}},
		{[]int{1040}, "BE-BRU", []string{"Brussel", "Etterbeek"}, []string{"Bruxelles", "Etterbeek"}},
		{[]int{1050}, "BE-BRU", []string{"Brussel", "Elsene"}, []string{"Bruxelles", "Ixelles"}},
		{[]int{1804}, "BE-VBR", []string{"Vilvoorde", "Zemst"}, []string{"Vilvorde", "Zemst"}},
		{[]int{1931}, "BE-VBR", []string{"Machelen"}, []string{"Machelen"}},
		{[]int{7010}, "BE-WHT", []string{"Bergen"}, []string{"Mons"}},
	}
	for _, tc := range tests {
		for _, zip := range tc.zips {
			got, ok := belgianpostcodes.Lookup(zip)
			if !ok || got.ISORegion.ISOCode() != tc.region || !slices.Equal(got.NL, tc.nl) || !slices.Equal(got.FR, tc.fr) {
				t.Errorf("Lookup(%d) = (%+v, %v), want %s with NL %q and FR %q", zip, got, ok, tc.region, tc.nl, tc.fr)
			}
		}
	}
	if _, found, err := belgianpostcodes.MunicipalitiesByZipCode(2070, "BE-VAN", ""); found || !errors.Is(err, belgianpostcodes.ErrZipcodeDoesNotBelongToRegion) {
		t.Errorf("2070 in BE-VAN = (found=%v, err=%v), want region mismatch", found, err)
	}
}
