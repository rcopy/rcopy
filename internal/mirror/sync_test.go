package mirror

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rcopy/rcopy/internal/provider"
	"github.com/rcopy/rcopy/internal/workspace"
)

type mirrorProvider struct {
	provider.RepositoryProvider
	remote string
}

func (p mirrorProvider) CreateRepo(name string) (*provider.Repo, error) {
	if p.remote != "" {
		return &provider.Repo{Name: name, CloneURL: p.remote}, nil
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
	root, err := workspace.Open()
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
	jobs, err := ReadPlan(root, "github", config)
	if err != nil {
		t.Fatal(err)
	}
	j := jobs[0]
	local := filepath.Join(base, "github/repos/app")
	source := &account{repos: map[string]string{"app": src}}
	target := &account{repos: map[string]string{j.mirror(): dst}}
	accounts := map[string]*account{"github": source, "gitlab": target}
	git := func(dir string, args ...string) string {
		t.Helper()
		command := exec.Command("git", args...)
		command.Dir = dir
		out, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(base, "init", "-b", "trunk", src)
	git(base, "init", "--bare", dst)
	git(src, "commit", "--allow-empty", "-m", "first")
	git(src, "branch", "other")
	git(src, "tag", "v1")
	if err := os.WriteFile(config, []byte("repos: [{name: offline, owner: acme/platform, destinations: []}]"), 0600); err != nil {
		t.Fatal(err)
	}
	source.repos["acme/platform/offline"] = src
	offline := filepath.Join(base, "github/repos/acme/platform/offline")
	for _, tc := range []struct {
		action  string
		verbose bool
	}{
		{"clone", true},
		{"pull", true},
		{"pull", false},
	} {
		action := tc.action
		git(src, "commit", "--allow-empty", "-m", action)
		plan, err := ReadPlan(root, "github", config)
		if err != nil || len(plan) != 1 || plan[0].mirror() != "mirror_github_acme_platform_offline" {
			t.Fatalf("local plan: %v, %v", plan, err)
		}
		var progress strings.Builder
		if err := plan[0].execute(root, accounts, &progress, tc.verbose); err != nil {
			t.Fatal(err)
		}
		want := action + " github/repos/acme/platform/offline\n"
		if tc.verbose {
			want += "ok github/repos/acme/platform/offline\n"
		}
		if progress.String() != want {
			t.Fatal(progress.String())
		}
		if git(offline, "rev-parse", "HEAD") != git(src, "rev-parse", "HEAD") || git(offline, "remote") != "origin" {
			t.Fatal("expected current local copy with only origin")
		}
	}
	git(offline, "checkout", "-b", "work")
	var progress strings.Builder
	localJob := job{source: "github", name: "acme/platform/offline", local: "github/repos/acme/platform/offline", action: "pull"}
	if err := localJob.execute(root, accounts, &progress, true); err == nil || strings.Contains(progress.String(), "ok ") {
		t.Fatalf("unexpected pull result: %v, %q", err, progress.String())
	}
	if err := j.execute(root, accounts, io.Discard, false); err != nil {
		t.Fatal(err)
	}
	if got := git(dst, "for-each-ref", "--format=%(refname)"); got != "refs/heads/trunk" {
		t.Fatal(got)
	}
	if git(local, "remote", "get-url", "gitlab") != dst || git(local, "remote", "get-url", "origin") != src {
		t.Fatal("incorrect remotes")
	}
	if git(local, "rev-parse", "refs/remotes/gitlab/trunk") != git(src, "rev-parse", "HEAD") {
		t.Fatal("missing destination tracking branch")
	}
	j.action = "fetch"
	git(local, "commit", "--allow-empty", "-m", "local")
	localHead := git(local, "rev-parse", "HEAD")
	git(src, "commit", "--allow-empty", "-m", "second")
	j.destinations = []string{"bitbucket", "gitlab"}
	accounts["bitbucket"] = &account{provider: mirrorProvider{}}
	if err := j.execute(root, accounts, io.Discard, false); err == nil || !strings.Contains(err.Error(), "private visibility unconfirmed") {
		t.Fatal(err)
	}
	if git(local, "rev-parse", "HEAD") != localHead || git(dst, "rev-parse", "trunk") != git(src, "rev-parse", "HEAD") {
		t.Fatal("incorrect local or mirror commit")
	}
	previous := git(dst, "rev-parse", "trunk")
	git(src, "commit", "--allow-empty", "-m", "third")
	bb := filepath.Join(base, "bitbucket")
	git(base, "init", "--bare", bb)
	accounts["bitbucket"] = &account{repos: map[string]string{j.mirror(): bb}}
	j.destinations = []string{"bitbucket"}
	if err := j.execute(root, accounts, io.Discard, false); err != nil {
		t.Fatal(err)
	}
	if git(local, "remote", "get-url", "gitlab") != dst || git(dst, "rev-parse", "trunk") != previous {
		t.Fatal("changed removed destination")
	}
	j.destinations = []string{"gitlab"}
	other := filepath.Join(base, "other")
	git(base, "init", "--bare", other)
	for _, key := range []string{"remote.gitlab.url", "remote.gitlab.pushurl"} {
		if key == "remote.gitlab.pushurl" {
			git(local, "config", key, dst)
			git(local, "config", "--add", key, other)
		} else {
			git(local, "config", key, other)
		}
		if err := j.execute(root, accounts, io.Discard, false); err == nil || !strings.Contains(err.Error(), "gitlab remote") {
			t.Fatal(err)
		}
		if git(local, "config", key) != other || git(dst, "rev-parse", "trunk") != previous || git(other, "for-each-ref") != "" {
			t.Fatal("changed conflicting destination")
		}
		git(local, "config", "--unset-all", key)
		if key == "remote.gitlab.url" {
			git(local, "config", key, dst)
		}
	}
	git(local, "push", "--force", dst, "HEAD:refs/heads/trunk")
	if err := j.execute(root, accounts, io.Discard, false); err == nil || !strings.Contains(err.Error(), "git push") {
		t.Fatal(err)
	}
	if git(dst, "rev-parse", "trunk") != localHead {
		t.Fatal("overwrote diverged mirror")
	}
}

func TestCreatedMirrorURL(t *testing.T) {
	const name = "mirror_github_app"
	const remote = "https://gitlab.com/user/" + name + ".git"
	target := &account{provider: mirrorProvider{remote: remote}, owner: "user", host: "gitlab.com", repos: map[string]string{}}
	got, err := target.mirrorURL(io.Discard, name)
	if err != nil || got != remote || target.repos[name] != remote {
		t.Fatalf("created mirror: %q, %v", got, err)
	}
}

func TestCreatedMirrorRejectsDifferentOwner(t *testing.T) {
	target := &account{provider: mirrorProvider{remote: "https://gitlab.com/team/mirror_github_app.git"}, owner: "user", host: "gitlab.com", repos: map[string]string{}}
	if _, err := target.mirrorURL(io.Discard, "mirror_github_app"); err == nil {
		t.Fatal("accepted mirror outside destination account")
	}
}
