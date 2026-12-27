package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

type GitLab struct {
	urlBase       *url.URL
	User          string
	Token         string
	Prototype     string
	name          string
	remoteURLTmpl string
}

type glRepo struct {
	MarkedForDeletionOn string `json:"marked_for_deletion_on"`
	MarkedForDeletionAt string `json:"marked_for_deletion_at"`
	Visibility          string `json:"visibility"`
	Name                string `json:"name"`
	HttpURL             string `json:"http_url_to_repo"`
	SshURL              string `json:"ssh_url_to_repo"`
}

type glReq struct {
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
}

type GitLabFactory struct {
}

var gitLabInstance = GitLab{
	urlBase: &url.URL{
		Scheme: "https",
		Host:   "gitlab.com",
	},
	name:          "gitlab",
	remoteURLTmpl: "git@gitlab.com:%v/%v.git",
}

var GL_STATUSES = map[int]bool{200: true, 201: true, 202: true, 204: true}

var GitLabFactoryInstance = GitLabFactory{}

var _ RepositoryProvider = &gitLabInstance

var _ RepositoryProviderFactory = &GitLabFactoryInstance

func (gl *GitLab) GetRepos() ([]Repo, error) {
	const perPage = 100
	allRepos := []glRepo{}
	for page := 1; ; page++ {
		url := &url.URL{
			Scheme:   gl.urlBase.Scheme,
			Host:     gl.urlBase.Host,
			Path:     "/api/v4/projects",
			RawQuery: fmt.Sprintf("membership=true&per_page=%d&page=%d", perPage, page),
		}

		req := &http.Request{
			Method: "GET",
			URL:    url,
			Header: map[string][]string{},
		}
		req.Header.Set("PRIVATE-TOKEN", gl.Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
		}
		if ok, found := GL_STATUSES[resp.StatusCode]; !ok || !found {
			_ = resp.Body.Close()
			return nil, fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
		}

		byteArray, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
		}
		pageRepos := []glRepo{}
		if err := json.Unmarshal(byteArray, &pageRepos); err != nil {
			return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(byteArray), err)
		}
		allRepos = append(allRepos, pageRepos...)
		if nextPage := resp.Header.Get("X-Next-Page"); nextPage != "" {
			if parsedPage, err := strconv.Atoi(nextPage); err == nil && parsedPage > page {
				page = parsedPage - 1
			}
			continue
		}
		if len(pageRepos) < perPage {
			break
		}
	}

	return convertGitLabRepos(allRepos, gl.Prototype), nil
}

func (gl *GitLab) CreateRepo(name string) (*Repo, error) {
	url := &url.URL{
		Scheme: gl.urlBase.Scheme,
		Host:   gl.urlBase.Host,
		Path:   "/api/v4/projects",
	}

	fmt.Printf("create repo url: '%v'\n", url.String())

	glReq := &glReq{
		Name:       name,
		Visibility: "private",
	}

	body, err := json.Marshal(glReq)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal body: '%v', with error: '%v'", glReq, err)
	}

	req := &http.Request{
		Method: "POST",
		URL:    url,
		Header: map[string][]string{
			"Content-Type":  {"application/json"},
			"PRIVATE-TOKEN": {gl.Token},
		},
		Body: io.NopCloser(bytes.NewReader(body)),
	}
	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
	}

	if ok, found := GL_STATUSES[resp.StatusCode]; !ok || !found {
		return nil, fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
	}

	repo := glRepo{}
	var byteArray []byte

	byteArray, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
	}

	err = json.Unmarshal(byteArray, &repo)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(byteArray), err)
	}

	if repo.Visibility != "private" {
		return nil, fmt.Errorf("provider did not confirm private visibility for repository %q", name)
	}

	return convertGitLabRepo(repo, gl.Prototype), nil
}

func (gl *GitLab) RemoveRepo(name string) error {
	name, rawName := fullNameRepo(gl.User, name)
	url := &url.URL{
		Scheme: gl.urlBase.Scheme,
		Host:   gl.urlBase.Host,
		// see [net.url.EscapedPath]
		Path:    "/api/v4/projects/" + name,
		RawPath: "/api/v4/projects/" + rawName,
	}

	fmt.Printf("remove repo url: '%v'\n", url.String())

	req := &http.Request{
		Method: "DELETE",
		URL:    url,
		Header: map[string][]string{
			"PRIVATE-TOKEN": {gl.Token},
		},
	}

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
	}

	if ok, found := GL_STATUSES[resp.StatusCode]; !ok || !found {
		return fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
	}

	return nil
}

func (gl *GitLab) ExistsRepo(name string) (bool, *Repo, error) {
	return baseExistsRepo(gl, name)
}

func (gl *GitLab) Name() string {
	return gl.name
}

func (gl *GitLab) RemoteURL(name string) string {
	return fmt.Sprintf(gl.remoteURLTmpl, gl.User, name)
}

func convertGitLabRepos(gitlabRepos []glRepo, prototype string) []Repo {
	result := make([]Repo, 0, len(gitlabRepos))

	for _, repo := range gitlabRepos {
		if repo.MarkedForDeletionOn != "" || repo.MarkedForDeletionAt != "" {
			continue
		}
		result = append(result, *convertGitLabRepo(repo, prototype))
	}

	return result
}

func convertGitLabRepo(gitlabRepo glRepo, prototype string) *Repo {
	var cloneURL string

	switch prototype {
	case "http":
		cloneURL = gitlabRepo.HttpURL
	case "ssh":
		cloneURL = gitlabRepo.SshURL
	}

	return &Repo{
		Name:     gitlabRepo.Name,
		CloneURL: cloneURL,
	}
}

func fullNameRepo(user, name string) (string, string) {
	return user + "/" + name, user + "%2F" + name
}

func (glf *GitLabFactory) Create(
	user, token, prototype string) RepositoryProvider {

	gitLabInstance.User = user
	gitLabInstance.Token = token
	gitLabInstance.Prototype = prototype

	return &gitLabInstance
}
