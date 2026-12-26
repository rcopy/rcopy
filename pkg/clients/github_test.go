package clients

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGitHubGetRepos(t *testing.T) {
	originalTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Path != "/user/repos" || r.URL.Query().Get("visibility") != "all" {
			t.Errorf("request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "token test-token" {
			t.Errorf("Authorization = %q", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`[{"name":"sample","clone_url":"https://github.com/me/sample.git","ssh_url":"git@github.com:me/sample.git"}]`)),
		}, nil
	})
	t.Cleanup(func() { http.DefaultClient.Transport = originalTransport })

	provider := &GitHub{urlBase: gitHubInstance.urlBase, Token: "test-token", Prototype: "http"}
	repos, err := provider.GetRepos()
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 || repos[0].Name != "sample" || repos[0].CloneURL != "https://github.com/me/sample.git" {
		t.Fatalf("GetRepos() = %#v", repos)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
