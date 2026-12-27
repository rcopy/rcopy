package workspace

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExportedConfigLoadsFromProviderDirectory(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Mkdir("github", 0700); err != nil {
		t.Fatal(err)
	}
	config := Config{Repos: []Repository{{Name: "app", Source: "github", Destinations: []string{"gitlab"}}}}
	if err := config.Write(filepath.Join(dir, "github", "config.yaml")); err != nil {
		t.Fatal(err)
	}
	got, err := ReadConfig(root, "github", "")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Repos, config.Repos) {
		t.Fatalf("got %+v, want %+v", got.Repos, config.Repos)
	}
}
