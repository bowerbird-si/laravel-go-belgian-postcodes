// Command gen builds the bundled Belgian postcode tables and provenance record of this module.
//
// It reads the PHP package this module ports (optiosteam/belgian-region-zip 1.0.0, MIT) directly
// from a maintainer-created full clone at its pinned commit. It verifies the commit, MIT licence
// and parity.toml pin before writing these files.
//
//   - data_gen.go: static Go tables for all 11 ISO 3166-2:BE subdivisions, 1,146 postcodes,
//     2,721 Dutch and 2,721 French municipality entries, and a precomputed normalized
//     municipality lookup index;
//   - data/PROVENANCE.json: pinned upstream metadata, SHA-256 digests of the four upstream JSON
//     files and of data_gen.go, and dataset counts.
//
// Run it from the module root. The generator requires a full clone and reads local Git objects.
//
//	BELGIAN_POSTCODES_SOURCE=/path/to/belgian-region-zip go run ./internal/gen
//	BELGIAN_POSTCODES_SOURCE=/path/to/belgian-region-zip go run ./internal/gen -check
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type pin struct {
	pkg           string
	version       string
	commit        string
	license       string
	url           string
	licence       string
	licenceSHA256 string
}

var upstream = pin{
	pkg:     "optiosteam/belgian-region-zip",
	version: "1.0.0",
	commit:  "13b21328e5a90989c5239bf7e4204609c0b51d23",
	license: "MIT",
	url:     "https://github.com/optiosteam/belgian-region-zip",
	licence: "LICENSE",
	// SHA-256 of the reviewed LICENSE blob at the pinned commit.
	licenceSHA256: "208cb87308a4a552afeda0dbd91db2b4b035ca366764a3bfbbae56163e78cc9b",
}

const (
	generatedGoPath = "data_gen.go"
	provenancePath  = "data/PROVENANCE.json"
)

var sourceFiles = []string{
	"belgian_region_iso3166.json",
	"belgian_region_zipcode_mapping.json",
	"belgian_region_zipcode_mapping_nl.json",
	"belgian_region_zipcode_mapping_fr.json",
}

type isoMeta struct {
	isoConst      string
	regionConst   string
	provinceConst string
}

var isoMetadata = map[string]isoMeta{
	"BE-BRU": {isoConst: "ISORegionBrussels", regionConst: "RegionBrusselsCapital", provinceConst: `""`},
	"BE-WBR": {isoConst: "ISORegionWalloonBrabant", regionConst: "RegionWallonia", provinceConst: "ProvinceWalloonBrabant"},
	"BE-VBR": {isoConst: "ISORegionFlemishBrabant", regionConst: "RegionFlanders", provinceConst: "ProvinceFlemishBrabant"},
	"BE-VAN": {isoConst: "ISORegionAntwerp", regionConst: "RegionFlanders", provinceConst: "ProvinceAntwerp"},
	"BE-VLI": {isoConst: "ISORegionLimburg", regionConst: "RegionFlanders", provinceConst: "ProvinceLimburg"},
	"BE-WLG": {isoConst: "ISORegionLiege", regionConst: "RegionWallonia", provinceConst: "ProvinceLiege"},
	"BE-WNA": {isoConst: "ISORegionNamur", regionConst: "RegionWallonia", provinceConst: "ProvinceNamur"},
	"BE-WHT": {isoConst: "ISORegionHainaut", regionConst: "RegionWallonia", provinceConst: "ProvinceHainaut"},
	"BE-WLX": {isoConst: "ISORegionLuxembourg", regionConst: "RegionWallonia", provinceConst: "ProvinceLuxembourg"},
	"BE-VWV": {isoConst: "ISORegionWestFlanders", regionConst: "RegionFlanders", provinceConst: "ProvinceWestFlanders"},
	"BE-VOV": {isoConst: "ISORegionEastFlanders", regionConst: "RegionFlanders", provinceConst: "ProvinceEastFlanders"},
}

