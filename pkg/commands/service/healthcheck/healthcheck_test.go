package healthcheck_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	root "github.com/fastly/cli/pkg/commands/service"
	sub "github.com/fastly/cli/pkg/commands/service/healthcheck"
	"github.com/fastly/go-fastly/v19/fastly"

	"github.com/fastly/cli/pkg/mock"
	"github.com/fastly/cli/pkg/testutil"
)

func TestHealthCheckCreate(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--version 1",
			EnvVars:   map[string]string{"FASTLY_SERVICE_ID": ""},
			WantError: "error reading service: no service ID found",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				CreateHealthCheckFn: createHealthCheckError,
			},
			WantError: errTest.Error(),
		},
		// NOTE: Added --timeout flag to validate that a nil pointer dereference is
		// not triggered at runtime when parsing the arguments.
		{
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone --timeout 10",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				CreateHealthCheckFn: createHealthCheckOK,
			},
			WantOutput: "Created healthcheck www.test.com (service 123 version 4)",
		},
		{
			Name: "validate --header values are sent to the API",
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone --header X-Foo:bar --header X-Baz:qux",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				CreateHealthCheckFn: createHealthCheckWantHeaders([]string{"X-Foo:bar", "X-Baz:qux"}),
			},
			WantOutput: "Created healthcheck www.test.com (service 123 version 4)",
		},
		{
			Name: "validate headers are not sent when --header is omitted",
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				CreateHealthCheckFn: createHealthCheckWantHeaders(nil),
			},
			WantOutput: "Created healthcheck www.test.com (service 123 version 4)",
		},
		{
			Name:      "validate --header without a colon is rejected",
			Args:      "--service-id 123 --version 1 --name www.test.com --autoclone --header X-Foo",
			WantError: `invalid --header value "X-Foo"`,
		},
		{
			Name:      "validate --header without a name is rejected",
			Args:      "--service-id 123 --version 1 --name www.test.com --autoclone --header :bar",
			WantError: `invalid --header value ":bar"`,
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "create"}, scenarios)
}

func TestHealthCheckList(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args: "--service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:       testutil.GetVersion,
				ListHealthChecksFn: listHealthChecksOK,
			},
			WantOutput: listHealthChecksShortOutput,
		},
		{
			Args: "--service-id 123 --version 1 --verbose",
			API: &mock.API{
				GetVersionFn:       testutil.GetVersion,
				ListHealthChecksFn: listHealthChecksOK,
			},
			WantOutput: listHealthChecksVerboseOutput,
		},
		{
			Args: "--service-id 123 --version 1 -v",
			API: &mock.API{
				GetVersionFn:       testutil.GetVersion,
				ListHealthChecksFn: listHealthChecksOK,
			},
			WantOutput: listHealthChecksVerboseOutput,
		},
		{
			Args: "--verbose --service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:       testutil.GetVersion,
				ListHealthChecksFn: listHealthChecksOK,
			},
			WantOutput: listHealthChecksVerboseOutput,
		},
		{
			Args: "-v --service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:       testutil.GetVersion,
				ListHealthChecksFn: listHealthChecksOK,
			},
			WantOutput: listHealthChecksVerboseOutput,
		},
		{
			Args: "--service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:       testutil.GetVersion,
				ListHealthChecksFn: listHealthChecksError,
			},
			WantError: errTest.Error(),
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "list"}, scenarios)
}

func TestHealthCheckDescribe(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--service-id 123 --version 1",
			WantError: "error parsing arguments: required flag --name not provided",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com",
			API: &mock.API{
				GetVersionFn:     testutil.GetVersion,
				GetHealthCheckFn: getHealthCheckError,
			},
			WantError: errTest.Error(),
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com",
			API: &mock.API{
				GetVersionFn:     testutil.GetVersion,
				GetHealthCheckFn: getHealthCheckOK,
			},
			WantOutput: describeHealthCheckOutput,
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "describe"}, scenarios)
}

