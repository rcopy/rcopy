package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Filename string `yaml:"-"`
	Repos    []struct {
		Name         string
		Source       string
		Destinations []string
	}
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
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	config.Filename = filename
	return &config, nil
}
