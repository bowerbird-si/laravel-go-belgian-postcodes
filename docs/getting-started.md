# Getting started

Install laravel-go-belgian-postcodes, look up Belgian postcodes, provinces and regions without a framework, and wire the package into Laravel for Go.

## Install

Add the module to a Go project (requires Go 1.27 or newer; the Laravel adapter targets
`go.laravel.com` v0.3.0):

```sh
go get github.com/bowerbird-si/laravel-go-belgian-postcodes
```

Importing the root package (`github.com/bowerbird-si/laravel-go-belgian-postcodes`) uses only the
Go standard library and does not import `go.laravel.com`.

## Look up postcodes without a framework

The binary includes the 1 January 2025 Statbel tables for 1,149 postcodes and 565
administrative municipalities. You can call the lookup functions directly.

```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/bowerbird-si/laravel-go-belgian-postcodes"
)

func main() {
	// All 11 ISO 3166-2:BE postal subdivisions (BE-BRU + 10 provinces).
	fmt.Println(len(belgianpostcodes.Regions()))

	// Postcodes in a subdivision (ASCII case-insensitive).
	brusselsZips, err := belgianpostcodes.ZipCodesByRegionISOCode("be-bru")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(brusselsZips), brusselsZips[0])

	// Municipalities by postcode, optionally checked against a region and language.
	brugge, ok, err := belgianpostcodes.MunicipalitiesByZipCode(8000, "BE-Vwv", "nl")
	if err != nil {
		log.Fatal(err)
	}
	if ok {
		if names, single := brugge.Single(); single {
			fmt.Println(strings.Join(names, ", "))
		}
	}

	// Typed bidirectional lookups.
	entry, _ := belgianpostcodes.Lookup(8000)
	fmt.Println(
		entry.Region.Name(belgianpostcodes.LanguageEn),
		entry.Province.Name(belgianpostcodes.LanguageNl),
		entry.ISORegion,
	)

	matches := belgianpostcodes.PostcodesByMunicipality("Bruxelles")
	fmt.Println(len(matches), matches[0].ZipCode)
}
```

## Use it in Laravel for Go

Add `laravelbelgianpostcodes.New()` to `laravel.Options.Packages` when building your application:

```go
package main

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

func main() {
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
}
```

The package has no environment variables or configuration keys.

## Next

- [Cookbook](cookbook.md): address validation, region routing, province pickers and reverse city search.
- [Migrating from PHP](migrating-from-php.md): exact mapping from `BelgianRegionZipHelper` and its exceptions.
- [Troubleshooting](troubleshooting.md): error sentinels, Brussels having no province, and administrative municipality names.
