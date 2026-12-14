package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

type statbelRow struct {
	postcode int
	refnis   int
	nl       string
	fr       string
}

// parseStatbelWorkbook reads the four columns of the pinned workbook's only
// worksheet. Its cells are shared string references, including the numeric codes.
func parseStatbelWorkbook(raw []byte) ([]statbelRow, error) {
	book, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("open Statbel workbook: %w", err)
	}
	var shared struct {
		XMLName xml.Name `xml:"sst"`
		Strings []struct {
			Text string `xml:"t"`
		} `xml:"si"`
	}
	if err := decodeWorkbookPart(book, "xl/sharedStrings.xml", &shared); err != nil {
		return nil, err
	}
	var sheet struct {
		XMLName xml.Name `xml:"worksheet"`
		Rows    []struct {
			Cells []struct {
				Ref   string `xml:"r,attr"`
				Type  string `xml:"t,attr"`
				Value string `xml:"v"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := decodeWorkbookPart(book, "xl/worksheets/sheet1.xml", &sheet); err != nil {
		return nil, err
	}
	if len(sheet.Rows) < 2 {
		return nil, fmt.Errorf("workbook has no data rows")
	}

	rows := make([]statbelRow, 0, len(sheet.Rows)-1)
	for i, row := range sheet.Rows {
		if len(row.Cells) != 4 {
			return nil, fmt.Errorf("worksheet row %d has %d cells, want 4", i+1, len(row.Cells))
		}
		var values [4]string
		for j, cell := range row.Cells {
			ref := string(rune('A'+j)) + strconv.Itoa(i+1)
			index, err := strconv.Atoi(cell.Value)
			if cell.Ref != ref || cell.Type != "s" || err != nil || index < 0 || index >= len(shared.Strings) {
				return nil, fmt.Errorf("worksheet cell %s: invalid shared string reference", ref)
			}
			values[j] = shared.Strings[index].Text
		}
		if i == 0 {
			if !slices.Equal(values[:], []string{"Postal code", "Refnis code", "Gemeentenaam", "Nom commune"}) {
				return nil, fmt.Errorf("unexpected worksheet header: %q", values)
			}
			continue
		}
		postcode, zipErr := strconv.Atoi(values[0])
		refnis, refnisErr := strconv.Atoi(values[1])
		if zipErr != nil || postcode < 1000 || postcode > 9999 || strconv.Itoa(postcode) != values[0] ||
			refnisErr != nil || refnis < 10000 || refnis > 99999 || strconv.Itoa(refnis) != values[1] {
			return nil, fmt.Errorf("worksheet row %d: invalid postcode or REFNIS code: %q", i+1, values[:2])
		}
		if strings.TrimSpace(values[2]) == "" || strings.TrimSpace(values[3]) == "" {
			return nil, fmt.Errorf("worksheet row %d: missing municipality name", i+1)
		}
		rows = append(rows, statbelRow{postcode: postcode, refnis: refnis, nl: values[2], fr: values[3]})
	}
	return rows, nil
}

const maxWorkbookPartBytes = 16 << 20 // 16 MiB decompressed XML part limit

func decodeWorkbookPart(book *zip.Reader, path string, target any) error {
	file, err := book.Open(path)
	if err != nil {
		return fmt.Errorf("open workbook part %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	raw, err := io.ReadAll(io.LimitReader(file, maxWorkbookPartBytes+1))
	if err != nil {
		return fmt.Errorf("read workbook part %s: %w", path, err)
	}
	if len(raw) > maxWorkbookPartBytes {
		return fmt.Errorf("workbook part %s exceeds %d-byte decompressed limit", path, maxWorkbookPartBytes)
	}
	if err := xml.NewDecoder(bytes.NewReader(raw)).Decode(target); err != nil {
		return fmt.Errorf("decode workbook part %s: %w", path, err)
	}
	return nil
}

func isoForREFNIS(code int) (string, error) {
	switch code / 1000 {
	case 21:
		return "BE-BRU", nil
	case 23, 24:
		return "BE-VBR", nil
	case 25:
		return "BE-WBR", nil
	}
	switch code / 10000 {
	case 1:
		return "BE-VAN", nil
	case 3:
		return "BE-VWV", nil
	case 4:
		return "BE-VOV", nil
	case 5:
		return "BE-WHT", nil
	case 6:
		return "BE-WLG", nil
	case 7:
		return "BE-VLI", nil
	case 8:
		return "BE-WLX", nil
	case 9:
		return "BE-WNA", nil
	default:
		return "", fmt.Errorf("unknown REFNIS prefix for %d", code)
	}
}
