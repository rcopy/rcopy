package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/rcopy/rcopy/internal/keychain"
	"github.com/rcopy/rcopy/internal/provider"
	"github.com/rcopy/rcopy/internal/workspace"
)

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	selected := providerFlag(flags)
	var targets []string
	namedProviderFlag(flags, "default-target", func(name string) {
		if !slices.Contains(targets, name) {
			targets = append(targets, name)
		}
	})
	outputPath := flags.String("output", "", "write a YAML sync configuration to a new file")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("--format must be text or json")
	}

	providers, err := store.Configured(*selected)
	if err != nil {
		return err
	}
	if len(providers) == 0 {
		if *selected != "" {
			return fmt.Errorf("missing credentials for %s; run rcopy keychain set --provider %s", *selected, *selected)
		}
		return fmt.Errorf("no providers have complete credentials; run rcopy keychain set --provider <github|gitlab|bitbucket>")
	}
	slices.Sort(targets)
	return listRepositories(providers, *format, *outputPath, targets, provider.List, os.Stdout)
}

type listedRepo struct {
	Destinations []string `json:"destinations,omitempty"`
	Provider     string   `json:"provider"`
	Owner        string   `json:"owner,omitempty"`
	Name         string   `json:"name"`
	CloneURL     string   `json:"clone_url"`
}

func listRepositories(providers []keychain.Credentials, format, outputPath string, destinations []string,
	list func(keychain.Credentials) ([]provider.Repo, error), output io.Writer) error {
	listed := []listedRepo{}
	for _, credentials := range providers {
		name := credentials.Provider
		repos, err := list(credentials)
		if err != nil {
			return fmt.Errorf("[from=%s] cannot list repositories: %w", name, err)
		}
		for _, repo := range repos {
			listed = append(listed, listedRepo{Provider: name, Name: repo.Name, Owner: repo.Owner, CloneURL: repo.CloneURL, Destinations: destinations})
		}
	}
	sort.Slice(listed, func(i, j int) bool {
		if listed[i].Provider == listed[j].Provider {
			if listed[i].Name == listed[j].Name {
				return listed[i].Owner < listed[j].Owner
			}
			return listed[i].Name < listed[j].Name
		}
		return listed[i].Provider < listed[j].Provider
	})
	if outputPath != "" {
		if err := exportList(outputPath, listed); err != nil {
			return fmt.Errorf("cannot export sync configuration to %q: %w", outputPath, err)
		}
	}
	if err := writeList(output, format, listed); err != nil {
		return fmt.Errorf("cannot write repository list to stdout: %w", err)
	}
	return nil
}

func exportList(filename string, listed []listedRepo) error {
	var config workspace.Config
	for _, repo := range listed {
		config.Repos = append(config.Repos, workspace.Repository{Name: repo.Name, Owner: repo.Owner, Source: repo.Provider, Destinations: repo.Destinations})
	}
	return config.Write(filename)
}

func writeList(output io.Writer, format string, repos []listedRepo) error {
	if format == "json" {
		return json.NewEncoder(output).Encode(repos)
	}
	if len(repos) == 0 {
		_, err := fmt.Fprintln(output, "No repositories found.")
		return err
	}
	w := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	header := "PROVIDER\tREPOSITORY\tCLONE URL"
	if len(repos[0].Destinations) > 0 {
		header += "\tTARGET"
	}
	if _, err := fmt.Fprintln(w, header); err != nil {
		return err
	}
	for _, repo := range repos {
		row := repo.Provider + "\t" + path.Join(repo.Owner, repo.Name) + "\t" + repo.CloneURL
		if len(repo.Destinations) > 0 {
			row += "\t" + strings.Join(repo.Destinations, ", ")
		}
		if _, err := fmt.Fprintln(w, row); err != nil {
			return err
		}
	}
	return w.Flush()
}
