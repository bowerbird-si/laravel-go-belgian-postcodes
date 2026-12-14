package belgianpostcodes

import (
	"encoding/json"
	"slices"
)

// Language identifies the display language for region and province names.
type Language string

const (
	// LanguageEn selects English names ("en").
	LanguageEn Language = "en"
	// LanguageNl selects Dutch names ("nl").
	LanguageNl Language = "nl"
	// LanguageFr selects French names ("fr").
	LanguageFr Language = "fr"
)

// Languages returns all supported display languages ([LanguageEn], [LanguageNl], [LanguageFr]).
func Languages() []Language {
	return []Language{LanguageEn, LanguageNl, LanguageFr}
}

// Code returns the two-letter lowercase language code ("en", "nl", or "fr"), or "" for an unknown
// Language value.
func (l Language) Code() string {
	if !l.IsValid() {
		return ""
	}
	return string(l)
}

// String returns the language code as stored in l.
func (l Language) String() string {
	return string(l)
}

// IsValid reports whether l is one of [LanguageEn], [LanguageNl], or [LanguageFr].
func (l Language) IsValid() bool {
	return l == LanguageEn || l == LanguageNl || l == LanguageFr
}

// Region identifies one of Belgium's three constitutional regions.
type Region string

const (
	// RegionBrusselsCapital is the Brussels-Capital Region ("BE-BRU"). It has no provinces.
	RegionBrusselsCapital Region = "BE-BRU"
	// RegionFlanders is the Flemish Region / Flanders ("BE-VLG"). It contains five provinces.
	RegionFlanders Region = "BE-VLG"
	// RegionWallonia is the Walloon Region / Wallonia ("BE-WAL"). It contains five provinces.
	RegionWallonia Region = "BE-WAL"
)

// AllRegions returns Belgium's three constitutional regions: Brussels-Capital, Flanders, Wallonia.
func AllRegions() []Region {
	return []Region{RegionBrusselsCapital, RegionFlanders, RegionWallonia}
}

// ParseRegion parses an ISO 3166-2:BE constitutional region code ("BE-BRU", "BE-VLG", or
// "BE-WAL") ASCII case-insensitively. Unknown codes return [*InvalidISO3166RegionCodeError].
func ParseRegion(s string) (Region, error) {
	if len(s) == 6 {
		switch {
		case asciiEqualFold(s, "BE-BRU"):
			return RegionBrusselsCapital, nil
		case asciiEqualFold(s, "BE-VLG"):
			return RegionFlanders, nil
		case asciiEqualFold(s, "BE-WAL"):
			return RegionWallonia, nil
		}
	}
	return "", &InvalidISO3166RegionCodeError{Code: asciiToUpper(s)}
}

// IsValid reports whether r is one of Belgium's three constitutional regions.
func (r Region) IsValid() bool {
	return r == RegionBrusselsCapital || r == RegionFlanders || r == RegionWallonia
}

// ISOCode returns the ISO 3166-2:BE code ("BE-BRU", "BE-VLG", or "BE-WAL"), or "" if r is invalid.
func (r Region) ISOCode() string {
	if !r.IsValid() {
		return ""
	}
	return string(r)
}

// String returns r as a string.
func (r Region) String() string {
	return string(r)
}

// Name returns the region's name in lang, or "" if r or lang is invalid.
func (r Region) Name(lang Language) string {
	switch r {
	case RegionBrusselsCapital:
		switch lang {
		case LanguageEn:
			return "Brussels-Capital"
		case LanguageNl:
			return "Brussel"
		case LanguageFr:
			return "Bruxelles"
		}
	case RegionFlanders:
		switch lang {
		case LanguageEn:
			return "Flanders"
		case LanguageNl:
			return "Vlaanderen"
		case LanguageFr:
			return "Flandre"
		}
	case RegionWallonia:
		switch lang {
		case LanguageEn:
			return "Wallonia"
		case LanguageNl:
			return "Wallonië"
		case LanguageFr:
			return "Wallonie"
		}
	}
	return ""
}

