package clients

type RepositoryProviderFactory interface {
	Create(user, token, cloneType string) RepositoryProvider
	Name() string
}
