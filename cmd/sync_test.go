package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/pkg/clients"
)

type mirrorProvider struct {
	clients.RepositoryProvider
	remote string
}

func (p mirrorProvider) CreateRepo(name string) (*clients.Repo, error) {
	if p.remote != "" {
		return &clients.Repo{Name: name, CloneURL: p.remote}, nil
	}
	return nil, errors.New("private visibility unconfirmed for " + name)
}

func TestSyncDefaultBranch(t *testing.T) {
	for _, role := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+role+"_NAME", "Test")
		t.Setenv("GIT_"+role+"_EMAIL", "test@example.org")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	base := t.TempDir()
	t.Chdir(base)
	if err := os.WriteFile(".rcopy-workspace", nil, 0600); err != nil {
		t.Fatal(err)
	}
	root, err := openWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	src := filepath.Join(base, "source")
	dst := filepath.Join(base, "mirror")
	config := filepath.Join(t.TempDir(), "backup.yaml")
	if err := os.WriteFile(config, []byte("repos: [{name: app, destinations: [gitlab]}]"), 0600); err != nil {
		t.Fatal(err)
	}
	jobs, err := readPlan(root, "github", config)
	if err != nil {
		t.Fatal(err)
	}
	j := jobs[0]
	local := filepath.Join(base, "github/repos/app")
	source := &syncAccount{repos: map[string]string{"app": src}}
	remote := "https://gitlab.com/user/" + j.mirror() + ".git"
	target := &syncAccount{provider: mirrorProvider{remote: remote}, owner: "user", host: "gitlab.com", repos: map[string]string{}}
	accounts := map[string]*syncAccount{"github": source, "gitlab": target}
	git := func(dir string, args ...string) string {
		t.Helper()
		out, err := source.git(dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git(base, "config", "--global", "url."+dst+".insteadOf", remote)
	git(base, "init", "-b", "trunk", src)
	git(base, "init", "--bare", dst)
	git(src, "commit", "--allow-empty", "-m", "first")
	git(src, "branch", "other")
	git(src, "tag", "v1")
	if err := j.execute(root, accounts); err != nil {
		t.Fatal(err)
	}
	if got := git(dst, "for-each-ref", "--format=%(refname)"); got != "refs/heads/trunk" {
		t.Fatal(got)
	}
	if target.repos[j.mirror()] != remote {
		t.Fatal("missing created mirror")
	}
	target.provider = nil
	j.action = "fetch"
	git(local, "commit", "--allow-empty", "-m", "local")
	localHead := git(local, "rev-parse", "HEAD")
	git(src, "commit", "--allow-empty", "-m", "second")
	j.destinations = []string{"bitbucket", "gitlab"}
	accounts["bitbucket"] = &syncAccount{provider: mirrorProvider{}}
	if err := j.execute(root, accounts); err == nil || !strings.Contains(err.Error(), "private visibility unconfirmed") {
		t.Fatal(err)
	}
	if git(local, "rev-parse", "HEAD") != localHead || git(dst, "rev-parse", "trunk") != git(src, "rev-parse", "HEAD") {
		t.Fatal("incorrect local or mirror commit")
	}
	git(local, "push", "--force", dst, "HEAD:refs/heads/trunk")
	j.destinations = []string{"gitlab"}
	if err := j.execute(root, accounts); err == nil || !strings.Contains(err.Error(), "git push") {
		t.Fatal(err)
	}
	if git(dst, "rev-parse", "trunk") != localHead {
		t.Fatal("overwrote diverged mirror")
	}
}
