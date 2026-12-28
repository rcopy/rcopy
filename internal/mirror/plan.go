package mirror

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/rcopy/rcopy/internal/keychain"
	"github.com/rcopy/rcopy/internal/workspace"
)

type Plan []job

type job struct {
	source, name, local, action string
	destinations                []string
}

func (j job) mirror() string {
	return "mirror_" + j.source + "_" + strings.ReplaceAll(j.name, "/", "_")
}

func (jobs Plan) Preview() string {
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

func ReadPlan(root *os.Root, source, filename string) (Plan, error) {
	config, err := workspace.ReadConfig(root, source, filename)
	if err != nil {
		return nil, err
	}
	filename = config.Filename
	var jobs Plan
	targets := map[string]bool{}
	seen := map[string]bool{}
	for _, repo := range config.Repos {
		if repo.Source != "" && repo.Source != source {
			return nil, fmt.Errorf("%s: conflicting source %q for %q", filename, repo.Source, repo.Name)
		}
		if !filepath.IsLocal(repo.Name) || filepath.Base(repo.Name) != repo.Name || repo.Name == "." {
			return nil, fmt.Errorf("%s: invalid repository name %q", filename, repo.Name)
		}
		if repo.Owner != "" && (!fs.ValidPath(repo.Owner) || repo.Owner == "." || strings.Contains(repo.Owner, "\\") || !filepath.IsLocal(repo.Owner)) {
			return nil, fmt.Errorf("%s: invalid owner %q", filename, repo.Owner)
		}
		name := path.Join(repo.Owner, repo.Name)
		key := strings.ToLower(name)
		if seen[key] {
			return nil, fmt.Errorf("%s: duplicate repository %q", filename, name)
		}
		seen[key] = true
		local := filepath.Join(source, "repos", name)
		action := "clone"
		info, err := root.Lstat(local)
		if err == nil {
			if !info.IsDir() {
				return nil, fmt.Errorf("%s is not a directory", local)
			}
			action = "fetch"
			if len(repo.Destinations) == 0 {
				action = "pull"
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		job := job{source, name, local, action, repo.Destinations}
		for _, dest := range repo.Destinations {
			if _, ok := keychain.Fields[dest]; !ok {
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
	for _, j := range jobs {
		for parent := path.Dir(j.name); parent != "."; parent = path.Dir(parent) {
			if seen[strings.ToLower(parent)] {
				return nil, fmt.Errorf("%s: overlapping repository paths %q and %q", filename, parent, j.name)
			}
		}
	}
	return jobs, nil
}
