package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/rcopy/rcopy/pkg/clients"
	"github.com/rcopy/rcopy/pkg/util"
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
	if os.Args[1] == "list" {
		if err := runList(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintf(os.Stderr, "unknown command %q; use workspace, list, auth, or keychain\n", os.Args[1])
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

	config, err := util.LoadConfig()
	config, err = listConfig(*provider, config, err)
	if err != nil {
		return err
	}
	secrets, err := loadCredentials(config)
	if err != nil {
		return err
	}
	return listRepositories(*provider, *format, *outputPath, config, secrets, resolveProvider, os.Stdout)
}

func listConfig(provider string, config *util.Config, loadErr error) (*util.Config, error) {
	if loadErr == nil {
		return config, nil
	}
	if provider != "" && errors.Is(loadErr, os.ErrNotExist) {
		return &util.Config{RepositoryProviders: map[string]util.ConfigRepo{
			provider: {Prototype: "http"},
		}}, nil
	}
	return nil, fmt.Errorf("cannot load config from %q: %w", util.ConfigFileName(), loadErr)
}

type listedRepo struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	CloneURL string `json:"clone_url"`
}

func listRepositories(provider, format, outputPath string, config *util.Config, secrets *util.Secrets,
	createProvider func(string, string, *util.Secrets) clients.RepositoryProvider, output io.Writer) error {
	providerNames := make([]string, 0, len(config.RepositoryProviders))
	for name := range config.RepositoryProviders {
		providerNames = append(providerNames, name)
	}
	sort.Strings(providerNames)
	if provider != "" {
		if _, ok := config.RepositoryProviders[provider]; !ok {
			return fmt.Errorf("provider %q is not configured", provider)
		}
		providerNames = []string{provider}
	}

	listed := []listedRepo{}
	for _, name := range providerNames {
		cfg := config.RepositoryProviders[name]
		repos, err := createProvider(name, cfg.Prototype, secrets).GetRepos()
		if err != nil {
			return fmt.Errorf("[from=%s] cannot get repos: %w", name, err)
		}
		sort.Slice(repos, func(i, j int) bool { return repos[i].Name < repos[j].Name })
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

func loadCredentials(config *util.Config) (*util.Secrets, error) {
	secrets := util.Secrets{}
	fileSecrets, err := util.LoadSecrets()
	if err == nil {
		secrets = *fileSecrets
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for provider := range config.RepositoryProviders {
		fields, ok := providerFields[provider]
		if !ok {
			continue
		}
		secret := secrets[provider]
		for _, field := range fields {
			value, err := getCredential(provider, field)
			if err != nil {
				return nil, err
			}
			if value == "" {
				continue
			}
			switch field {
			case "token":
				secret.Token = value
			case "username":
				secret.User = value
			}
		}
		secrets[provider] = secret
	}
	return &secrets, nil
}

func resolveProvider(provider, prototype string, secrets *util.Secrets) clients.RepositoryProvider {
	secret := (*secrets)[provider]

	switch provider {
	case "github":
		return clients.GitHubFactoryInstance.Create(
			secret.User, secret.Token, prototype)
	case "gitlab":
		return clients.GitLabFactoryInstance.Create(
			secret.User, secret.Token, prototype)
	case "bitbucket":
		return clients.BitBucketFactoryInstance.Create(
			secret.User, secret.Token, prototype)
	default:
		panic(fmt.Sprintf("Hosting provider '%v' yet not implemented", provider))
	}
}

func Help() string {
	return `
rcopy lists repositories and prepares workspaces for GitHub, GitLab, and Bitbucket.

Usage:
  rcopy <command> [options]

Commands:
  workspace init                            Initialize the current directory for providers with stored credentials
  list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--output <file>]
                                            List repositories and optionally export a YAML sync configuration
  auth login --provider <github|gitlab|bitbucket>
                                            Check provider credentials
  keychain <set|status|remove> --provider <github|gitlab|bitbucket>
                                            Manage provider credentials

`
}
