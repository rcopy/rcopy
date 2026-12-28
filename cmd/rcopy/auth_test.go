package main

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/internal/keychain"
)

type authTransport func(*http.Request) (*http.Response, error)

func (f authTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGitHubLoginPermissions(t *testing.T) {
	originalGet, originalTransport := store.Get, http.DefaultTransport
	t.Cleanup(func() { store.Get, http.DefaultTransport = originalGet, originalTransport })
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
			store.Get = func(service, key string) (string, error) {
				if service != keychain.Service || key != "github.token" {
					t.Fatalf("lookup %s/%s", service, key)
				}
				return token, nil
			}
			http.DefaultTransport = authTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method != "GET" || r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "Bearer "+token {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				}
				h := http.Header{}
				status, body := 0, "{}"
				switch r.URL.Path {
				case "/user":
					status = tc.userStatus
					if tc.name == "classic" {
						h.Set("GitHub-Authentication-Token-Expiration", "2030-05-01 18:30:00 UTC")
					}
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
			if err != nil || (tc.scopes != "" && !strings.Contains(out, "Granted scopes: "+tc.scopes)) || strings.Contains(out, token) {
				t.Fatalf("%v %q", err, out)
			}
			want := "Token expires: unavailable"
			if tc.name == "classic" {
				want = "Granted scopes: read:user, repo\n\nToken expires: 2030-05-01 ("
			}
			if !strings.Contains(out, want) {
				t.Error(out)
			}
			checkReport(t, out, "GitHub", tc.list, tc.read, tc.write, tc.create, tc.ready)
			if tc.name == "fine grained" && !strings.Contains(out, "Repository creation (write)") {
				t.Error(out)
			}
			if tc.name == "classic" && !strings.Contains(out, "me/sample (main)") {
				t.Error(out)
			}
		})
	}
}

func testProviderLogin(t *testing.T, provider string, transport authTransport) (string, error) {
	t.Helper()
	get, rt := store.Get, http.DefaultTransport
	t.Cleanup(func() { store.Get, http.DefaultTransport = get, rt })
	store.Get = func(service, key string) (string, error) {
		if service == keychain.Service && key == provider+".token" {
			return "test-token", nil
		}
		if provider == "bitbucket" && key == "bitbucket.username" {
			return "team", nil
		}
		t.Fatalf("unexpected key %s", key)
		return "", nil
	}
	http.DefaultTransport = transport
	return captureOutput(t, func() error { return runAuth([]string{"login", "--provider", provider}) })
}

