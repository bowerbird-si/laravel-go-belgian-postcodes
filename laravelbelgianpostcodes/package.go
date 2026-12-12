package laravelbelgianpostcodes

import (
	"context"
	"errors"

	belgianpostcodes "github.com/bowerbird-si/laravel-go-belgian-postcodes"
	laravel "go.laravel.com"
)

// Package installs the Belgian postcode service into a Laravel for Go application.
//
// Its zero value is ready to use; [New] returns a Package value for readability. Neither PHP's
// optiosteam/belgian-region-zip nor this package requires environment variables or configuration
// keys.
type Package struct{}

// New returns a [Package] that registers [*BelgianPostcodes] in a Laravel for Go application.
func New() Package {
	return Package{}
}

// Register installs [*BelgianPostcodes] into app. Laravel may call Register more than once for
// one Package value, so Package holds no per-application state.
func (Package) Register(app *laravel.Registrar) error {
	if app == nil {
		return errors.New("laravelbelgianpostcodes: registrar is nil")
	}
	app.Services(&BelgianPostcodes{})
	return nil
}

// BelgianPostcodes is the application service for Belgian postcodes, municipalities, provinces
// and regions. Resolve it with [From] or use the package-level context helpers.
//
// PHP equivalent: Optios\BelgianRegionZip\BelgianRegionZipHelper.
type BelgianPostcodes struct{}

// Regions returns all 11 Belgian ISO 3166-2 postal subdivisions with en, nl, and fr names in
// upstream file order.
//
// PHP: BelgianRegionZipHelper::getRegions().
func (*BelgianPostcodes) Regions() []belgianpostcodes.RegionInfo {
	return belgianpostcodes.Regions()
}

// ZipCodesByRegionISOCode returns all postcodes belonging to a Belgian ISO 3166-2 subdivision
// (ASCII case-insensitive).
//
// PHP: BelgianRegionZipHelper::getZipCodesByRegionIsoCode($regionIsoCode).
func (*BelgianPostcodes) ZipCodesByRegionISOCode(regionISOCode string) ([]int, error) {
	return belgianpostcodes.ZipCodesByRegionISOCode(regionISOCode)
}

// MunicipalitiesByZipCode returns municipalities for a Belgian postcode, optionally filtered by
// ISO 3166-2 region and language.
//
// PHP: BelgianRegionZipHelper::getMunicipalitiesByZipCode($zipCode, $regionIsoCode, $languageCode).
func (*BelgianPostcodes) MunicipalitiesByZipCode(zipCode int, regionISOCode, languageCode string) (belgianpostcodes.Municipalities, bool, error) {
	return belgianpostcodes.MunicipalitiesByZipCode(zipCode, regionISOCode, languageCode)
}

// Lookup returns full metadata for a Belgian postcode, or (Postcode{}, false) if unknown.
func (*BelgianPostcodes) Lookup(zipCode int) (belgianpostcodes.Postcode, bool) {
	return belgianpostcodes.Lookup(zipCode)
}

// IsValidPostcode reports whether zipCode exists in the dataset.
func (*BelgianPostcodes) IsValidPostcode(zipCode int) bool {
	return belgianpostcodes.IsValidPostcode(zipCode)
}

// RegionForPostcode returns the constitutional [belgianpostcodes.Region] for zipCode, or ("",
// false) if unknown.
func (*BelgianPostcodes) RegionForPostcode(zipCode int) (belgianpostcodes.Region, bool) {
	return belgianpostcodes.RegionForPostcode(zipCode)
}

// ProvinceForPostcode returns the [belgianpostcodes.Province] for zipCode, or ("", false) for
// Brussels-Capital or unknown postcodes.
func (*BelgianPostcodes) ProvinceForPostcode(zipCode int) (belgianpostcodes.Province, bool) {
	return belgianpostcodes.ProvinceForPostcode(zipCode)
}

// ISORegionForPostcode returns the [belgianpostcodes.ISORegion] subdivision for zipCode, or ("",
// false) if unknown.
func (*BelgianPostcodes) ISORegionForPostcode(zipCode int) (belgianpostcodes.ISORegion, bool) {
	return belgianpostcodes.ISORegionForPostcode(zipCode)
}

// PostcodesInISORegion returns all postcodes in isoRegion in ascending numerical order.
func (*BelgianPostcodes) PostcodesInISORegion(isoRegion belgianpostcodes.ISORegion) []int {
	return belgianpostcodes.PostcodesInISORegion(isoRegion)
}

// PostcodesInProvince returns all postcodes in province in ascending numerical order.
func (*BelgianPostcodes) PostcodesInProvince(province belgianpostcodes.Province) []int {
	return belgianpostcodes.PostcodesInProvince(province)
}

