package main

import "strings"

var windows1252Runes = [32]rune{
	'\u20AC', '\u0081', '\u201A', '\u0192', '\u201E', '\u2026', '\u2020', '\u2021',
	'\u02C6', '\u2030', '\u0160', '\u2039', '\u0152', '\u008D', '\u017D', '\u008F',
	'\u0090', '\u2018', '\u2019', '\u201C', '\u201D', '\u2022', '\u2013', '\u2014',
	'\u02DC', '\u2122', '\u0161', '\u203A', '\u0153', '\u009D', '\u017E', '\u0178',
}

func decodeWindows1252ToUTF8(input []byte) []byte {
	runes := make([]rune, 0, len(input))
	for _, b := range input {
		switch {
		case b < 0x80:
			runes = append(runes, rune(b))
		case b < 0xA0:
			runes = append(runes, windows1252Runes[b-0x80])
		default:
			runes = append(runes, rune(b))
		}
	}

	return stripUTF8BOM([]byte(string(runes)))
}

func stripUTF8BOM(input []byte) []byte {
	return []byte(strings.TrimPrefix(string(input), "\uFEFF"))
}
