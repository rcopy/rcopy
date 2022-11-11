package clients

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

type GitHub struct {
	URL           *url.URL
	User          string
	Token         string
	CloneType     string
	name          string
	remoteURLTmpl string
}

type ghRepo struct {
	Name    string `json:"name"`
	HttpURL string `json:"clone_url"`
	SshURL  string `json:"ssh_url"`
}

type GitHubFactory struct {
}

var gitHubInstance = GitHub{
	URL: &url.URL{
		Scheme:   "https",
		Host:     "api.github.com",
		Path:     "/user/repos",
		RawQuery: "visibility=all",
	},
	name:          "github",
	remoteURLTmpl: "git@github.com:%v/%v.git",
}

var GitHubFactoryInstance = GitHubFactory{}

var _ RepositoryProvider = &gitHubInstance

var _ RepositoryProviderFactory = &GitHubFactoryInstance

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
	repos := []ghRepo{}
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

func (gh *GitHub) Name() string {
	return gh.name
}

func (gh *GitHub) RemoteURL(name string) string {
	return fmt.Sprintf(gh.remoteURLTmpl, gh.User, name)
}

func convertGitHubRepos(githubRepos []ghRepo, cloneType string) []Repo {
	result := make([]Repo, len(githubRepos))

	for i, ghRepo := range githubRepos {
		result[i] = convertGitHubRepo(ghRepo, cloneType)
	}

	return result
}

func convertGitHubRepo(githubRepo ghRepo, cloneType string) Repo {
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

func (ghf *GitHubFactory) Create(
	user, token, cloneType string) RepositoryProvider {

	gitHubInstance.User = user
	gitHubInstance.Token = token
	gitHubInstance.CloneType = cloneType

	return &gitHubInstance
}
