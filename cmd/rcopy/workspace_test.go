package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/internal/keychain"
	"github.com/zalando/go-keyring"
)

func TestWorkspaceInit(t *testing.T) {
	t.Chdir(t.TempDir())
	credentials := map[string]string{}
	original := store.Get
	t.Cleanup(func() { store.Get = original })
	store.Get = func(service, key string) (string, error) {
		if service != keychain.Service {
			t.Fatal(service)
		}
		if value, ok := credentials[key]; ok {
			return value, nil
		}
		return "", keyring.ErrNotFound
	}
	initWorkspace := func() {
		t.Helper()
		if err := runWorkspace([]string{"init"}); err != nil {
			t.Fatal(err)
		}
	}
	initWorkspace()
	checkIgnore := func(want string) {
		t.Helper()
		if data, err := os.ReadFile(".gitignore"); err != nil || string(data) != want {
			t.Fatalf(".gitignore = %q, error %v", data, err)
		}
	}
	checkIgnore("")
	if data, err := os.ReadFile(".rcopy-workspace"); err != nil || len(data) != 0 {
		t.Fatalf("expected empty marker: %v", err)
	}

	credentials["github.token"] = "token"
	credentials["gitlab.token"] = "token"
	credentials["bitbucket.token"] = "token"
	initWorkspace()
	checkIgnore("/github/repos/\n/gitlab/repos/\n")
	if _, err := os.Stat("bitbucket"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("incomplete credentials: %v", err)
	}
	for _, name := range []string{"github/config.yaml", "github/repos/local", "unrelated"} {
		if err := os.WriteFile(name, []byte("existing"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(".gitignore", []byte("/github/repos/\r\n/gitlab/repos/\r\n# custom\n*.log"), 0600); err != nil {
		t.Fatal(err)
	}
	delete(credentials, "github.token")
	credentials["bitbucket.username"] = "team"
	initWorkspace()
	initWorkspace()
	checkIgnore("/github/repos/\r\n/gitlab/repos/\r\n# custom\n*.log\n/bitbucket/repos/\n")
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	ignored, err := exec.Command("git", "-c", "core.excludesFile=/dev/null", "check-ignore", "github/repos/local", "github/config.yaml", "bitbucket/repos/example").Output()
	if err != nil || string(ignored) != "github/repos/local\nbitbucket/repos/example\n" {
		t.Fatalf("ignored %q, error %v", ignored, err)
	}
	for _, name := range []string{"github/repos", "gitlab/repos", "bitbucket/repos"} {
		if info, err := os.Stat(name); err != nil || !info.IsDir() {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"github/config.yaml", "github/repos/local", "unrelated"} {
		if data, err := os.ReadFile(name); err != nil || string(data) != "existing" {
			t.Fatalf("%s changed: %v", name, err)
		}
	}
	if _, err := os.Stat("gitlab/config.yaml"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unexpected config: %v", err)
	}
}

func TestWorkspaceRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"unknown"}, {"init", "other"}} {
		if err := runWorkspace(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestWorkspaceInitErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	original := store.Get
	t.Cleanup(func() { store.Get = original })
	locked := errors.New("keychain locked")
	store.Get = func(string, string) (string, error) { return "", locked }
	if err := runWorkspace([]string{"init"}); !errors.Is(err, locked) {
		t.Fatalf("expected keychain error, got %v", err)
	}
	store.Get = func(string, string) (string, error) { return "value", nil }
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, "github"); err != nil {
		t.Fatal(err)
	}
	if err := runWorkspace([]string{"init"}); err == nil {
		t.Fatal("accepted external provider directory")
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Fatalf("outside workspace: %v %v", entries, err)
	}
}

func TestWorkspaceInitPreservesConflictingMarkerDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	original := store.Get
	t.Cleanup(func() { store.Get = original })
	store.Get = func(string, string) (string, error) { return "", keyring.ErrNotFound }
	if err := os.Mkdir(".rcopy-workspace", 0700); err != nil {
		t.Fatal(err)
	}
	if err := runWorkspace([]string{"init"}); err == nil {
		t.Fatal("accepted directory as marker")
	}
	if info, err := os.Stat(".rcopy-workspace"); err != nil || !info.IsDir() {
		t.Fatalf("marker directory changed: %v", err)
	}
}

func TestWorkspaceInitRejectsNonemptyDirectory(t *testing.T) {
	original := store.Get
	t.Cleanup(func() { store.Get = original })
	store.Get = func(string, string) (string, error) {
		t.Error("accessed keychain before checking directory")
		return "", nil
	}
	for _, name := range []string{"notes", ".hidden", "github"} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if name == "github" {
				if err := os.Mkdir(name, 0700); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(name, []byte("existing"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := runWorkspace([]string{"init"}); err == nil || !strings.Contains(err.Error(), "not empty") {
				t.Fatalf("expected nonempty directory error, got %v", err)
			}
			entries, err := os.ReadDir(".")
			if err != nil || len(entries) != 1 || entries[0].Name() != name {
				t.Fatalf("directory changed: %v %v", entries, err)
			}
		})
	}
}
