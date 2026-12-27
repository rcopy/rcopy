package keychain

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/zalando/go-keyring"
)

const Service = "rcopy"

type Store struct {
	Get    func(service, key string) (string, error)
	Set    func(service, key, value string) error
	Delete func(service, key string) error
}

func System() Store { return Store{keyring.Get, keyring.Set, keyring.Delete} }

func (s Store) Save(provider, field, value string) error {
	return s.Set(Service, Key(provider, field), value)
}

func (s Store) Remove(provider, field string) error {
	err := s.Delete(Service, Key(provider, field))
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

var Fields = map[string][]string{
	"github":    {"token"},
	"gitlab":    {"token"},
	"bitbucket": {"username", "token"},
}

func Key(provider, field string) string { return provider + "." + field }

func (s Store) Credential(provider, field string) (string, error) {
	value, err := s.Get(Service, Key(provider, field))
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cannot read %s from OS keychain: %w", field, err)
	}
	return value, nil
}

type Credentials struct {
	Provider, Username, Token string
}

func (s Store) Configured(selected string) ([]Credentials, error) {
	var result []Credentials
nextProvider:
	for _, name := range slices.Sorted(maps.Keys(Fields)) {
		if selected != "" && selected != name {
			continue
		}
		credentials := Credentials{Provider: name}
		for _, field := range Fields[name] {
			value, err := s.Credential(name, field)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if value == "" {
				continue nextProvider
			}
			switch field {
			case "username":
				credentials.Username = value
			case "token":
				credentials.Token = value
			}
		}
		result = append(result, credentials)
	}
	return result, nil
}