func main() {
	dir := flag.String("source", os.Getenv("BELGIAN_POSTCODES_SOURCE"), "Maintainer-created full clone of "+upstream.pkg+" "+upstream.version+" at its pinned commit (default: $BELGIAN_POSTCODES_SOURCE)")
	check := flag.Bool("check", false, "compare the committed files with what gen would write, and write nothing")
	flag.Parse()
	if *dir == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dir, *check); err != nil {
		fmt.Fprintln(os.Stderr, "gen: "+err.Error())
		os.Exit(1)
	}
}

func run(dir string, check bool) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	if err := verifyParityPin(root); err != nil {
		return err
	}
	outputs, err := generate(dir)
	if err != nil {
		return err
	}
	if check {
		if err := checkOutputs(root, outputs); err != nil {
			return err
		}
		fmt.Println("the generated files are what gen writes")
		return nil
	}
	if err := writeOutputs(root, outputs); err != nil {
		return err
	}
	for _, out := range outputs {
		fmt.Printf("wrote %s (%d bytes)\n", out.path, len(out.data))
	}
	return nil
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory; run gen from the module root")
		}
		dir = parent
	}
}

// verifyParityPin checks that parity.toml at the module root declares the exact same upstream
// package, version, commit and MIT licence as this generator.
func verifyParityPin(root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "parity.toml"))
	if err != nil {
		return fmt.Errorf("read parity.toml: %w", err)
	}
	fields := parseTOMLSection(string(raw), "upstream")
	checks := [][2]string{
		{"package", upstream.pkg},
		{"version", upstream.version},
		{"commit", upstream.commit},
		{"license", upstream.license},
	}
	for _, pair := range checks {
		if got := fields[pair[0]]; got != pair[1] {
			return fmt.Errorf("parity.toml [upstream].%s is %q, want %q", pair[0], got, pair[1])
		}
	}
	return nil
}

func parseTOMLSection(text, section string) map[string]string {
	out := make(map[string]string)
	inSection := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inSection = line == "["+section+"]"
			continue
		}
		if !inSection {
			continue
		}
		key, rest, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		rest = strings.TrimSpace(rest)
		if len(rest) >= 2 && rest[0] == '"' {
			if end := strings.IndexByte(rest[1:], '"'); end >= 0 {
				out[key] = rest[1 : 1+end]
			}
		}
	}
	return out
}

type output struct {
	path string
	data []byte
}

type regionRow struct {
	code string
	en   string
	nl   string
	fr   string
}

type regionZipsRow struct {
	code string
	zips []int
}

type postcodeRow struct {
	zipCode int
	isoCode string
	nl      []string
	fr      []string
}

type indexRow struct {
	key     string
	indices []int
}

type dataset struct {
	regions      []regionRow
	regionZips   []regionZipsRow
	postcodes    []postcodeRow
	munIndex     []indexRow
	sourceHashes map[string]string
}

func generate(dir string) ([]output, error) {
	src, err := verify(dir)
	if err != nil {
		return nil, err
	}
	if err := checkLicence(src); err != nil {
		return nil, err
	}
	ds, err := loadDataset(src)
	if err != nil {
		return nil, err
	}
	goSrc, err := renderGo(ds)
	if err != nil {
		return nil, err
	}
	prov, err := renderProvenance(ds, goSrc)
	if err != nil {
		return nil, err
	}
	return []output{
		{path: generatedGoPath, data: goSrc},
		{path: provenancePath, data: prov},
	}, nil
}

type source struct {
	dir    string
	commit string
}

func verify(dir string) (source, error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return source{}, fmt.Errorf("%s is not a Git checkout: gen reads %s's files from the pinned commit's objects", dir, upstream.pkg)
	}
	src := source{dir: dir}
	if err := src.verifyFullClone(); err != nil {
		return source{}, err
	}
	head, err := src.git("rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return source{}, fmt.Errorf("git rev-parse HEAD in %s: %w", dir, err)
	}
	if h := strings.TrimSpace(string(head)); h != upstream.commit {
		return source{}, fmt.Errorf("%s is at commit %s, but the pinned %s %s is %s", dir, h, upstream.pkg, upstream.version, upstream.commit)
	}
	src.commit = upstream.commit
	return src, nil
}

