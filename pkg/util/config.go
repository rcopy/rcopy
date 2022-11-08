package util

import (
	"fmt"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Providers Providers `yaml:"providers"`
	Storage   storage   `yaml:"storage"`
}

type Providers struct {
	Github    ConfigRepo `yaml:"github"`
	Gitlab    ConfigRepo `yaml:"gitlab"`
	Bitbucket ConfigRepo `yaml:"bitbucket"`
}

type ConfigRepo struct {
	CloneType string `yaml:"clone_type"`
	Repos     []repo `yaml:"repos"`
}

type repo struct {
	Name string `yaml:"name"`
}

type storage struct {
	Path string `yaml:"path"`
}

const config = ".config"

func ConfigFileName() string {
	return config
}

func LoadConfig() (*Config, error) {
	root, err := findRoot()
	if err != nil {
		return nil, fmt.Errorf("cannot find root, with error: '%v'", err)
	}

	config, err := LoadConfigFrom(root, config)

	return config, err
}

func LoadConfigFrom(root, filename string) (*Config, error) {
	config := &Config{}

	raw, err := read(root, filename)
	if err != nil {
		return nil, err
	}

	err = yaml.UnmarshalStrict(raw, config)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal config, with error: '%v'", err)
	}
	return config, nil
}
