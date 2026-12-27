package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCreateRepoRequiresPrivateVisibility(t *testing.T) {
	for _, tc := range []struct {
		provider RepositoryProvider
		field    string
		private  any
		other    string
	}{
		{&gitHubInstance, "private", true, `{"private":false}`},
		{&gitLabInstance, "visibility", "private", `{"visibility":"internal"}`},
		{&bitBucketInstance, "is_private", true, `{"is_private":false}`},
	} {
		t.Run(tc.provider.Name(), func(t *testing.T) {
			original := http.DefaultClient.Transport
			t.Cleanup(func() { http.DefaultClient.Transport = original })
			for _, reply := range []string{"private", tc.other, "{}"} {
				http.DefaultClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
					var request map[string]any
					if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
						t.Fatal(err)
					}
					if r.Method != "POST" || request[tc.field] != tc.private {
						t.Fatalf("expected private creation request, got %v", request)
					}
					body := reply
					if reply == "private" {
						data, _ := json.Marshal(map[string]any{tc.field: tc.private})
						body = string(data)
					}
					return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(body))}, nil
				})
				repo, err := tc.provider.CreateRepo("mirror_github_demo")
				if reply == "private" {
					if err != nil || repo == nil {
						t.Fatalf("private repository: %v", err)
					}
				} else if err == nil || repo != nil || !strings.Contains(err.Error(), "private") {
					t.Errorf("response %s: repo=%v error=%v", reply, repo, err)
				}
			}
		})
	}
}