// Provinces returns the provinces in this region. Returns nil for [RegionBrusselsCapital] or an
// invalid Region.
func (r Region) Provinces() []Province {
	switch r {
	case RegionFlanders:
		return []Province{
			ProvinceFlemishBrabant,
			ProvinceAntwerp,
			ProvinceLimburg,
			ProvinceWestFlanders,
			ProvinceEastFlanders,
		}
	case RegionWallonia:
		return []Province{
			ProvinceWalloonBrabant,
			ProvinceLiege,
			ProvinceNamur,
			ProvinceHainaut,
			ProvinceLuxembourg,
		}
	default:
		return nil
	}
}

// ISORegions returns the ISO 3166-2 postal subdivisions belonging to this region, or nil if r is
// invalid.
func (r Region) ISORegions() []ISORegion {
	switch r {
	case RegionBrusselsCapital:
		return []ISORegion{ISORegionBrussels}
	case RegionFlanders:
		return []ISORegion{
			ISORegionFlemishBrabant,
			ISORegionAntwerp,
			ISORegionLimburg,
			ISORegionWestFlanders,
			ISORegionEastFlanders,
		}
	case RegionWallonia:
		return []ISORegion{
			ISORegionWalloonBrabant,
			ISORegionLiege,
			ISORegionNamur,
			ISORegionHainaut,
			ISORegionLuxembourg,
		}
	default:
		return nil
	}
}

// ZipCodes returns all postcodes in this region in ascending numerical order, or nil if r is
// invalid.
func (r Region) ZipCodes() []int {
	return PostcodesInRegion(r)
}

// Province identifies one of Belgium's ten provinces.
//
// Brussels-Capital ("BE-BRU") is a constitutional region rather than a province; its Province
// field on [Postcode] and [RegionInfo] is the zero value ("").
type Province string

const (
	// ProvinceWalloonBrabant is Walloon Brabant ("BE-WBR", Wallonia).
	ProvinceWalloonBrabant Province = "BE-WBR"
	// ProvinceFlemishBrabant is Flemish Brabant ("BE-VBR", Flanders).
	ProvinceFlemishBrabant Province = "BE-VBR"
	// ProvinceAntwerp is Antwerp ("BE-VAN", Flanders).
	ProvinceAntwerp Province = "BE-VAN"
	// ProvinceLimburg is Limburg ("BE-VLI", Flanders).
	ProvinceLimburg Province = "BE-VLI"
	// ProvinceLiege is Liège ("BE-WLG", Wallonia).
	ProvinceLiege Province = "BE-WLG"
	// ProvinceNamur is Namur ("BE-WNA", Wallonia).
	ProvinceNamur Province = "BE-WNA"
	// ProvinceHainaut is Hainaut ("BE-WHT", Wallonia).
	ProvinceHainaut Province = "BE-WHT"
	// ProvinceLuxembourg is Luxembourg ("BE-WLX", Wallonia).
	ProvinceLuxembourg Province = "BE-WLX"
	// ProvinceWestFlanders is West Flanders ("BE-VWV", Flanders).
	ProvinceWestFlanders Province = "BE-VWV"
	// ProvinceEastFlanders is East Flanders ("BE-VOV", Flanders).
	ProvinceEastFlanders Province = "BE-VOV"
)

// AllProvinces returns Belgium's ten provinces in the order of PHP's belgian_region_iso3166.json.
func AllProvinces() []Province {
	return []Province{
		ProvinceWalloonBrabant,
		ProvinceFlemishBrabant,
		ProvinceAntwerp,
		ProvinceLimburg,
		ProvinceLiege,
		ProvinceNamur,
		ProvinceHainaut,
		ProvinceLuxembourg,
		ProvinceWestFlanders,
		ProvinceEastFlanders,
	}
}

// ParseProvince parses one of Belgium's ten province ISO 3166-2 codes ASCII case-insensitively.
// It rejects "BE-BRU" because Brussels-Capital is a region, not a province. Unknown codes return
// [*InvalidISO3166RegionCodeError].
func ParseProvince(s string) (Province, error) {
	if iso, ok := parseISORegionBorrowed(s); ok && iso != ISORegionBrussels {
		p, _ := iso.Province()
		return p, nil
	}
	return "", &InvalidISO3166RegionCodeError{Code: asciiToUpper(s)}
}

// IsValid reports whether p is one of Belgium's ten provinces.
func (p Province) IsValid() bool {
	return p.ISORegion() != ""
}

