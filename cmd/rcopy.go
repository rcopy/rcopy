package main

import (
	"flag"
	"fmt"
	"github.com/rcopy/rcopy/pkg/clients"
	"github.com/rcopy/rcopy/pkg/util"
	"os"
)

func main() {
	var command string
	var provider string
	var cloneType string

	flag.StringVar(&command, "command", "info", "allowed values: info")
	flag.StringVar(&provider, "provider", "github", "allowed values: all, github, gitlab, bitbucket")
	flag.StringVar(&cloneType, "clone-type", "http", "allowed values: all, http, ssh")

	flag.Parse()
	fmt.Printf("command='%v', provider='%v', clone-type='%v'\n", command, provider, cloneType)

	secrets, err := util.LoadSecrets()

	if err != nil {
		fmt.Printf("Cannot load secrets from: '%v'\n", util.SecretFileName())
		os.Exit(1)
	}

	err = ValidateCommand(command)
	if err != nil {
		fmt.Println(err)
		fmt.Println(Help())
		os.Exit(1)
	}

	err = ValidateProvider(provider)
	if err != nil {
		fmt.Println(err)
		fmt.Println(Help())
		os.Exit(1)
	}

	err = ValidateCloneType(cloneType)
	if err != nil {
		fmt.Println(err)
		fmt.Println(Help())
		os.Exit(1)
	}

	Info(provider, cloneType, secrets)
}

func Info(provider, cloneType string, secrets *util.Secrets) {
	var providers []string
	if provider == "all" {
		providers = []string{"github", "gitlab", "bitbucket"}
	} else {
		providers = []string{provider}
	}

	var cloneTypes []string
	if cloneType == "all" {
		cloneTypes = []string{"ssh", "http"}
	} else {
		cloneTypes = []string{cloneType}
	}

	for _, p := range providers {
		for _, ct := range cloneTypes {
			infoInt(p, ct, secrets)
		}
	}
}

func infoInt(provider, cloneType string, secrets *util.Secrets) {
	switch provider {
	case "github":
		inst := clients.GitHubInstance
		inst.Token = secrets.Github.Token
		inst.CloneType = cloneType
		fmt.Println(inst.GetRepos())
	case "gitlab":
		inst := clients.GitLabInstance
		inst.User = secrets.Gitlab.User
		inst.Token = secrets.Gitlab.Token
		inst.CloneType = cloneType
		fmt.Println(inst.GetRepos())
	case "bitbucket":
		inst := clients.BitBucketInstance
		inst.User = secrets.Bitbucket.User
		inst.Token = secrets.Bitbucket.Token
		inst.CloneType = cloneType
		fmt.Println(inst.GetRepos())
	default:
		panic(fmt.Sprintf("Hosting provider '%v' yet not implemented", provider))
	}
}

func ValidateCommand(command string) error {
	if command != "info" {
		return fmt.Errorf("unknown command: '%v', allowed values: '%v'", command, "info")
	}

	return nil
}

func ValidateProvider(provider string) error {
	switch provider {
	case "all":
		return nil
	case "github":
		return nil
	case "gitlab":
		return nil
	case "bitbucket":
		return nil
	default:
		return fmt.Errorf("uknown provider: '%v', allowed values: '%v'", provider, "github, gitlab, bitbucket")
	}
}

func ValidateCloneType(cloneType string) error {
	switch cloneType {
	case "all":
		return nil
	case "ssh":
		return nil
	case "http":
		return nil
	default:
		return fmt.Errorf("unkown clone-type: '%v', allowed values: '%v'", cloneType, "http, ssh")
	}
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
