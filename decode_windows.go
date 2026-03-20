//go:build windows

package main

import (
	"fmt"
	"unicode/utf16"
	"unsafe"
)

var procMultiByteToWideChar = kernel32.NewProc("MultiByteToWideChar")

func decodeToUTF8(input []byte, codePage uint32) ([]byte, error) {
	if len(input) == 0 {
		return nil, nil
	}

	if codePage == 1252 {
		return decodeWindows1252ToUTF8(input), nil
	}

	wideLen, _, err := procMultiByteToWideChar.Call(
		uintptr(codePage),
		0,
		uintptr(unsafe.Pointer(&input[0])),
		uintptr(len(input)),
		0,
		0,
	)
	if wideLen == 0 {
		return nil, fmt.Errorf("MultiByteToWideChar size query failed: %w", err)
	}

	wide := make([]uint16, wideLen)
	converted, _, err := procMultiByteToWideChar.Call(
		uintptr(codePage),
		0,
		uintptr(unsafe.Pointer(&input[0])),
		uintptr(len(input)),
		uintptr(unsafe.Pointer(&wide[0])),
		wideLen,
	)
	if converted == 0 {
		return nil, fmt.Errorf("MultiByteToWideChar conversion failed: %w", err)
	}

	return stripUTF8BOM([]byte(string(utf16.Decode(wide)))), nil
}
