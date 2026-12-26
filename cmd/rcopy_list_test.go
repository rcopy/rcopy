package main

import (
	"errors"
	"os"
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

	output, err := captureOutput(t, func() error {
		return listRepositories("github", config, secrets, createProvider)
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(created, ",") != "github:http" {
		t.Fatalf("created providers = %v", created)
	}
	if want := "[from=github] alpha\thttps://github.com/me/alpha.git\n[from=github] zulu\thttps://github.com/me/zulu.git\n"; output != want {
		t.Fatalf("list output = %q, want %q", output, want)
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
		return listTestProvider{repos: []clients.Repo{{Name: name}}}
	}

	output, err := captureOutput(t, func() error {
		return listRepositories("", config, &util.Secrets{}, createProvider)
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(created, ",") != "github:ssh,gitlab:http" {
		t.Fatalf("created providers = %v", created)
	}
	if want := "[from=github] github\t\n[from=gitlab] gitlab\t\n"; output != want {
		t.Fatalf("list output = %q, want %q", output, want)
	}
}

func TestListRepositoriesRejectsUnconfiguredProvider(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{"gitlab": {}}}
	_, err := captureOutput(t, func() error {
		return listRepositories("github", config, &util.Secrets{}, func(string, string, *util.Secrets) clients.RepositoryProvider {
			t.Fatal("created a provider that is not configured")
			return nil
		})
	})
	if err == nil || !strings.Contains(err.Error(), `provider "github" is not configured`) {
		t.Fatalf("listRepositories error = %v", err)
	}
}

func TestListRepositoriesReportsProviderFailure(t *testing.T) {
	config := &util.Config{RepositoryProviders: map[string]util.ConfigRepo{"github": {}}}
	_, err := captureOutput(t, func() error {
		return listRepositories("github", config, &util.Secrets{}, func(string, string, *util.Secrets) clients.RepositoryProvider {
			return listTestProvider{err: errors.New("request failed")}
		})
	})
	if err == nil || !strings.Contains(err.Error(), "[from=github] cannot get repos: request failed") {
		t.Fatalf("listRepositories error = %v", err)
	}
}

func TestRunListRejectsInvalidProvider(t *testing.T) {
	err := runList([]string{"--provider", "github-enterprise"})
	if err == nil || !strings.Contains(err.Error(), "--provider must be github, gitlab, or bitbucket") {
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
