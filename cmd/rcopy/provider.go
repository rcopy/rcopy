package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/rcopy/rcopy/internal/keychain"
)

func providerFlag(flags *flag.FlagSet) *string {
	var provider string
	flags.Func("provider", "github, gitlab, or bitbucket (case-insensitive unique subsequences accepted)", func(value string) error {
		input := strings.ToLower(value)
		match := ""
		for name := range keychain.Fields {
			if !isSubsequence(input, name) {
				continue
			}
			if match != "" {
				return fmt.Errorf("unknown provider %q for --provider: ambiguous abbreviation", value)
			}
			match = name
		}
		if match == "" {
			return fmt.Errorf("unknown provider %q for --provider", value)
		}
		provider = match
		return nil
	})
	return &provider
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
