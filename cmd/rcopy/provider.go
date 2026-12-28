package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/rcopy/rcopy/internal/keychain"
)

func providerFlag(flags *flag.FlagSet) *string {
	var provider string
	namedProviderFlag(flags, "provider", func(name string) { provider = name })
	return &provider
}

func namedProviderFlag(flags *flag.FlagSet, flagName string, set func(string)) {
	flags.Func(flagName, "github, gitlab, or bitbucket (case-insensitive unique subsequences accepted)", func(value string) error {
		input := strings.ToLower(value)
		match := ""
		for name := range keychain.Fields {
			if !isSubsequence(input, name) {
				continue
			}
			if match != "" {
				return fmt.Errorf("unknown provider %q for --%s: ambiguous abbreviation", value, flagName)
			}
			match = name
		}
		if match == "" {
			return fmt.Errorf("unknown provider %q for --%s", value, flagName)
		}
		set(match)
		return nil
	})
}

func isSubsequence(input, name string) bool {
	for _, ch := range input {
		i := strings.IndexRune(name, ch)
		if i < 0 {
			return false
		}
		name = name[i+1:]
	}
	return input != ""
}
