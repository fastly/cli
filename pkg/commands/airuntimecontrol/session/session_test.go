package session_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	root "github.com/fastly/cli/pkg/commands/airuntimecontrol"
	sub "github.com/fastly/cli/pkg/commands/airuntimecontrol/session"
	fstfmt "github.com/fastly/cli/pkg/fmt"
	"github.com/fastly/cli/pkg/testutil"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/session"
)

func TestSessionList(t *testing.T) {
	sessions := session.Sessions{
		Data: []session.Session{
			{
				ID:                   "5f8a3b2c1d0e9f8a7b6c5d4e",
				VirtualKeyID:         "75352aad10d9828b8de7",
				VirtualKeyName:       "go-fastly-test-key",
				Model:                "claude-sonnet-4-20250514",
				Provider:             "my-anthropic-connection",
				ProviderConnectionID: "pTfnUUBcU1yv8SoRJn5PZ2",
				PrimaryProvider:      "3n9xK2mQpL8vRtY4wBzC7d",
				Requests:             3,
				InputTokens:          120,
				OutputTokens:         240,
				Violations:           2,
				FirewallEnabled:      true,
				FirewallOutcome:      "blocked",
				FirewallStage:        "input",
				FirewallPolicy:       "default",
				CreatedAt:            "2026-07-29T16:22:36Z",
				UpdatedAt:            "2026-07-29T16:22:36Z",
			},
			{
				ID:                   "6a9b4c3d2e1f0a9b8c7d6e5f",
				VirtualKeyID:         "75352aad10d9828b8de7",
				VirtualKeyName:       "go-fastly-test-key",
				Model:                "claude-sonnet-4-20250514",
				Provider:             "my-anthropic-connection",
				ProviderConnectionID: "pTfnUUBcU1yv8SoRJn5PZ2",
				PrimaryProvider:      "pTfnUUBcU1yv8SoRJn5PZ2",
				Requests:             1,
				InputTokens:          10,
				OutputTokens:         20,
				CreatedAt:            "2026-07-29T17:22:36Z",
				UpdatedAt:            "2026-07-29T17:22:36Z",
			},
		},
		Meta: session.Meta{Total: 2},
	}

	scenarios := []testutil.CLIScenario{
		{
			Name: "validate API success",
			Args: "",
			Client: &http.Client{
				Transport: &testutil.MockRoundTripper{
					Response: &http.Response{
						StatusCode: http.StatusOK,
						Status:     http.StatusText(http.StatusOK),
						Body:       io.NopCloser(bytes.NewReader(testutil.GenJSON(sessions))),
					},
				},
			},
			WantOutputs:     []string{sessions.Data[0].ID, sessions.Data[0].VirtualKeyName, sessions.Data[0].Provider, "Failover", "yes", "Violations"},
			DontWantOutputs: []string{"Provider Connection ID", sessions.Data[0].ProviderConnectionID, "Primary Provider", sessions.Data[0].PrimaryProvider, "Firewall"},
		},
		{
			Name: "validate --verbose flag",
			Args: "--verbose",
			Client: &http.Client{
				Transport: &testutil.MockRoundTripper{
					Response: &http.Response{
						StatusCode: http.StatusOK,
						Status:     http.StatusText(http.StatusOK),
						Body:       io.NopCloser(bytes.NewReader(testutil.GenJSON(sessions))),
					},
				},
			},
			WantOutputs: []string{
				"Session 1/2",
				"Virtual Key ID: " + sessions.Data[0].VirtualKeyID,
				"Provider: " + sessions.Data[0].Provider,
				"Provider Connection ID: " + sessions.Data[0].ProviderConnectionID,
				"Primary Provider: " + sessions.Data[0].PrimaryProvider,
				"Failover: yes",
				"Violations: 2",
				"Firewall Enabled: true",
				"Firewall Outcome: blocked",
				"Firewall Stage: input",
				"Firewall Policy: default",
				"Session 2/2",
				"Failover: no",
				"Firewall Enabled: false",
			},
			DontWantOutputs: []string{"Firewall Incomplete Reason"},
		},
		{
			Name:      "validate --verbose and --json flags are mutually exclusive",
			Args:      "--verbose --json",
			WantError: "invalid flag combination, --verbose and --json",
		},
		{
			Name: "validate optional --json flag",
			Args: "--json",
			Client: &http.Client{
				Transport: &testutil.MockRoundTripper{
					Response: &http.Response{
						StatusCode: http.StatusOK,
						Status:     http.StatusText(http.StatusOK),
						Body:       io.NopCloser(bytes.NewReader(testutil.GenJSON(sessions))),
					},
				},
			},
			WantOutput: fstfmt.EncodeJSON(sessions.Data),
		},
	}

	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "list"}, scenarios)
}