// ISOCode returns the ISO 3166-2:BE province code (for example "BE-VWV"), or "" if p is invalid.
func (p Province) ISOCode() string {
	if !p.IsValid() {
		return ""
	}
	return string(p)
}

// String returns p as a string.
func (p Province) String() string {
	return string(p)
}

// ISORegion returns the corresponding [ISORegion] subdivision, or "" if p is invalid.
func (p Province) ISORegion() ISORegion {
	switch p {
	case ProvinceWalloonBrabant:
		return ISORegionWalloonBrabant
	case ProvinceFlemishBrabant:
		return ISORegionFlemishBrabant
	case ProvinceAntwerp:
		return ISORegionAntwerp
	case ProvinceLimburg:
		return ISORegionLimburg
	case ProvinceLiege:
		return ISORegionLiege
	case ProvinceNamur:
		return ISORegionNamur
	case ProvinceHainaut:
		return ISORegionHainaut
	case ProvinceLuxembourg:
		return ISORegionLuxembourg
	case ProvinceWestFlanders:
		return ISORegionWestFlanders
	case ProvinceEastFlanders:
		return ISORegionEastFlanders
	default:
		return ""
	}
}

// Region returns the constitutional [Region] containing this province ([RegionFlanders] or
// [RegionWallonia]), or "" if p is invalid.
func (p Province) Region() Region {
	return p.ISORegion().Region()
}

// Name returns the province's name in lang, matching PHP's belgian_region_iso3166.json, or "" if
// p or lang is invalid.
func (p Province) Name(lang Language) string {
	return p.ISORegion().Name(lang)
}

// ZipCodes returns all postcodes belonging to this province in ascending numerical order, or nil
// if p is invalid.
func (p Province) ZipCodes() []int {
	return p.ISORegion().ZipCodes()
}

// ISORegion identifies one of the 11 ISO 3166-2:BE postal subdivisions returned by PHP's
// BelgianRegionZipHelper::getRegions(): Brussels-Capital ("BE-BRU") and the ten provinces.
type ISORegion string

const (
	// ISORegionBrussels is Brussels-Capital ("BE-BRU").
	ISORegionBrussels ISORegion = "BE-BRU"
	// ISORegionWalloonBrabant is Walloon Brabant ("BE-WBR").
	ISORegionWalloonBrabant ISORegion = "BE-WBR"
	// ISORegionFlemishBrabant is Flemish Brabant ("BE-VBR").
	ISORegionFlemishBrabant ISORegion = "BE-VBR"
	// ISORegionAntwerp is Antwerp ("BE-VAN").
	ISORegionAntwerp ISORegion = "BE-VAN"
	// ISORegionLimburg is Limburg ("BE-VLI").
	ISORegionLimburg ISORegion = "BE-VLI"
	// ISORegionLiege is Liège ("BE-WLG").
	ISORegionLiege ISORegion = "BE-WLG"
	// ISORegionNamur is Namur ("BE-WNA").
	ISORegionNamur ISORegion = "BE-WNA"
	// ISORegionHainaut is Hainaut ("BE-WHT").
	ISORegionHainaut ISORegion = "BE-WHT"
	// ISORegionLuxembourg is Luxembourg ("BE-WLX").
	ISORegionLuxembourg ISORegion = "BE-WLX"
	// ISORegionWestFlanders is West Flanders ("BE-VWV").
	ISORegionWestFlanders ISORegion = "BE-VWV"
	// ISORegionEastFlanders is East Flanders ("BE-VOV").
	ISORegionEastFlanders ISORegion = "BE-VOV"
)

// AllISORegions returns all 11 ISO 3166-2:BE subdivisions in the exact order of PHP's
// BelgianRegionZipHelper::getRegions().
func AllISORegions() []ISORegion {
	return []ISORegion{
		ISORegionBrussels,
		ISORegionWalloonBrabant,
		ISORegionFlemishBrabant,
		ISORegionAntwerp,
		ISORegionLimburg,
		ISORegionLiege,
		ISORegionNamur,
		ISORegionHainaut,
		ISORegionLuxembourg,
		ISORegionWestFlanders,
		ISORegionEastFlanders,
	}
}

