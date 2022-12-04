package util

import (
	"fmt"
	"gopkg.in/yaml.v2"
)

type Config struct {
	RepositoryProviders map[string]ConfigRepo `yaml:"providers"`
	Storage             storage               `yaml:"storage"`
	Init                initConfig            `yaml:"init"`
}

type ConfigRepo struct {
	Prototype string `yaml:"prototype"`
	Repos     []repo `yaml:"repos"`
}

type repo struct {
	Name string `yaml:"name"`
}

type storage struct {
	Path string `yaml:"path"`
}

type initConfig struct {
	Name string `yaml:"name"`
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
