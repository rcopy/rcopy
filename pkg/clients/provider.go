package clients

type RepositoryProvider interface {
	GetRepos() ([]Repo, error)
	CreateRepo(name string) (*Repo, error)
	RemoveRepo(name string) error
	ExistsRepo(name string) (bool, error)
	Name() string
	RemoteURL(name string) string
}

func baseExistsRepo(provider RepositoryProvider, name string) (bool, error) {
	repos, err := provider.GetRepos()
	if err != nil {
		return false, err
	}

	for _, repo := range repos {
		if repo.Name == name {
			return true, nil
		}
	}

	return false, nil
}
