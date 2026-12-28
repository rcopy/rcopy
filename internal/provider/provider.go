package provider

type Repo struct {
	Owner    string
	Name     string
	CloneURL string
}

type RepositoryProviderFactory interface {
	Create(user, token, prototype string) RepositoryProvider
}

type RepositoryProvider interface {
	GetRepos() ([]Repo, error)
	CreateRepo(name string) (*Repo, error)
	RemoveRepo(name string) error
	ExistsRepo(name string) (bool, *Repo, error)
	Name() string
	RemoteURL(name string) string
}

func baseExistsRepo(provider RepositoryProvider, name string) (bool, *Repo, error) {
	repos, err := provider.GetRepos()
	if err != nil {
		return false, nil, err
	}

	for _, repo := range repos {
		if repo.Name == name {
			return true, &repo, nil
		}
	}

	return false, nil, nil
}
