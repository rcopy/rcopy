package main

import (
	"fmt"
	"os"

	"github.com/rcopy/rcopy/internal/workspace"
)

func runWorkspace(args []string) error {
	if len(args) != 1 || args[0] != "init" {
		return fmt.Errorf("usage: rcopy workspace init")
	}

	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	firstRun, err := workspace.ValidateInit(root)
	if err != nil {
		return err
	}
	credentials, err := store.Configured("")
	if err != nil {
		return err
	}
	var providers []string
	for _, credential := range credentials {
		providers = append(providers, credential.Provider)
	}

	if err := workspace.Init(root, firstRun, providers); err != nil {
		return err
	}
	fmt.Println("Workspace initialized in the current directory.")
	for _, provider := range providers {
		fmt.Println("  " + provider + "/repos/")
	}
	return nil
}
