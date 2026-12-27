package util

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("cannot get current directory, with error: '%v", err)
	}

	for {
		isRoot, err := isRoot(dir)
		if err != nil {
			return "", err
		}

		if isRoot {
			break
		}

		dir = filepath.Dir(dir)

		if dir == "/" {
			return "", fmt.Errorf("rcopy root: %w", os.ErrNotExist)
		}
	}

	return dir, nil
}

func isRoot(path string) (bool, error) {
	for _, dir := range []string{"cmd", "pkg"} {
		info, err := os.Stat(filepath.Join(path, dir))
		if os.IsNotExist(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !info.IsDir() {
			return false, nil
		}
	}
	data, err := os.ReadFile(filepath.Join(path, "go.mod"))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for line := range strings.Lines(string(data)) {
		if strings.TrimSpace(line) == "module github.com/rcopy/rcopy" {
			return true, nil
		}
	}
	return false, nil
}
