package main

import (
	"bytes"
	"testing"
)

var expectedWindows1252_80To9F = [32]rune{
	'\u20AC', '\u0081', '\u201A', '\u0192', '\u201E', '\u2026', '\u2020', '\u2021',
	'\u02C6', '\u2030', '\u0160', '\u2039', '\u0152', '\u008D', '\u017D', '\u008F',
	'\u0090', '\u2018', '\u2019', '\u201C', '\u201D', '\u2022', '\u2013', '\u2014',
	'\u02DC', '\u2122', '\u0161', '\u203A', '\u0153', '\u009D', '\u017E', '\u0178',
}

func TestDecodeToUTF8Windows1252(t *testing.T) {
	input := []byte{
		'C', 'a', 'f', 0xE9, ' ',
		0x97, ' ',
		0x80, ' ',
		0x93, 'q', 'u', 'o', 't', 'e', 's', 0x94,
	}

	output, err := decodeToUTF8(input, 1252)
	if err != nil {
		t.Fatalf("decodeToUTF8 returned error: %v", err)
	}

	want := []byte("Café — € “quotes”")
	if !bytes.Equal(output, want) {
		t.Fatalf("unexpected output: got %q want %q", output, want)
	}
}

func TestDecodeToUTF8Windows1252AllHighBytes(t *testing.T) {
	input := make([]byte, 0, 128)
	for b := 0x80; b <= 0xFF; b++ {
		input = append(input, byte(b))
	}

	output, err := decodeToUTF8(input, 1252)
	if err != nil {
		t.Fatalf("decodeToUTF8 returned error: %v", err)
	}

	expectedRunes := make([]rune, 0, 128)
	expectedRunes = append(expectedRunes, expectedWindows1252_80To9F[:]...)
	for b := 0xA0; b <= 0xFF; b++ {
		expectedRunes = append(expectedRunes, rune(b))
	}

	want := []byte(string(expectedRunes))
	if !bytes.Equal(output, want) {
		t.Fatalf("unexpected output for 0x80-0xFF:\ngot  %x\nwant %x", output, want)
	}
}

func TestDecodeWindows1252Controls(t *testing.T) {
	input := []byte{0x81, 0x8D, 0x8F, 0x90, 0x9D}

	output := decodeWindows1252ToUTF8(input)
	want := []byte("\u0081\u008D\u008F\u0090\u009D")
	if !bytes.Equal(output, want) {
		t.Fatalf("unexpected output: got %q want %q", output, want)
	}
}
