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

Postcode and municipality lookups use the Statbel postcode-to-REFNIS conversion table valid from
1 January 2025 (CC BY 4.0). It covers 1,149 postcodes and 565 administrative municipalities.
For example, postcode 2070 returns Beveren-Kruibeke-Zwijndrecht in East Flanders (`BE-VOV`).

- Use `Single()` on the `Municipalities` result for `"nl"` or `"fr"`, and `Bilingual()` for
  `""` or unrecognized languages. `Municipalities.MarshalJSON()` matches the PHP result shapes.
- Pass `""` for a PHP `null` region or language argument.
- The data tables ship with the binary. Calls return fresh copies of slices.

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
	fmt.Println(nl) // [Brugge]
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

- **Invalid region in `MunicipalitiesByZipCode()`:** An unrecognized region code falls back to
  a lookup across all regions. To reject invalid ISO codes, call `ParseISORegion` first (see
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
