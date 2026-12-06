package feedback

import (
	"os"
	"os/exec"
	"strings"

	"github.com/cli/go-gh/v2/pkg/auth"
)

// authToken finds the token for host the way gh itself does: the environment
// (GH_TOKEN, GITHUB_TOKEN, their enterprise forms) and gh's hosts.yml first,
// then `gh auth token --hostname <host>`.
//
// go-gh's own fallback runs `gh auth token --secure-storage`, which gh 2.106
// still accepts but answers with "no oauth token found" for an account whose
// token is in the system keyring. That left every command without a token
// ("authentication token not found for host github.com") while `gh` itself
// was logged in. Asking without the flag gets the active account's token from
// wherever gh keeps it.
//
// An empty result leaves the lookup to go-gh, which reports the missing token.
func authToken(host string) string {
	if token, _ := auth.TokenFromEnvOrConfig(host); token != "" {
		return token
	}
	gh := os.Getenv("GH_PATH")
	if gh == "" {
		var err error
		if gh, err = exec.LookPath("gh"); err != nil {
			return ""
		}
	}
	out, err := exec.Command(gh, "auth", "token", "--hostname", host).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
