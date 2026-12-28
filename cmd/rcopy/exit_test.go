package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func checkCommandFailure(t *testing.T, args []string, want string) {
	t.Helper()
	if os.Getenv("RCOPY_TEST_COMMAND") == t.Name() {
		os.Args = append([]string{"rcopy"}, args...)
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), "RCOPY_TEST_COMMAND="+t.Name())
	cmd.Stdin = strings.NewReader("test-secret\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(stdout) != 0 {
		t.Fatalf("want exit 1 and empty stdout, got %v, stdout %q", err, stdout)
	}
	if !strings.Contains(stderr.String(), want) || strings.Contains(stderr.String(), "test-secret") {
		t.Errorf("unexpected stderr %q, want %q without credentials", stderr.String(), want)
	}
}
