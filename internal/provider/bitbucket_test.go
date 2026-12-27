package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestBitbucketGetReposFollowsNextPage(t *testing.T) {
	var requestedURLs []string
	originalTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Path != "/2.0/repositories/my-workspace" || r.URL.Query().Get("role") != "" || r.URL.Query().Get("pagelen") != "100" {
			t.Errorf("request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		requestedURLs = append(requestedURLs, r.URL.String())
		body := `{"values":[{"name":"second","links":{"clone":[{"name":"https","href":"https://bitbucket.org/me/second.git"}]}}]}`
		if len(requestedURLs) == 1 {
			if got := r.URL.Query().Get("pagelen"); got != "100" {
				t.Errorf("pagelen = %q", got)
			}
			body = `{"next":"https://api.bitbucket.org/2.0/repositories/my-workspace?pagelen=100&page=2","values":[{"name":"first","links":{"clone":[{"name":"https","href":"https://bitbucket.org/me/first.git"}]}}]}`
		} else if r.URL.Query().Get("page") != "2" {
			t.Errorf("next request query = %q", r.URL.RawQuery)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
	t.Cleanup(func() { http.DefaultClient.Transport = originalTransport })

	provider := &BitBucket{urlBase: bitBucketInstance.urlBase, User: "my-workspace", Token: "test-token", Prototype: "http"}
	repos, err := provider.GetRepos()
	if err != nil {
		t.Fatal(err)
	}
	if len(requestedURLs) != 2 {
		t.Fatalf("requests = %v", requestedURLs)
	}
	if len(repos) != 2 || repos[0].Name != "first" || repos[1].Name != "second" {
		t.Fatalf("GetRepos() = %#v", repos)
	}
}
