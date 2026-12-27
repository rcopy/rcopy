package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGitLabGetReposFetchesAllPages(t *testing.T) {
	var requestedPages []string
	originalTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v4/projects" || r.URL.Query().Get("membership") != "true" || r.URL.Query().Get("per_page") != "100" {
			t.Errorf("request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "test-token" {
			t.Errorf("PRIVATE-TOKEN = %q", got)
		}
		page := r.URL.Query().Get("page")
		requestedPages = append(requestedPages, page)
		body := `[ {"name":"second","http_url_to_repo":"https://gitlab.com/me/second.git"} ]`
		header := http.Header{}
		if page == "1" {
			body = `[
				{"name":"pending","marked_for_deletion_on":"2030-01-01"},
				{"name":"legacy","marked_for_deletion_at":"2030-01-01"},
				{"name":"first","archived":true,"marked_for_deletion_on":null,"http_url_to_repo":"https://gitlab.com/me/first.git"}
			]`
			header.Set("X-Next-Page", "2")
		} else if page != "2" {
			t.Errorf("unexpected page = %q", page)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     header,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
	t.Cleanup(func() { http.DefaultClient.Transport = originalTransport })

	provider := &GitLab{urlBase: gitLabInstance.urlBase, User: "my-user", Token: "test-token", Prototype: "http"}
	repos, err := provider.GetRepos()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(requestedPages, ",") != "1,2" {
		t.Fatalf("requested pages = %v", requestedPages)
	}
	if len(repos) != 2 || repos[0].Name != "first" || repos[1].Name != "second" {
		t.Fatalf("GetRepos() = %#v", repos)
	}
}
