package belgianpostcodes

import (
	"errors"
	"fmt"
)

// ErrInvalidISO3166RegionCode is matched with [errors.Is] when an input string is not a valid
// Belgian ISO 3166-2 code.
//
// PHP: Optios\BelgianRegionZip\Exception\InvalidIso3166RegionCodeException.
var ErrInvalidISO3166RegionCode = errors.New("belgianpostcodes: invalid ISO 3166-2 region code for Belgium")

// ErrZipcodeDoesNotBelongToRegion is matched with [errors.Is] when a postcode does not belong to
// the requested Belgian ISO 3166-2 subdivision.
//
// PHP: Optios\BelgianRegionZip\Exception\ZipcodeDoesNotBelongToRegionException.
var ErrZipcodeDoesNotBelongToRegion = errors.New("belgianpostcodes: zip code does not belong to region")

// InvalidISO3166RegionCodeError reports that the supplied string is not a recognized Belgian
// ISO 3166-2 code.
//
// PHP: Optios\BelgianRegionZip\Exception\InvalidIso3166RegionCodeException.
//
// Code holds the ASCII-uppercased input, matching PHP's strtoupper(). Because Error() includes
// the raw uppercased input verbatim for PHP message parity, applications logging Error() as plain
// text should escape control characters (for example with %q or strconv.Quote).
type InvalidISO3166RegionCodeError struct {
	// Code is the ASCII-uppercased caller input that was not recognized.
	Code string
}

// Error returns the PHP exception message verbatim.
func (e *InvalidISO3166RegionCodeError) Error() string {
	return e.Code + " is not a valid 3166 iso code for Belgium"
}

// Unwrap returns [ErrInvalidISO3166RegionCode] for [errors.Is].
func (e *InvalidISO3166RegionCodeError) Unwrap() error {
	return ErrInvalidISO3166RegionCode
}

// ZipcodeDoesNotBelongToRegionError reports that a postcode does not belong to the requested
// Belgian ISO 3166-2 postal subdivision.
//
// PHP: Optios\BelgianRegionZip\Exception\ZipcodeDoesNotBelongToRegionException.
type ZipcodeDoesNotBelongToRegionError struct {
	// ZipCode is the postcode that was looked up.
	ZipCode int
	// RegionISOCode is the canonical ASCII-uppercased ISO 3166-2 region code that lacks ZipCode.
	RegionISOCode string
}

// Error returns the PHP exception message verbatim.
func (e *ZipcodeDoesNotBelongToRegionError) Error() string {
	return fmt.Sprintf("Zip code %d does not belong to region %s", e.ZipCode, e.RegionISOCode)
}

// Unwrap returns [ErrZipcodeDoesNotBelongToRegion] for [errors.Is].
func (e *ZipcodeDoesNotBelongToRegionError) Unwrap() error {
	return ErrZipcodeDoesNotBelongToRegion
}
