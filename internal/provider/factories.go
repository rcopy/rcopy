package provider

type RepositoryProviderFactory interface {
	Create(user, token, prototype string) RepositoryProvider
}
