package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
)

var checkGitHubToken = func(token string) error {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("request to GitHub failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub rejected the token (HTTP %d)", resp.StatusCode)
	}
	return nil
}

var checkGitLabToken = func(token string) error {
	req, err := http.NewRequest(http.MethodGet, "https://gitlab.com/api/v4/user", nil)
	if err != nil {
		return err
	}
	req.Header.Set("PRIVATE-TOKEN", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("request to GitLab failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitLab rejected the token (HTTP %d)", resp.StatusCode)
	}
	return nil
}

var checkBitbucketToken = func(username, token string) error {
	req, err := http.NewRequest(http.MethodGet, "https://api.bitbucket.org/2.0/repositories/"+username+"?role=owner", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("request to Bitbucket failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Bitbucket rejected the token (HTTP %d)", resp.StatusCode)
	}
	return nil
}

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
		if err := checkBitbucketToken(username, token); err != nil {
			return fmt.Errorf("Bitbucket authentication failed: %w", err)
		}
		fmt.Println("Bitbucket authentication successful")
		return nil
	}
	token, err := getCredential(*provider, "token")
	if err != nil {
		return err
	}
	if token == "" {
		return fmt.Errorf("%s token is not set; run rcopy keychain set --provider %s", providerName, *provider)
	}
	var check func(string) error
	if *provider == "github" {
		check = checkGitHubToken
	} else {
		check = checkGitLabToken
	}
	if err := check(token); err != nil {
		return fmt.Errorf("%s authentication failed: %w", providerName, err)
	}
	fmt.Printf("%s authentication successful\n", providerName)
	return nil
}
