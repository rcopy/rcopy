package clients

type RepositoryProvider interface {
	GetRepos() ([]Repo, error)
	Name() string
	RemoteURL(name string) string
}
