package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/rcopy/rcopy/internal/mirror"
	"github.com/rcopy/rcopy/internal/workspace"
)

func runSync(args []string) error {
	flags := flag.NewFlagSet("sync", flag.ContinueOnError)
	provider := providerFlag(flags)
	config := flags.String("config", "", "source configuration file (default <provider>/config.yaml)")
	yes := flags.Bool("yes", false, "skip confirmation")
	dry := flags.Bool("dry-run", false, "preview offline")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *provider == "" {
		return errors.New("sync requires --provider <github|gitlab|bitbucket>")
	}
	if flags.NArg() != 0 || (*yes && *dry) {
		return errors.New("usage: rcopy sync --provider <github|gitlab|bitbucket> [--config <file>] [--yes | --dry-run]")
	}
	root, err := workspace.Open()
	if err != nil {
		return err
	}
	defer root.Close()
	jobs, err := mirror.ReadPlan(root, *provider, *config)
	if err != nil {
		return err
	}
	fmt.Print(jobs.Preview())
	if *dry || len(jobs) == 0 {
		return nil
	}
	if !*yes {
		fmt.Print("Synchronize these repositories? [y/N] ")
		input := bufio.NewScanner(os.Stdin)
		if !input.Scan() {
			return input.Err()
		}
		switch strings.ToLower(strings.TrimSpace(input.Text())) {
		case "y", "yes":
		default:
			return nil
		}
	}
	return jobs.Execute(root, store, os.Stdout)
}
