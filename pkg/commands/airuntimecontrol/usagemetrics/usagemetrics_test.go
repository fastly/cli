package usagemetrics_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	root "github.com/fastly/cli/pkg/commands/airuntimecontrol"
	sub "github.com/fastly/cli/pkg/commands/airuntimecontrol/usagemetrics"
	fstfmt "github.com/fastly/cli/pkg/fmt"
	"github.com/fastly/cli/pkg/testutil"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/usagemetrics"
)

func TestUsageMetricsList(t *testing.T) {
	metrics := usagemetrics.UsageMetrics{
		Data: []usagemetrics.UsageMetric{
			{
				Date:                 "2026-07-29",
				UsageType:            "requests",
				Quantity:             42,
				VirtualKeyID:         "75352aad10d9828b8de7",
				VirtualKeyName:       "go-fastly-test-key",
				Provider:             "my-anthropic-connection",
				ProviderConnectionID: "pTfnUUBcU1yv8SoRJn5PZ2",
				PrimaryProvider:      "3n9xK2mQpL8vRtY4wBzC7d",
				Model:                "claude-sonnet-4-20250514",
			},
			{
				Date:                 "2026-07-29",
				UsageType:            "input_tokens",
				Quantity:             120,
				VirtualKeyID:         "75352aad10d9828b8de7",
				VirtualKeyName:       "go-fastly-test-key",
				Provider:             "my-anthropic-connection",
				ProviderConnectionID: "pTfnUUBcU1yv8SoRJn5PZ2",
				PrimaryProvider:      "pTfnUUBcU1yv8SoRJn5PZ2",
				Model:                "claude-sonnet-4-20250514",
			},
		},
		Meta: usagemetrics.Meta{Total: 2},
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
						Body:       io.NopCloser(bytes.NewReader(testutil.GenJSON(metrics))),
					},
				},
			},
			WantOutputs:     []string{metrics.Data[0].VirtualKeyName, "requests", metrics.Data[0].Provider, "Failover", "yes"},
			DontWantOutputs: []string{"Provider Connection ID", metrics.Data[0].ProviderConnectionID, "Primary Provider", metrics.Data[0].PrimaryProvider},
		},
		{
			Name: "validate --verbose flag",
			Args: "--verbose",
			Client: &http.Client{
				Transport: &testutil.MockRoundTripper{
					Response: &http.Response{
						StatusCode: http.StatusOK,
						Status:     http.StatusText(http.StatusOK),
						Body:       io.NopCloser(bytes.NewReader(testutil.GenJSON(metrics))),
					},
				},
			},
			WantOutputs: []string{
				"Usage Metric 1/2",
				"Virtual Key ID: " + metrics.Data[0].VirtualKeyID,
				"Provider: " + metrics.Data[0].Provider,
				"Provider Connection ID: " + metrics.Data[0].ProviderConnectionID,
				"Primary Provider: " + metrics.Data[0].PrimaryProvider,
				"Failover: yes",
				"Usage Metric 2/2",
				"Usage Type: input_tokens",
				"Failover: no",
			},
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
						Body:       io.NopCloser(bytes.NewReader(testutil.GenJSON(metrics))),
					},
				},
			},
			WantOutput: fstfmt.EncodeJSON(metrics.Data),
		},
	}

	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "list"}, scenarios)
}

func TestUsageMetricsExport(t *testing.T) {
	csv := "date,usage_type,quantity\n2026-07-29,requests,42\n"

	scenarios := []testutil.CLIScenario{
		{
			Name: "validate API success",
			Args: "",
			Client: &http.Client{
				Transport: &testutil.MockRoundTripper{
					Response: &http.Response{
						StatusCode: http.StatusOK,
						Status:     http.StatusText(http.StatusOK),
						Body:       io.NopCloser(bytes.NewReader([]byte(csv))),
					},
				},
			},
			WantOutput: csv,
		},
	}

	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "export"}, scenarios)
}
