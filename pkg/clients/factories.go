package clients

type ProviderFactory interface {
	Create(user, token, cloneType string) Provider
	Name() string
}
