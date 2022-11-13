package clients

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

type GitLab struct {
	URLFunc       func(user string) *url.URL
	User          string
	Token         string
	Prototype     string
	name          string
	remoteURLTmpl string
}

type glRepo struct {
	Name    string `json:"name"`
	HttpURL string `json:"http_url_to_repo"`
	SshURL  string `json:"ssh_url_to_repo"`
}

type GitLabFactory struct {
}

var gitLabInstance = GitLab{
	URLFunc: func(user string) *url.URL {
		return &url.URL{
			Scheme: "https",
			Host:   "gitlab.com",
			Path:   fmt.Sprintf("/api/v4/users/%v/projects", user),
		}
	},
	name:          "gitlab",
	remoteURLTmpl: "git@gitlab.com:%v/%v.git",
}

var GitLabFactoryInstance = GitLabFactory{}

var _ RepositoryProvider = &gitLabInstance

var _ RepositoryProviderFactory = &GitLabFactoryInstance

func (gl *GitLab) GetRepos() ([]Repo, error) {
	url := gl.URLFunc(gl.User)

	fmt.Printf("repos url: '%v'\n", url.String())
	req := &http.Request{
		Method: "GET",
		URL:    url,
		Header: map[string][]string{
			"Authorization": {fmt.Sprintf("token %v", gl.Token)},
			"PRIVATE-TOKEN": {gl.Token},
		},
	}
	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("execute request: '%v', with error: '%v'", req, err)
	}
	repos := []glRepo{}
	var bytes []byte

	bytes, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
	}

	err = json.Unmarshal(bytes, &repos)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(bytes), err)
	}

	return convertGitLabRepos(repos, gl.Prototype), nil
}

func (gl *GitLab) Name() string {
	return gl.name
}

func (gl *GitLab) RemoteURL(name string) string {
	return fmt.Sprintf(gl.remoteURLTmpl, gl.User, name)
}

func convertGitLabRepos(gitlabRepos []glRepo, prototype string) []Repo {
	result := make([]Repo, len(gitlabRepos))

	for i, glRepo := range gitlabRepos {
		result[i] = convertGitLabRepo(glRepo, prototype)
	}

	return result
}

func convertGitLabRepo(gitlabRepo glRepo, prototype string) Repo {
	var cloneURL string

	switch prototype {
	case "http":
		cloneURL = gitlabRepo.HttpURL
	case "ssh":
		cloneURL = gitlabRepo.SshURL
	}

	return Repo{
		Name:     gitlabRepo.Name,
		CloneURL: cloneURL,
	}
}

func (glf *GitLabFactory) Create(
	user, token, prototype string) RepositoryProvider {

	gitLabInstance.User = user
	gitLabInstance.Token = token
	gitLabInstance.Prototype = prototype

	return &gitLabInstance
}
