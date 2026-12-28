package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Filename string `yaml:"-"`
	Repos    []Repository
}

type Repository struct {
	Name         string
	Source       string
	Owner        string `yaml:"owner,omitempty"`
	Destinations []string
}

func ReadConfig(root *os.Root, source, filename string) (*Config, error) {
	var data []byte
	var err error
	if filename == "" {
		filename = filepath.Join(source, "config.yaml")
		data, err = root.ReadFile(filename)
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("missing %s; use --config <file> or run rcopy list --provider %s --output %s", filename, source, filename)
		}
	} else {
		data, err = os.ReadFile(filename)
	}
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.UnmarshalStrict(data, &config); err != nil {
		message := "expected valid YAML"
		if _, ok := err.(*yaml.TypeError); ok {
			message = "invalid YAML configuration"
		}
		return nil, fmt.Errorf("%s: %s: %s", filename, message, strings.TrimPrefix(err.Error(), "yaml: "))
	}
	config.Filename = filename
	return &config, nil
}

func (config Config) Write(filename string) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
