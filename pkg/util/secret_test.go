package util

import (
	"fmt"
	"strings"
	"testing"
)

func TestLoadSecretsSuccess(t *testing.T) {
	dir, err := GetTestDirectory()
	if err != nil {
		t.Fatal(err)
	}

	name := ".secret_success"
	val, err := LoadSecretsFrom(dir, name)

	var errorMsg = fmt.Sprintf("file %v must be parsed", name)
	if err != nil {
		t.Fatal(errorMsg)
	}

	github := secretRepo{
		User:  "gh",
		Token: "gh-token",
	}

	gitlab := secretRepo{
		User:  "gl",
		Token: "gl-token",
	}

	bitbucket := secretRepo{
		User:  "bb",
		Token: "bb-token",
	}

	if (*val)["github"] != github || (*val)["gitlab"] != gitlab ||
		(*val)["bitbucket"] != bitbucket {
		t.Fatal(errorMsg)
	}
}

func TestLoadSecretsFailedParse(t *testing.T) {
	dir, err := GetTestDirectory()
	if err != nil {
		t.Fatal(err)
	}

	name := ".secret_not_parsed"
	_, err = LoadSecretsFrom(dir, name)
	if err == nil || !strings.Contains(err.Error(), "cannot unmarshal secrets") {
		t.Fatalf("file %v must cannot be parsed", name)
	}
}

func TestLoadFailedFoundFile(t *testing.T) {
	dir, err := GetTestDirectory()

	if err != nil {
		t.Fatal(err)
	}

	name := ".secret_not_found"
	_, err = LoadSecretsFrom(dir, name)
	if err == nil || !strings.Contains(err.Error(), "cannot open file") {
		t.Fatalf("file %v must be not found in drectory", name)
	}
}
