package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/rcopy/rcopy/internal/provider"
)

func runAuth(args []string) error {
	if len(args) == 0 || args[0] != "login" {
		return fmt.Errorf("usage: rcopy auth login --provider <github|gitlab|bitbucket>")
	}
	flags := flag.NewFlagSet("auth login", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	selected := providerFlag(flags)
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if *selected == "" {
		return fmt.Errorf("--provider is required for auth login")
	}
	name := map[string]string{"github": "GitHub", "gitlab": "GitLab", "bitbucket": "Bitbucket"}[*selected]
	credentials, err := store.Configured(*selected)
	if err != nil {
		return err
	}
	if len(credentials) == 0 {
		if *selected == "bitbucket" {
			return fmt.Errorf("Bitbucket username and token are required; run rcopy keychain set --provider bitbucket")
		}
		return fmt.Errorf("%s token is not set; run rcopy keychain set --provider %s", name, *selected)
	}
	r, err := provider.Login(credentials[0])
	if err != nil {
		return err
	}
	fmt.Println(name, "authentication successful")
	fmt.Println()
	if r.Scopes != "" {
		fmt.Println("Granted scopes:", r.Scopes)
		fmt.Println()
	}
	fmt.Println("Token expires:", r.Expiration)
	fmt.Println()
	if r.Repository != "" {
		fmt.Println("Repository:", r.Repository)
	}
	fmt.Printf("%-22s %-7s %s\n", "Capability", "Result", "Required scope or permission")
	ready := "YES"
	printCheck := func(name string, check provider.Permission) {
		scope, reason := check.Scope, check.Reason
		result := "YES"
		if reason != "" {
			result, ready = "NO", "NO"
			scope += " — " + reason
		}
		fmt.Printf("%-22s %-7s %s\n", name, result, scope)
	}
	printCheck("List repositories", r.List)
	printCheck("Read repository", r.Read)
	printCheck("Write to repository", r.Write)
	printCheck("Create repository", r.Create)
	fmt.Println()
	fmt.Println("Token ready:", ready)
	return nil
}
