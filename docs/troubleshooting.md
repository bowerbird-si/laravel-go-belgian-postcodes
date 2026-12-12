# Troubleshooting

Diagnose lookup errors, unexpected bilingual results, Brussels province checks and upstream 1.0.0 data quirks.

## `ErrInvalidISO3166RegionCode` on `"BE-VLG"` or `"BE-WAL"`

**Cause:** `ZipCodesByRegionISOCode` and `ParseISORegion` accept the 11 ISO 3166-2:BE postal
subdivisions from `optiosteam/belgian-region-zip` (`BE-BRU` and the 10 provinces), not the
regional umbrella codes `BE-VLG` (Flanders) or `BE-WAL` (Wallonia).

**Fix:** Parse a constitutional `Region` with `ParseRegion` and call `PostcodesInRegion`:

```go
flanders, err := belgianpostcodes.ParseRegion("BE-VLG")
if err != nil {
	return err
}
zips := belgianpostcodes.PostcodesInRegion(flanders) // 519 postcodes
```

## `ErrZipcodeDoesNotBelongToRegion` for a non-existent postcode

**Cause:** When `regionISOCode` is a valid Belgian subdivision (such as `"BE-BRU"`),
`MunicipalitiesByZipCode` checks membership in that subdivision before checking whether the
postcode exists anywhere in Belgium. Passing `9999` with `"BE-BRU"` therefore returns
`*ZipcodeDoesNotBelongToRegionError` instead of `(Municipalities{}, false, nil)`, matching PHP
1.0.0.

**Fix:** Call `IsValidPostcode(zip)` or `Lookup(zip)` first when you need to distinguish unknown
postcodes from region mismatches.

## `MunicipalitiesByZipCode` ignored an invalid region code

**Cause:** PHP's `BelgianRegionZipHelper::getMunicipalitiesByZipCode()` only checks membership
when `$regionIsoCode` exists in the region table; an unknown string such as `"INVALID"` falls
through to scanning every region. `MunicipalitiesByZipCode` matches PHP verbatim.

**Fix:** Parse the region into an `ISORegion` with `ParseISORegion` first, then compare it against
`Lookup(zip)`.

## `ProvinceForPostcode(1000)` returns `("", false)`

**Cause:** Brussels-Capital (`1000..1210`, `BE-BRU`) is one of Belgium's three constitutional
regions and is not part of any province.

**Fix:** Call `RegionForPostcode(1000)` (`RegionBrusselsCapital, true`) or
`ISORegionForPostcode(1000)` (`ISORegionBrussels, true`).

## Accented municipality names contain `Ã©` or extra spaces around hyphens

**Cause:** `v0.1.0` reproduces `optiosteam/belgian-region-zip` 1.0.0 (released August 2021)
verbatim. That upstream release contains 427 double-encoded UTF-8 municipality strings (such as
`PiÃ©trebais` and `CÃ©roux - Mousty`), 31 non-Brussels postcodes whose `nl` and `fr` lists differ
(including hyphen-spacing differences such as `Louvain - La - Neuve` vs `Louvain-La-Neuve`), and
predates the 1 January 2025 Belgian municipal mergers.

**Fix:** Do not hand-edit `data_gen.go`. Track the planned primary-source data refresh in
[issue #3](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/issues/3).

## Logging `InvalidISO3166RegionCodeError` with untrusted input

**Cause:** `InvalidISO3166RegionCodeError.Error()` includes the ASCII-uppercased caller input
verbatim to match PHP's `InvalidIso3166RegionCodeException` message. Untrusted input can contain
newlines or terminal escape sequences.

**Fix:** Format untrusted errors with `%q` or `strconv.Quote` when writing plain-text logs, or
log structured fields with `errors.As`.

## `laravelbelgianpostcodes.From(ctx)` panics

**Cause:** Calling `laravelbelgianpostcodes.From(ctx)` or any context helper with a context that
does not carry a Laravel application, or when `laravelbelgianpostcodes.New()` was not passed in
`laravel.Options.Packages`, panics in `laravel.ServicesOf`.

**Fix:** Pass the request or handler context from an application built with
`laravelbelgianpostcodes.New()`, or call the root `belgianpostcodes` package directly when no
application context is needed.