func checkReport(t *testing.T, out, provider, list, read, write, create, ready string) {
	t.Helper()
	_, expiration, found := strings.Cut(out, "\n\nToken expires: ")
	_, after, _ := strings.Cut(expiration, "\n")
	if !found || !strings.HasPrefix(after, "\n") || strings.Contains(out, "\n\n\n") {
		t.Errorf("unexpected expiration spacing: %q", out)
	}
	normalized := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"List repositories " + list, "Read repository " + read, "Write to repository " + write, "Create repository " + create} {
		if !strings.Contains(normalized, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if !strings.HasPrefix(out, provider+" authentication successful\n\n") || !strings.HasSuffix(out, "\n\nToken ready: "+ready+"\n") || strings.Contains(out, "test-token") {
		t.Error(out)
	}
}

func TestBitbucketLoginPermissions(t *testing.T) {
	const apiWrite = "read:repository:bitbucket, write:repository:bitbucket"
	const api = "read:repository:bitbucket, admin:repository:bitbucket, write:repository:bitbucket"
	const all = "repository:write, repository:admin"
	for _, tc := range []struct{ name, scopes, read, write, create, ready string }{
		{"api token", api, "YES", "YES", "YES", "YES"},
		{"api without admin", apiWrite, "YES", "YES", "NO", "NO"},
		{"ready", all, "YES", "YES", "YES", "YES"},
		{"without admin", "repository:write", "YES", "YES", "NO", "NO"},
		{"missing scopes", "", "YES", "NO", "NO", "NO"},
		{"no push", all, "YES", "NO", "YES", "NO"},
		{"empty", all, "NO", "NO", "YES", "NO"},
		{"read denied", all, "NO", "YES", "YES", "NO"},
		{"rejected", "", "", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := testProviderLogin(t, "bitbucket", func(r *http.Request) (*http.Response, error) {
				if r.Method != "GET" || r.URL.Host != "api.bitbucket.org" || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Fatal(r.URL)
				}
				status, body := 200, "{}"
				switch r.URL.Path {
				case "/2.0/repositories/team":
					body = `{"values":[{"slug":"demo","mainbranch":{"name":"main"}}]}`
					if tc.name == "rejected" {
						status = 401
					}
					if tc.name == "empty" || tc.name == "no push" && r.URL.Query().Get("role") == "contributor" {
						body = `{"values":[]}`
					}
				case "/2.0/repositories/team/demo/src/main/":
					if tc.name == "read denied" {
						status = 403
					}
				default:
					t.Fatal(r.URL)
				}
				h := http.Header{}
				h.Set("X-OAuth-Scopes", tc.scopes)
				return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			if tc.name == "rejected" {
				if err == nil || out != "" {
					t.Fatal(err, out)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, "\nToken expires: unavailable\n") {
				t.Error(out)
			}
			checkReport(t, out, "Bitbucket", "YES", tc.read, tc.write, tc.create, tc.ready)
			if strings.HasPrefix(tc.name, "api ") {
				report := strings.Join(strings.Fields(out), " ")
				for _, want := range []string{"List repositories YES read:repository:bitbucket", "Read repository YES read:repository:bitbucket", "Write to repository YES write:repository:bitbucket", "Create repository " + tc.create + " admin:repository:bitbucket"} {
					if !strings.Contains(report, want) {
						t.Errorf("missing %q in %s", want, out)
					}
				}
			} else if !strings.Contains(out, "repository:admin") {
				t.Error(out)
			}
		})
	}
}

func TestGitLabLoginPermissions(t *testing.T) {
	for _, tc := range []struct{ name, list, read, write, create, ready string }{
		{"ready", "YES", "YES", "YES", "YES", "YES"},
		{"protected", "YES", "YES", "NO", "YES", "NO"},
		{"no creation", "YES", "YES", "YES", "NO", "NO"},
		{"repository write", "YES", "YES", "YES", "NO", "NO"},
		{"read only", "YES", "YES", "NO", "NO", "NO"},
		{"no scopes", "YES", "YES", "NO", "NO", "NO"},
		{"empty", "YES", "NO", "NO", "YES", "NO"},
		{"list denied", "NO", "NO", "NO", "YES", "NO"},
		{"read denied", "YES", "NO", "YES", "YES", "NO"},
		{"rejected", "", "", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := testProviderLogin(t, "gitlab", func(r *http.Request) (*http.Response, error) {
				if r.Method != "GET" || r.URL.Host != "gitlab.com" || r.Header.Get("PRIVATE-TOKEN") != "test-token" {
					t.Fatal(r.URL)
				}
				status, body := 200, "{}"
				switch r.URL.EscapedPath() {
				case "/api/v4/user":
					body = `{"can_create_project":true}`
					if tc.name == "rejected" {
						status = 401
					}
					if tc.name == "no creation" {
						body = `{"can_create_project":false}`
					}
				case "/api/v4/personal_access_tokens/self":
					body = `{"scopes":["api"]}`
					switch tc.name {
					case "ready":
						body = `{"scopes":["api"],"expires_at":"2030-05-01"}`
					case "protected":
						body = `{"scopes":["api"],"expires_at":null}`
					case "repository write":
						body = `{"scopes":["read_api","write_repository"]}`
					case "read only":
						body = `{"scopes":["read_api"]}`
					case "no scopes":
						status = 403
					}
				case "/api/v4/projects":
					if r.URL.Query().Get("active") != "true" || r.URL.Query().Get("membership") != "true" {
						t.Fatal(r.URL)
					}
					body = `[{"id":42,"path_with_namespace":"me/demo","default_branch":"dev/main","namespace":{"kind":"user"}}]`
					if tc.name == "empty" {
						body = "[]"
					}
					if tc.name == "list denied" {
						status = 403
					}
				case "/api/v4/projects/42/repository/tree":
					if r.URL.Query().Get("ref") != "dev/main" {
						t.Fatal(r.URL)
					}
					if tc.name == "read denied" {
						status = 403
					}
				case "/api/v4/projects/42/repository/branches/dev%2Fmain":
					body = `{"can_push":true}`
					if tc.name == "protected" {
						body = `{"can_push":false}`
					}
				default:
					t.Fatal(r.URL)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			if tc.name == "rejected" {
				if err == nil || out != "" {
					t.Fatal(err, out)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := "Token expires: unavailable"
			if tc.name == "ready" {
				want = "Granted scopes: api\n\nToken expires: 2030-05-01 ("
			}
			if !strings.Contains(out, want) {
				t.Error(out)
			}
			checkReport(t, out, "GitLab", tc.list, tc.read, tc.write, tc.create, tc.ready)
			if tc.name == "ready" && (!strings.Contains(out, "Granted scopes: api") || !strings.Contains(out, "Repository: me/demo (dev/main)")) {
				t.Error(out)
			}
		})
	}
}

func TestAuthFailureExit(t *testing.T) {
	get, transport := store.Get, http.DefaultTransport
	t.Cleanup(func() { store.Get, http.DefaultTransport = get, transport })
	http.DefaultTransport = authTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusUnauthorized, Body: http.NoBody}, nil
	})
	args := []string{"auth", "login", "--provider", "gh"}
	t.Run("missing", func(t *testing.T) {
		store.Get = func(string, string) (string, error) { return "", nil }
		checkCommandFailure(t, args, "GitHub token is not set; run rcopy keychain set --provider github")
	})
	t.Run("rejected", func(t *testing.T) {
		store.Get = func(string, string) (string, error) { return "test-secret", nil }
		checkCommandFailure(t, args, "GitHub authentication failed: HTTP 401 Unauthorized. Check that the stored token is valid and has not expired.")
	})
}
