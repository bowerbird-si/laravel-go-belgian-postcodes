# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-belgian-postcodes v0.3.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-belgian-postcodes@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-belgian-postcodes v0.4.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-belgian-postcodes v0.2.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-belgian-postcodes@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-belgian-postcodes v0.3.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-14

### Changed

- **Breaking:** Postcode lookups, province lists and reverse municipality searches now use Statbel's
  postcode-to-REFNIS conversion table valid from 1 January 2025. It covers 1,149 postcodes and
  565 administrative municipalities, adds postcodes 1804, 1931 and 7010, and assigns 2070 to
  East Flanders (`BE-VOV`).
- **Breaking:** The package licence is now `MIT AND CC-BY-4.0`. Statbel data is distributed under
  CC BY 4.0. See [NOTICE](NOTICE) for attribution and licence details.
- **Breaking:** To regenerate the data, supply the pinned Statbel workbook via `-statbel` or
  `BELGIAN_POSTCODES_STATBEL`. `Provenance()` now records Statbel under `source` and the upstream
  ISO subdivision names under `region_names_source`.
- Updated the package kit to v0.3.21.

### Migration from 0.1

```sh
go get github.com/bowerbird-si/laravel-go-belgian-postcodes@v0.2.0
```

Update stored province filters, locality labels and reverse-lookup keys. The Go call signatures
stay the same.

| Call or metadata | 0.1 | 0.2 |
| --- | --- | --- |
| `ISORegionForPostcode(2070)` | `BE-VAN` | `BE-VOV` |
| `MunicipalitiesByZipCode(2070, "BE-VAN", "nl")` | `["Burcht", "Zwijndrecht"]` | `ErrZipcodeDoesNotBelongToRegion` |
| `MunicipalitiesByZipCode(2070, "BE-VOV", "nl")` | `ErrZipcodeDoesNotBelongToRegion` | `["Beveren-Kruibeke-Zwijndrecht"]` |
| `PostcodesByMunicipality("Koolkerke")` | Includes 8000 | Use `PostcodesByMunicipality("Brugge")` for the administrative municipality |
| Package licence | `MIT` | `MIT AND CC-BY-4.0` |

## [0.1.1] - 2026-12-12

### Fixed

- Read generator inputs from local Git objects in a full clone and verify the upstream MIT
  licence against its reviewed SHA-256 digest.
- Confine generator output pathname resolution to the module root with `os.Root`, reject symlinked
  parents and targets, and replace generated files via same-directory temporary file and rename
  (atomic on Unix; as with `os.Root`, an already-open parent directory moved outside the module
  after verification cannot be prevented from userspace).

### Changed

- Explain request-boundary byte limits for municipality names and ISO codes, and the Laravel
  for Go v0.3.0 adapter's 64-bit requirement.

## [0.1.0] - 2026-12-12

Requires Go 1.27 or newer; the `laravelbelgianpostcodes` adapter targets `go.laravel.com` v0.3.0, while the root `belgianpostcodes` package uses only the Go standard library.

### Added

- Framework-free root package (`belgianpostcodes`) with static Go tables generated from `optiosteam/belgian-region-zip` 1.0.0 (`internal/gen`), covering all 11 ISO 3166-2:BE postal subdivisions, 1,146 Belgian postcodes, and 2,721 Dutch and 2,721 French municipality entries, with SHA-256 provenance (`data/PROVENANCE.json`).
- Typed `Region` (`RegionBrusselsCapital`, `RegionFlanders`, `RegionWallonia`), `Province`, `ISORegion`, `Language`, `Municipalities`, `BilingualMunicipalities`, `Postcode`, `RegionInfo`, sentinel errors (`ErrInvalidISO3166RegionCode`, `ErrZipcodeDoesNotBelongToRegion`), and typed error structs matching PHP's exception messages verbatim.
- Full PHP 1.0.0 parity entry points (`Regions`, `ZipCodesByRegionISOCode`, `MunicipalitiesByZipCode`) verified against 1,196 shared PHP conformance fixtures, plus bidirectional lookups (`Lookup`, `IsValidPostcode`, `RegionForPostcode`, `ProvinceForPostcode`, `ISORegionForPostcode`, `PostcodesInISORegion`, `PostcodesInProvince`, `PostcodesInRegion`, `PostcodesByMunicipality`, `AllPostcodes`, `Provenance`).
- Laravel for Go v0.3.0 adapter (`laravelbelgianpostcodes`) with `Package`, `New()`, `BelgianPostcodes`, `From(ctx)`, and context helpers mirroring the root package.
- User documentation (`docs/`), `docs/home.toml`, README, and runnable `Example*` tests.
