package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func runWorkspace(args []string) error {
	if len(args) != 1 || args[0] != "init" {
		return fmt.Errorf("usage: rcopy workspace init")
	}

	var providers []string
nextProvider:
	for provider, fields := range providerFields {
		for _, field := range fields {
			value, err := getCredential(provider, field)
			if err != nil {
				return fmt.Errorf("%s: %w", provider, err)
			}
			if value == "" {
				continue nextProvider
			}
		}
		providers = append(providers, provider)
	}
	slices.Sort(providers)

	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	const marker = ".rcopy-workspace"
	info, err := root.Lstat(marker)
	switch {
	case errors.Is(err, os.ErrNotExist):
		file, err := root.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	case err != nil:
		return err
	case !info.Mode().IsRegular():
		return fmt.Errorf("%s must be a regular file", marker)
	}
	for _, provider := range providers {
		if err := root.MkdirAll(filepath.Join(provider, "repos"), 0700); err != nil {
			return err
		}
	}
	fmt.Println("Workspace initialized in the current directory.")
	for _, provider := range providers {
		fmt.Println("  " + provider + "/repos/")
	}
	return nil
}