// PostcodesInRegion returns all postcodes in region in ascending numerical order.
func (*BelgianPostcodes) PostcodesInRegion(region belgianpostcodes.Region) []int {
	return belgianpostcodes.PostcodesInRegion(region)
}

// PostcodesByMunicipality performs a case-insensitive reverse lookup by Dutch or French
// municipality name.
func (*BelgianPostcodes) PostcodesByMunicipality(name string) []belgianpostcodes.Postcode {
	return belgianpostcodes.PostcodesByMunicipality(name)
}

// AllPostcodes returns all 1,146 Belgian postcodes in ascending ZipCode order.
func (*BelgianPostcodes) AllPostcodes() []belgianpostcodes.Postcode {
	return belgianpostcodes.AllPostcodes()
}

// From returns the application's [*BelgianPostcodes] service. Like [laravel.ServicesOf], it
// panics when ctx does not carry a Laravel application or when [Package] was not installed.
func From(ctx context.Context) *BelgianPostcodes {
	return laravel.ServicesOf[*BelgianPostcodes](ctx)
}

// Regions returns all 11 Belgian ISO 3166-2 postal subdivisions through the application service.
//
// PHP: BelgianRegionZipHelper::getRegions().
func Regions(ctx context.Context) []belgianpostcodes.RegionInfo {
	return From(ctx).Regions()
}

// ZipCodesByRegionISOCode returns all postcodes in regionISOCode through the application service.
//
// PHP: BelgianRegionZipHelper::getZipCodesByRegionIsoCode($regionIsoCode).
func ZipCodesByRegionISOCode(ctx context.Context, regionISOCode string) ([]int, error) {
	return From(ctx).ZipCodesByRegionISOCode(regionISOCode)
}

// MunicipalitiesByZipCode returns municipalities for zipCode through the application service.
//
// PHP: BelgianRegionZipHelper::getMunicipalitiesByZipCode($zipCode, $regionIsoCode, $languageCode).
func MunicipalitiesByZipCode(ctx context.Context, zipCode int, regionISOCode, languageCode string) (belgianpostcodes.Municipalities, bool, error) {
	return From(ctx).MunicipalitiesByZipCode(zipCode, regionISOCode, languageCode)
}

// Lookup returns full metadata for zipCode through the application service.
func Lookup(ctx context.Context, zipCode int) (belgianpostcodes.Postcode, bool) {
	return From(ctx).Lookup(zipCode)
}

// IsValidPostcode reports whether zipCode exists in the dataset through the application service.
func IsValidPostcode(ctx context.Context, zipCode int) bool {
	return From(ctx).IsValidPostcode(zipCode)
}

// RegionForPostcode returns the constitutional [belgianpostcodes.Region] for zipCode through the
// application service.
func RegionForPostcode(ctx context.Context, zipCode int) (belgianpostcodes.Region, bool) {
	return From(ctx).RegionForPostcode(zipCode)
}

// ProvinceForPostcode returns the [belgianpostcodes.Province] for zipCode through the application
// service.
func ProvinceForPostcode(ctx context.Context, zipCode int) (belgianpostcodes.Province, bool) {
	return From(ctx).ProvinceForPostcode(zipCode)
}

// ISORegionForPostcode returns the [belgianpostcodes.ISORegion] for zipCode through the
// application service.
func ISORegionForPostcode(ctx context.Context, zipCode int) (belgianpostcodes.ISORegion, bool) {
	return From(ctx).ISORegionForPostcode(zipCode)
}

// PostcodesInISORegion returns all postcodes in isoRegion through the application service.
func PostcodesInISORegion(ctx context.Context, isoRegion belgianpostcodes.ISORegion) []int {
	return From(ctx).PostcodesInISORegion(isoRegion)
}

// PostcodesInProvince returns all postcodes in province through the application service.
func PostcodesInProvince(ctx context.Context, province belgianpostcodes.Province) []int {
	return From(ctx).PostcodesInProvince(province)
}

// PostcodesInRegion returns all postcodes in region through the application service.
func PostcodesInRegion(ctx context.Context, region belgianpostcodes.Region) []int {
	return From(ctx).PostcodesInRegion(region)
}

// PostcodesByMunicipality performs a reverse lookup by municipality name through the application
// service.
func PostcodesByMunicipality(ctx context.Context, name string) []belgianpostcodes.Postcode {
	return From(ctx).PostcodesByMunicipality(name)
}

// AllPostcodes returns all 1,146 Belgian postcodes through the application service.
func AllPostcodes(ctx context.Context) []belgianpostcodes.Postcode {
	return From(ctx).AllPostcodes()
}
