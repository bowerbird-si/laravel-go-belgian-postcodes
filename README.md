# laravel-go-belgian-postcodes

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-belgian-postcodes/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-belgian-postcodes) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-belgian-postcodes/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%201%2C196%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND CC-BY-4.0](https://img.shields.io/badge/licence-MIT%20AND%20CC--BY--4.0-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`optiosteam/belgian-region-zip`](https://github.com/optiosteam/belgian-region-zip): Belgian postcodes, municipalities, provinces and regions, for Laravel for Go and for programs without a framework.

Look up 1,149 Belgian postcodes and Dutch and French names for 565 administrative municipalities.
The embedded tables cover the 11 ISO 3166-2:BE postal subdivisions and three constitutional
regions (Flanders, Wallonia and Brussels-Capital). Source: Statbel, CC BY 4.0, valid from
1 January 2025.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-belgian-postcodes
```

```go
package belgianpostcodes_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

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
	// 8000 (nl): Brugge
	// 1000 -> region=Brussels-Capital (BE-BRU) nl=[Brussel] fr=[Bruxelles]
	// Bruxelles -> 1000
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it.

In a Laravel for Go application, register `laravelbelgianpostcodes.New()` and resolve the service
with `laravelbelgianpostcodes.From(ctx)` or call the context helpers:

```go
package laravelbelgianpostcodes_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	belgianpostcodes "github.com/bowerbird-si/laravel-go-belgian-postcodes"
	"github.com/bowerbird-si/laravel-go-belgian-postcodes/laravelbelgianpostcodes"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

func Example() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			laravelbelgianpostcodes.New(),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = app.Close() }()

	ctx := app.Context(context.Background())

	svc := laravelbelgianpostcodes.From(ctx)
	region, _ := svc.RegionForPostcode(8000)
	fmt.Println(region.Name(belgianpostcodes.LanguageEn))

	m, ok, err := laravelbelgianpostcodes.MunicipalitiesByZipCode(ctx, 8000, "BE-Vwv", "nl")
	if err != nil {
		log.Fatal(err)
	}
	if ok {
		if names, single := m.Single(); single {
			fmt.Println(strings.Join(names, ", "))
		}
	}
	// Output:
	// Flanders
	// Brugge
}
```

The same code is in [`laravelbelgianpostcodes/example_test.go`](laravelbelgianpostcodes/example_test.go).
See the [guide](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/blob/main/docs/index.md)
for recipes, migration notes and troubleshooting.

## PHP parity

<!-- kit:parity -->
Follows [optiosteam/belgian-region-zip](https://github.com/optiosteam/belgian-region-zip) 1.0.0 (commit `13b21328e5a9`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 13 | 8 | 5 | 0 | 1,196 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Postcode and municipality results use Statbel's 2025 postcode-to-REFNIS table.
Postcode 2070 belongs to East Flanders (`BE-VOV`). Postcodes 1804, 1931 and 7010 are included.
Municipality lookups return administrative names, with 1,152 postcode-to-municipality
mappings per language. When a postcode maps to more than one municipality, Dutch and French
entries align in REFNIS order.

`MunicipalitiesByZipCode()` returns `(Municipalities, bool, error)`. Use `Single()` for `"nl"`
or `"fr"` and `Bilingual()` for the fallback result. Pass `""` for a PHP `null` region or language.
The PHP fixtures cover region names and order, case handling, fallbacks and error contracts.
The Go tables compile into the binary, and each returned slice is a fresh copy.

In addition to PHP's three helper methods, the package provides typed `Region`, `Province` and
`ISORegion` types and bidirectional lookups (`Lookup`, `PostcodesInRegion`, `PostcodesInProvince`,
`PostcodesByMunicipality`).

[Migrating from PHP](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/blob/main/docs/migrating-from-php.md)
maps every PHP method and exception.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-belgian-postcodes
```

Importing `github.com/bowerbird-si/laravel-go-belgian-postcodes` needs no framework and has zero
third-party dependencies.

In a Laravel for Go application, pass `laravelbelgianpostcodes.New()` in
`laravel.Options.Packages`. The package has no configuration keys or environment variables.

See [Getting started](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/blob/main/docs/getting-started.md)
and the [Cookbook](https://github.com/bowerbird-si/laravel-go-belgian-postcodes/blob/main/docs/cookbook.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-belgian-postcodes` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

The core `belgianpostcodes` package builds and passes its tests on `GOARCH=386`.
The `laravelbelgianpostcodes` adapter requires a 64-bit target because
`go.laravel.com@v0.3.0/pagination` uses a `maxPage` constant that overflows a 32-bit `int`.

<!-- kit:counts -->
42 tests · 1,196 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-belgian-postcodes`](https://github.com/bowerbird-si/laravel-rust-belgian-postcodes): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked.
Run `scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If
you aren't sure, open an issue first.

## Credits

Source: Statbel. The [postcode-to-REFNIS conversion table](https://statbel.fgov.be/sites/default/files/Over_Statbel_FR/Nomenclaturen/Conversion%20Postal%20code_Refnis%20code_va01012025.xlsx)
is valid from 1 January 2025 and licensed under [CC BY 4.0](https://statbel.fgov.be/en/cc-40).
[`optiosteam/belgian-region-zip`](https://github.com/optiosteam/belgian-region-zip) 1.0.0 (MIT)
supplies the API contract and names of the 11 ISO subdivisions. See [NOTICE](NOTICE) and
[the provenance record](data/PROVENANCE.json).

## Status and licence

Maintenance status: active. For version 0.2.0 changes and steps for existing applications, see
[Migration from 0.1](CHANGELOG.md#migration-from-01).

<!-- kit:licence -->
Licence: `MIT AND CC-BY-4.0`. The [MIT licence](LICENSE) covers the code. See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for bundled data.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
