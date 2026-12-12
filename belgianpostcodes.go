package belgianpostcodes

import (
	_ "embed"
	"slices"
	"strings"
)

//go:embed data/PROVENANCE.json
var provenanceJSON string

// Provenance returns data/PROVENANCE.json: the pinned optiosteam/belgian-region-zip version and
// commit, SHA-256 hashes of every upstream JSON file and of data_gen.go, and dataset counts.
func Provenance() string {
	return provenanceJSON
}

// Regions returns all 11 Belgian ISO 3166-2 postal subdivisions with en, nl, and fr names in
// upstream file order. The returned slice is a fresh copy.
//
// PHP: BelgianRegionZipHelper::getRegions().
func Regions() []RegionInfo {
	out := make([]RegionInfo, len(regionsData))
	copy(out, regionsData[:])
	return out
}

// ZipCodesByRegionISOCode returns all postcodes belonging to a Belgian ISO 3166-2 postal
// subdivision in ascending numerical order.
//
// regionISOCode is matched ASCII case-insensitively (matching PHP's strtoupper()). Unknown or
// empty codes return [*InvalidISO3166RegionCodeError] (matching [ErrInvalidISO3166RegionCode])
// with the ASCII-uppercased input. See [ParseISORegion] for handling untrusted codes.
// The returned slice is a fresh copy.
//
// PHP: BelgianRegionZipHelper::getZipCodesByRegionIsoCode($regionIsoCode).
func ZipCodesByRegionISOCode(regionISOCode string) ([]int, error) {
	iso, err := ParseISORegion(regionISOCode)
	if err != nil {
		return nil, err
	}
	return iso.ZipCodes(), nil
}

// MunicipalitiesByZipCode returns the municipalities for a Belgian postcode, optionally filtered
// by ISO 3166-2 region and language.
//
// PHP: BelgianRegionZipHelper::getMunicipalitiesByZipCode($zipCode, $regionIsoCode, $languageCode).
//
// Behaviour matches optiosteam/belgian-region-zip 1.0.0 verbatim:
//   - languageCode is matched ASCII case-insensitively: "nl" returns a single-language
//     [Municipalities] with Dutch names, "fr" returns a single-language [Municipalities] with
//     French names, and "" or any other string returns a bilingual [Municipalities] with both.
//   - If regionISOCode is one of the 11 Belgian ISO 3166-2 postal subdivisions (matched ASCII
//     case-insensitively) and zipCode does not belong to that subdivision, this returns
//     [*ZipcodeDoesNotBelongToRegionError] (matching [ErrZipcodeDoesNotBelongToRegion]), even when
//     zipCode does not exist in Belgium at all.
//   - If regionISOCode is "" or is not a recognized Belgian ISO 3166-2 code, all subdivisions are
//     searched and (Municipalities{}, false, nil) is returned when zipCode is unknown.
func MunicipalitiesByZipCode(zipCode int, regionISOCode, languageCode string) (Municipalities, bool, error) {
	if iso, ok := parseISORegionBorrowed(regionISOCode); ok {
		rec, found := lookupRecord(zipCode)
		if !found || rec.isoRegion != iso {
			return Municipalities{}, false, &ZipcodeDoesNotBelongToRegionError{
				ZipCode:       zipCode,
				RegionISOCode: iso.ISOCode(),
			}
		}
		return selectLanguage(rec, languageCode), true, nil
	}

	rec, found := lookupRecord(zipCode)
	if !found {
		return Municipalities{}, false, nil
	}
	return selectLanguage(rec, languageCode), true, nil
}

func selectLanguage(rec postcodeRecord, languageCode string) Municipalities {
	if len(languageCode) == 2 {
		if asciiEqualFold(languageCode, "nl") {
			return Municipalities{
				single:    slices.Clone(rec.nl),
				isSingle:  true,
				populated: true,
			}
		}
		if asciiEqualFold(languageCode, "fr") {
			return Municipalities{
				single:    slices.Clone(rec.fr),
				isSingle:  true,
				populated: true,
			}
		}
	}
	return Municipalities{
		bilingual: BilingualMunicipalities{
			NL: slices.Clone(rec.nl),
			FR: slices.Clone(rec.fr),
		},
		populated: true,
	}
}

func lookupRecord(zipCode int) (postcodeRecord, bool) {
	if zipCode < postcodesData[0].zipCode || zipCode > postcodesData[len(postcodesData)-1].zipCode {
		return postcodeRecord{}, false
	}
	idx, found := slices.BinarySearchFunc(postcodesData[:], zipCode, func(rec postcodeRecord, target int) int {
		return rec.zipCode - target
	})
	if !found {
		return postcodeRecord{}, false
	}
	return postcodesData[idx], true
}

// Lookup returns full metadata for a Belgian postcode in O(log n) time, or (Postcode{}, false) if
// zipCode is not one of the 1,146 postcodes in upstream 1.0.0.
func Lookup(zipCode int) (Postcode, bool) {
	rec, found := lookupRecord(zipCode)
	if !found {
		return Postcode{}, false
	}
	return rec.toPostcode(), true
}

// IsValidPostcode reports whether zipCode exists in the Belgian postcode dataset.
func IsValidPostcode(zipCode int) bool {
	_, found := lookupRecord(zipCode)
	return found
}

// RegionForPostcode returns the constitutional [Region] (Brussels-Capital, Flanders, or Wallonia)
// for zipCode, or ("", false) if zipCode is unknown.
func RegionForPostcode(zipCode int) (Region, bool) {
	rec, found := lookupRecord(zipCode)
	if !found {
		return "", false
	}
	return rec.region, true
}

