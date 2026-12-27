package main

import (
	"flag"
	"fmt"
	"os"
)

func runAuth(args []string) error {
	if len(args) == 0 || args[0] != "login" {
		return fmt.Errorf("usage: rcopy auth login --provider <github|gitlab|bitbucket>")
	}
	flags := flag.NewFlagSet("auth login", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	provider := flags.String("provider", "", "github, gitlab, or bitbucket")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if *provider != "github" && *provider != "gitlab" && *provider != "bitbucket" {
		return fmt.Errorf("auth login supports --provider github, gitlab, or bitbucket")
	}
	providerName := "GitHub"
	if *provider == "gitlab" {
		providerName = "GitLab"
	} else if *provider == "bitbucket" {
		providerName = "Bitbucket"
	}
	if *provider == "bitbucket" {
		username, err := getCredential(*provider, "username")
		if err != nil {
			return err
		}
		token, err := getCredential(*provider, "token")
		if err != nil {
			return err
		}
		if username == "" || token == "" {
			return fmt.Errorf("Bitbucket username and token are required; run rcopy keychain set --provider bitbucket")
		}
		return loginBitbucket(username, token)
	}
	token, err := getCredential(*provider, "token")
	if err != nil {
		return err
	}
	if token == "" {
		return fmt.Errorf("%s token is not set; run rcopy keychain set --provider %s", providerName, *provider)
	}
	if *provider == "github" {
		return loginGitHub(token)
	}
	return loginGitLab(token)
}
