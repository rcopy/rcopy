package git

import (
	"os"
	"strings"
	"testing"
)

func TestUpdateRejectsDifferentOrigin(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var client Client
	if _, err := client.run(root.Name(), "init", "repo"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.run(root.Name(), "-C", "repo", "remote", "add", "origin", "old"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Update(root, "repo", "new", false); err == nil || !strings.Contains(err.Error(), "origin does not match source") {
		t.Fatalf("unexpected error: %v", err)
	}
}
