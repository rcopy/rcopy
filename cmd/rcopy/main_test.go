package main

import (
	"strings"
	"testing"
)

func TestHelpDescribesBackupScope(t *testing.T) {
	summary, _, _ := strings.Cut(Help(), "Usage:")
	for _, phrase := range []string{"backs up", "default branch", "GitHub", "GitLab", "Bitbucket Cloud"} {
		if !strings.Contains(summary, phrase) {
			t.Errorf("help summary missing %q: %q", phrase, summary)
		}
	}
}
