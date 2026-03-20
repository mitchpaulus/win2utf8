//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
)

var (
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	procGetACP              = kernel32.NewProc("GetACP")
)

func convertFile(path string) error {
	codePage, err := currentCodePage()
	if err != nil {
		return err
	}

	input, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}

	output, err := decodeToUTF8(input, codePage)
	if err != nil {
		return fmt.Errorf("convert %q from code page %d: %w", path, codePage, err)
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %q: %w", path, err)
	}

	if err := os.WriteFile(path, output, info.Mode().Perm()); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}

	return nil
}

func currentCodePage() (uint32, error) {
	codePage, _, err := procGetACP.Call()
	if codePage == 0 {
		return 0, fmt.Errorf("GetACP failed: %w", err)
	}

	return uint32(codePage), nil
}