func TestHealthCheckUpdate(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--service-id 123 --version 1 --new-name www.test.com --comment ",
			WantError: "error parsing arguments: required flag --name not provided",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				UpdateHealthCheckFn: updateHealthCheckOK,
			},
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				UpdateHealthCheckFn: updateHealthCheckError,
			},
			WantError: errTest.Error(),
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				UpdateHealthCheckFn: updateHealthCheckOK,
			},
			WantOutput: "Updated healthcheck www.example.com (service 123 version 4)",
		},
		{
			Name: "validate --header values are sent to the API",
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --autoclone --header X-Foo:bar --header X-Baz:qux",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				UpdateHealthCheckFn: updateHealthCheckWantHeaders([]string{"X-Foo:bar", "X-Baz:qux"}),
			},
			WantOutput: "Updated healthcheck www.example.com (service 123 version 4)",
		},
		{
			Name: "validate headers are not sent when --header is omitted",
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				UpdateHealthCheckFn: updateHealthCheckWantHeaders(nil),
			},
			WantOutput: "Updated healthcheck www.example.com (service 123 version 4)",
		},
		{
			Name:      "validate --header without a colon is rejected",
			Args:      "--service-id 123 --version 1 --name www.test.com --autoclone --header X-Foo",
			WantError: `invalid --header value "X-Foo"`,
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "update"}, scenarios)
}

func TestHealthCheckDelete(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--service-id 123 --version 1",
			WantError: "error parsing arguments: required flag --name not provided",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				DeleteHealthCheckFn: deleteHealthCheckError,
			},
			WantError: errTest.Error(),
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:        testutil.GetVersion,
				CloneVersionFn:      testutil.CloneVersionResult(4),
				DeleteHealthCheckFn: deleteHealthCheckOK,
			},
			WantOutput: "Deleted healthcheck www.test.com (service 123 version 4)",
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "delete"}, scenarios)
}

var errTest = errors.New("fixture error")

func createHealthCheckOK(_ context.Context, i *fastly.CreateHealthCheckInput) (*fastly.HealthCheck, error) {
	return &fastly.HealthCheck{
		ServiceID:      new(i.ServiceID),
		ServiceVersion: new(i.ServiceVersion),
		Name:           i.Name,
		Host:           new("www.test.com"),
		Path:           new("/health"),
	}, nil
}

// createHealthCheckWantHeaders returns a mock that fails unless the input
// headers match want. A nil want means no headers should be sent.
func createHealthCheckWantHeaders(want []string) func(context.Context, *fastly.CreateHealthCheckInput) (*fastly.HealthCheck, error) {
	return func(ctx context.Context, i *fastly.CreateHealthCheckInput) (*fastly.HealthCheck, error) {
		if err := checkHeaders(i.Headers, want); err != nil {
			return nil, err
		}
		return createHealthCheckOK(ctx, i)
	}
}

// updateHealthCheckWantHeaders returns a mock that fails unless the input
// headers match want. A nil want means no headers should be sent.
func updateHealthCheckWantHeaders(want []string) func(context.Context, *fastly.UpdateHealthCheckInput) (*fastly.HealthCheck, error) {
	return func(ctx context.Context, i *fastly.UpdateHealthCheckInput) (*fastly.HealthCheck, error) {
		if err := checkHeaders(i.Headers, want); err != nil {
			return nil, err
		}
		return updateHealthCheckOK(ctx, i)
	}
}

func checkHeaders(got *[]string, want []string) error {
	if want == nil {
		if got != nil {
			return fmt.Errorf("expected no headers, got %q", *got)
		}
		return nil
	}
	if got == nil || !slices.Equal(*got, want) {
		return fmt.Errorf("expected headers %q, got %v", want, got)
	}
	return nil
}

func createHealthCheckError(_ context.Context, _ *fastly.CreateHealthCheckInput) (*fastly.HealthCheck, error) {
	return nil, errTest
}

