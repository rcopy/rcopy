package main

import (
	"errors"
	"strings"
	"testing"
)

func TestAuthLoginChecksStoredGitHubToken(t *testing.T) {
	originalGet, originalCheck := keychainGet, checkGitHubToken
	t.Cleanup(func() {
		keychainGet = originalGet
		checkGitHubToken = originalCheck
	})
	keychainGet = func(service, key string) (string, error) {
		if service != keychainService || key != "github.token" {
			t.Fatalf("keychain lookup = %q/%q", service, key)
		}
		return "test-token", nil
	}
	checkGitHubToken = func(token string) error {
		if token != "test-token" {
			t.Fatalf("checked token = %q", token)
		}
		return nil
	}
	output, err := captureOutput(t, func() error {
		return runAuth([]string{"login", "--provider", "github"})
	})
	if err != nil || !strings.Contains(output, "GitHub authentication successful") {
		t.Fatalf("runAuth error=%v output=%q", err, output)
	}
}

func TestAuthLoginReportsRejectedGitHubToken(t *testing.T) {
	originalGet, originalCheck := keychainGet, checkGitHubToken
	t.Cleanup(func() {
		keychainGet = originalGet
		checkGitHubToken = originalCheck
	})
	keychainGet = func(string, string) (string, error) { return "bad-token", nil }
	checkGitHubToken = func(string) error { return errors.New("GitHub rejected the token (HTTP 401)") }
	_, err := captureOutput(t, func() error {
		return runAuth([]string{"login", "--provider", "github"})
	})
	if err == nil || !strings.Contains(err.Error(), "GitHub authentication failed") {
		t.Fatalf("runAuth error = %v", err)
	}
}

func TestAuthLoginChecksStoredGitLabToken(t *testing.T) {
	originalGet, originalCheck := keychainGet, checkGitLabToken
	t.Cleanup(func() {
		keychainGet = originalGet
		checkGitLabToken = originalCheck
	})
	keychainGet = func(service, key string) (string, error) {
		if service != keychainService || key != "gitlab.token" {
			t.Fatalf("keychain lookup = %q/%q", service, key)
		}
		return "test-token", nil
	}
	checkGitLabToken = func(token string) error {
		if token != "test-token" {
			t.Fatalf("checked token = %q", token)
		}
		return nil
	}
	output, err := captureOutput(t, func() error {
		return runAuth([]string{"login", "--provider", "gitlab"})
	})
	if err != nil || !strings.Contains(output, "GitLab authentication successful") {
		t.Fatalf("runAuth error=%v output=%q", err, output)
	}
}

func TestAuthLoginChecksStoredBitbucketCredentials(t *testing.T) {
	originalGet, originalCheck := keychainGet, checkBitbucketCredentials
	t.Cleanup(func() {
		keychainGet = originalGet
		checkBitbucketCredentials = originalCheck
	})
	keychainGet = func(service, key string) (string, error) {
		if service != keychainService {
			t.Fatalf("keychain service = %q", service)
		}
		switch key {
		case "bitbucket.email":
			return "user@example.com", nil
		case "bitbucket.token":
			return "test-token", nil
		default:
			t.Fatalf("unexpected keychain key %q", key)
			return "", nil
		}
	}
	checkBitbucketCredentials = func(email, token string) error {
		if email != "user@example.com" || token != "test-token" {
			t.Fatalf("checked credentials = %q/%q", email, token)
		}
		return nil
	}
	output, err := captureOutput(t, func() error {
		return runAuth([]string{"login", "--provider", "bitbucket"})
	})
	if err != nil || !strings.Contains(output, "Bitbucket authentication successful") {
		t.Fatalf("runAuth error=%v output=%q", err, output)
	}
}