func (s source) verifyFullClone() error {
	// Git config exits 1 when no keys match. Reject partial-clone settings
	// before requesting any objects, including on Git versions without GIT_NO_LAZY_FETCH.
	_, err := s.git("config", "--includes", "--get-regexp", `^(extensions\.partialclone|remote\..*\.(promisor|partialclonefilter))$`)
	var exit *exec.ExitError
	switch {
	case err == nil:
		return fmt.Errorf("%s has partial-clone or promisor settings. Use a maintainer-created full clone", s.dir)
	case !errors.As(err, &exit) || exit.ExitCode() != 1 || len(exit.Stderr) != 0:
		return fmt.Errorf("inspect Git clone configuration in %s: %w", s.dir, err)
	}

	shallow, err := s.git("rev-parse", "--is-shallow-repository")
	if err != nil {
		return fmt.Errorf("check whether %s is shallow: %w", s.dir, err)
	}
	if strings.TrimSpace(string(shallow)) != "false" {
		return fmt.Errorf("%s is shallow. Use a maintainer-created full clone", s.dir)
	}
	return nil
}

func checkLicence(src source) error {
	licence, err := src.readFile(upstream.licence)
	if err != nil {
		return fmt.Errorf("%s of %s: %w", upstream.licence, upstream.pkg, err)
	}
	if got := sha256Hex(licence); got != upstream.licenceSHA256 {
		return fmt.Errorf("%s of %s at %s has SHA-256 %s, want %s. Review the upstream licence before updating the digest",
			upstream.licence, upstream.pkg, src.commit, got, upstream.licenceSHA256)
	}
	return nil
}

func (s source) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", s.dir}, args...)...)
	cmd.Env = gitEnv()
	return cmd.Output()
}

func gitEnv() []string {
	env := make([]string, 0, len(os.Environ())+5)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			env = append(env, v)
		}
	}
	// Deny all transport protocols as a fallback for older Git versions.
	return append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1",
		"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
}

func (s source) readFile(path string) ([]byte, error) {
	out, err := s.git("cat-file", "blob", s.commit+":"+path)
	if err != nil {
		return nil, fmt.Errorf("read Git blob %s:%s: %w", s.commit, path, err)
	}
	return out, nil
}

type kv struct {
	key string
	raw json.RawMessage
}

func decodeOrderedObject(raw []byte) ([]kv, error) {
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if tok != json.Delim('{') {
		return nil, fmt.Errorf("expected JSON object")
	}
	var pairs []kv
	seen := make(map[string]struct{})
	for dec.More() {
		kTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := kTok.(string)
		if !ok {
			return nil, fmt.Errorf("expected string key")
		}
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("duplicate key %q", key)
		}
		seen[key] = struct{}{}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, fmt.Errorf("key %q: %w", key, err)
		}
		pairs = append(pairs, kv{key: key, raw: val})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("trailing JSON data")
	}
	return pairs, nil
}

func decodeStringSlice(raw json.RawMessage) ([]string, error) {
	var items []string
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("empty municipality list")
	}
	for _, s := range items {
		if strings.TrimSpace(s) == "" {
			return nil, fmt.Errorf("blank municipality name %q", s)
		}
	}
	return items, nil
}