// ParseISORegion parses one of the 11 Belgian ISO 3166-2 postal subdivision codes ASCII
// case-insensitively, matching PHP's BelgianRegionZipHelper::getZipCodesByRegionIsoCode().
// Unknown codes return [*InvalidISO3166RegionCodeError]. For PHP error parity, producing
// an ASCII-uppercased copy of an invalid code can allocate in proportion to its byte length.
// HTTP handlers should limit untrusted codes by byte length before calling it.
func ParseISORegion(s string) (ISORegion, error) {
	if iso, ok := parseISORegionBorrowed(s); ok {
		return iso, nil
	}
	return "", &InvalidISO3166RegionCodeError{Code: asciiToUpper(s)}
}

func (r ISORegion) index() int {
	switch r {
	case ISORegionBrussels:
		return 0
	case ISORegionWalloonBrabant:
		return 1
	case ISORegionFlemishBrabant:
		return 2
	case ISORegionAntwerp:
		return 3
	case ISORegionLimburg:
		return 4
	case ISORegionLiege:
		return 5
	case ISORegionNamur:
		return 6
	case ISORegionHainaut:
		return 7
	case ISORegionLuxembourg:
		return 8
	case ISORegionWestFlanders:
		return 9
	case ISORegionEastFlanders:
		return 10
	default:
		return -1
	}
}

// IsValid reports whether r is one of the 11 Belgian ISO 3166-2 postal subdivisions.
func (r ISORegion) IsValid() bool {
	return r.index() >= 0
}

// ISOCode returns the ISO 3166-2:BE code string (for example "BE-BRU"), or "" if r is invalid.
func (r ISORegion) ISOCode() string {
	if idx := r.index(); idx >= 0 {
		return regionsData[idx].ISOCode
	}
	return ""
}

// String returns r as a string.
func (r ISORegion) String() string {
	return string(r)
}

// Info returns the full [RegionInfo] row from PHP's belgian_region_iso3166.json and true, or the
// zero value and false if r is invalid.
func (r ISORegion) Info() (RegionInfo, bool) {
	if idx := r.index(); idx >= 0 {
		return regionsData[idx], true
	}
	return RegionInfo{}, false
}

// Region returns the constitutional [Region] for this subdivision, or "" if r is invalid.
func (r ISORegion) Region() Region {
	if idx := r.index(); idx >= 0 {
		return regionsData[idx].Region
	}
	return ""
}

// Province returns the [Province] for this subdivision and true, or ("", false) for
// [ISORegionBrussels] or an invalid ISORegion.
func (r ISORegion) Province() (Province, bool) {
	if idx := r.index(); idx >= 0 {
		p := regionsData[idx].Province
		return p, p != ""
	}
	return "", false
}

// Name returns the localized name from PHP's belgian_region_iso3166.json, or "" if r or lang is
// invalid.
func (r ISORegion) Name(lang Language) string {
	if idx := r.index(); idx >= 0 {
		return regionsData[idx].Name(lang)
	}
	return ""
}

// ZipCodes returns a fresh slice of all postcodes belonging to this subdivision in ascending
// numerical order, or nil if r is invalid.
//
// PHP: BelgianRegionZipHelper::getZipCodesByRegionIsoCode($regionIsoCode).
func (r ISORegion) ZipCodes() []int {
	if idx := r.index(); idx >= 0 {
		return slices.Clone(regionZipCodesData[idx])
	}
	return nil
}

// RegionInfo is one entry of PHP's BelgianRegionZipHelper::getRegions(). Values are comparable.
type RegionInfo struct {
	// ISOCode is the ISO 3166-2:BE code string (for example "BE-BRU").
	ISOCode string `json:"iso_code"`
	// Code is the typed ISORegion value.
	Code ISORegion `json:"code"`
	// Region is the constitutional region (Brussels-Capital, Flanders, or Wallonia).
	Region Region `json:"region"`
	// Province is the province for the ten provinces, or "" for Brussels-Capital.
	Province Province `json:"province,omitempty"`
	// En is the English name ("en" in PHP).
	En string `json:"en"`
	// Nl is the Dutch name ("nl" in PHP).
	Nl string `json:"nl"`
	// Fr is the French name ("fr" in PHP).
	Fr string `json:"fr"`
}

