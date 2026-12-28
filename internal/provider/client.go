package provider

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/rcopy/rcopy/internal/keychain"
)

func New(credentials keychain.Credentials) RepositoryProvider {
	var factory RepositoryProviderFactory
	switch credentials.Provider {
	case "github":
		factory = &GitHubFactoryInstance
	case "gitlab":
		factory = &GitLabFactoryInstance
	case "bitbucket":
		factory = &BitBucketFactoryInstance
	default:
		panic("unknown provider: " + credentials.Provider)
	}
	return factory.Create(credentials.Username, credentials.Token, "http")
}

func GitIdentity(c keychain.Credentials) (owner, username, host string, err error) {
	var user struct{ Login, Username string }
	owner, username, host = c.Username, "x-token-auth", "bitbucket.org"
	switch c.Provider {
	case "github":
		_, err = githubGet(c.Token, "/user", &user)
		owner, username, host = user.Login, "x-access-token", "github.com"
	case "gitlab":
		_, err = authGet("https://gitlab.com/api/v4/user", http.Header{"Private-Token": {c.Token}}, &user)
		owner, username, host = user.Username, "oauth2", "gitlab.com"
	}
	if err != nil {
		return "", "", "", err
	}
	if owner == "" {
		return "", "", "", errors.New("missing account name")
	}
	return owner, username, host, nil
}

func Login(c keychain.Credentials) (Report, error) {
	switch c.Provider {
	case "github":
		return loginGitHub(c.Token)
	case "gitlab":
		return loginGitLab(c.Token)
	case "bitbucket":
		return loginBitbucket(c.Username, c.Token)
	default:
		return Report{}, errors.New("unknown provider: " + c.Provider)
	}
}

func List(c keychain.Credentials) ([]Repo, error) {
	owner, _, host, err := GitIdentity(c)
	if err != nil {
		return nil, err
	}
	return Repositories(New(c), owner, host)
}

func Repositories(client RepositoryProvider, owner, host string) ([]Repo, error) {
	repos, err := client.GetRepos()
	if err != nil {
		return nil, err
	}
	for i := range repos {
		if err := repos[i].Resolve(owner, host); err != nil {
			return nil, err
		}
	}
	return repos, nil
}

func (r *Repo) Resolve(account, host string) error {
	u, err := url.Parse(r.CloneURL)
	if err != nil || u.Scheme != "https" || u.Host != host || !fs.ValidPath(strings.TrimPrefix(u.Path, "/")) {
		return fmt.Errorf("unexpected clone URL for %s", r.Name)
	}
	owner := strings.TrimPrefix(path.Dir(u.Path), "/")
	slug := strings.TrimSuffix(path.Base(u.Path), ".git")
	if owner == "" || slug == "" {
		return fmt.Errorf("unexpected clone URL for %s", r.Name)
	}
	if strings.EqualFold(owner, account) {
		owner = ""
	}
	u.User = nil
	r.Owner, r.Name, r.CloneURL = owner, slug, u.String()
	return nil
}
