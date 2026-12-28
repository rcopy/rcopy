package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncDryRunRequiresWorkspace(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := runSync([]string{"--provider", "gh", "--dry-run"}); err == nil || !strings.Contains(err.Error(), ".rcopy-workspace") {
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
- name: My_App-v2
  owner: acme
  destinations: [gitlab]
- name: existing
  destinations: [gitlab]
- name: local
  destinations: []
`
	if err := os.WriteFile("github/config.yaml", []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("gitlab", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("gitlab/config.yaml", []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := captureOutput(t, func() error { return runSync([]string{"--provider", "gh", "--dry-run"}) })
	if err != nil {
		t.Fatal(err)
	}
	want := `clone github/repos/My_App-v2
  push default branch to gitlab/mirror_github_My_App-v2 (create private if missing)
  push default branch to bitbucket/mirror_github_My_App-v2 (create private if missing)
clone github/repos/acme/My_App-v2
  push default branch to gitlab/mirror_github_acme_My_App-v2 (create private if missing)
fetch github/repos/existing
  push default branch to gitlab/mirror_github_existing (create private if missing)
clone github/repos/local
`
	if plan != want {
		t.Fatalf("got %q, want %q", plan, want)
	}
	if _, err := os.Stat("github/repos/My_App-v2"); !os.IsNotExist(err) {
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
	for _, entry := range []string{
		"{name: acme}, {owner: acme, name: app}",
		"{name: app, owner: acme/../team}",
		"{name: app, owner: ../outside}",
		"{name: app, owner: acme, destinations: [gitlab]}, {name: acme_app, destinations: [gitlab]}",
		"{name: ../outside, destinations: [gitlab]}",
		"{name: app, destinations: [unknown]}",
		"{name: app, source: gitlab, destinations: [bitbucket]}",
		"{name: app, destinations: [gitlab, gitlab]}",
	} {
		if err := os.WriteFile("github/config.yaml", []byte("repos: ["+entry+"]"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := runSync([]string{"--provider", "gh", "--dry-run"}); err == nil {
			t.Errorf("accepted %s", entry)
		}
	}
}

func TestSyncRequiresRootAndSource(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := runSync([]string{"--dry-run"}); err == nil || !strings.Contains(err.Error(), "--provider") {
		t.Fatalf("missing provider: %v", err)
	}
	if err := runSync([]string{"--provider", "gh", "--dry-run"}); err == nil || !strings.Contains(err.Error(), "github/config.yaml") {
		t.Fatalf("missing config: %v", err)
	}
	if err := os.Mkdir("github", 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir("github")
	for _, mode := range []string{"--yes", "--dry-run", "--verbose"} {
		if err := runSync([]string{"--provider", "gh", mode}); err == nil || !strings.Contains(err.Error(), ".rcopy-workspace") {
			t.Fatalf("subdirectory %s: %v", mode, err)
		}
	}
}

func TestSyncExternalConfig(t *testing.T) {
	base := t.TempDir()
	workspace := filepath.Join(base, "workspace")
	if err := os.Mkdir(workspace, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(workspace)
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(base, "backup.yaml")
	if err := os.WriteFile(config, []byte("repos: [{name: app, destinations: [github]}]"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{config, "../backup.yaml"} {
		output, err := captureOutput(t, func() error { return runSync([]string{"--provider", "gl", "--config", path, "--dry-run"}) })
		if err != nil || !strings.HasPrefix(output, "clone gitlab/repos/app\n") {
			t.Fatalf("%s: %q, %v", path, output, err)
		}
	}
}

func TestSyncRejectsVerboseDryRun(t *testing.T) {
	err := runSync([]string{"--provider", "gh", "--dry-run", "--verbose"})
	if err == nil || !strings.Contains(err.Error(), "--verbose cannot be used with --dry-run") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSyncRejectsYesDryRun(t *testing.T) {
	err := runSync([]string{"--provider", "gh", "--dry-run", "--yes"})
	if err == nil || !strings.Contains(err.Error(), "--yes cannot be used with --dry-run") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSyncConfirmation(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("config.yaml", []byte("repos: [{name: app, destinations: []}]"), 0600); err != nil {
		t.Fatal(err)
	}
	stdin, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	oldStdin, oldGet := os.Stdin, store.Get
	defer func() { os.Stdin, store.Get = oldStdin, oldGet }()
	os.Stdin = stdin
	requestedCredentials := false
	store.Get = func(string, string) (string, error) {
		requestedCredentials = true
		return "", os.ErrPermission
	}

	args := []string{"--provider", "gh", "--config", "config.yaml"}
	const prompt = "Synchronize these repositories?"
	output, err := captureOutput(t, func() error { return runSync(args) })
	if err != nil || requestedCredentials || !strings.Contains(output, prompt) {
		t.Fatalf("default sync: %q, %v, credentials requested: %t", output, err, requestedCredentials)
	}
	output, err = captureOutput(t, func() error { return runSync(append(args, "--yes")) })
	if err == nil || !requestedCredentials || strings.Contains(output, prompt) {
		t.Fatalf("sync --yes: %q, %v, credentials requested: %t", output, err, requestedCredentials)
	}
}

func TestSyncInvalidYAMLConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ input, want string }{
		{"repos: [", "expected valid YAML: line 1"},
		{"unknown: true", "invalid YAML configuration: unmarshal errors:\n  line 1: field unknown"},
	} {
		if err := os.WriteFile("backup.txt", []byte(tc.input), 0600); err != nil {
			t.Fatal(err)
		}
		err := runSync([]string{"--provider", "gh", "--config", "backup.txt", "--dry-run"})
		if err == nil || !strings.Contains(err.Error(), "backup.txt: "+tc.want) {
			t.Errorf("%q: got %v, want %q", tc.input, err, tc.want)
		}
	}
}
