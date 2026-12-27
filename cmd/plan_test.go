package main

import (
	"os"
	"strings"
	"testing"
)

func TestSyncDryRunRequiresWorkspace(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := runSync([]string{"--dry-run"}); err == nil || !strings.Contains(err.Error(), ".rcopy-workspace") {
		t.Fatalf("missing workspace: %v", err)
	}
}

func TestSyncDryRun(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("github/repos/existing", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	config := `repos:
- name: My_App-v2
  source: github
  destinations: [gitlab, bitbucket]
- name: existing
  destinations: [gitlab]
- name: skipped
  destinations: []
`
	if err := os.WriteFile("github/config.yaml", []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir("github/repos")
	plan, err := captureOutput(t, func() error { return runSync([]string{"--dry-run"}) })
	if err != nil {
		t.Fatal(err)
	}
	want := `clone github/repos/My_App-v2
  push default branch to gitlab/mirror_github_My_App-v2 (create private if missing)
  push default branch to bitbucket/mirror_github_My_App-v2 (create private if missing)
fetch github/repos/existing
  push default branch to gitlab/mirror_github_existing (create private if missing)
`
	if plan != want {
		t.Fatalf("got %q, want %q", plan, want)
	}
	if _, err := os.Stat("My_App-v2"); !os.IsNotExist(err) {
		t.Fatalf("unexpected clone: %v", err)
	}
}

func TestSyncDryRunRejectsConflicts(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("github", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{"name: ../outside, destinations: [gitlab]", "name: app, destinations: [unknown]", "name: app, source: gitlab, destinations: [bitbucket]", "name: app, destinations: [gitlab, gitlab]"} {
		if err := os.WriteFile("github/config.yaml", []byte("repos: [{"+entry+"}]"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := runSync([]string{"--dry-run"}); err == nil {
			t.Errorf("accepted %s", entry)
		}
	}
}
