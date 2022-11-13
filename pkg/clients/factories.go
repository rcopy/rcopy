package clients

type RepositoryProviderFactory interface {
	Create(user, token, prototype string) RepositoryProvider
}