func loadDataset(src source) (dataset, error) {
	rawFiles := make(map[string][]byte, len(sourceFiles))
	hashes := make(map[string]string, len(sourceFiles))
	for _, name := range sourceFiles {
		b, err := src.readFile("src/Data/" + name)
		if err != nil {
			return dataset{}, err
		}
		rawFiles[name] = b
		hashes[name] = sha256Hex(b)
	}

	isoPairs, err := decodeOrderedObject(rawFiles["belgian_region_iso3166.json"])
	if err != nil {
		return dataset{}, fmt.Errorf("belgian_region_iso3166.json: %w", err)
	}
	bothPairs, err := decodeOrderedObject(rawFiles["belgian_region_zipcode_mapping.json"])
	if err != nil {
		return dataset{}, fmt.Errorf("belgian_region_zipcode_mapping.json: %w", err)
	}
	nlPairs, err := decodeOrderedObject(rawFiles["belgian_region_zipcode_mapping_nl.json"])
	if err != nil {
		return dataset{}, fmt.Errorf("belgian_region_zipcode_mapping_nl.json: %w", err)
	}
	frPairs, err := decodeOrderedObject(rawFiles["belgian_region_zipcode_mapping_fr.json"])
	if err != nil {
		return dataset{}, fmt.Errorf("belgian_region_zipcode_mapping_fr.json: %w", err)
	}

	isoKeys := keysOf(isoPairs)
	if !slices.Equal(isoKeys, keysOf(bothPairs)) || !slices.Equal(isoKeys, keysOf(nlPairs)) || !slices.Equal(isoKeys, keysOf(frPairs)) {
		return dataset{}, fmt.Errorf("region ISO key lists or order differ across upstream data files")
	}
	if len(isoKeys) != len(isoMetadata) {
		return dataset{}, fmt.Errorf("got %d region ISO keys, want %d", len(isoKeys), len(isoMetadata))
	}
	for _, code := range isoKeys {
		if _, ok := isoMetadata[code]; !ok {
			return dataset{}, fmt.Errorf("unexpected region ISO key %q", code)
		}
	}

	regions := make([]regionRow, 0, len(isoPairs))
	for _, pair := range isoPairs {
		namePairs, err := decodeOrderedObject(pair.raw)
		if err != nil {
			return dataset{}, fmt.Errorf("region %s: %w", pair.key, err)
		}
		names := make(map[string]string, len(namePairs))
		for _, np := range namePairs {
			var s string
			if err := json.Unmarshal(np.raw, &s); err != nil || s == "" {
				return dataset{}, fmt.Errorf("region %s.%s is not a non-empty string", pair.key, np.key)
			}
			names[np.key] = s
		}
		if len(names) != 3 || names["en"] == "" || names["nl"] == "" || names["fr"] == "" {
			return dataset{}, fmt.Errorf("region %s must have exactly en, nl, fr names", pair.key)
		}
		regions = append(regions, regionRow{
			code: pair.key,
			en:   names["en"],
			nl:   names["nl"],
			fr:   names["fr"],
		})
	}

	bothByRegion := pairsToMap(bothPairs)
	nlByRegion := pairsToMap(nlPairs)
	frByRegion := pairsToMap(frPairs)

	regionZips := make([]regionZipsRow, 0, len(isoKeys))
	var postcodes []postcodeRow
	seenZips := make(map[int]struct{})

	for _, code := range isoKeys {
		zBoth, err := decodeOrderedObject(bothByRegion[code])
		if err != nil {
			return dataset{}, fmt.Errorf("mapping %s: %w", code, err)
		}
		zNL, err := decodeOrderedObject(nlByRegion[code])
		if err != nil {
			return dataset{}, fmt.Errorf("mapping_nl %s: %w", code, err)
		}
		zFR, err := decodeOrderedObject(frByRegion[code])
		if err != nil {
			return dataset{}, fmt.Errorf("mapping_fr %s: %w", code, err)
		}
		kBoth, kNL, kFR := keysOf(zBoth), keysOf(zNL), keysOf(zFR)
		if !slices.Equal(kBoth, kNL) || !slices.Equal(kBoth, kFR) {
			return dataset{}, fmt.Errorf("postcode keys or order differ for %s", code)
		}

		intZips := make([]int, 0, len(zNL))
		for i := range zNL {
			zStr := zNL[i].key
			zNum, err := strconv.Atoi(zStr)
			if err != nil || zNum < 0 || strconv.Itoa(zNum) != zStr {
				return dataset{}, fmt.Errorf("non-canonical postcode key %q in %s", zStr, code)
			}
			if _, dup := seenZips[zNum]; dup {
				return dataset{}, fmt.Errorf("duplicate postcode %d", zNum)
			}
			seenZips[zNum] = struct{}{}
			if len(intZips) > 0 && zNum <= intZips[len(intZips)-1] {
				return dataset{}, fmt.Errorf("postcodes for %s are not strictly ascending at %d", code, zNum)
			}
			intZips = append(intZips, zNum)

			nlNames, err := decodeStringSlice(zNL[i].raw)
			if err != nil {
				return dataset{}, fmt.Errorf("%s %d nl: %w", code, zNum, err)
			}
			frNames, err := decodeStringSlice(zFR[i].raw)
			if err != nil {
				return dataset{}, fmt.Errorf("%s %d fr: %w", code, zNum, err)
			}

			bothObj, err := decodeOrderedObject(zBoth[i].raw)
			if err != nil {
				return dataset{}, fmt.Errorf("%s %d both: %w", code, zNum, err)
			}
			bothMap := pairsToMap(bothObj)
			if len(bothMap) != 2 {
				return dataset{}, fmt.Errorf("%s %d combined mapping must have exactly nl and fr", code, zNum)
			}
			bothNL, err := decodeStringSlice(bothMap["nl"])
			if err != nil {
				return dataset{}, fmt.Errorf("%s %d both.nl: %w", code, zNum, err)
			}
			bothFR, err := decodeStringSlice(bothMap["fr"])
			if err != nil {
				return dataset{}, fmt.Errorf("%s %d both.fr: %w", code, zNum, err)
			}
			if !slices.Equal(bothNL, nlNames) || !slices.Equal(bothFR, frNames) {
				return dataset{}, fmt.Errorf("combined mapping mismatch for %s %d", code, zNum)
			}

			postcodes = append(postcodes, postcodeRow{
				zipCode: zNum,
				isoCode: code,
				nl:      nlNames,
				fr:      frNames,
			})
		}

		regionZips = append(regionZips, regionZipsRow{code: code, zips: intZips})
	}

	slices.SortFunc(postcodes, func(a, b postcodeRow) int {
		return a.zipCode - b.zipCode
	})

	// Build precomputed normalized municipality index for O(log n) reverse lookups.
	// Keys use strings.ToLower(strings.TrimSpace(name)) so every stored name (including
	// upstream trailing U+00A0 in postcode 5541) round-trips without scanning all 5,442 strings.
	byNorm := make(map[string][]int)
	for idx, pc := range postcodes {
		seenForPostcode := make(map[string]struct{})
		for _, list := range [][]string{pc.nl, pc.fr} {
			for _, name := range list {
				norm := strings.ToLower(strings.TrimSpace(name))
				if norm == "" {
					return dataset{}, fmt.Errorf("postcode %d has municipality name %q that normalizes to empty", pc.zipCode, name)
				}
				if _, already := seenForPostcode[norm]; already {
					continue
				}
				seenForPostcode[norm] = struct{}{}
				byNorm[norm] = append(byNorm[norm], idx)
			}
		}
	}
	munIndex := make([]indexRow, 0, len(byNorm))
	for key, indices := range byNorm {
		munIndex = append(munIndex, indexRow{key: key, indices: indices})
	}
	slices.SortFunc(munIndex, func(a, b indexRow) int {
		return strings.Compare(a.key, b.key)
	})

	return dataset{
		regions:      regions,
		regionZips:   regionZips,
		postcodes:    postcodes,
		munIndex:     munIndex,
		sourceHashes: hashes,
	}, nil
}

