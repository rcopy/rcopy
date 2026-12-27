package main

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestKeychainCommands(t *testing.T) {
	for provider, fields := range providerFields {
		t.Run(provider, func(t *testing.T) {
			originalGet, originalSet, originalDelete := keychainGet, keychainSet, keychainDelete
			t.Cleanup(func() { keychainGet, keychainSet, keychainDelete = originalGet, originalSet, originalDelete })

			var gotSet, gotDelete []string
			values := map[string]string{}
			keychainGet = func(service, key string) (string, error) {
				if service != keychainService {
					t.Fatalf("service = %q, want %q", service, keychainService)
				}
				value, ok := values[key]
				if !ok {
					return "", keyring.ErrNotFound
				}
				return value, nil
			}
			keychainSet = func(service, key, value string) error {
				if service != keychainService {
					t.Fatalf("service = %q, want %q", service, keychainService)
				}
				gotSet = append(gotSet, key)
				values[key] = value
				return nil
			}
			keychainDelete = func(service, key string) error {
				if service != keychainService {
					t.Fatalf("service = %q, want %q", service, keychainService)
				}
				gotDelete = append(gotDelete, key)
				return nil
			}

			oldStdin := os.Stdin
			stdin, err := os.CreateTemp(t.TempDir(), "stdin")
			if err != nil {
				t.Fatal(err)
			}
			for range fields {
				_, _ = io.WriteString(stdin, "do-not-print-this\n")
			}
			_, _ = stdin.Seek(0, io.SeekStart)
			os.Stdin = stdin
			t.Cleanup(func() { os.Stdin = oldStdin })

			output, err := captureOutput(t, func() error {
				return runKeychain(append([]string{"set"}, providerArgs(provider)...))
			})
			if err != nil {
				t.Fatalf("set failed: %v", err)
			}
			if strings.Contains(output, "do-not-print-this") || len(gotSet) != len(fields) {
				t.Fatalf("set leaked a credential or saved unexpected fields: output=%q fields=%v", output, gotSet)
			}

			output, err = captureOutput(t, func() error {
				return runKeychain(append([]string{"status"}, providerArgs(provider)...))
			})
			if err != nil || strings.Contains(output, "do-not-print-this") {
				t.Fatalf("status error=%v output=%q", err, output)
			}
			for _, field := range fields {
				if !strings.Contains(output, field+": set") {
					t.Errorf("status missing field state for %q: %q", field, output)
				}
			}

			if _, err := captureOutput(t, func() error {
				return runKeychain(append([]string{"remove"}, providerArgs(provider)...))
			}); err != nil {
				t.Fatalf("remove failed: %v", err)
			}
			wantKeys := make([]string, len(fields))
			for i, field := range fields {
				wantKeys[i] = keychainKey(provider, field)
			}
			if !reflect.DeepEqual(gotSet, wantKeys) || !reflect.DeepEqual(gotDelete, wantKeys) {
				t.Fatalf("set/delete keys = %v/%v, want %v", gotSet, gotDelete, wantKeys)
			}
		})
	}
}

func TestKeychainHelpListsCredentials(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"-h"}} {
		output, err := captureOutput(t, func() error { return runKeychain(args) })
		if err != nil {
			t.Fatalf("runKeychain(%v) error = %v", args, err)
		}
		for _, want := range []string{"github     token", "gitlab     token", "bitbucket  username, token"} {
			if !strings.Contains(output, want) {
				t.Errorf("runKeychain(%v) help missing %q: %q", args, want, output)
			}
		}
	}
}

func TestKeychainRejectsInvalidProviderBeforeStoreAccess(t *testing.T) {
	originalGet := keychainGet
	keychainGet = func(string, string) (string, error) {
		t.Fatal("keychain accessed for invalid provider")
		return "", nil
	}
	t.Cleanup(func() { keychainGet = originalGet })

	for _, args := range [][]string{{"status"}, {"status", "--provider", "github-enterprise"}, {"status", "--provider", ""}} {
		_, err := captureOutput(t, func() error { return runKeychain(args) })
		if err == nil || !strings.Contains(err.Error(), "--provider") {
			t.Errorf("runKeychain(%v) error = %v, want helpful provider error", args, err)
		}
	}
}

func TestKeychainErrorsDoNotPrintCredentials(t *testing.T) {
	originalSet := keychainSet
	keychainSet = func(string, string, string) error { return errors.New("keychain unavailable") }
	t.Cleanup(func() { keychainSet = originalSet })

	oldStdin := os.Stdin
	stdin, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(stdin, "super-secret-value\n")
	_, _ = stdin.Seek(0, io.SeekStart)
	os.Stdin = stdin
	t.Cleanup(func() { os.Stdin = oldStdin })

	output, err := captureOutput(t, func() error {
		return runKeychain([]string{"set", "--provider", "github"})
	})
	if err == nil || !strings.Contains(err.Error(), "cannot save token") || !strings.Contains(err.Error(), "keychain unavailable") {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(output, "super-secret-value") || strings.Contains(err.Error(), "super-secret-value") {
		t.Fatalf("credential leaked: output=%q error=%q", output, err)
	}
}

func providerArgs(provider string) []string { return []string{"--provider", provider} }

func captureOutput(t *testing.T, run func() error) (string, error) {
	t.Helper()
	oldStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	runErr := run()
	_ = writer.Close()
	os.Stdout = oldStdout
	output, readErr := io.ReadAll(reader)
	_ = reader.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(output), runErr
}

func TestConfiguredProvidersReadsOnlySelectedKeychainFields(t *testing.T) {
	original := keychainGet
	t.Cleanup(func() { keychainGet = original })
	keychainGet = func(service, key string) (string, error) {
		switch key {
		case "bitbucket.username":
			return "team", nil
		case "bitbucket.token":
			return "test-token", nil
		default:
			t.Fatalf("unexpected key %s", key)
			return "", nil
		}
	}
	got, err := configuredProviders("bitbucket")
	want := []providerCredentials{{provider: "bitbucket", username: "team", token: "test-token"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, error %v", got, err)
	}
}
