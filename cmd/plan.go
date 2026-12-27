package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v2"
)

func runPlan(args []string) error {
	flags := flag.NewFlagSet("plan", flag.ContinueOnError)
	dryRun := flags.Bool("dry-run", false, "preview workspace synchronization offline")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	if !*dryRun {
		return fmt.Errorf("plan execution is not implemented; use rcopy plan --dry-run")
	}
	plan, err := workspacePlan()
	if err != nil {
		return err
	}
	_, err = fmt.Print(plan)
	return err
}

func openWorkspace() (*os.Root, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		info, err := os.Lstat(filepath.Join(dir, ".rcopy-workspace"))
		if err == nil {
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf(".rcopy-workspace must be a regular file")
			}
			return os.OpenRoot(dir)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("no .rcopy-workspace found; run rcopy workspace init in an empty directory")
		}
		dir = parent
	}
}

func workspacePlan() (string, error) {
	root, err := openWorkspace()
	if err != nil {
		return "", err
	}
	defer root.Close()
	jobs, err := readPlan(root)
	if err != nil {
		return "", err
	}
	return preview(jobs), nil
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

func readPlan(root *os.Root) ([]syncJob, error) {
	var jobs []syncJob
	targets := map[string]bool{}
	for _, source := range slices.Sorted(maps.Keys(providerFields)) {
		filename := filepath.Join(source, "config.yaml")
		data, err := root.ReadFile(filename)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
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
	}
	return jobs, nil
}
