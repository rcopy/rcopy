package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGitHubGetRepos(t *testing.T) {
	firstPage := make([]ghRepo, 100)
	for i := range firstPage {
		firstPage[i] = ghRepo{Name: "first-page", HttpURL: "https://github.com/me/first-page.git"}
	}
	firstBody, _ := json.Marshal(firstPage)
	secondBody := []byte(`[{"name":"second-page","clone_url":"https://github.com/me/second-page.git"}]`)
	var requestedPages []string
	originalTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Path != "/user/repos" || r.URL.Query().Get("visibility") != "all" || r.URL.Query().Get("per_page") != "100" {
			t.Errorf("request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		page := r.URL.Query().Get("page")
		requestedPages = append(requestedPages, page)
		if got := r.Header.Get("Authorization"); got != "token test-token" {
			t.Errorf("Authorization = %q", got)
		}
		body := firstBody
		if page == "2" {
			body = secondBody
		} else if page != "1" {
			t.Errorf("unexpected page = %q", page)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(string(body))),
		}, nil
	})
	t.Cleanup(func() { http.DefaultClient.Transport = originalTransport })

	provider := &GitHub{urlBase: gitHubInstance.urlBase, Token: "test-token", Prototype: "http"}
	repos, err := provider.GetRepos()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(requestedPages, ",") != "1,2" {
		t.Fatalf("requested pages = %v", requestedPages)
	}
	if len(repos) != 101 || repos[0].Name != "first-page" || repos[100].Name != "second-page" {
		t.Fatalf("GetRepos() returned %d repos, last = %#v", len(repos), repos[len(repos)-1])
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
