package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/internal/keychain"
	"github.com/rcopy/rcopy/internal/provider"
)

func TestListRepositoriesListsAllReposFromSelectedProvider(t *testing.T) {
	providers := []keychain.Credentials{{Provider: "github"}}
	createProvider := func(keychain.Credentials) provider.RepositoryProvider {
		return listTestProvider{repos: []provider.Repo{
			{Name: "zulu", CloneURL: "https://github.com/me/zulu.git"},
			{Name: "alpha", CloneURL: "https://github.com/me/alpha.git"},
		}}
	}

	var output bytes.Buffer
	err := listRepositories(providers, "text", "", "", createProvider, &output)
	if err != nil {
		t.Fatal(err)
	}
	if want := "PROVIDER  REPOSITORY  CLONE URL\ngithub    alpha       https://github.com/me/alpha.git\ngithub    zulu        https://github.com/me/zulu.git\n"; output.String() != want {
		t.Fatalf("list output = %q, want %q", output.String(), want)
	}
}

func TestListRepositoriesReportsProviderFailure(t *testing.T) {
	providers := []keychain.Credentials{{Provider: "github"}}
	file := filepath.Join(t.TempDir(), "repos.yaml")
	var output bytes.Buffer
	err := listRepositories(providers, "text", file, "", func(keychain.Credentials) provider.RepositoryProvider {
		return listTestProvider{err: errors.New("request failed")}
	}, &output)
	if err == nil || !strings.Contains(err.Error(), "[from=github] cannot get repos: request failed") {
		t.Fatalf("listRepositories error = %v", err)
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no export after provider failure, got %v", err)
	}
}

func TestListRepositoriesJSONUsesSharedProviderStructure(t *testing.T) {
	providers := []keychain.Credentials{{Provider: "gitlab"}, {Provider: "github"}}
	createProvider := func(c keychain.Credentials) provider.RepositoryProvider {
		name := c.Provider
		return listTestProvider{repos: []provider.Repo{{Name: name + "-repo", CloneURL: "url-" + name}}}
	}
	var output bytes.Buffer
	if err := listRepositories(providers, "json", "", "", createProvider, &output); err != nil {
		t.Fatal(err)
	}
	var got []listedRepo
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON output %q: %v", output.String(), err)
	}
	want := []listedRepo{
		{Provider: "github", Name: "github-repo", CloneURL: "url-github"},
		{Provider: "gitlab", Name: "gitlab-repo", CloneURL: "url-gitlab"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON repos = %#v, want %#v", got, want)
	}
}

func TestRunListRejectsInvalidProvider(t *testing.T) {
	err := runList([]string{"--provider", "github-enterprise"})
	if err == nil || !strings.Contains(err.Error(), `unknown provider "github-enterprise"`) {
		t.Fatalf("runList error = %v", err)
	}
}

func TestRunListRejectsInvalidFormat(t *testing.T) {
	err := runList([]string{"--format", "yaml"})
	if err == nil || !strings.Contains(err.Error(), "--format must be text or json") {
		t.Fatalf("runList error = %v", err)
	}
}

type listTestProvider struct {
	repos []provider.Repo
	err   error
}

func (p listTestProvider) GetRepos() ([]provider.Repo, error)        { return p.repos, p.err }
func (p listTestProvider) CreateRepo(string) (*provider.Repo, error) { return nil, nil }
func (p listTestProvider) RemoveRepo(string) error                   { return nil }
func (p listTestProvider) ExistsRepo(string) (bool, *provider.Repo, error) {
	return false, nil, nil
}
func (p listTestProvider) Name() string            { return "test" }
func (p listTestProvider) RemoteURL(string) string { return "" }

func TestListExportsSyncConfig(t *testing.T) {
	for _, tc := range []struct{ provider, want string }{
		{"github", "repos:\n- name: demo\n  source: github\n  destinations: []\n"},
		{"", "repos:\n- name: demo\n  source: github\n  destinations: []\n- name: demo\n  source: gitlab\n  destinations: []\n"},
		{"gitlab", "repos: []\n"},
	} {
		t.Run("provider="+tc.provider, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "repos.yaml")
			providers := []keychain.Credentials{{Provider: tc.provider}}
			if tc.provider == "" {
				providers = []keychain.Credentials{{Provider: "github"}, {Provider: "gitlab"}}
			}
			create := func(keychain.Credentials) provider.RepositoryProvider {
				if tc.provider == "gitlab" {
					return listTestProvider{}
				}
				return listTestProvider{repos: []provider.Repo{{Name: "demo", CloneURL: "private-url"}}}
			}
			var out bytes.Buffer
			if err := listRepositories(providers, "json", file, "", create, &out); err != nil {
				t.Fatal(err)
			}
			if !json.Valid(out.Bytes()) {
				t.Fatal(out.String())
			}
			data, err := os.ReadFile(file)
			if err != nil || string(data) != tc.want {
				t.Fatalf("export %q, error %v", data, err)
			}
		})
	}
}

func TestListExportPreservesExistingFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "repos.yaml")
	if err := os.WriteFile(file, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := exportList(file, nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected file exists error, got %v", err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "edited" {
		t.Fatalf("file %q, error %v", data, err)
	}
}

func TestRunListUsesOnlyKeychain(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"cmd", "pkg"} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{"go.mod": "module github.com/rcopy/rcopy\n", ".config": "[", ".secret": "["} {
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	get, rt := store.Get, http.DefaultTransport
	t.Cleanup(func() { store.Get, http.DefaultTransport = get, rt })
	creds := map[string]string{"github.token": "gh", "gitlab.token": "gl", "bitbucket.token": "bb"}
	store.Get = func(_, key string) (string, error) { return creds[key], nil }
	http.DefaultTransport = authTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host {
		case "api.github.com":
			if r.Header.Get("Authorization") != "token gh" {
				t.Fatal("missing github token")
			}
			body = `[{"name":"demo","clone_url":"https://github.com/me/demo.git"}]`
		case "gitlab.com":
			if r.Header.Get("PRIVATE-TOKEN") != "gl" {
				t.Fatal("missing gitlab token")
			}
			body = `[{"name":"demo","http_url_to_repo":"https://gitlab.com/me/demo.git"}]`
		case "api.bitbucket.org":
			if r.Header.Get("Authorization") != "Bearer bb" || r.URL.Path != "/2.0/repositories/team" {
				t.Fatal("wrong workspace or token")
			}
			body = `{"values":[]}`
		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	out, err := captureOutput(t, func() error { return runList([]string{"--format", "json"}) })
	if err != nil || !strings.Contains(out, "https://github.com/me/demo.git") || !strings.Contains(out, "https://gitlab.com/me/demo.git") {
		t.Fatalf("%v %s", err, out)
	}
	if err := runList([]string{"--provider", "bb"}); err == nil || !strings.Contains(err.Error(), "keychain set --provider bitbucket") {
		t.Fatalf("missing username: %v", err)
	}
	jsonOut, err := captureOutput(t, func() error {
		return runList([]string{"--format", "json", "--default-target", "Bb"})
	})
	if err != nil || !json.Valid([]byte(jsonOut)) || strings.Count(jsonOut, `"destinations":["bitbucket"]`) != 2 {
		t.Fatalf("JSON %q, error %v", jsonOut, err)
	}
	table, err := captureOutput(t, func() error {
		return runList([]string{"--provider", "gh", "--default-target", "GL"})
	})
	if err != nil || !strings.Contains(table, "TARGET\n") || !strings.HasSuffix(table, "gitlab\n") {
		t.Fatalf("table %q, error %v", table, err)
	}
	exported, err := captureOutput(t, func() error {
		return runList([]string{"--format", "json", "--output", "repos.yaml", "--default-target", "Bb"})
	})
	if err != nil || exported != jsonOut {
		t.Fatalf("export changed stdout: %v %q", err, exported)
	}
	data, err := os.ReadFile("repos.yaml")
	if err != nil || strings.Count(string(data), "  destinations:\n  - bitbucket\n") != 2 {
		t.Fatalf("export %q, error %v", data, err)
	}
	creds["bitbucket.username"] = "team"
	if err := runList([]string{"--provider", "BB"}); err != nil {
		t.Fatal(err)
	}
	clear(creds)
	if err := runList(nil); err == nil || !strings.Contains(err.Error(), "keychain set") {
		t.Fatalf("empty keychain: %v", err)
	}
}

func TestListDefaultTargetValidation(t *testing.T) {
	for target, want := range map[string]string{"git": "ambiguous abbreviation", "xyz": "unknown provider"} {
		err := runList([]string{"--default-target", target})
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "--default-target") {
			t.Errorf("target %q: %v", target, err)
		}
	}
}