// ProvinceForPostcode returns the [Province] for zipCode, or ("", false) if zipCode is in
// Brussels-Capital or unknown.
func ProvinceForPostcode(zipCode int) (Province, bool) {
	rec, found := lookupRecord(zipCode)
	if !found || rec.province == "" {
		return "", false
	}
	return rec.province, true
}

// ISORegionForPostcode returns the ISO 3166-2:BE [ISORegion] subdivision for zipCode, or ("",
// false) if zipCode is unknown.
func ISORegionForPostcode(zipCode int) (ISORegion, bool) {
	rec, found := lookupRecord(zipCode)
	if !found {
		return "", false
	}
	return rec.isoRegion, true
}

// PostcodesInISORegion returns a fresh slice of all postcodes in isoRegion in ascending numerical
// order, or nil if isoRegion is invalid.
//
// Typed, infallible counterpart to [ZipCodesByRegionISOCode].
func PostcodesInISORegion(isoRegion ISORegion) []int {
	return isoRegion.ZipCodes()
}

// PostcodesInProvince returns a fresh slice of all postcodes in province in ascending numerical
// order, or nil if province is invalid.
func PostcodesInProvince(province Province) []int {
	return province.ZipCodes()
}

// PostcodesInRegion returns a fresh slice of all postcodes in a constitutional [Region]
// ([RegionBrusselsCapital], [RegionFlanders], or [RegionWallonia]), sorted in ascending numerical
// order, or nil if region is invalid.
func PostcodesInRegion(region Region) []int {
	subs := region.ISORegions()
	if len(subs) == 0 {
		return nil
	}
	total := 0
	for _, sub := range subs {
		total += len(regionZipCodesData[sub.index()])
	}
	out := make([]int, 0, total)
	for _, sub := range subs {
		out = append(out, regionZipCodesData[sub.index()]...)
	}
	slices.Sort(out)
	return out
}

// PostcodesByMunicipality returns all postcodes whose Dutch or French municipality list
// contains name. It trims Unicode whitespace and lowercases the input before searching the
// municipality index. HTTP handlers should limit untrusted names by byte length before calling it.
//
// Results are returned in ascending ZipCode order. Returns nil for empty, whitespace-only, or
// unmatched input.
func PostcodesByMunicipality(name string) []Postcode {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return nil
	}
	pos, found := slices.BinarySearchFunc(municipalityIndexData[:], key, func(e municipalityIndexEntry, target string) int {
		return strings.Compare(e.key, target)
	})
	if !found {
		return nil
	}
	indices := municipalityIndexData[pos].indices
	out := make([]Postcode, len(indices))
	for i, idx := range indices {
		out[i] = postcodesData[idx].toPostcode()
	}
	return out
}

// AllPostcodes returns a fresh slice of all 1,146 Belgian postcodes in ascending ZipCode order.
func AllPostcodes() []Postcode {
	out := make([]Postcode, len(postcodesData))
	for i, rec := range postcodesData {
		out[i] = rec.toPostcode()
	}
	return out
}

// parseISORegionBorrowed parses one of the 11 Belgian ISO 3166-2 postal subdivision codes ASCII
// case-insensitively without allocating.
func parseISORegionBorrowed(s string) (ISORegion, bool) {
	if len(s) != 6 {
		return "", false
	}
	switch {
	case asciiEqualFold(s, "BE-BRU"):
		return ISORegionBrussels, true
	case asciiEqualFold(s, "BE-WBR"):
		return ISORegionWalloonBrabant, true
	case asciiEqualFold(s, "BE-VBR"):
		return ISORegionFlemishBrabant, true
	case asciiEqualFold(s, "BE-VAN"):
		return ISORegionAntwerp, true
	case asciiEqualFold(s, "BE-VLI"):
		return ISORegionLimburg, true
	case asciiEqualFold(s, "BE-WLG"):
		return ISORegionLiege, true
	case asciiEqualFold(s, "BE-WNA"):
		return ISORegionNamur, true
	case asciiEqualFold(s, "BE-WHT"):
		return ISORegionHainaut, true
	case asciiEqualFold(s, "BE-WLX"):
		return ISORegionLuxembourg, true
	case asciiEqualFold(s, "BE-VWV"):
		return ISORegionWestFlanders, true
	case asciiEqualFold(s, "BE-VOV"):
		return ISORegionEastFlanders, true
	default:
		return "", false
	}
}

// asciiEqualFold compares two strings of equal length ASCII case-insensitively, leaving non-ASCII
// bytes untouched (matching PHP's strtoupper/strtolower).
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		ca, cb := a[i], b[i]
		if ca >= 'a' && ca <= 'z' {
			ca -= 'a' - 'A'
		}
		if cb >= 'a' && cb <= 'z' {
			cb -= 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// asciiToUpper converts ASCII bytes 'a'..'z' to 'A'..'Z', leaving all other bytes unchanged
// (matching PHP's strtoupper()).
func asciiToUpper(s string) string {
	var b strings.Builder
	for i := range len(s) {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			if b.Len() == 0 {
				b.Grow(len(s))
				b.WriteString(s[:i])
			}
			b.WriteByte(c - ('a' - 'A'))
		} else if b.Len() > 0 {
			b.WriteByte(c)
		}
	}
	if b.Len() == 0 {
		return s
	}
	return b.String()
}
