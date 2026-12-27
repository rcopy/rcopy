package mirror

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/rcopy/rcopy/internal/git"
	"github.com/rcopy/rcopy/internal/keychain"
	"github.com/rcopy/rcopy/internal/provider"
)

func (jobs Plan) Execute(root *os.Root, store keychain.Store, out io.Writer, verbose bool) error {
	accounts := map[string]*account{}
	var failures []error
	for _, j := range jobs {
		for _, name := range append([]string{j.source}, j.destinations...) {
			if _, ok := accounts[name]; !ok {
				account, err := loadAccount(store, name)
				accounts[name] = account
				if err != nil {
					failures = append(failures, fmt.Errorf("%s: %w", name, err))
				}
			}
		}
		if err := j.execute(root, accounts, out, verbose); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

type account struct {
	provider    provider.RepositoryProvider
	owner, host string
	git         git.Client
	repos       map[string]string
}

func loadAccount(store keychain.Store, name string) (*account, error) {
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
	a := &account{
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

func (a *account) remote(repo provider.Repo) (string, error) {
	u, err := url.Parse(repo.CloneURL)
	if err != nil || u.Scheme != "https" || u.Host != a.host || !strings.EqualFold(filepath.Dir(u.Path), "/"+a.owner) {
		return "", fmt.Errorf("unexpected clone URL for %s", repo.Name)
	}
	u.User = nil
	return u.String(), nil
}

func (j job) execute(root *os.Root, accounts map[string]*account, out io.Writer, verbose bool) error {
	dir := filepath.Join(root.Name(), j.local)
	fmt.Fprintln(out, j.action, j.local)
	if !verbose {
		out = io.Discard
	}
	branch, err := j.update(root, accounts[j.source])
	if err != nil {
		if len(j.destinations) == 0 {
			return fmt.Errorf("%s %s: %w", j.action, j.local, err)
		}
		return fmt.Errorf("%s: skipping %s on %v: %w", j.local, j.mirror(), j.destinations, err)
	}
	var failures []error
	for _, dest := range j.destinations {
		fmt.Fprintf(out, "push %s to %s/%s\n", branch, dest, j.mirror())
		if err := accounts[dest].push(out, dir, dest, j.mirror(), branch); err != nil {
			failures = append(failures, fmt.Errorf("%s -> %s/%s: %w", j.local, dest, j.mirror(), err))
		}
	}
	if len(failures) == 0 {
		fmt.Fprintln(out, "ok", j.local)
	}
	return errors.Join(failures...)
}

func (j job) update(root *os.Root, a *account) (string, error) {
	if a == nil {
		return "", errors.New("source provider unavailable")
	}
	remote := a.repos[strings.ToLower(j.name)]
	if remote == "" {
		return "", errors.New("source repository not found")
	}
	branch, err := a.git.Update(root, j.local, remote, j.action == "clone")
	if err == nil && j.action == "pull" {
		err = a.git.FastForward(filepath.Join(root.Name(), j.local), branch)
	}
	return branch, err
}

func (a *account) push(out io.Writer, dir, dest, name, branch string) error {
	if a == nil {
		return errors.New("destination provider unavailable")
	}
	remote, err := a.mirrorURL(out, name)
	if err != nil {
		return err
	}
	return a.git.Push(dir, dest, remote, branch)
}

func (a *account) mirrorURL(out io.Writer, name string) (string, error) {
	key := strings.ToLower(name)
	if remote := a.repos[key]; remote != "" {
		return remote, nil
	}
	fmt.Fprintln(out, "create private", name)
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
