package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type GitHub struct {
	urlBase       *url.URL
	User          string
	Token         string
	Prototype     string
	name          string
	remoteURLTmpl string
}

type ghRepo struct {
	Private bool   `json:"private"`
	Name    string `json:"name"`
	HttpURL string `json:"clone_url"`
	SshURL  string `json:"ssh_url"`
}

type ghReq struct {
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
	Private    bool   `json:"private"`
}

type GitHubFactory struct {
}

var gitHubInstance = GitHub{
	urlBase: &url.URL{
		Scheme: "https",
		Host:   "api.github.com",
	},
	name:          "github",
	remoteURLTmpl: "git@github.com:%v/%v.git",
}

var GH_STATUSES = map[int]bool{200: true, 201: true, 202: true, 204: true}

var GitHubFactoryInstance = GitHubFactory{}

var _ RepositoryProvider = &gitHubInstance

var _ RepositoryProviderFactory = &GitHubFactoryInstance

func (gh *GitHub) GetRepos() ([]Repo, error) {
	const perPage = 100
	allRepos := []ghRepo{}
	for page := 1; ; page++ {
		url := &url.URL{
			Scheme:   gh.urlBase.Scheme,
			Host:     gh.urlBase.Host,
			Path:     "/user/repos",
			RawQuery: fmt.Sprintf("visibility=all&per_page=%d&page=%d", perPage, page),
		}

		req := &http.Request{
			Method: "GET",
			URL:    url,
			Header: map[string][]string{
				"Authorization": {fmt.Sprintf("token %v", gh.Token)},
				"Accept":        {"application/vnd.github.v3+json"},
			},
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
		}
		if ok, found := GH_STATUSES[resp.StatusCode]; !ok || !found {
			_ = resp.Body.Close()
			return nil, fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
		}

		byteArray, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
		}
		pageRepos := []ghRepo{}
		if err := json.Unmarshal(byteArray, &pageRepos); err != nil {
			return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(byteArray), err)
		}
		allRepos = append(allRepos, pageRepos...)
		if len(pageRepos) < perPage {
			break
		}
	}

	return convertGitHubRepos(allRepos, gh.Prototype), nil
}

func (gh *GitHub) CreateRepo(name string) (*Repo, error) {
	url := &url.URL{
		Scheme: gh.urlBase.Scheme,
		Host:   gh.urlBase.Host,
		Path:   "/user/repos",
	}

	fmt.Printf("create repo url: '%v'\n", url.String())

	ghReq := &ghReq{
		Name:       name,
		Visibility: "private",
		Private:    true,
	}

	body, err := json.Marshal(ghReq)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal body: '%v' with error: '%v'", ghReq, err)
	}
	req := &http.Request{
		Method: "POST",
		URL:    url,
		Header: map[string][]string{
			"Content-Type":  {"application/json"},
			"Authorization": {fmt.Sprintf("token %v", gh.Token)},
			"Accept":        {"application/vnd.github.v3+json"},
		},
		Body: io.NopCloser(bytes.NewReader(body)),
	}
	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
	}

	if ok, found := GH_STATUSES[resp.StatusCode]; !ok || !found {
		return nil, fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
	}
	repos := ghRepo{}
	var byteArray []byte

	byteArray, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
	}

	err = json.Unmarshal(byteArray, &repos)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(byteArray), err)
	}

	if !repos.Private {
		return nil, fmt.Errorf("provider did not confirm private visibility for repository %q", name)
	}

	return convertGitHubRepo(repos, gh.Prototype), nil

}

func (gh *GitHub) RemoveRepo(name string) error {
	url := &url.URL{
		Scheme: gh.urlBase.Scheme,
		Host:   gh.urlBase.Host,
		Path:   fmt.Sprintf("/repos/%v/%v", gh.User, name),
	}

	fmt.Printf("remove repo url: '%v'\n", url.String())

	req := &http.Request{
		Method: "DELETE",
		URL:    url,
		Header: map[string][]string{
			"Authorization": {fmt.Sprintf("token %v", gh.Token)},
			"Accept":        {"application/vnd.github.v3+json"},
		},
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
	}

	if ok, found := GH_STATUSES[resp.StatusCode]; !ok || !found {
		return fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
	}

	return nil
}

func (gh *GitHub) ExistsRepo(name string) (bool, *Repo, error) {
	return baseExistsRepo(gh, name)
}

func (gh *GitHub) Name() string {
	return gh.name
}

func (gh *GitHub) RemoteURL(name string) string {
	return fmt.Sprintf(gh.remoteURLTmpl, gh.User, name)
}

func convertGitHubRepos(githubRepos []ghRepo, protoype string) []Repo {
	result := make([]Repo, len(githubRepos))

	for i, ghRepo := range githubRepos {
		result[i] = *convertGitHubRepo(ghRepo, protoype)
	}

	return result
}

func convertGitHubRepo(githubRepo ghRepo, prototype string) *Repo {
	var cloneURL string

	switch prototype {
	case "http":
		cloneURL = githubRepo.HttpURL
	case "ssh":
		cloneURL = githubRepo.SshURL
	}

	return &Repo{
		Name:     githubRepo.Name,
		CloneURL: cloneURL,
	}
}

func (ghf *GitHubFactory) Create(
	user, token, prototype string) RepositoryProvider {

	gitHubInstance.User = user
	gitHubInstance.Token = token
	gitHubInstance.Prototype = prototype

	return &gitHubInstance
}
