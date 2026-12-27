package provider

import (
	"errors"
	"net/http"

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
