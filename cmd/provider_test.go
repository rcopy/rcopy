package main

import (
	"flag"
	"strings"
	"testing"
)

func TestProviderFlag(t *testing.T) {
	for input, want := range map[string]string{
		"GitHub": "github", "GITLAB": "gitlab", "BitBucket": "bitbucket",
		"GH": "github", "gh": "github", "gL": "gitlab", "bb": "bitbucket", "iHu": "github", "L": "gitlab",
		"git": "", "gb": "", "b": "", "hg": "", "gg": "", "unknown": "", "": "",
	} {
		flags := flag.NewFlagSet("test", flag.ContinueOnError)
		provider := providerFlag(flags)
		err := flags.Set("provider", input)
		if want == "" {
			if err == nil || !strings.Contains(err.Error(), "unknown provider") {
				t.Errorf("%q: expected unknown provider, got %v", input, err)
			}
		} else if err != nil || *provider != want {
			t.Errorf("%q: got %q, %v; want %q", input, *provider, err, want)
		}
	}
}

func TestCommandsRejectAmbiguousProvider(t *testing.T) {
	for _, tc := range []struct {
		run     func([]string) error
		command string
	}{
		{runList, ""}, {runAuth, "login"}, {runKeychain, "set"}, {runKeychain, "status"}, {runKeychain, "remove"},
	} {
		args := []string{"--provider", "git"}
		if tc.command != "" {
			args = append([]string{tc.command}, args...)
		}
		if err := tc.run(args); err == nil || !strings.Contains(err.Error(), "unknown provider") {
			t.Errorf("%v: got %v", args, err)
		}
	}
}
