package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type githubTransport func(*http.Request) (*http.Response, error)

func (f githubTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGitHubLoginPermissions(t *testing.T) {
	originalGet, originalTransport := keychainGet, http.DefaultTransport
	t.Cleanup(func() { keychainGet, http.DefaultTransport = originalGet, originalTransport })
	const repo = `[{"full_name":"me/sample","default_branch":"main","permissions":{"push":true}}]`
	for _, tc := range []struct {
		name, scopes, repos                string
		userStatus, listStatus, readStatus int
		list, read, write, create, ready   string
	}{
		{"classic", "read:user, repo", repo, 200, 200, 200, "YES", "YES", "YES", "YES", "YES"},
		{"read denied", "repo", repo, 200, 200, 403, "YES", "NO", "YES", "YES", "NO"},
		{"push denied", "repo", strings.Replace(repo, "true", "false", 1), 200, 200, 200, "YES", "YES", "NO", "YES", "NO"},
		{"public only", "public_repo", repo, 200, 200, 200, "YES", "YES", "NO", "NO", "NO"},
		{"fine grained", "", repo, 200, 200, 200, "YES", "YES", "NO", "NO", "NO"},
		{"empty", "repo", "[]", 200, 200, 0, "YES", "NO", "NO", "YES", "NO"},
		{"list denied", "repo", "", 200, 403, 0, "NO", "NO", "NO", "YES", "NO"},
		{"rejected", "", "", 401, 0, 0, "", "", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := "ghp_test"
			if tc.name == "fine grained" {
				token = "github_pat_test"
			}
			keychainGet = func(service, key string) (string, error) {
				if service != keychainService || key != "github.token" {
					t.Fatalf("lookup %s/%s", service, key)
				}
				return token, nil
			}
			http.DefaultTransport = githubTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method != "GET" || r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "Bearer "+token {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				}
				h := http.Header{}
				status, body := 0, "{}"
				switch r.URL.Path {
				case "/user":
					status = tc.userStatus
					if tc.scopes != "" {
						h.Set("X-OAuth-Scopes", tc.scopes)
					}
				case "/user/repos":
					status, body = tc.listStatus, tc.repos
				case "/repos/me/sample/contents/":
					status, body = tc.readStatus, "[]"
				}
				if status == 0 {
					t.Fatalf("unexpected request %s", r.URL)
				}
				return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			out, err := captureOutput(t, func() error { return runAuth([]string{"login", "--provider", "github"}) })
			if tc.userStatus == 401 {
				if err == nil || !strings.Contains(err.Error(), "GitHub authentication failed") || out != "" {
					t.Fatalf("%v %q", err, out)
				}
				return
			}
			if err != nil || !strings.HasSuffix(out, "Token ready: "+tc.ready+"\n") || strings.Contains(out, token) {
				t.Fatalf("%v %q", err, out)
			}
			normalized := strings.Join(strings.Fields(out), " ")
			for _, want := range []string{"GitHub authentication successful", "List repositories " + tc.list, "Read repository " + tc.read, "Write to repository " + tc.write, "Create repository " + tc.create, tc.scopes} {
				if !strings.Contains(normalized, want) {
					t.Errorf("missing %q in %s", want, out)
				}
			}
			if tc.name == "fine grained" && !strings.Contains(out, "Repository creation (write)") {
				t.Error(out)
			}
			if tc.name == "classic" && !strings.Contains(out, "me/sample (main)") {
				t.Error(out)
			}
		})
	}
}

func TestAuthLoginChecksStoredGitLabToken(t *testing.T) {
	originalGet, originalCheck := keychainGet, checkGitLabToken
	t.Cleanup(func() {
		keychainGet = originalGet
		checkGitLabToken = originalCheck
	})
	keychainGet = func(service, key string) (string, error) {
		if service != keychainService || key != "gitlab.token" {
			t.Fatalf("keychain lookup = %q/%q", service, key)
		}
		return "test-token", nil
	}
	checkGitLabToken = func(token string) error {
		if token != "test-token" {
			t.Fatalf("checked token = %q", token)
		}
		return nil
	}
	output, err := captureOutput(t, func() error {
		return runAuth([]string{"login", "--provider", "gitlab"})
	})
	if err != nil || !strings.Contains(output, "GitLab authentication successful") {
		t.Fatalf("runAuth error=%v output=%q", err, output)
	}
}

func TestAuthLoginChecksStoredBitbucketCredentials(t *testing.T) {
	originalGet, originalCheck := keychainGet, checkBitbucketToken
	t.Cleanup(func() {
		keychainGet = originalGet
		checkBitbucketToken = originalCheck
	})
	keychainGet = func(service, key string) (string, error) {
		if service != keychainService {
			t.Fatalf("keychain service = %q", service)
		}
		switch key {
		case "bitbucket.username":
			return "test-workspace", nil
		case "bitbucket.token":
			return "test-token", nil
		default:
			t.Fatalf("unexpected keychain key %q", key)
			return "", nil
		}
	}
	checkBitbucketToken = func(username, token string) error {
		if username != "test-workspace" || token != "test-token" {
			t.Fatalf("checked credentials = %q/%q", username, token)
		}
		return nil
	}
	output, err := captureOutput(t, func() error {
		return runAuth([]string{"login", "--provider", "bitbucket"})
	})
	if err != nil || !strings.Contains(output, "Bitbucket authentication successful") {
		t.Fatalf("runAuth error=%v output=%q", err, output)
	}
}
