package feedback

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGh writes a `gh` that records its arguments and prints out (or fails
// when out is empty), points GH_PATH at it and leaves no token in the
// environment or in gh's config, so only the fake can answer.
func fakeGh(t *testing.T, out string) (argsFile string) {
	t.Helper()
	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args")
	body := "#!/bin/sh\necho \"$@\" > " + argsFile + "\n"
	if out == "" {
		body += "echo 'no oauth token found for github.com' >&2\nexit 1\n"
	} else {
		body += "echo " + out + "\n"
	}
	gh := filepath.Join(dir, "gh")
	if err := os.WriteFile(gh, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", gh)
	t.Setenv("GH_CONFIG_DIR", t.TempDir())
	for _, v := range []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"} {
		t.Setenv(v, "")
	}
	return argsFile
}

func TestAuthTokenAsksGhWithoutSecureStorage(t *testing.T) {
	args := fakeGh(t, "keyring-token")

	if got := authToken("github.com"); got != "keyring-token" {
		t.Fatalf("token = %q, want the one gh printed", got)
	}
	b, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(b)); got != "auth token --hostname github.com" {
		t.Fatalf("gh called with %q", got)
	}
}

func TestAuthTokenPrefersTheEnvironment(t *testing.T) {
	args := fakeGh(t, "keyring-token")
	t.Setenv("GH_TOKEN", "env-token")

	if got := authToken("github.com"); got != "env-token" {
		t.Fatalf("token = %q, want GH_TOKEN's", got)
	}
	if _, err := os.Stat(args); !os.IsNotExist(err) {
		t.Fatal("gh was run although GH_TOKEN was set")
	}
}

func TestAuthTokenIsEmptyWhenGhHasNone(t *testing.T) {
	fakeGh(t, "")

	if got := authToken("github.com"); got != "" {
		t.Fatalf("token = %q, want empty so go-gh reports the missing token", got)
	}
}
