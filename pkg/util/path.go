package util

import (
	"fmt"
	"os"
	"path/filepath"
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
	file, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("cannot open file: '%v', with error: '%v'", file, err)
	}

	infos, err := file.Readdir(-1)
	if err != nil {
		return false, fmt.Errorf("cannot read dir: '%v', with error: '%v'", file, err)
	}

	var hasRootMarker bool = false
	var hasPkg bool = false
	var hasCmd bool = false

	for _, info := range infos {
		switch info.Name() {
		case "junk", ".config_template":
			hasRootMarker = true
		case "pkg":
			hasPkg = true
		case "cmd":
			hasCmd = true
		}
	}

	return hasRootMarker && hasPkg && hasCmd, nil
}
