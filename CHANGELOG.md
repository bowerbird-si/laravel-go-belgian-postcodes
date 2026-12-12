# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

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
