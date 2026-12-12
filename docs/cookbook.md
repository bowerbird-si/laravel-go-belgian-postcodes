# Cookbook

End-to-end recipes for Belgian address forms, regional shipping rules, province pickers and reverse city-to-postcode lookups.

The snippets below use the root package `belgianpostcodes`. Inside a Laravel for Go application,
resolve `laravelbelgianpostcodes.From(ctx)` or call the matching helpers in
`laravelbelgianpostcodes`.

## Route shipping or tax logic by Belgian region

Goal: determine whether a customer postcode belongs to Flanders, Wallonia, or Brussels-Capital,
and handle unknown postcodes explicitly.

```go
func carrierZone(zip int) (string, bool) {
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
```

`RegionForPostcode` returns `("", false)` for postcodes outside the 1,146 entries in the dataset.

## Populate a localized province and Brussels picker

Goal: build a dropdown list of all 11 Belgian ISO 3166-2 subdivisions in the user's display
language (`en`, `nl`, or `fr`), preserving the order of PHP's `getRegions()`.

```go
regions := belgianpostcodes.Regions()
options := make([][2]string, len(regions))
for i, info := range regions {
	options[i] = [2]string{info.ISOCode, info.Name(belgianpostcodes.LanguageFr)}
}
// options[0] == {"BE-BRU", "Bruxelles"}
// options[5] == {"BE-WLG", "Liège"}
```

`Regions()` returns a fresh slice copy on every call so callers can sort or filter without
affecting other goroutines.

## Validate that a postcode matches a selected province

Goal: check user-submitted form fields (`zipCode` and `regionCode`) and distinguish an invalid
region code from a postcode that belongs to another province.

```go
func validateAddress(zip int, regionCode string) ([]string, error) {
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
```

Unlike PHP's `getMunicipalitiesByZipCode()` (which ignores an unrecognized region string and scans
all regions), calling `ParseISORegion` first rejects invalid ISO codes with
`ErrInvalidISO3166RegionCode` before checking the postcode.

## Reverse lookup: find postcodes for a city name

Goal: given a city name typed in Dutch or French, list all matching Belgian postcodes in ascending
order.

```go
brussels := belgianpostcodes.PostcodesByMunicipality("Bruxelles")
// len(brussels) == 1, brussels[0].ZipCode == 1000, brussels[0].HasProvince() == false

brugge := belgianpostcodes.PostcodesByMunicipality("  brugge ")
// len(brugge) == 1, brugge[0].ZipCode == 8000, brugge[0].Province == ProvinceWestFlanders
```

`PostcodesByMunicipality` trims Unicode whitespace, matches case-insensitively against a
precomputed index of both `nl` and `fr` municipality names in `O(log n)` time, and returns `nil`
for empty or unknown names.

## Collect every postcode in a region or province

Goal: build a sorted allowlist of all postcodes in a single province or across Flanders.

```go
westFlanders := belgianpostcodes.PostcodesInProvince(belgianpostcodes.ProvinceWestFlanders)
// len(westFlanders) == 104, westFlanders[0] == 8000

flanders := belgianpostcodes.PostcodesInRegion(belgianpostcodes.RegionFlanders)
// len(flanders) == 519, sorted strictly ascending
```
