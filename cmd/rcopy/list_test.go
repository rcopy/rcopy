package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/internal/keychain"
	"github.com/rcopy/rcopy/internal/provider"
)

func TestListRepositoriesListsAllReposFromSelectedProvider(t *testing.T) {
	providers := []keychain.Credentials{{Provider: "github"}}
	createProvider := func(keychain.Credentials) ([]provider.Repo, error) {
		return []provider.Repo{
			{Name: "zulu", CloneURL: "https://github.com/me/zulu.git"},
			{Name: "alpha", CloneURL: "https://github.com/me/alpha.git"},
		}, nil
	}

	var output bytes.Buffer
	err := listRepositories(providers, "text", "", nil, createProvider, &output)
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
	err := listRepositories(providers, "text", file, nil, func(keychain.Credentials) ([]provider.Repo, error) {
		return nil, errors.New("request failed")
	}, &output)
	if err == nil || !strings.Contains(err.Error(), "[from=github] cannot list repositories: request failed") {
		t.Fatalf("listRepositories error = %v", err)
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no export after provider failure, got %v", err)
	}
}

func TestListRepositoriesJSONUsesSharedProviderStructure(t *testing.T) {
	providers := []keychain.Credentials{{Provider: "gitlab"}, {Provider: "github"}}
	createProvider := func(c keychain.Credentials) ([]provider.Repo, error) {
		name := c.Provider
		return []provider.Repo{{Name: name + "-repo", CloneURL: "url-" + name}}, nil
	}
	var output bytes.Buffer
	if err := listRepositories(providers, "json", "", nil, createProvider, &output); err != nil {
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
			create := func(keychain.Credentials) ([]provider.Repo, error) {
				if tc.provider == "gitlab" {
					return nil, nil
				}
				return []provider.Repo{{Name: "demo", CloneURL: "private-url"}}, nil
			}
			var out bytes.Buffer
			if err := listRepositories(providers, "json", file, nil, create, &out); err != nil {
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
			if r.URL.Path == "/user" {
				body = `{"login":"me"}`
				break
			}
			if r.Header.Get("Authorization") != "token gh" {
				t.Fatal("missing github token")
			}
			body = `[{"name":"demo","clone_url":"https://github.com/me/demo.git"}]`
		case "gitlab.com":
			if r.URL.Path == "/api/v4/user" {
				body = `{"username":"me"}`
				break
			}
			if r.Header.Get("PRIVATE-TOKEN") != "gl" {
				t.Fatal("missing gitlab token")
			}
			body = `[{"name":"Demo Project","http_url_to_repo":"https://gitlab.com/acme/platform/demo.git"}]`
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
	if err != nil || !strings.Contains(out, "https://github.com/me/demo.git") || !strings.Contains(out, "https://gitlab.com/acme/platform/demo.git") {
		t.Fatalf("%v %s", err, out)
	}
	if err := runList([]string{"--provider", "bb"}); err == nil || !strings.Contains(err.Error(), "keychain set --provider bitbucket") {
		t.Fatalf("missing username: %v", err)
	}
	jsonOut, err := captureOutput(t, func() error {
		return runList([]string{"--format", "json", "--default-target", "gl", "--default-target", "bitbucket"})
	})
	if err != nil || !json.Valid([]byte(jsonOut)) || strings.Count(jsonOut, `"destinations":["bitbucket","gitlab"]`) != 2 {
		t.Fatalf("JSON %q, error %v", jsonOut, err)
	}
	table, err := captureOutput(t, func() error {
		return runList([]string{"--provider", "gh", "--default-target", "GL"})
	})
	if err != nil || !strings.Contains(table, "TARGET\n") || !strings.HasSuffix(table, "gitlab\n") {
		t.Fatalf("table %q, error %v", table, err)
	}
	table, err = captureOutput(t, func() error {
		return runList([]string{"--provider", "gh", "--default-target", "gl", "--default-target", "bitbucket", "--default-target", "GitLab"})
	})
	if err != nil || !strings.HasSuffix(table, "bitbucket, gitlab\n") {
		t.Fatalf("table %q, error %v", table, err)
	}
	exported, err := captureOutput(t, func() error {
		return runList([]string{"--format", "json", "--output", "repos.yaml", "--default-target", "gl", "--default-target", "bitbucket"})
	})
	if err != nil || exported != jsonOut {
		t.Fatalf("export changed stdout: %v %q", err, exported)
	}
	data, err := os.ReadFile("repos.yaml")
	if strings.Count(string(data), "owner:") != 1 || !strings.Contains(string(data), "owner: acme/platform") || strings.Count(string(data), "name: demo") != 2 || !strings.Contains(exported, `"owner":"acme/platform"`) {
		t.Fatalf("unexpected owner or slug: %s %s", data, exported)
	}
	if err != nil || strings.Count(string(data), "  destinations:\n  - bitbucket\n  - gitlab\n") != 2 {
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

func TestListProviderFailureExit(t *testing.T) {
	if os.Getenv("RCOPY_TEST_LIST_FAILURE") == "1" {
		store.Get = func(_, _ string) (string, error) { return "test-token", nil }
		http.DefaultTransport = authTransport(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("provider unavailable")
		})
		os.Args = []string{"rcopy", "list", "--provider", "gh", "--format", "json"}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestListProviderFailureExit$")
	cmd.Env = append(os.Environ(), "RCOPY_TEST_LIST_FAILURE=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || len(stdout) != 0 {
		t.Fatalf("want exit 1 and empty stdout, got %v, stdout %q", err, stdout)
	}
	for _, want := range []string{"github", "cannot list repositories", "provider unavailable"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr %q missing %q", stderr.String(), want)
		}
	}
}

func TestListReportsOutputFailure(t *testing.T) {
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	err := listRepositories(nil, "json", "", nil, nil, writer)
	if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), "cannot write repository list to stdout") {
		t.Fatalf("unexpected output error: %v", err)
	}
}