func listHealthChecksOK(_ context.Context, i *fastly.ListHealthChecksInput) ([]*fastly.HealthCheck, error) {
	return []*fastly.HealthCheck{
		{
			ServiceID:      new(i.ServiceID),
			ServiceVersion: new(i.ServiceVersion),
			Name:           new("test"),
			Comment:        new("test"),
			Method:         new(http.MethodHead),
			Host:           new("www.test.com"),
			Path:           new("/health"),
		},
		{
			ServiceID:      new(i.ServiceID),
			ServiceVersion: new(i.ServiceVersion),
			Name:           new("example"),
			Comment:        new("example"),
			Method:         new(http.MethodHead),
			Host:           new("www.example.com"),
			Path:           new("/health"),
		},
	}, nil
}

func listHealthChecksError(_ context.Context, _ *fastly.ListHealthChecksInput) ([]*fastly.HealthCheck, error) {
	return nil, errTest
}

var listHealthChecksShortOutput = strings.TrimSpace(`
SERVICE  VERSION  NAME     METHOD  HOST             PATH
123      1        test     HEAD    www.test.com     /health
123      1        example  HEAD    www.example.com  /health
`) + "\n"

var listHealthChecksVerboseOutput = strings.Join([]string{
	"Fastly API endpoint: https://api.fastly.com",
	"Fastly API token provided via config file (auth: user)",
	"",
	"Service ID (via --service-id): 123",
	"",
	"Version: 1",
	"	Healthcheck 1/2",
	"		Name: test",
	"		Comment: test",
	"		Method: HEAD",
	"		Host: www.test.com",
	"		Path: /health",
	"		HTTP version: ",
	"		Headers: ",
	"		Timeout: 0",
	"		Check interval: 0",
	"		Expected response: 0",
	"		Window: 0",
	"		Threshold: 0",
	"		Initial: 0",
	"	Healthcheck 2/2",
	"		Name: example",
	"		Comment: example",
	"		Method: HEAD",
	"		Host: www.example.com",
	"		Path: /health",
	"		HTTP version: ",
	"		Headers: ",
	"		Timeout: 0",
	"		Check interval: 0",
	"		Expected response: 0",
	"		Window: 0",
	"		Threshold: 0",
	"		Initial: 0",
}, "\n") + "\n\n"

func getHealthCheckOK(_ context.Context, i *fastly.GetHealthCheckInput) (*fastly.HealthCheck, error) {
	return &fastly.HealthCheck{
		ServiceID:      new(i.ServiceID),
		ServiceVersion: new(i.ServiceVersion),
		Name:           new("test"),
		Method:         new(http.MethodHead),
		Host:           new("www.test.com"),
		Path:           new("/healthcheck"),
		Comment:        new("test"),
		Headers:        []string{"X-Foo: bar", "X-Baz: qux"},
	}, nil
}

func getHealthCheckError(_ context.Context, _ *fastly.GetHealthCheckInput) (*fastly.HealthCheck, error) {
	return nil, errTest
}

var describeHealthCheckOutput = "\n" + strings.Join([]string{
	"Service ID: 123",
	"Version: 1",
	"Name: test",
	"Comment: test",
	"Method: HEAD",
	"Host: www.test.com",
	"Path: /healthcheck",
	"HTTP version: ",
	"Headers: X-Foo: bar, X-Baz: qux",
	"Timeout: 0",
	"Check interval: 0",
	"Expected response: 0",
	"Window: 0",
	"Threshold: 0",
	"Initial: 0",
}, "\n") + "\n"

func updateHealthCheckOK(_ context.Context, i *fastly.UpdateHealthCheckInput) (*fastly.HealthCheck, error) {
	return &fastly.HealthCheck{
		ServiceID:      new(i.ServiceID),
		ServiceVersion: new(i.ServiceVersion),
		Name:           i.NewName,
	}, nil
}

func updateHealthCheckError(_ context.Context, _ *fastly.UpdateHealthCheckInput) (*fastly.HealthCheck, error) {
	return nil, errTest
}

func deleteHealthCheckOK(_ context.Context, _ *fastly.DeleteHealthCheckInput) error {
	return nil
}

func deleteHealthCheckError(_ context.Context, _ *fastly.DeleteHealthCheckInput) error {
	return errTest
}
