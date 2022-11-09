package clients

type RepositoryProvider interface {
	GetRepos() ([]Repo, error)
}
