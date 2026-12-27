package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/rcopy/rcopy/pkg/clients"
	"gopkg.in/yaml.v2"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Print(Help())
		return
	}
	if os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Print(Help())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "keychain" {
		if err := runKeychain(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "workspace" {
		if err := runWorkspace(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "auth" {
		if err := runAuth(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "sync" {
		if err := runSync(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "plan" {
		if err := runPlan(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "list" {
		if err := runList(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintf(os.Stderr, "unknown command %q; use keychain, auth, workspace, list, plan, or sync\n", os.Args[1])
	os.Exit(2)
}

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	provider := providerFlag(flags)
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

	providers, err := configuredProviders(*provider)
	if err != nil {
		return err
	}
	if len(providers) == 0 {
		if *provider != "" {
			return fmt.Errorf("missing credentials for %s; run rcopy keychain set --provider %s", *provider, *provider)
		}
		return fmt.Errorf("no providers have complete credentials; run rcopy keychain set --provider <github|gitlab|bitbucket>")
	}
	return listRepositories(providers, *format, *outputPath, resolveProvider, os.Stdout)
}

type listedRepo struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	CloneURL string `json:"clone_url"`
}

func listRepositories(providers []providerCredentials, format, outputPath string,
	createProvider func(providerCredentials) clients.RepositoryProvider, output io.Writer) error {
	listed := []listedRepo{}
	for _, credentials := range providers {
		name := credentials.provider
		repos, err := createProvider(credentials).GetRepos()
		if err != nil {
			return fmt.Errorf("[from=%s] cannot get repos: %w", name, err)
		}
		for _, repo := range repos {
			listed = append(listed, listedRepo{Provider: name, Name: repo.Name, CloneURL: repo.CloneURL})
		}
	}
	sort.Slice(listed, func(i, j int) bool {
		if listed[i].Provider == listed[j].Provider {
			return listed[i].Name < listed[j].Name
		}
		return listed[i].Provider < listed[j].Provider
	})
	if outputPath != "" {
		if err := exportList(outputPath, listed); err != nil {
			return fmt.Errorf("cannot export sync configuration to %q: %w", outputPath, err)
		}
	}
	return writeList(output, format, listed)
}

func exportList(filename string, listed []listedRepo) error {
	type syncRepo struct {
		Name         string
		Source       string
		Destinations []string
	}
	var config struct{ Repos []syncRepo }
	for _, repo := range listed {
		config.Repos = append(config.Repos, syncRepo{Name: repo.Name, Source: repo.Provider})
	}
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

func writeList(output io.Writer, format string, repos []listedRepo) error {
	if format == "json" {
		return json.NewEncoder(output).Encode(repos)
	}
	if len(repos) == 0 {
		_, err := fmt.Fprintln(output, "No repositories found.")
		return err
	}
	w := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "PROVIDER\tREPOSITORY\tCLONE URL"); err != nil {
		return err
	}
	for _, repo := range repos {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\n", repo.Provider, repo.Name, repo.CloneURL); err != nil {
			return err
		}
	}
	return w.Flush()
}

func resolveProvider(credentials providerCredentials) clients.RepositoryProvider {
	var factory clients.RepositoryProviderFactory
	switch credentials.provider {
	case "github":
		factory = &clients.GitHubFactoryInstance
	case "gitlab":
		factory = &clients.GitLabFactoryInstance
	case "bitbucket":
		factory = &clients.BitBucketFactoryInstance
	default:
		panic("unknown provider: " + credentials.provider)
	}
	return factory.Create(credentials.username, credentials.token, "http")
}

func Help() string {
	return `
rcopy lists repositories and prepares workspaces for GitHub, GitLab, and Bitbucket.

Usage:
  rcopy <command> [options]

Commands:
  keychain <set|status|remove> --provider <github|gitlab|bitbucket>
                                            Manage provider credentials

  auth login --provider <github|gitlab|bitbucket>
                                            Check provider credentials

  workspace init                            Initialize the current directory for providers with stored credentials

  list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--output <file>]
                                            List repositories and optionally export a YAML sync configuration

  plan --dry-run                            Preview workspace synchronization offline

  sync [--yes | --dry-run]                  Synchronize workspace repositories

`
}
