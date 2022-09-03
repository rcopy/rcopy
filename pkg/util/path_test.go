package util

import (
	"os"
	"testing"
)

func TestFindRoot(t *testing.T) {
	dir, err := findRoot()
	if err != nil {
		t.Fatal("find root must not be failed")
	}

	file, err := os.Open(dir)
	if err != nil {
		t.Fatal("cannot open result dir")
	}

	infos, err := file.Readdir(-1)
	if err != nil {
		t.Fatal("cannot get read dir information")
	}

	hasLicense := false

	for _, info := range infos {
		if !info.IsDir() && info.Name() == "LICENSE" {
			hasLicense = true
			break
		}
	}

	if !hasLicense {
		t.Fatal("root must heave LICENSE file")
	}
}
