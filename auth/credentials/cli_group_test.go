package credentials

import (
	"embed"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/databricks/sdk-go/auth"
	"github.com/databricks/sdk-go/core/profiles"
	"github.com/google/go-cmp/cmp"
)

//go:embed testdata/cli-groups
var cliGroupFixtures embed.FS

type cliGroupScenario struct {
	Profile profiles.Profile
	Steps   []struct{ Mode, Token, Expiry string }
}

type cliGroupAuthResult struct {
	Headers       []auth.Header
	Provider      string
	Error         string
	CLINotFound   bool
	TargetMissing bool
}

type cliGroupResult struct {
	Results      []cliGroupAuthResult
	Invocations  []string
	OIDCRequests []url.Values
}

func TestDefaultCredentials_CLIWithGroup(t *testing.T) {
	cases, err := cliGroupFixtures.ReadDir("testdata/cli-groups")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range cases {
		t.Run(entry.Name(), func(t *testing.T) {
			dir := path.Join("testdata/cli-groups", entry.Name())
			var input cliGroupScenario
			readCLIGroupFixture(t, path.Join(dir, "input.json"), &input)
			var want cliGroupResult
			readCLIGroupFixture(t, path.Join(dir, "want.json"), &want)
			if diff := cmp.Diff(want, runCLIGroupScenario(t, input)); diff != "" {
				t.Errorf("grouped CLI authentication mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func readCLIGroupFixture(t *testing.T, name string, target any) {
	t.Helper()
	content, err := cliGroupFixtures.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, target); err != nil {
		t.Fatal(err)
	}
}

func runCLIGroupScenario(t *testing.T, input cliGroupScenario) cliGroupResult {
	t.Helper()
	isolateOIDCEnvironment(t)
	t.Setenv(defaultOIDCTokenEnv, "id-token")
	t.Setenv(envFakeCLIArgs, "")
	server := newFakeOIDCServer()
	t.Cleanup(server.Close)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	input.Profile.Host = strings.ReplaceAll(input.Profile.Host, "HOST", server.server.URL)
	input.Profile.DatabricksCLIPath = strings.ReplaceAll(input.Profile.DatabricksCLIPath, "CLI", executable)
	logPath := filepath.Join(t.TempDir(), "cli-args")
	if err := os.WriteFile(logPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envFakeCLILog, logPath)
	creds := NewDefaultCredentials(DefaultCredentialsOptions{Profile: &input.Profile})
	var got cliGroupResult
	for _, step := range input.Steps {
		setFakeCLIEnv(t, step.Mode)
		t.Setenv(envFakeToken, step.Token)
		t.Setenv(envFakeExpiry, step.Expiry)
		headers, err := creds.AuthHeaders(t.Context())
		result := cliGroupAuthResult{Headers: headers, Provider: creds.Name(),
			CLINotFound: errors.Is(err, errCLINotFound), TargetMissing: errors.Is(err, errProfileOrHostRequired)}
		if err != nil {
			result.Error = err.Error()
		}
		if result.CLINotFound {
			// LookPath includes platform-specific details after the sentinel.
			result.Error = errCLINotFound.Error()
		}
		got.Results = append(got.Results, result)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) > 0 {
		got.Invocations = strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(log), server.server.URL, "HOST"), "\n"), "\n")
	}
	got.OIDCRequests = server.requests
	return got
}
