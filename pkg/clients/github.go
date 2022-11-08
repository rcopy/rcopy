package clients

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

type GitHub struct {
	URL       *url.URL
	Token     string
	CloneType string
}

type GHRepo struct {
	Name    string `json:"name"`
	HttpURL string `json:"clone_url"`
	SshURL  string `json:"ssh_url"`
}

var GitHubInstance = GitHub{
	URL: &url.URL{
		Scheme:   "https",
		Host:     "api.github.com",
		Path:     "/user/repos",
		RawQuery: "visibility=all",
	},
}

func (gh *GitHub) GetRepos() ([]Repo, error) {
	fmt.Printf("repos url: '%v'\n", gh.URL.String())
	req := &http.Request{
		Method: "GET",
		URL:    gh.URL,
		Header: map[string][]string{
			"Authorization": {fmt.Sprintf("token %v", gh.Token)},
			"Accept":        {"application/vnd.github.v3+json"},
		},
	}
	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("execute request: '%v', with error: '%v'", req, err)
	}
	repos := []GHRepo{}
	var bytes []byte

	bytes, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
	}

	err = json.Unmarshal(bytes, &repos)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(bytes), err)
	}

	return convertGitHubRepos(repos, gh.CloneType), nil
}

func convertGitHubRepos(githubRepos []GHRepo, cloneType string) []Repo {
	result := make([]Repo, len(githubRepos))

	for i, ghRepo := range githubRepos {
		result[i] = convertGitHubRepo(ghRepo, cloneType)
	}

	return result
}

func convertGitHubRepo(githubRepo GHRepo, cloneType string) Repo {
	var cloneURL string

	switch cloneType {
	case "http":
		cloneURL = githubRepo.HttpURL
	case "ssh":
		cloneURL = githubRepo.SshURL
	}

	return Repo{
		Name:     githubRepo.Name,
		CloneURL: cloneURL,
	}
}
