package belgianpostcodes_test

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

// Back every non-trivial snippet in docs/getting-started.md, docs/cookbook.md,
// docs/migrating-from-php.md, docs/troubleshooting.md, and docs/home.toml.

func Example_gettingStarted() {
	fmt.Println(len(belgianpostcodes.Regions()))

	brusselsZips, err := belgianpostcodes.ZipCodesByRegionISOCode("be-bru")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(brusselsZips), brusselsZips[0])

	brugge, ok, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-Vwv", "nl")
	if err != nil {
		panic(err)
	}
	if ok {
		if names, single := brugge.Single(); single {
			fmt.Println(strings.Join(names, ", "))
		}
	}

	entry, _ := belgianpostcodes.Lookup(8000)
	fmt.Println(
		entry.Region.Name(belgianpostcodes.LanguageEn),
		entry.Province.Name(belgianpostcodes.LanguageNl),
		entry.ISORegion,
	)

	matches := belgianpostcodes.PostcodesByMunicipality("Bruxelles")
	fmt.Println(len(matches), matches[0].ZipCode)
	// Output:
	// 11
	// 22 1000
	// Brugge, Koolkerke
	// Flanders West-Vlaanderen BE-VWV
	// 1 1000
}

func Example_cookbookCarrierZone() {
	carrierZone := func(zip int) (string, bool) {
		region, ok := belgianpostcodes.RegionForPostcode(zip)
		if !ok {
			return "", false
		}
		switch region {
		case belgianpostcodes.RegionBrusselsCapital:
			return "brussels-metro", true
		case belgianpostcodes.RegionFlanders:
			return "flanders", true
		case belgianpostcodes.RegionWallonia:
			return "wallonia", true
		default:
			return "", false
		}
	}

	for _, zip := range []int{1000, 8000, 4000, 9999} {
		zone, ok := carrierZone(zip)
		fmt.Println(zip, zone, ok)
	}
	// Output:
	// 1000 brussels-metro true
	// 8000 flanders true
	// 4000 wallonia true
	// 9999  false
}

func Example_cookbookProvincePicker() {
	regions := belgianpostcodes.Regions()
	options := make([][2]string, len(regions))
	for i, info := range regions {
		options[i] = [2]string{info.ISOCode, info.Name(belgianpostcodes.LanguageFr)}
	}
	fmt.Println(len(options), options[0], options[5])
	// Output:
	// 11 [BE-BRU Bruxelles] [BE-WLG Liège]
}

func Example_cookbookValidateAddress() {
	validateAddress := func(zip int, regionCode string) ([]string, error) {
		expected, err := belgianpostcodes.ParseISORegion(regionCode)
		if err != nil {
			return nil, err
		}
		entry, ok := belgianpostcodes.Lookup(zip)
		if !ok || entry.ISORegion != expected {
			return nil, &belgianpostcodes.ZipcodeDoesNotBelongToRegionError{
				ZipCode:       zip,
				RegionISOCode: expected.ISOCode(),
			}
		}
		return entry.NL, nil
	}

	names, err := validateAddress(8000, "be-vwv")
	fmt.Println(names, err)
	_, errMismatch := validateAddress(8000, "BE-BRU")
	fmt.Println(errors.Is(errMismatch, belgianpostcodes.ErrZipcodeDoesNotBelongToRegion))
	_, errInvalid := validateAddress(8000, "INVALID")
	fmt.Println(errors.Is(errInvalid, belgianpostcodes.ErrInvalidISO3166RegionCode))
	// Output:
	// [Brugge Koolkerke] <nil>
	// true
	// true
}

func Example_cookbookReverseLookupAndAllowlist() {
	brussels := belgianpostcodes.PostcodesByMunicipality("Bruxelles")
	fmt.Println(len(brussels), brussels[0].ZipCode, brussels[0].HasProvince())

	brugge := belgianpostcodes.PostcodesByMunicipality("  brugge ")
	fmt.Println(len(brugge), brugge[0].ZipCode, brugge[0].Province)

	westFlanders := belgianpostcodes.PostcodesInProvince(belgianpostcodes.ProvinceWestFlanders)
	flanders := belgianpostcodes.PostcodesInRegion(belgianpostcodes.RegionFlanders)
	fmt.Println(len(westFlanders), westFlanders[0], len(flanders))
	// Output:
	// 1 1000 false
	// 1 8000 BE-VWV
	// 104 8000 519
}

func Example_migratingFromPhpAndTroubleshooting() {
	migrate := func() error {
		zips, err := belgianpostcodes.ZipCodesByRegionISOCode("be-bru")
		if err != nil {
			return err
		}
		fmt.Println(len(zips))

		names, ok, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-Vwv", "nl")
		if err != nil {
			return err
		}
		if ok {
			nl, _ := names.Single()
			fmt.Println(nl)
		}

		both, ok, err := belgianpostcodes.MunicipalitiesByZipCode(1000, "", "")
		if err != nil {
			return err
		}
		if ok {
			pair, _ := both.Bilingual()
			fmt.Println(pair.NL, pair.FR)
		}
		return nil
	}
	if err := migrate(); err != nil {
		panic(err)
	}

	flanders, err := belgianpostcodes.ParseRegion("BE-VLG")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(belgianpostcodes.PostcodesInRegion(flanders)))
	// Output:
	// 22
	// [Brugge Koolkerke]
	// [Brussel] [Bruxelles]
	// 519
}

func Example_homeTomlSnippets() {
	m, ok, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-Vwv", "nl")
	if err == nil && ok {
		names, _ := m.Single()
		fmt.Println(names)
	}
	entry, ok := belgianpostcodes.Lookup(8000)
	fmt.Println(ok, entry.Region, entry.Province)
	matches := belgianpostcodes.PostcodesByMunicipality("Bruxelles")
	fmt.Println(matches[0].ZipCode)
	// Output:
	// [Brugge Koolkerke]
	// true BE-VLG BE-VWV
	// 1000
}
