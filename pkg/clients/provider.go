package clients

type Provider interface {
	GetRepos() ([]Repo, error)
}
