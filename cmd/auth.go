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

func runAuth(args []string) error {
	if len(args) == 0 || args[0] != "login" {
		return fmt.Errorf("usage: rcopy auth login --provider <github>")
	}
	flags := flag.NewFlagSet("auth login", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	provider := flags.String("provider", "", "github")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if *provider != "github" {
		return fmt.Errorf("auth login currently supports only --provider github")
	}
	token, err := getCredential("github", "token")
	if err != nil {
		return err
	}
	if token == "" {
		return fmt.Errorf("GitHub token is not set; run rcopy keychain set --provider github")
	}
	if err := checkGitHubToken(token); err != nil {
		return fmt.Errorf("GitHub authentication failed: %w", err)
	}
	fmt.Println("GitHub authentication successful")
	return nil
}
