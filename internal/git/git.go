package git

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type Client struct{ host, header string }

func New(host, username, token string) Client {
	return Client{host: host, header: "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+token))}
}

func (c Client) Update(root *os.Root, local, remote string, clone bool) (string, error) {
	dir := filepath.Join(root.Name(), local)
	if !clone {
		info, err := root.Lstat(filepath.Join(local, ".git"))
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", errors.New("expected a local .git directory")
		}
		origin, err := c.run(dir, "remote", "get-url", "origin")
		if err != nil {
			return "", err
		}
		if origin != remote {
			return "", errors.New("origin does not match source")
		}
	}
	head, err := c.run(root.Name(), "ls-remote", "--symref", remote, "HEAD")
	if err != nil {
		return "", err
	}
	ref, _, _ := strings.Cut(head, "\t")
	branch, ok := strings.CutPrefix(ref, "ref: refs/heads/")
	if !ok {
		return "", errors.New("source has no default branch")
	}
	if clone {
		_, err = c.run(root.Name(), "clone", "--single-branch", "--no-tags", "--branch", branch, remote, dir)
	} else {
		_, err = c.run(dir, "fetch", "--no-tags", remote, "+refs/heads/"+branch+":refs/remotes/origin/"+branch)
	}
	return branch, err
}

func (c Client) FastForward(dir, branch string) error {
	current, err := c.run(dir, "symbolic-ref", "HEAD")
	if err != nil {
		return err
	}
	if current != "refs/heads/"+branch {
		return fmt.Errorf("expected default branch %s to be checked out", branch)
	}
	_, err = c.run(dir, "merge", "--ff-only", "refs/remotes/origin/"+branch)
	return err
}

func (c Client) Push(dir, dest, remote, branch string) error {
	remotes, err := c.run(dir, "remote")
	if err != nil {
		return err
	}
	if !slices.Contains(strings.Split(remotes, "\n"), dest) {
		if _, err := c.run(dir, "remote", "add", dest, remote); err != nil {
			return err
		}
	}
	fetchURL, err := c.run(dir, "remote", "get-url", "--all", dest)
	if err != nil {
		return err
	}
	pushURL, err := c.run(dir, "remote", "get-url", "--push", "--all", dest)
	if err != nil {
		return err
	}
	if fetchURL != remote || pushURL != remote {
		return fmt.Errorf("%s remote does not match destination", dest)
	}
	_, err = c.run(dir, "push", "--no-follow-tags", dest, "refs/remotes/origin/"+branch+":refs/heads/"+branch)
	return err
}

func (c Client) run(dir string, args ...string) (string, error) {
	options := []string{"-c", "credential.helper=", "-c", "core.hooksPath=/dev/null"}
	if c.header != "" {
		options = append(options, "-c", "http.followRedirects=false", "--config-env=http.https://"+c.host+"/.extraHeader=RCOPY_AUTH")
	}
	cmd := exec.Command("git", append(options, args...)...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0", "RCOPY_AUTH="+c.header)
	out, err := cmd.Output()
	var failure *exec.ExitError
	if errors.As(err, &failure) {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(failure.Stderr)))
	}
	return strings.TrimSpace(string(out)), err
}
