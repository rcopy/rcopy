package main

import (
	"fmt"
	"github.com/rcopy/rcopy/pkg/clients"
	"github.com/rcopy/rcopy/pkg/util"
	"os"
	"path"
	"time"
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
	if _, err := os.Stat(store); err != nil {
		if !os.IsExist(err) {
			fmt.Printf("cannot check on exists path: %v with error: %v", store, err)
			os.Exit(1)
		}
	} else {
		os.RemoveAll(store)
	}

	err = os.MkdirAll(store, 0700)
	if err != nil {
		fmt.Printf("cannot create directory '%v' for storage with error: '%v'\n", store, err)
		os.Exit(1)
	}

	providers := map[string]clients.RepositoryProvider{}
	for provider, cfg := range config.RepositoryProviders {
		providers[provider] = resolveProvider(provider, cfg.Prototype, secrets)
	}

	for provider, cfg := range config.RepositoryProviders {
		process(
			providers[provider],
			providers,
			cfg,
			store,
		)
	}
}

func resolveProvider(provider, prototype string, secrets *util.Secrets) clients.RepositoryProvider {
	secret := (*secrets)[provider]

	switch provider {
	case "github":
		return clients.GitHubFactoryInstance.Create(
			secret.User, secret.Token, prototype)
	case "gitlab":
		return clients.GitLabFactoryInstance.Create(
			secret.User, secret.Token, prototype)
	case "bitbucket":
		return clients.BitBucketFactoryInstance.Create(
			secret.User, secret.Token, prototype)
	default:
		panic(fmt.Sprintf("Hosting provider '%v' yet not implemented", provider))
	}
}

func process(provider clients.RepositoryProvider,
	providers map[string]clients.RepositoryProvider,
	repo util.ConfigRepo, store string) {
	providerRepos, err := extractRepos(provider, repo)
	if err != nil {
		fmt.Printf("[from=%v] cannot get github repos, with error: '%v'\n", provider.Name(), err)
		os.Exit(1)
	}
	fmt.Printf("[from=%v] repos: %v\n", provider.Name(), providerRepos)

	anotherProviders := []clients.RepositoryProvider{}

	for name, prv := range providers {
		if name != provider.Name() {
			anotherProviders = append(anotherProviders, prv)
		}
	}

	err = dupRepos(provider, providerRepos, anotherProviders, store)
	if err != nil {
		fmt.Printf("[from=%v] cannot clone repos with error '%v'\n", provider.Name(), err)
		os.Exit(1)
	}
}

func extractRepos(provider clients.RepositoryProvider, config util.ConfigRepo) ([]clients.Repo, error) {
	providerRepos, err := provider.GetRepos()
	if err != nil {
		return nil, fmt.Errorf("cannot get github repos, with error: '%v'", providerRepos)
	}

	repoDict := map[string]clients.Repo{}
	for _, repo := range providerRepos {
		repoDict[repo.Name] = repo
	}

	repos := []clients.Repo{}

	for _, repo := range config.Repos {
		if providerRepo, ok := repoDict[repo.Name]; ok {
			repos = append(repos, providerRepo)
		} else {
			return nil, fmt.Errorf("[from=%v] repo '%v' marked as master in '%v', but it doesn't exist",
				provider.Name(),
				repo.Name,
				provider)
		}
	}

	return repos, nil
}

func dupRepos(sourceProvider clients.RepositoryProvider, repos []clients.Repo,
	providers []clients.RepositoryProvider, store string) (errResult error) {
	for _, repo := range repos {
		repoDir := path.Join(store, repo.Name)
		err := clients.GitInstance.Clone(repo.CloneURL, repoDir)
		if err == nil {
			fmt.Printf("[from=%v] successful cloned '%v' from '%v' into '%v'\n",
				sourceProvider.Name(),
				repo.Name,
				repo.CloneURL,
				repoDir)
		} else {
			return fmt.Errorf("[from=%v] clone failed with error: '%v'\n", sourceProvider.Name(), err)
		}

		var workDir string

		workDir, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("internal err: '%v'\n", err)
		}
		curDir := workDir

		err = os.Chdir(repoDir)
		if err != nil {
			return fmt.Errorf("cannot set dir err: '%v'\n", err)
		}

		defer func() {
			err = os.Chdir(curDir)
			if err != nil {
				setDirErr := fmt.Errorf("cannot set dir err: '%v'\n", err)
				if errResult == nil {
					errResult = setDirErr
				} else {
					errResult = fmt.Errorf("mutliple errors: '%v' and '%v'\n", errResult, setDirErr)
				}
			}
		}()

		for _, destinationProvider := range providers {
			exists, err := destinationProvider.ExistsRepo(repo.Name)
			if err != nil {
				return fmt.Errorf("[] [] cannot check repository: %v exists with error: %v\n",
					exists,
					err)
			}

			if exists {
				err = destinationProvider.RemoveRepo(repo.Name)
				if err != nil {
					return fmt.Errorf("[from=%v] [to=%v] cannot remove repostory: %v with error: %v\n",
						sourceProvider.Name(),
						destinationProvider.Name(),
						repo.Name,
						err,
					)
				}
			}

			for exists, err = destinationProvider.ExistsRepo(repo.Name); exists && err != nil; {
				time.Sleep(5 * time.Second)
			}

			if err != nil {
				return fmt.Errorf("[] [] cannot check repository: %v exists with error: %v\n",
					exists,
					err)
			}

			newRepo, err := destinationProvider.CreateRepo(repo.Name)
			if err != nil {
				return fmt.Errorf("[from=%v] [to=%v] cannot create repostory: %v with error: %v",
					sourceProvider.Name(),
					destinationProvider.Name(),
					repo.Name,
					err,
				)
			}

			fmt.Printf("[from=%v] [to=%v] create new repo: %v\n",
				sourceProvider.Name(),
				destinationProvider.Name(),
				newRepo.Name)

			remoteURL := destinationProvider.RemoteURL(repo.Name)
			err = clients.GitInstance.RemoteAdd(destinationProvider.Name(), remoteURL)
			if err == nil {
				fmt.Printf("[from=%v] [to=%v] succecssul set remote for '%v' to '%v'\n",
					sourceProvider.Name(),
					destinationProvider.Name(),
					repoDir,
					remoteURL,
				)
			} else {
				return fmt.Errorf("[from=%v] [to=%v] set remote failed with error: '%v'\n",
					sourceProvider.Name(),
					destinationProvider.Name(),
					err,
				)
			}

			branch := "master"
			err = clients.GitInstance.Push(destinationProvider.Name(), branch)
			if err != nil {
				return fmt.Errorf("[from=%v] [to=%v] cannot push repository: %v, branch: %v with error: %v",
					sourceProvider.Name(),
					destinationProvider.Name(),
					repo.Name,
					branch,
					err,
				)
			}

			fmt.Printf("[from=%v] [to=%v] successfull push repository: %v, branch: %v\n",
				sourceProvider.Name(),
				destinationProvider.Name(),
				repo.Name,
				branch)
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
