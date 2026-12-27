package util

import (
	"errors"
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

func TestMissingRootMakesLocalFilesOptional(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := LoadConfig(); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected missing config, got %v", err)
	}
	if _, err := LoadSecrets(); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected missing secrets, got %v", err)
	}
}

func TestCheckoutRootRequiresRcopyModule(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"cmd", "pkg", "junk"} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, module := range []string{"example.org/other", "github.com/rcopy/rcopy"} {
		if err := os.WriteFile("go.mod", []byte("module "+module+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := isRoot(".")
		if err != nil || got != (module == "github.com/rcopy/rcopy") {
			t.Fatalf("module %s: root=%t, err=%v", module, got, err)
		}
	}
}
