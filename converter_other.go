//go:build !windows

package main

import (
	"fmt"
	"runtime"
)

func convertFile(path string) error {
	return fmt.Errorf("%s is only supported on windows (file: %s)", runtime.GOOS, path)
}
