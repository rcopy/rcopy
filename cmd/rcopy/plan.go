package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

func openWorkspace() (*os.Root, error) {
	info, err := os.Lstat(".rcopy-workspace")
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

type syncJob struct {
	source, name, local, action string
	destinations                []string
}

func (j syncJob) mirror() string { return "mirror_" + j.source + "_" + j.name }

func preview(jobs []syncJob) string {
	if len(jobs) == 0 {
		return "No repositories selected.\n"
	}
	var plan strings.Builder
	for _, j := range jobs {
		fmt.Fprintf(&plan, "%s %s\n", j.action, j.local)
		for _, dest := range j.destinations {
			fmt.Fprintf(&plan, "  push default branch to %s/%s (create private if missing)\n", dest, j.mirror())
		}
	}
	return plan.String()
}

func readPlan(root *os.Root, source, filename string) ([]syncJob, error) {
	var data []byte
	var err error
	if filename == "" {
		filename = filepath.Join(source, "config.yaml")
		data, err = root.ReadFile(filename)
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("missing %s; use --config <file> or run rcopy list --provider %s --output %s", filename, source, filename)
		}
	} else {
		data, err = os.ReadFile(filename)
	}
	if err != nil {
		return nil, err
	}
	var jobs []syncJob
	targets := map[string]bool{}
	var config struct {
		Repos []struct {
			Name         string
			Source       string
			Destinations []string
		}
	}
	if err := yaml.UnmarshalStrict(data, &config); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	seen := map[string]bool{}
	for _, repo := range config.Repos {
		if len(repo.Destinations) == 0 {
			continue
		}
		if repo.Source != "" && repo.Source != source {
			return nil, fmt.Errorf("%s: conflicting source %q for %q", filename, repo.Source, repo.Name)
		}
		if !filepath.IsLocal(repo.Name) || filepath.Base(repo.Name) != repo.Name || repo.Name == "." {
			return nil, fmt.Errorf("%s: invalid repository name %q", filename, repo.Name)
		}
		if seen[repo.Name] {
			return nil, fmt.Errorf("%s: duplicate repository %q", filename, repo.Name)
		}
		seen[repo.Name] = true
		local := filepath.Join(source, "repos", repo.Name)
		action := "clone"
		info, err := root.Lstat(local)
		if err == nil {
			if !info.IsDir() {
				return nil, fmt.Errorf("%s is not a directory", local)
			}
			action = "fetch"
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		job := syncJob{source, repo.Name, local, action, repo.Destinations}
		for _, dest := range repo.Destinations {
			if _, ok := providerFields[dest]; !ok {
				return nil, fmt.Errorf("%s: unknown destination %q for %q", filename, dest, repo.Name)
			}
			target := dest + "/" + job.mirror()
			key := strings.ToLower(target)
			if targets[key] {
				return nil, fmt.Errorf("%s: conflicting destination %s", filename, target)
			}
			targets[key] = true
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}