func keysOf(pairs []kv) []string {
	keys := make([]string, len(pairs))
	for i, p := range pairs {
		keys[i] = p.key
	}
	return keys
}

func pairsToMap(pairs []kv) map[string]json.RawMessage {
	m := make(map[string]json.RawMessage, len(pairs))
	for _, p := range pairs {
		m[p.key] = p.raw
	}
	return m
}

func renderGo(ds dataset) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by internal/gen from %s %s (%s); DO NOT EDIT.\n", upstream.pkg, upstream.version, upstream.license)
	fmt.Fprintf(&b, "// Upstream commit: %s.\n", upstream.commit)
	fmt.Fprintf(&b, "// Source: %s (MIT).\n", upstream.url)
	b.WriteString("// Regenerate with: BELGIAN_POSTCODES_SOURCE=/path/to/belgian-region-zip go run ./internal/gen\n\n")
	b.WriteString("package belgianpostcodes\n\n")

	fmt.Fprintf(&b, "var regionsData = [%d]RegionInfo{\n", len(ds.regions))
	for _, r := range ds.regions {
		meta := isoMetadata[r.code]
		fmt.Fprintf(&b, "\t{\n\t\tISOCode: %s,\n\t\tCode: %s,\n\t\tRegion: %s,\n\t\tProvince: %s,\n\t\tEn: %s,\n\t\tNl: %s,\n\t\tFr: %s,\n\t},\n",
			strconv.Quote(r.code), meta.isoConst, meta.regionConst, meta.provinceConst,
			strconv.Quote(r.en), strconv.Quote(r.nl), strconv.Quote(r.fr))
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "var regionZipCodesData = [%d][]int{\n", len(ds.regionZips))
	for _, rz := range ds.regionZips {
		fmt.Fprintf(&b, "\t// %s\n\t{", rz.code)
		for i, z := range rz.zips {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Itoa(z))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "var postcodesData = [%d]postcodeRecord{\n", len(ds.postcodes))
	for _, pc := range ds.postcodes {
		meta := isoMetadata[pc.isoCode]
		fmt.Fprintf(&b, "\t{\n\t\tzipCode: %d,\n\t\tisoRegion: %s,\n\t\tregion: %s,\n\t\tprovince: %s,\n\t\tnl: []string{",
			pc.zipCode, meta.isoConst, meta.regionConst, meta.provinceConst)
		for i, s := range pc.nl {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Quote(s))
		}
		b.WriteString("},\n\t\tfr: []string{")
		for i, s := range pc.fr {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Quote(s))
		}
		b.WriteString("},\n\t},\n")
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "var municipalityIndexData = [%d]municipalityIndexEntry{\n", len(ds.munIndex))
	for _, entry := range ds.munIndex {
		fmt.Fprintf(&b, "\t{key: %s, indices: []int{", strconv.Quote(entry.key))
		for i, idx := range entry.indices {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Itoa(idx))
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n")

	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt generated source: %w", err)
	}
	return formatted, nil
}

