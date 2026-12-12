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

// Register laravelbelgianpostcodes in a Laravel for Go application and resolve lookups from ctx.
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

	// Resolve the service or call the package-level helpers directly.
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
	// Brugge, Koolkerke
}
