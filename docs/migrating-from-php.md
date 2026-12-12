# Migrating from PHP

Map every optiosteam/belgian-region-zip method, return shape and exception to its Go equivalent, and avoid common migration traps.

## Call mapping

| PHP (`BelgianRegionZipHelper`) | Go core (`belgianpostcodes`) | Go Laravel adapter (`laravelbelgianpostcodes`) |
| --- | --- | --- |
| `getRegions()` | `Regions()` | `Regions(ctx)` |
| `getZipCodesByRegionIsoCode($code)` | `ZipCodesByRegionISOCode(code)` | `ZipCodesByRegionISOCode(ctx, code)` |
| `getMunicipalitiesByZipCode($zip)` | `MunicipalitiesByZipCode(zip, "", "")` | `MunicipalitiesByZipCode(ctx, zip, "", "")` |
| `getMunicipalitiesByZipCode($zip, $reg, 'nl')` | `MunicipalitiesByZipCode(zip, reg, "nl")` | `MunicipalitiesByZipCode(ctx, zip, reg, "nl")` |
| `getMunicipalitiesByZipCode($zip, $reg, 'fr')` | `MunicipalitiesByZipCode(zip, reg, "fr")` | `MunicipalitiesByZipCode(ctx, zip, reg, "fr")` |
| `InvalidIso3166RegionCodeException` | `ErrInvalidISO3166RegionCode` / `*InvalidISO3166RegionCodeError` | same |
| `ZipcodeDoesNotBelongToRegionException` | `ErrZipcodeDoesNotBelongToRegion` / `*ZipcodeDoesNotBelongToRegionError` | same |

Error `Error()` strings match PHP's exception messages verbatim, including ASCII-uppercasing of
the region code (`"BE-XXX is not a valid 3166 iso code for Belgium"` and
`"Zip code 8000 does not belong to region BE-BRU"`). Match errors with `errors.Is` against the
sentinels or inspect fields with `errors.As`.

## Differences from PHP

Every ability of `optiosteam/belgian-region-zip` 1.0.0 is covered (`level = "full"`, 13/13 covered,
0 diverged in [`parity.toml`](../parity.toml)). Three Go idioms shape the API without changing
observable behaviour:

- **Typed `Municipalities` return value:** PHP's `getMunicipalitiesByZipCode()` returns `string[]`,
  `['nl' => string[], 'fr' => string[]]`, or `null`. Go returns `(Municipalities, bool, error)`:
  use `Single()` for `"nl"`/`"fr"` and `Bilingual()` for `""` or unrecognized languages.
  `Municipalities.MarshalJSON()` produces the same JSON shapes as PHP.
- **Empty string for `null` optional arguments:** `""` behaves identically to PHP `null` for both
  `$regionIsoCode` and `$languageCode`, so callers pass plain strings instead of `*string`.
- **Compiled static Go tables:** PHP decodes JSON files from `src/Data/` on every call. Go compiles
  generated static tables (`data_gen.go` built by `internal/gen`) into the binary and returns fresh
  copies of slices so callers cannot mutate shared state.

Go also adds typed bidirectional lookups (`Region`, `Province`, `ISORegion`, `Lookup`,
`PostcodesInRegion`, `PostcodesInProvince`, `PostcodesByMunicipality`).

## Before and after

```php
use Optios\BelgianRegionZip\BelgianRegionZipHelper;

$zips = BelgianRegionZipHelper::getZipCodesByRegionIsoCode('be-bru');
$names = BelgianRegionZipHelper::getMunicipalitiesByZipCode(8000, 'BE-Vwv', 'nl');
$both = BelgianRegionZipHelper::getMunicipalitiesByZipCode(1000);
```

```go
zips, err := belgianpostcodes.ZipCodesByRegionISOCode("be-bru")
if err != nil {
	return err
}
fmt.Println(len(zips)) // 22

names, ok, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-Vwv", "nl")
if err != nil {
	return err
}
if ok {
	nl, _ := names.Single()
	fmt.Println(nl) // [Brugge Koolkerke]
}

both, ok, err := belgianpostcodes.MunicipalitiesByZipCode(1000, "", "")
if err != nil {
	return err
}
if ok {
	pair, _ := both.Bilingual()
	fmt.Println(pair.NL, pair.FR) // [Brussel] [Bruxelles]
}
```

## Migration traps

- **Invalid region in `getMunicipalitiesByZipCode()`:** PHP does *not* throw
  `InvalidIso3166RegionCodeException` when `$regionIsoCode` is unrecognized in
  `getMunicipalitiesByZipCode()`; it ignores the region and scans all regions.
  `MunicipalitiesByZipCode` preserves that behaviour for parity. To reject invalid ISO codes, call
  `ParseISORegion` first (see
  [Cookbook](cookbook.md#validate-that-a-postcode-matches-a-selected-province)).
- **Region-level codes (`BE-VLG`, `BE-WAL`):** PHP's `getZipCodesByRegionIsoCode()` only accepts
  the 11 subdivision codes in `belgian_region_iso3166.json` (`BE-BRU` and the 10 provinces).
  Passing `"BE-VLG"` returns `ErrInvalidISO3166RegionCode`. Use
  `PostcodesInRegion(RegionFlanders)` for constitutional regions.
- **Unrecognized language codes:** Passing `"en"`, `"de"`, or `""` to `MunicipalitiesByZipCode`
  returns a bilingual result (both `nl` and `fr`), matching PHP's `switch` default.
- **Logging invalid-region errors:** `InvalidISO3166RegionCodeError.Error()` echoes the
  ASCII-uppercased caller input verbatim for PHP exception parity. Escape control characters (for
  example with `%q`) when logging it as plain text.
