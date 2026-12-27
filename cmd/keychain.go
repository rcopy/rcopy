package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

const keychainService = "rcopy"

var (
	keychainGet    = keyring.Get
	keychainSet    = keyring.Set
	keychainDelete = keyring.Delete
)

var providerFields = map[string][]string{
	"github":    {"token"},
	"gitlab":    {"token"},
	"bitbucket": {"username", "token"},
}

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
	fields, ok := providerFields[*provider]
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
				return err
			}
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("%s cannot be empty", field)
			}
			if err := keychainSet(keychainService, keychainKey(*provider, field), value); err != nil {
				return fmt.Errorf("cannot save %s to OS keychain: %w", field, err)
			}
		}
		fmt.Printf("[OK] %s credentials saved to OS keychain\n", *provider)
	case "status":
		for _, field := range fields {
			value, err := getCredential(*provider, field)
			if err != nil {
				return err
			}
			status := "set"
			if value == "" {
				status = "not set"
			}
			fmt.Printf("%s: %s\n", field, status)
		}
	case "remove":
		for _, field := range fields {
			err := keychainDelete(keychainService, keychainKey(*provider, field))
			if err != nil && !errors.Is(err, keyring.ErrNotFound) {
				return fmt.Errorf("cannot remove %s from OS keychain: %w", field, err)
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

func keychainKey(provider, field string) string { return provider + "." + field }

func getCredential(provider, field string) (string, error) {
	value, err := keychainGet(keychainService, keychainKey(provider, field))
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cannot read %s from OS keychain: %w", field, err)
	}
	return value, nil
}

type providerCredentials struct {
	provider, username, token string
}

func configuredProviders(selected string) ([]providerCredentials, error) {
	var result []providerCredentials
nextProvider:
	for _, name := range slices.Sorted(maps.Keys(providerFields)) {
		if selected != "" && selected != name {
			continue
		}
		credentials := providerCredentials{provider: name}
		for _, field := range providerFields[name] {
			value, err := getCredential(name, field)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if value == "" {
				continue nextProvider
			}
			switch field {
			case "username":
				credentials.username = value
			case "token":
				credentials.token = value
			}
		}
		result = append(result, credentials)
	}
	return result, nil
}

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