// Name returns the subdivision name in lang, or "" if lang is not [LanguageEn], [LanguageNl], or
// [LanguageFr].
func (r RegionInfo) Name(lang Language) string {
	switch lang {
	case LanguageEn:
		return r.En
	case LanguageNl:
		return r.Nl
	case LanguageFr:
		return r.Fr
	default:
		return ""
	}
}

type postcodeRecord struct {
	zipCode   int
	isoRegion ISORegion
	region    Region
	province  Province
	nl        []string
	fr        []string
}

func (p postcodeRecord) toPostcode() Postcode {
	return Postcode{
		ZipCode:   p.zipCode,
		ISORegion: p.isoRegion,
		Region:    p.region,
		Province:  p.province,
		NL:        slices.Clone(p.nl),
		FR:        slices.Clone(p.fr),
	}
}

type municipalityIndexEntry struct {
	key     string
	indices []int
}

// Postcode holds full metadata for one Belgian postcode.
type Postcode struct {
	// ZipCode is the four-digit Belgian postal code (1000..9992).
	ZipCode int `json:"zip_code"`
	// ISORegion is the ISO 3166-2:BE postal subdivision (BE-BRU or one of the ten provinces).
	ISORegion ISORegion `json:"iso_region"`
	// Region is the constitutional region (Brussels-Capital, Flanders, or Wallonia).
	Region Region `json:"region"`
	// Province is the province, or "" for Brussels-Capital.
	Province Province `json:"province,omitempty"`
	// NL holds the Dutch administrative municipality names from Statbel.
	NL []string `json:"nl"`
	// FR holds the French administrative municipality names from Statbel.
	FR []string `json:"fr"`
}

// HasProvince reports whether this postcode belongs to one of Belgium's ten provinces (false for
// Brussels-Capital).
func (p Postcode) HasProvince() bool {
	return p.Province != ""
}

// Bilingual returns fresh copies of both Dutch and French municipality lists.
func (p Postcode) Bilingual() BilingualMunicipalities {
	return BilingualMunicipalities{
		NL: slices.Clone(p.NL),
		FR: slices.Clone(p.FR),
	}
}

// BilingualMunicipalities holds both Dutch and French municipality names for one postcode.
//
// PHP: ['nl' => [...], 'fr' => [...]] returned by
// BelgianRegionZipHelper::getMunicipalitiesByZipCode() when $languageCode is null or neither
// 'nl' nor 'fr'.
type BilingualMunicipalities struct {
	// NL holds the Dutch municipality names.
	NL []string `json:"nl"`
	// FR holds the French municipality names.
	FR []string `json:"fr"`
}

// Municipalities is the result of [MunicipalitiesByZipCode], matching PHP's two return shapes:
// either a single-language list (for "nl" or "fr") or both Dutch and French lists (for "" or any
// other language).
type Municipalities struct {
	single    []string
	bilingual BilingualMunicipalities
	isSingle  bool
	populated bool
}

// IsSingle reports whether m holds a single-language municipality list.
func (m Municipalities) IsSingle() bool {
	return m.populated && m.isSingle
}

// Single returns a fresh copy of the single-language municipality list and true when [IsSingle] is
// true, or (nil, false) for a bilingual or zero value.
func (m Municipalities) Single() ([]string, bool) {
	if !m.populated || !m.isSingle {
		return nil, false
	}
	return slices.Clone(m.single), true
}

// Bilingual returns fresh copies of both Dutch and French municipality lists and true when m holds
// a bilingual result, or (BilingualMunicipalities{}, false) for a single-language or zero value.
func (m Municipalities) Bilingual() (BilingualMunicipalities, bool) {
	if !m.populated || m.isSingle {
		return BilingualMunicipalities{}, false
	}
	return BilingualMunicipalities{
		NL: slices.Clone(m.bilingual.NL),
		FR: slices.Clone(m.bilingual.FR),
	}, true
}

// MarshalJSON encodes a single-language result as a JSON string array, a bilingual result as
// {"nl":[...],"fr":[...]}, and a zero value as null, matching PHP's return shapes.
func (m Municipalities) MarshalJSON() ([]byte, error) {
	if !m.populated {
		return []byte("null"), nil
	}
	if m.isSingle {
		return json.Marshal(m.single)
	}
	return json.Marshal(m.bilingual)
}