type provenanceDoc struct {
	Generator string `json:"generator"`
	Source    struct {
		Package string            `json:"package"`
		Version string            `json:"version"`
		Commit  string            `json:"commit"`
		License string            `json:"license"`
		URL     string            `json:"url"`
		Path    string            `json:"path"`
		Files   map[string]string `json:"files"`
	} `json:"source"`
	Output struct {
		Path                  string `json:"path"`
		SHA256                string `json:"sha256"`
		Regions               int    `json:"regions"`
		Postcodes             int    `json:"postcodes"`
		NLMunicipalities      int    `json:"nl_municipalities"`
		FRMunicipalities      int    `json:"fr_municipalities"`
		MunicipalityIndexKeys int    `json:"municipality_index_keys"`
	} `json:"output"`
}

func renderProvenance(ds dataset, goSrc []byte) ([]byte, error) {
	var doc provenanceDoc
	doc.Generator = "internal/gen"
	doc.Source.Package = upstream.pkg
	doc.Source.Version = upstream.version
	doc.Source.Commit = upstream.commit
	doc.Source.License = upstream.license
	doc.Source.URL = upstream.url
	doc.Source.Path = "src/Data/*.json"
	doc.Source.Files = ds.sourceHashes

	nlCount, frCount := 0, 0
	for _, pc := range ds.postcodes {
		nlCount += len(pc.nl)
		frCount += len(pc.fr)
	}
	doc.Output.Path = generatedGoPath
	doc.Output.SHA256 = sha256Hex(goSrc)
	doc.Output.Regions = len(ds.regions)
	doc.Output.Postcodes = len(ds.postcodes)
	doc.Output.NLMunicipalities = nlCount
	doc.Output.FRMunicipalities = frCount
	doc.Output.MunicipalityIndexKeys = len(ds.munIndex)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
