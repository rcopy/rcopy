package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/rcopy/rcopy/internal/keychain"
	"golang.org/x/term"
)

var store = keychain.System()

func runKeychain(args []string) error {
	if len(args) == 0 {
		fmt.Print(keychainUsage)
		return nil
	}
	action := args[0]
	if action == "help" || action == "--help" || action == "-h" {
		fmt.Print(keychainUsage)
		return nil
	}
	if action != "set" && action != "status" && action != "remove" {
		return fmt.Errorf("unknown keychain action %q; use set, status, or remove", action)
	}
	flags := flag.NewFlagSet("keychain "+action, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	provider := providerFlag(flags)
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	fields, ok := keychain.Fields[*provider]
	if !ok {
		return fmt.Errorf("--provider is required and must be github, gitlab, or bitbucket")
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	switch action {
	case "set":
		input := bufio.NewReader(os.Stdin)
		for _, field := range fields {
			value, err := readCredential(input, field)
			if err != nil {
				return fmt.Errorf("%s: %w", *provider, err)
			}
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("%s: %s cannot be empty", *provider, field)
			}
			if err := store.Save(*provider, field, value); err != nil {
				return fmt.Errorf("%s: cannot save %s to OS keychain: %w", *provider, field, err)
			}
		}
		fmt.Printf("[OK] %s credentials saved to OS keychain\n", *provider)
	case "status":
		for _, field := range fields {
			value, err := store.Credential(*provider, field)
			if err != nil {
				return fmt.Errorf("%s: %w", *provider, err)
			}
			status := "set"
			if value == "" {
				status = "not set"
			}
			fmt.Printf("%s: %s\n", field, status)
		}
	case "remove":
		for _, field := range fields {
			err := store.Remove(*provider, field)
			if err != nil {
				return fmt.Errorf("%s: cannot remove %s from OS keychain: %w", *provider, field, err)
			}
		}
		fmt.Printf("[OK] %s credentials removed from OS keychain\n", *provider)
	}
	return nil
}

const keychainUsage = `Usage: rcopy keychain <set|status|remove> --provider <github|gitlab|bitbucket>

Credentials required by set:
  github     token
  gitlab     token
  bitbucket  username, token

Actions:
  set        Prompt for and save the provider credentials
  status     Show whether each credential is set
  remove     Remove the provider credentials
`

func readCredential(input *bufio.Reader, field string) (string, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		fmt.Fprintf(os.Stderr, "%s: ", field)
		value, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", fmt.Errorf("cannot read %s: %w", field, err)
		}
		return string(value), nil
	}
	line, err := input.ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("cannot read %s: %w", field, err)
	}
	return strings.TrimRight(line, "\r\n"), nil
}
