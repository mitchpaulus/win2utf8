//go:build !windows

package main

import "fmt"

func decodeToUTF8(input []byte, codePage uint32) ([]byte, error) {
	if len(input) == 0 {
		return nil, nil
	}

	if codePage == 1252 {
		return decodeWindows1252ToUTF8(input), nil
	}

	return nil, fmt.Errorf("code page %d conversion is only available on windows", codePage)
}
