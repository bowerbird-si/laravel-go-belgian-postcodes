package belgianpostcodes_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	// PHP: BelgianRegionZipHelper::getRegions()
	fmt.Printf("%d Belgian ISO 3166-2 subdivisions\n", len(belgianpostcodes.Regions()))

	// PHP: BelgianRegionZipHelper::getZipCodesByRegionIsoCode('BE-BRU')
	brusselsZips, err := belgianpostcodes.ZipCodesByRegionISOCode("BE-BRU")
	if err != nil {
		panic(err)
	}
	fmt.Printf("BE-BRU has %d postcodes (first: %d)\n", len(brusselsZips), brusselsZips[0])

	// PHP: BelgianRegionZipHelper::getMunicipalitiesByZipCode(8000, 'BE-Vwv', 'nl')
	m, ok, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-Vwv", "nl")
	if err != nil {
		panic(err)
	}
	if ok {
		if names, single := m.Single(); single {
			fmt.Printf("8000 (nl): %s\n", strings.Join(names, ", "))
		}
	}

	// Typed bidirectional lookups: postcode -> region/province, and city -> postcodes.
	if entry, found := belgianpostcodes.Lookup(1000); found {
		fmt.Printf("1000 -> region=%s (%s) nl=%v fr=%v\n",
			entry.Region.Name(belgianpostcodes.LanguageEn),
			entry.ISORegion,
			entry.NL,
			entry.FR)
	}

	matches := belgianpostcodes.PostcodesByMunicipality("Bruxelles")
	fmt.Printf("Bruxelles -> %d\n", matches[0].ZipCode)
	// Output:
	// 11 Belgian ISO 3166-2 subdivisions
	// BE-BRU has 22 postcodes (first: 1000)
	// 8000 (nl): Brugge, Koolkerke
	// 1000 -> region=Brussels-Capital (BE-BRU) nl=[Brussel] fr=[Bruxelles]
	// Bruxelles -> 1000
}

func ExampleRegions() {
	all := belgianpostcodes.Regions()
	fmt.Println(len(all), all[0].ISOCode, all[0].Nl, all[0].Fr)
	// Output:
	// 11 BE-BRU Brussel Bruxelles
}

func ExampleZipCodesByRegionISOCode() {
	zips, err := belgianpostcodes.ZipCodesByRegionISOCode("be-bru")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(zips), zips[0], zips[len(zips)-1])
	// Output:
	// 22 1000 1210
}

func ExampleMunicipalitiesByZipCode() {
	both, ok, err := belgianpostcodes.MunicipalitiesByZipCode(1000, "", "")
	if err != nil {
		panic(err)
	}
	if ok {
		if bi, isBi := both.Bilingual(); isBi {
			fmt.Println(bi.NL[0], bi.FR[0])
		}
	}
	// Output:
	// Brussel Bruxelles
}

func ExampleLookup() {
	entry, ok := belgianpostcodes.Lookup(2000)
	fmt.Println(ok, entry.Region.Name(belgianpostcodes.LanguageEn), entry.Province.Name(belgianpostcodes.LanguageNl), entry.NL[0])
	// Output:
	// true Flanders Antwerpen Antwerpen
}

func ExamplePostcodesByMunicipality() {
	matches := belgianpostcodes.PostcodesByMunicipality("Gent")
	fmt.Println(matches[0].ZipCode, matches[0].Province.ISOCode())
	// Output:
	// 9000 BE-VOV
}
