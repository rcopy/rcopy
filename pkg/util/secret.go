package util

import (
	"fmt"
	"gopkg.in/yaml.v2"
)

type Secrets struct {
	Github    secretRepo `yaml:"github"`
	Gitlab    secretRepo `yaml:"gitlab"`
	Bitbucket secretRepo `yaml:"bitbucket"`
}

type secretRepo struct {
	User  string `yaml:"user"`
	Token string `yaml:"token"`
}

const secret = ".secret"

func SecretFileName() string {
	return secret
}

func LoadSecrets() (*Secrets, error) {
	root, err := findRoot()
	if err != nil {
		return nil, fmt.Errorf("cannot find root, with error: '%v'", err)
	}

	secrets, err := LoadSecretsFrom(root, secret)

	return secrets, err
}

func LoadSecretsFrom(root, filename string) (*Secrets, error) {
	secrets := &Secrets{}

	raw, err := read(root, filename)
	if err != nil {
		return nil, err
	}

	err = yaml.UnmarshalStrict(raw, secrets)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal secrets, with error: '%v'", err)
	}
	return secrets, nil
}
