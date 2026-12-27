package workspace

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const marker = ".rcopy-workspace"

func Open() (*os.Root, error) {
	info, err := os.Lstat(marker)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("run rcopy sync from the workspace root containing .rcopy-workspace")
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New(".rcopy-workspace must be a regular file")
	}
	return os.OpenRoot(".")
}

func ValidateInit(root *os.Root) (bool, error) {
	info, err := root.Lstat(marker)
	firstRun := errors.Is(err, os.ErrNotExist)
	switch {
	case firstRun:
		dir, err := root.Open(".")
		if err != nil {
			return false, err
		}
		_, err = dir.Readdirnames(1)
		dir.Close()
		if err == nil {
			return false, fmt.Errorf("cannot initialize workspace: current directory is not empty and has no %s marker", marker)
		}
		if err != io.EOF {
			return false, err
		}
	case err != nil:
		return false, err
	case !info.Mode().IsRegular():
		return false, fmt.Errorf("%s must be a regular file", marker)
	}

	return firstRun, nil
}

func Init(root *os.Root, firstRun bool, providers []string) error {
	if firstRun {
		file, err := root.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	for _, provider := range providers {
		if err := root.MkdirAll(filepath.Join(provider, "repos"), 0700); err != nil {
			return err
		}
	}
	return updateWorkspaceGitignore(root, providers)
}
func updateWorkspaceGitignore(root *os.Root, providers []string) error {
	const name = ".gitignore"
	var existing string
	info, err := root.Lstat(name)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s must be a regular file", name)
		}
		data, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		existing = string(data)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	lines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
	var addition string
	for _, provider := range providers {
		rule := "/" + provider + "/repos/"
		if !slices.Contains(lines, rule) {
			addition += rule + "\n"
		}
	}
	if addition == "" && info != nil {
		return nil
	}
	if existing != "" && !strings.HasSuffix(existing, "\n") {
		addition = "\n" + addition
	}
	file, err := root.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(addition); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
