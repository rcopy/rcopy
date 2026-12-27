package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/pkg/clients"
	"github.com/rcopy/rcopy/pkg/util"
)

func TestListRepositoriesListsAllReposFromSelectedProvider(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{
		"github": {Prototype: "http"},
		"gitlab": {Prototype: "ssh"},
	}}
	secrets := &util.Secrets{}
	var created []string
	createProvider := func(name, prototype string, gotSecrets *util.Secrets) clients.RepositoryProvider {
		if gotSecrets != secrets {
			t.Fatal("list did not pass the loaded credentials")
		}
		created = append(created, name+":"+prototype)
		return listTestProvider{repos: []clients.Repo{
			{Name: "zulu", CloneURL: "https://github.com/me/zulu.git"},
			{Name: "alpha", CloneURL: "https://github.com/me/alpha.git"},
		}}
	}

	var output bytes.Buffer
	err := listRepositories("github", "text", "", config, secrets, createProvider, &output)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(created, ",") != "github:http" {
		t.Fatalf("created providers = %v", created)
	}
	if want := "PROVIDER  REPOSITORY  CLONE URL\ngithub    alpha       https://github.com/me/alpha.git\ngithub    zulu        https://github.com/me/zulu.git\n"; output.String() != want {
		t.Fatalf("list output = %q, want %q", output.String(), want)
	}
}

func TestListRepositoriesListsAllConfiguredProviders(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{
		"gitlab": {Prototype: "http"},
		"github": {Prototype: "ssh"},
	}}
	var created []string
	createProvider := func(name, prototype string, _ *util.Secrets) clients.RepositoryProvider {
		created = append(created, name+":"+prototype)
		return listTestProvider{repos: []clients.Repo{{Name: name, CloneURL: "url-" + name}}}
	}

	var output bytes.Buffer
	err := listRepositories("", "text", "", config, &util.Secrets{}, createProvider, &output)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(created, ",") != "github:ssh,gitlab:http" {
		t.Fatalf("created providers = %v", created)
	}
	if want := "PROVIDER  REPOSITORY  CLONE URL\ngithub    github      url-github\ngitlab    gitlab      url-gitlab\n"; output.String() != want {
		t.Fatalf("list output = %q, want %q", output.String(), want)
	}
}

func TestListRepositoriesRejectsUnconfiguredProvider(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{"gitlab": {}}}
	var output bytes.Buffer
	err := listRepositories("github", "text", "", config, &util.Secrets{}, func(string, string, *util.Secrets) clients.RepositoryProvider {
		t.Fatal("created a provider that is not configured")
		return nil
	}, &output)
	if err == nil || !strings.Contains(err.Error(), `provider "github" is not configured`) {
		t.Fatalf("listRepositories error = %v", err)
	}
}

func TestListRepositoriesReportsProviderFailure(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{"github": {}}}
	file := filepath.Join(t.TempDir(), "repos.yaml")
	var output bytes.Buffer
	err := listRepositories("github", "text", file, config, &util.Secrets{}, func(string, string, *util.Secrets) clients.RepositoryProvider {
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
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{
		"github": {Prototype: "http"},
		"gitlab": {Prototype: "ssh"},
	}}
	createProvider := func(name, _ string, _ *util.Secrets) clients.RepositoryProvider {
		return listTestProvider{repos: []clients.Repo{{Name: name + "-repo", CloneURL: "url-" + name}}}
	}
	var output bytes.Buffer
	if err := listRepositories("", "json", "", config, &util.Secrets{}, createProvider, &output); err != nil {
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
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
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

func TestListConfigUsesProviderDefaultsWhenConfigIsMissing(t *testing.T) {
	config, err := listConfig("github", nil, os.ErrNotExist)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, ok := config.RepositoryProviders["github"]; !ok || cfg.Prototype != "http" {
		t.Fatalf("list config providers = %#v", config.RepositoryProviders)
	}
}

func TestListConfigRequiresConfigWhenListingAllProviders(t *testing.T) {
	_, err := listConfig("", nil, os.ErrNotExist)
	if err == nil || !strings.Contains(err.Error(), ".config") {
		t.Fatalf("listConfig error = %v", err)
	}
}

type listTestProvider struct {
	repos []clients.Repo
	err   error
}

func (p listTestProvider) GetRepos() ([]clients.Repo, error)        { return p.repos, p.err }
func (p listTestProvider) CreateRepo(string) (*clients.Repo, error) { return nil, nil }
func (p listTestProvider) RemoveRepo(string) error                  { return nil }
func (p listTestProvider) ExistsRepo(string) (bool, *clients.Repo, error) {
	return false, nil, nil
}
func (p listTestProvider) Name() string            { return "test" }
func (p listTestProvider) RemoteURL(string) string { return "" }

func TestListExportsSyncConfig(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{"github": {}, "gitlab": {}}}
	for _, tc := range []struct{ provider, want string }{
		{"github", "repos:\n- name: demo\n  source: github\n  destinations: []\n"},
		{"", "repos:\n- name: demo\n  source: github\n  destinations: []\n- name: demo\n  source: gitlab\n  destinations: []\n"},
		{"gitlab", "repos: []\n"},
	} {
		t.Run("provider="+tc.provider, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "repos.yaml")
			create := func(name, _ string, _ *util.Secrets) clients.RepositoryProvider {
				if tc.provider == "gitlab" {
					return listTestProvider{}
				}
				return listTestProvider{repos: []clients.Repo{{Name: "demo", CloneURL: "private-url"}}}
			}
			var out bytes.Buffer
			if err := listRepositories(tc.provider, "json", file, config, &util.Secrets{}, create, &out); err != nil {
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
