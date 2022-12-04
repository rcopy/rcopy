package util

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestLoadConfigSuccess(t *testing.T) {
	dir, err := GetTestDirectory()
	if err != nil {
		t.Fatal(err)
	}

	name := ".config_success"
	errorMsg := fmt.Sprintf("file '%v' must be parsed", name)

	val, err := LoadConfigFrom(dir, name)
	if err != nil {
		t.Fatalf(errorMsg)
	}

	github := ConfigRepo{
		Prototype: "ssh",
		Repos:     []repo{{"only_one"}},
	}

	gitlab := ConfigRepo{
		Prototype: "http",
		Repos:     []repo{{"main"}, {"another_repo"}},
	}

	bitbucket := ConfigRepo{
		Prototype: "http",
	}

	storage := storage{
		Path: "/home/user/store",
	}

	init := initConfig{
		Name: "newif",
	}

	if !reflect.DeepEqual(val.Storage, storage) ||
		!reflect.DeepEqual(val.Init, init) ||
		!reflect.DeepEqual(val.RepositoryProviders["github"], github) ||
		!reflect.DeepEqual(val.RepositoryProviders["gitlab"], gitlab) ||
		!reflect.DeepEqual(val.RepositoryProviders["bitbucket"], bitbucket) {
		t.Fatalf(errorMsg)
	}
}

func TestLoadConfigFailed(t *testing.T) {
	dir, err := GetTestDirectory()
	if err != nil {
		t.Fatal(err)
	}

	name := ".config_not_parsed"

	_, err = LoadConfigFrom(dir, name)
	if err == nil || !strings.Contains(err.Error(), "cannot unmarshal config") {
		t.Fatalf("file %v must cannot be parsed", name)
	}
}
