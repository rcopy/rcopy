package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/rcopy/rcopy/internal/git"
	"github.com/rcopy/rcopy/internal/provider"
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
	jobs, err := readPlan(root, *provider, *config)
	if err != nil {
		return err
	}
	fmt.Print(preview(jobs))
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
	accounts := map[string]*syncAccount{}
	var failures []error
	for _, j := range jobs {
		for _, name := range append([]string{j.source}, j.destinations...) {
			if _, ok := accounts[name]; !ok {
				account, err := loadAccount(name)
				accounts[name] = account
				if err != nil {
					failures = append(failures, fmt.Errorf("%s: %w", name, err))
				}
			}
		}
		if err := j.execute(root, accounts); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

type syncAccount struct {
	provider    provider.RepositoryProvider
	owner, host string
	git         git.Client
	repos       map[string]string
}

func loadAccount(name string) (*syncAccount, error) {
	creds, err := store.Configured(name)
	if err != nil {
		return nil, err
	}
	if len(creds) == 0 {
		return nil, errors.New("missing keychain credentials")
	}
	c := creds[0]
	owner, username, host, err := provider.GitIdentity(c)
	if err != nil {
		return nil, err
	}
	a := &syncAccount{
		provider: provider.New(c),
		owner:    owner,
		host:     host,
		git:      git.New(host, username, c.Token),
		repos:    map[string]string{},
	}
	repos, err := a.provider.GetRepos()
	if err != nil {
		return nil, err
	}
	for _, repo := range repos {
		remote, err := a.remote(repo)
		if err != nil {
			continue
		}
		key := strings.ToLower(repo.Name)
		if _, ok := a.repos[key]; ok {
			return nil, fmt.Errorf("ambiguous repository %q", repo.Name)
		}
		a.repos[key] = remote
	}
	return a, nil
}

func (a *syncAccount) remote(repo provider.Repo) (string, error) {
	u, err := url.Parse(repo.CloneURL)
	if err != nil || u.Scheme != "https" || u.Host != a.host || !strings.EqualFold(filepath.Dir(u.Path), "/"+a.owner) {
		return "", fmt.Errorf("unexpected clone URL for %s", repo.Name)
	}
	u.User = nil
	return u.String(), nil
}

func (j syncJob) execute(root *os.Root, accounts map[string]*syncAccount) error {
	dir := filepath.Join(root.Name(), j.local)
	fmt.Println(j.action, j.local)
	branch, err := j.update(root, accounts[j.source])
	if err != nil {
		return fmt.Errorf("%s: skipping %s on %v: %w", j.local, j.mirror(), j.destinations, err)
	}
	var failures []error
	for _, dest := range j.destinations {
		fmt.Printf("push %s to %s/%s\n", branch, dest, j.mirror())
		if err := accounts[dest].push(dir, dest, j.mirror(), branch); err != nil {
			failures = append(failures, fmt.Errorf("%s -> %s/%s: %w", j.local, dest, j.mirror(), err))
		}
	}
	return errors.Join(failures...)
}

func (j syncJob) update(root *os.Root, a *syncAccount) (string, error) {
	if a == nil {
		return "", errors.New("source provider unavailable")
	}
	remote := a.repos[strings.ToLower(j.name)]
	if remote == "" {
		return "", errors.New("source repository not found")
	}
	return a.git.Update(root, j.local, remote, j.action == "clone")
}

func (a *syncAccount) push(dir, dest, name, branch string) error {
	if a == nil {
		return errors.New("destination provider unavailable")
	}
	remote, err := a.mirrorURL(name)
	if err != nil {
		return err
	}
	return a.git.Push(dir, dest, remote, branch)
}

func (a *syncAccount) mirrorURL(name string) (string, error) {
	key := strings.ToLower(name)
	if remote := a.repos[key]; remote != "" {
		return remote, nil
	}
	fmt.Println("create private", name)
	repo, err := a.provider.CreateRepo(name)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(repo.Name, name) {
		return "", fmt.Errorf("provider returned unexpected mirror %q", repo.Name)
	}
	remote, err := a.remote(*repo)
	if err != nil {
		return "", err
	}
	a.repos[key] = remote
	return remote, nil
}
