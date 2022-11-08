package main

import (
	"fmt"
	"github.com/rcopy/rcopy/pkg/clients"
	"github.com/rcopy/rcopy/pkg/util"
	"os"
	"path"
)

func main() {
	secrets, err := util.LoadSecrets()

	if err != nil {
		fmt.Printf("Cannot load secrets from: '%v'\n", util.SecretFileName())
		os.Exit(1)
	}

	config, err := util.LoadConfig()
	if err != nil {
		fmt.Printf("Cannot load config from: '%v'\n", util.ConfigFileName())
		os.Exit(1)
	}

	store := config.Storage.Path
	err = os.MkdirAll(store, 0700)
	if err != nil {
		fmt.Printf("cannot create directory '%v' for storage with error: '%v'\n", store, err)
		os.Exit(1)
	}

	process("github", config.Providers.Github, secrets, store)
	process("gitlab", config.Providers.Gitlab, secrets, store)
	process("bitbucket", config.Providers.Bitbucket, secrets, store)
}

func process(provider string, repo util.ConfigRepo, secrets *util.Secrets, store string) {
	providerRepos, err := extractRepos(provider, repo, secrets)
	if err != nil {
		fmt.Printf("cannot get github repos, with error: '%v'", err)
		os.Exit(1)
	}
	fmt.Printf("%vRepos: %v\n", provider, providerRepos)
	err = cloneRepos(providerRepos, store)
	if err != nil {
		fmt.Printf("cannot clone repos with error '%v'\n", err)
		os.Exit(1)
	}
}

func infoInt(provider, cloneType string, secrets *util.Secrets) ([]clients.Repo, error) {
	switch provider {
	case "github":
		inst := clients.GitHubInstance
		inst.Token = secrets.Github.Token
		inst.CloneType = cloneType
		return inst.GetRepos()
	case "gitlab":
		inst := clients.GitLabInstance
		inst.User = secrets.Gitlab.User
		inst.Token = secrets.Gitlab.Token
		inst.CloneType = cloneType
		return inst.GetRepos()
	case "bitbucket":
		inst := clients.BitBucketInstance
		inst.User = secrets.Bitbucket.User
		inst.Token = secrets.Bitbucket.Token
		inst.CloneType = cloneType
		return inst.GetRepos()
	default:
		panic(fmt.Sprintf("Hosting provider '%v' yet not implemented", provider))
	}
}

func extractRepos(provider string, config util.ConfigRepo, secrets *util.Secrets) ([]clients.Repo, error) {
	providerRepos, err := infoInt(provider, config.CloneType, secrets)
	if err != nil {
		return nil, fmt.Errorf("cannot get github repos, with error: '%v'", providerRepos)
	}

	githubRepoDict := map[string]clients.Repo{}
	for _, githubRepo := range providerRepos {
		githubRepoDict[githubRepo.Name] = githubRepo
	}

	repos := []clients.Repo{}

	for _, repo := range config.Repos {
		if providerRepo, ok := githubRepoDict[repo.Name]; ok {
			repos = append(repos, providerRepo)
		} else {
			return nil, fmt.Errorf("repo '%v' marked as master in '%v', but it doesn't exist",
				repo.Name,
				provider)
		}
	}

	return repos, nil
}

func cloneRepos(repos []clients.Repo, store string) error {
	for _, repo := range repos {
		repoDir := path.Join(store, repo.Name)
		err := clients.GitInstance.Clone(repo.CloneURL, repoDir)
		if err == nil {
			fmt.Printf("successful cloned '%v' from '%v' into '%v'\n",
				repo.Name,
				repo.CloneURL,
				repoDir)
		} else {
			return fmt.Errorf("clone failed with error: '%v'\n", err)

		}
	}

	return nil
}

func Help() string {
	return `
          rcopy program to synchronize git repositories from some providers
               (such as github, gitlab, bitbucket) and to do some supportive operations
          Usage: ./rcopy --command <command> [--provider provider] ...

          Options:
          
          command - what to do with repository
          allowed values: (info)
          info - print info about repository in specific format

          provider (also p) - provider git repositories.
          allowed values: (github, gitlab, bitbucket)

          
          Example of usage:
               TOKEN=<token> ./rcopy --command=info --provider=github - print info about all repositories 
                    of github user with tokens <token>
     `
}
