package backend_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/fastly/go-fastly/v19/fastly"

	root "github.com/fastly/cli/pkg/commands/service"
	sub "github.com/fastly/cli/pkg/commands/service/backend"
	fsterr "github.com/fastly/cli/pkg/errors"
	"github.com/fastly/cli/pkg/mock"
	"github.com/fastly/cli/pkg/testutil"
)

func TestBackendCreate(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--version 1",
			EnvVars:   map[string]string{"FASTLY_SERVICE_ID": ""},
			WantError: "error reading service: no service ID found",
		},
		// The following test appends --autoclone
		// so we can be sure the backend creation error still occurs.
		{
			Args: "--service-id 123 --version 1 --address example.com --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendError,
			},
			WantError: errTest.Error(),
		},
		// The following test is the same as the 'locked' test above but it appends --autoclone
		// so we can be sure the backend creation error still occurs.
		{
			Args: "--service-id 123 --version 1 --address example.com --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendError,
			},
			WantError: errTest.Error(),
		},
		// The following test is the same as above but with an IP address for the
		// --address flag instead of a hostname.
		{
			Args: "--service-id 123 --version 1 --address 127.0.0.1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendError,
			},
			WantError: errTest.Error(),
		},
		// The following test is the same as above but mocks a successful backend
		// creation so we can validate the correct service version was utilised.
		//
		// NOTE: Added --port flag to validate that a nil pointer dereference is
		// not triggered at runtime when parsing the arguments.
		{
			Args: "--service-id 123 --version 1 --address 127.0.0.1 --name www.test.com --autoclone --port 8080",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendWithPort(8080),
			},
			WantOutput: "Created backend www.test.com (service 123 version 4)",
		},
		// We test that setting an invalid host override does not result in an error
		{
			Args: "--service-id 123 --version 1 --address 127.0.0.1 --override-host invalid-host-override --name www.test.com --autoclone --port 8080",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendWithPort(8080),
			},
			WantOutput: "Created backend www.test.com (service 123 version 4)",
		},
		// The following test validates that --service-name can replace --service-id
		{
			Args: "--service-name test-service --version 1 --address 127.0.0.1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				GetServicesFn: func(ctx context.Context, _ *fastly.GetServicesInput) *fastly.ListPaginator[fastly.Service] {
					return fastly.NewPaginator[fastly.Service](ctx, &mock.HTTPClient{
						Errors: []error{nil},
						Responses: []*http.Response{
							{
								Body: io.NopCloser(strings.NewReader(`[{"id": "123", "name": "test-service"}]`)),
							},
						},
					}, fastly.ListOpts{}, "/example")
				},
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendOK,
			},
			WantOutput: "Created backend www.test.com (service 123 version 4)",
		},
		// The following test is the same as above but appends both --use-ssl and
		// --verbose so we may validate the expected output message regarding a
		// missing port is displayed.
		{
			Args: "--service-id 123 --version 1 --address 127.0.0.1 --name www.test.com --autoclone --use-ssl --verbose",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendWithPort(443),
			},
			WantOutput: "Use-ssl was set but no port was specified, using default port 443",
		},
		// The following test is the same as above but appends --port, --use-ssl and
		// --verbose so we may validate a successful backend creation.
		//
		{
			Args: "--service-id 123 --version 1 --address 127.0.0.1 --name www.test.com --autoclone --port 8443 --use-ssl --verbose",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				CreateBackendFn: createBackendWithPort(8443),
			},
			WantOutput: "Created backend www.test.com (service 123 version 4)",
		},
		// The following test specifies a service version that's 'inactive' and not 'locked',
		// and subsequently we expect it to be the same editable version.
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		// The following tests verify parsing of the --tcp-ka-enable flag.
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --tcp-ka-enabled=true",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --tcp-ka-enabled=false",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --tcp-ka-enabled=invalid",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantError: "'tcp-ka-enabled' flag must be one of the following [true, false]",
		},
		// The following tests verify parsing of the --prefer-ipv6 flag.
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --prefer-ipv6=true",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --prefer-ipv6=false",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --prefer-ipv6=invalid",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantError: "'prefer-ipv6' flag must be one of the following [true, false]",
		},
		// The following tests verify parsing of the --ssl-enable-pq-kex flag.
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --ssl-enable-pq-kex=true",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendWithSSLEnablePQKEX(new(true)),
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --ssl-enable-pq-kex=false",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendWithSSLEnablePQKEX(new(false)),
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendWithSSLEnablePQKEX(nil),
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --ssl-enable-pq-kex=default",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendWithSSLEnablePQKEX(nil),
			},
			WantOutput: "Created backend www.test.com (service 123 version 3)",
		},
		{
			Args: "--service-id 123 --version 3 --address 127.0.0.1 --name www.test.com --ssl-enable-pq-kex=invalid",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CreateBackendFn: createBackendOK,
			},
			WantError: "'ssl-enable-pq-kex' flag must be one of the following [default, true, false]",
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "create"}, scenarios)
}

func TestBackendList(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args: "--service-id 123 --version 1 --json",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantOutput: listBackendsJSONOutput,
		},
		{
			Args: "--service-id 123 --version 1 --json --verbose",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantError: fsterr.ErrInvalidVerboseJSONCombo.Error(),
		},
		{
			Args: "--service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantOutput: listBackendsShortOutput,
		},
		{
			Args: "--service-id 123 --version 1 --verbose",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantOutput: listBackendsVerboseOutput,
		},
		{
			Args: "--service-id 123 --version 1 -v",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantOutput: listBackendsVerboseOutput,
		},
		{
			Args: "--verbose --service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantOutput: listBackendsVerboseOutput,
		},
		{
			Args: "-v --service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsOK,
			},
			WantOutput: listBackendsVerboseOutput,
		},
		{
			Args: "--service-id 123 --version 1",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				ListBackendsFn: listBackendsError,
			},
			WantError: errTest.Error(),
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "list"}, scenarios)
}

func TestBackendDescribe(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--service-id 123 --version 1",
			WantError: "error parsing arguments: required flag --name not provided",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				GetBackendFn: getBackendError,
			},
			WantError: errTest.Error(),
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				GetBackendFn: getBackendOK,
			},
			WantOutput: describeBackendOutput,
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "describe"}, scenarios)
}

func TestBackendUpdate(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--service-id 123 --version 2 --new-name www.test.com --comment ",
			WantError: "error parsing arguments: required flag --name not provided",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendError,
			},
			WantError: errTest.Error(),
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --new-name www.example.com --comment  --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantOutput: "Updated backend www.example.com (service 123 version 4)",
		},
		{
			Name: "validate API error when modifying active version",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				GetBackendFn: getBackendOK,
				UpdateBackendFn: func(_ context.Context, i *fastly.UpdateBackendInput) (*fastly.Backend, error) {
					return nil, fmt.Errorf("Cannot update version %d. Versions that have been activated cannot be updated", i.ServiceVersion)
				},
			},
			Args:      "--name www.test.com --new-name www.example.com --service-id 123 --version 3",
			WantError: "Cannot update version 3. Versions that have been activated cannot be updated",
		},
		{
			Name: "validate API error when modifying locked version",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				GetBackendFn: getBackendOK,
				UpdateBackendFn: func(_ context.Context, i *fastly.UpdateBackendInput) (*fastly.Backend, error) {
					return nil, fmt.Errorf("Cannot update version %d. Versions that have been locked cannot be updated", i.ServiceVersion)
				},
			},
			Args:      "--name www.test.com --new-name www.example.com --service-id 123 --version 3",
			WantError: "Cannot update version 3. Versions that have been locked cannot be updated",
		},
		// The following tests verify parsing of the --tcp-ka-enable flag.
		{
			Args: "--service-id 123 --version 3 --name www.test.com --tcp-ka-enabled=true --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --tcp-ka-enabled=false --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --tcp-ka-enabled=invalid --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantError: "'tcp-ka-enabled' flag must be one of the following [true, false]",
		},
		// The following tests verify parsing of the --prefer-ipv6 flag.
		{
			Args: "--service-id 123 --version 1 --name www.test.com --prefer-ipv6=true --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --prefer-ipv6=false --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --prefer-ipv6=invalid --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			WantError: "'prefer-ipv6' flag must be one of the following [true, false]",
		},
		// The following tests verify parsing of the --ssl-enable-pq-kex flag.
		{
			Args: "--service-id 123 --version 1 --name www.test.com --ssl-enable-pq-kex=true --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				UpdateBackendFn: updateBackendWithSSLEnablePQKEX(fastly.NewNullable(true)),
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --ssl-enable-pq-kex=false --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				UpdateBackendFn: updateBackendWithSSLEnablePQKEX(fastly.NewNullable(false)),
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --ssl-enable-pq-kex=default --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				UpdateBackendFn: updateBackendWithSSLEnablePQKEX(fastly.NullValue[bool]()),
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --comment test --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				UpdateBackendFn: updateBackendWithSSLEnablePQKEX(nil),
			},
			WantOutput: "Updated backend  (service 123 version 4)",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --ssl-enable-pq-kex= --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				UpdateBackendFn: updateBackendOK,
			},
			WantError: "'ssl-enable-pq-kex' flag must be one of the following [default, true, false]",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --ssl-enable-pq-kex=invalid --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				UpdateBackendFn: updateBackendOK,
			},
			WantError: "'ssl-enable-pq-kex' flag must be one of the following [default, true, false]",
		},
		{
			Name: "validate --autoclone results in cloned service version",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				GetBackendFn:    getBackendOK,
				UpdateBackendFn: updateBackendOK,
			},
			Args:       "--autoclone --name www.test.com --new-name www.example.com --service-id 123 --version 1",
			WantOutput: "Updated backend www.example.com (service 123 version 4)",
		},
		{
			Name: "validate --autoclone on locked version",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				CloneVersionFn: testutil.CloneVersionResult(4),
				GetBackendFn:   getBackendOK,
				UpdateBackendFn: func(_ context.Context, i *fastly.UpdateBackendInput) (*fastly.Backend, error) {
					// Verify operation happens on the cloned version (4), not original (2)
					if i.ServiceVersion != 4 {
						return nil, fmt.Errorf("expected operation on cloned version 4, got %d", i.ServiceVersion)
					}
					return &fastly.Backend{
						ServiceID:      new(i.ServiceID),
						ServiceVersion: new(i.ServiceVersion),
						Name:           i.NewName,
						Comment:        i.Comment,
					}, nil
				},
			},
			Args:       "--autoclone --name www.test.com --new-name www.example.com --service-id 123 --version 2",
			WantOutput: "Updated backend www.example.com (service 123 version 4)",
		},
		{
			Name: "validate --autoclone on editable version",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				CloneVersionFn: testutil.CloneVersionResult(4),
				GetBackendFn:   getBackendOK,
				UpdateBackendFn: func(_ context.Context, i *fastly.UpdateBackendInput) (*fastly.Backend, error) {
					// Verify operation happens on the cloned version (4), not original (3)
					if i.ServiceVersion != 4 {
						return nil, fmt.Errorf("expected operation on cloned version 4, got %d", i.ServiceVersion)
					}
					return &fastly.Backend{
						ServiceID:      new(i.ServiceID),
						ServiceVersion: new(i.ServiceVersion),
						Name:           i.NewName,
						Comment:        i.Comment,
					}, nil
				},
			},
			Args:       "--autoclone --name www.test.com --new-name www.example.com --service-id 123 --version 3",
			WantOutput: "Updated backend www.example.com (service 123 version 4)",
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "update"}, scenarios)
}

func TestBackendDelete(t *testing.T) {
	scenarios := []testutil.CLIScenario{
		{
			Args:      "--service-id 123 --version 1",
			WantError: "error parsing arguments: required flag --name not provided",
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				DeleteBackendFn: deleteBackendError,
			},
			WantError: errTest.Error(),
		},
		{
			Args: "--service-id 123 --version 1 --name www.test.com --autoclone",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				DeleteBackendFn: deleteBackendOK,
			},
			WantOutput: "Deleted backend www.test.com (service 123 version 4)",
		},
		{
			Name: "validate API error when modifying active version",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				DeleteBackendFn: func(_ context.Context, i *fastly.DeleteBackendInput) error {
					return fmt.Errorf("Cannot update version %d. Versions that have been activated cannot be updated", i.ServiceVersion)
				},
			},
			Args:      "--name www.test.com --service-id 123 --version 3",
			WantError: "Cannot update version 3. Versions that have been activated cannot be updated",
		},
		{
			Name: "validate API error when modifying locked version",
			API: &mock.API{
				GetVersionFn: testutil.GetVersion,
				DeleteBackendFn: func(_ context.Context, i *fastly.DeleteBackendInput) error {
					return fmt.Errorf("Cannot update version %d. Versions that have been locked cannot be updated", i.ServiceVersion)
				},
			},
			Args:      "--name www.test.com --service-id 123 --version 3",
			WantError: "Cannot update version 3. Versions that have been locked cannot be updated",
		},
		{
			Name: "validate --autoclone results in cloned service version",
			API: &mock.API{
				GetVersionFn:    testutil.GetVersion,
				CloneVersionFn:  testutil.CloneVersionResult(4),
				DeleteBackendFn: deleteBackendOK,
			},
			Args:       "--autoclone --name www.test.com --service-id 123 --version 1",
			WantOutput: "Deleted backend www.test.com (service 123 version 4)",
		},
		{
			Name: "validate --autoclone on locked version",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				CloneVersionFn: testutil.CloneVersionResult(4),
				DeleteBackendFn: func(_ context.Context, i *fastly.DeleteBackendInput) error {
					// Verify operation happens on the cloned version (4), not original (2)
					if i.ServiceVersion != 4 {
						return fmt.Errorf("expected operation on cloned version 4, got %d", i.ServiceVersion)
					}
					return nil
				},
			},
			Args:       "--autoclone --name www.test.com --service-id 123 --version 2",
			WantOutput: "Deleted backend www.test.com (service 123 version 4)",
		},
		{
			Name: "validate --autoclone on editable version",
			API: &mock.API{
				GetVersionFn:   testutil.GetVersion,
				CloneVersionFn: testutil.CloneVersionResult(4),
				DeleteBackendFn: func(_ context.Context, i *fastly.DeleteBackendInput) error {
					// Verify operation happens on the cloned version (4), not original (3)
					if i.ServiceVersion != 4 {
						return fmt.Errorf("expected operation on cloned version 4, got %d", i.ServiceVersion)
					}
					return nil
				},
			},
			Args:       "--autoclone --name www.test.com --service-id 123 --version 3",
			WantOutput: "Deleted backend www.test.com (service 123 version 4)",
		},
	}
	testutil.RunCLIScenarios(t, []string{root.CommandName, sub.CommandName, "delete"}, scenarios)
}

var errTest = errors.New("fixture error")

func createBackendOK(_ context.Context, i *fastly.CreateBackendInput) (*fastly.Backend, error) {
	if i.Name == nil {
		i.Name = new("")
	}
	return &fastly.Backend{
		ServiceID:      new(i.ServiceID),
		ServiceVersion: new(i.ServiceVersion),
		Name:           i.Name,
	}, nil
}

func createBackendError(_ context.Context, _ *fastly.CreateBackendInput) (*fastly.Backend, error) {
	return nil, errTest
}

func createBackendWithPort(wantPort int) func(_ context.Context, _ *fastly.CreateBackendInput) (*fastly.Backend, error) {
	return func(ctx context.Context, i *fastly.CreateBackendInput) (*fastly.Backend, error) {
		switch {
		// if overridehost is set, should be a non "" value
		case i.Port != nil && *i.Port == wantPort && ((i.OverrideHost == nil) || (i.OverrideHost != nil && *i.OverrideHost != "")):
			return createBackendOK(ctx, i)
		default:
			return createBackendError(ctx, i)
		}
	}
}

func listBackendsOK(_ context.Context, i *fastly.ListBackendsInput) ([]*fastly.Backend, error) {
	return []*fastly.Backend{
		{
			Address:        new("www.test.com"),
			Comment:        new("test"),
			Name:           new("test.com"),
			Port:           new(80),
			ServiceID:      new(i.ServiceID),
			ServiceVersion: new(i.ServiceVersion),
		},
		{
			Address:        new("www.example.com"),
			Comment:        new("example"),
			Name:           new("example.com"),
			Port:           new(443),
			ServiceID:      new(i.ServiceID),
			ServiceVersion: new(i.ServiceVersion),
		},
	}, nil
}

func listBackendsError(_ context.Context, _ *fastly.ListBackendsInput) ([]*fastly.Backend, error) {
	return nil, errTest
}

var listBackendsJSONOutput = strings.TrimSpace(`
[
  {
    "Address": "www.test.com",
    "AutoLoadbalance": null,
    "BetweenBytesTimeout": null,
    "Comment": "test",
    "ConnectTimeout": null,
    "CreatedAt": null,
    "DeletedAt": null,
    "ErrorThreshold": null,
    "FirstByteTimeout": null,
    "HealthCheck": null,
    "Hostname": null,
    "IAMExternalID": null,
    "IAMProduct": null,
    "IAMRegion": null,
    "IAMRole": null,
    "IAMVendor": null,
    "KeepAliveTime": null,
    "MaxConn": null,
    "MaxUse": null,
    "MaxLifetime": null,
    "MaxTLSVersion": null,
    "MinTLSVersion": null,
    "Name": "test.com",
    "OverrideHost": null,
    "Port": 80,
    "PreferIPv6": null,
    "RequestCondition": null,
    "ShareKey": null,
    "SSLCACert": null,
    "SSLCertHostname": null,
    "SSLCheckCert": null,
    "SSLCiphers": null,
    "SSLClientCert": null,
    "SSLClientKey": null,
    "SSLEnablePQKEX": null,
    "SSLSNIHostname": null,
    "ServiceID": "123",
    "ServiceVersion": 1,
    "Shield": null,
    "TCPKeepAliveEnable": null,
    "TCPKeepAliveIntvl": null,
    "TCPKeepAliveProbes": null,
    "TCPKeepAliveTime": null,
    "UpdatedAt": null,
    "UseSSL": null,
    "Weight": null
  },
  {
    "Address": "www.example.com",
    "AutoLoadbalance": null,
    "BetweenBytesTimeout": null,
    "Comment": "example",
    "ConnectTimeout": null,
    "CreatedAt": null,
    "DeletedAt": null,
    "ErrorThreshold": null,
    "FirstByteTimeout": null,
    "HealthCheck": null,
    "Hostname": null,
    "IAMExternalID": null,
    "IAMProduct": null,
    "IAMRegion": null,
    "IAMRole": null,
    "IAMVendor": null,
    "KeepAliveTime": null,
    "MaxConn": null,
    "MaxUse": null,
    "MaxLifetime": null,
    "MaxTLSVersion": null,
    "MinTLSVersion": null,
    "Name": "example.com",
    "OverrideHost": null,
    "Port": 443,
    "PreferIPv6": null,
    "RequestCondition": null,
    "ShareKey": null,
    "SSLCACert": null,
    "SSLCertHostname": null,
    "SSLCheckCert": null,
    "SSLCiphers": null,
    "SSLClientCert": null,
    "SSLClientKey": null,
    "SSLEnablePQKEX": null,
    "SSLSNIHostname": null,
    "ServiceID": "123",
    "ServiceVersion": 1,
    "Shield": null,
    "TCPKeepAliveEnable": null,
    "TCPKeepAliveIntvl": null,
    "TCPKeepAliveProbes": null,
    "TCPKeepAliveTime": null,
    "UpdatedAt": null,
    "UseSSL": null,
    "Weight": null
  }
]
`) + "\n"

var listBackendsShortOutput = strings.TrimSpace(`
SERVICE  VERSION  NAME         ADDRESS          PORT  COMMENT
123      1        test.com     www.test.com     80    test
123      1        example.com  www.example.com  443   example
`) + "\n"

var listBackendsVerboseOutput = strings.Join([]string{
	"Fastly API endpoint: https://api.fastly.com",
	"Fastly API token provided via config file (auth: user)",
	"",
	"Service ID (via --service-id): 123",
	"",
	"Version: 1",
	"	Backend 1/2",
	"		Name: test.com",
	"		Comment: test",
	"		Address: www.test.com",
	"		Port: 80",
	"		Override host: ",
	"		Connect timeout: 0",
	"		Max connections: 0",
	"		Max connection use: 0",
	"		Max connection lifetime: 0",
	"		First byte timeout: 0",
	"		Between bytes timeout: 0",
	"		Auto loadbalance: false",
	"		Weight: 0",
	"		Healthcheck: ",
	"		Shield: ",
	"		Use SSL: false",
	"		SSL check cert: false",
	"		SSL CA cert: ",
	"		SSL client cert: ",
	"		SSL client key: ",
	"		SSL enable PQ KEX: unset",
	"		SSL cert hostname: ",
	"		SSL SNI hostname: ",
	"		Min TLS version: ",
	"		Max TLS version: ",
	"		SSL ciphers: ",
	"		HTTP KeepAlive Timeout: 0",
	"		TCP KeepAlive Enabled: unset",
	"		TCP KeepAlive Interval: 0",
	"		TCP KeepAlive Probes: 0",
	"		TCP KeepAlive Timeout: 0",
	"		IAM External ID: ",
	"		IAM Product: ",
	"		IAM Region: ",
	"		IAM Role: ",
	"		IAM Vendor: ",
	"	Backend 2/2",
	"		Name: example.com",
	"		Comment: example",
	"		Address: www.example.com",
	"		Port: 443",
	"		Override host: ",
	"		Connect timeout: 0",
	"		Max connections: 0",
	"		Max connection use: 0",
	"		Max connection lifetime: 0",
	"		First byte timeout: 0",
	"		Between bytes timeout: 0",
	"		Auto loadbalance: false",
	"		Weight: 0",
	"		Healthcheck: ",
	"		Shield: ",
	"		Use SSL: false",
	"		SSL check cert: false",
	"		SSL CA cert: ",
	"		SSL client cert: ",
	"		SSL client key: ",
	"		SSL enable PQ KEX: unset",
	"		SSL cert hostname: ",
	"		SSL SNI hostname: ",
	"		Min TLS version: ",
	"		Max TLS version: ",
	"		SSL ciphers: ",
	"		HTTP KeepAlive Timeout: 0",
	"		TCP KeepAlive Enabled: unset",
	"		TCP KeepAlive Interval: 0",
	"		TCP KeepAlive Probes: 0",
	"		TCP KeepAlive Timeout: 0",
	"		IAM External ID: ",
	"		IAM Product: ",
	"		IAM Region: ",
	"		IAM Role: ",
	"		IAM Vendor: ",
}, "\n") + "\n\n"

func getBackendOK(_ context.Context, i *fastly.GetBackendInput) (*fastly.Backend, error) {
	return &fastly.Backend{
		ServiceID:      new(i.ServiceID),
		ServiceVersion: new(i.ServiceVersion),
		Name:           new("test.com"),
		Address:        new("www.test.com"),
		Port:           new(80),
		Comment:        new("test"),
	}, nil
}

func getBackendError(_ context.Context, _ *fastly.GetBackendInput) (*fastly.Backend, error) {
	return nil, errTest
}

var describeBackendOutput = strings.Join([]string{
	"\nService ID: 123",
	"Service Version: 1\n",
	"Name: test.com",
	"Comment: test",
	"Address: www.test.com",
	"Port: 80",
	"Prefer IPv6: false",
	"Override host: ",
	"Connect timeout: 0",
	"Max connections: 0",
	"Max connection use: 0",
	"Max connection lifetime: 0",
	"First byte timeout: 0",
	"Between bytes timeout: 0",
	"Auto loadbalance: false",
	"Weight: 0",
	"Healthcheck: ",
	"Shield: ",
	"Use SSL: false",
	"SSL check cert: false",
	"SSL CA cert: ",
	"SSL client cert: ",
	"SSL client key: ",
	"SSL enable PQ KEX: unset",
	"SSL cert hostname: ",
	"SSL SNI hostname: ",
	"Min TLS version: ",
	"Max TLS version: ",
	"SSL ciphers: ",
	"HTTP KeepAlive Timeout: 0",
	"TCP KeepAlive Enabled: unset",
	"TCP KeepAlive Interval: 0",
	"TCP KeepAlive Probes: 0",
	"TCP KeepAlive Timeout: 0",
}, "\n") + "\n"

func updateBackendOK(_ context.Context, i *fastly.UpdateBackendInput) (*fastly.Backend, error) {
	return &fastly.Backend{
		ServiceID:      new(i.ServiceID),
		ServiceVersion: new(i.ServiceVersion),
		Name:           i.NewName,
		Comment:        i.Comment,
	}, nil
}

func createBackendWithSSLEnablePQKEX(want *bool) func(context.Context, *fastly.CreateBackendInput) (*fastly.Backend, error) {
	return func(ctx context.Context, i *fastly.CreateBackendInput) (*fastly.Backend, error) {
		if !reflect.DeepEqual(i.SSLEnablePQKEX, want) {
			return nil, fmt.Errorf("unexpected SSLEnablePQKEX: got %v, want %v", fastly.ToValue(i.SSLEnablePQKEX), fastly.ToValue(want))
		}
		return createBackendOK(ctx, i)
	}
}

func updateBackendWithSSLEnablePQKEX(want *fastly.Nullable[bool]) func(context.Context, *fastly.UpdateBackendInput) (*fastly.Backend, error) {
	return func(ctx context.Context, i *fastly.UpdateBackendInput) (*fastly.Backend, error) {
		if !reflect.DeepEqual(i.SSLEnablePQKEX, want) {
			return nil, fmt.Errorf("unexpected SSLEnablePQKEX: got %#v, want %#v", i.SSLEnablePQKEX, want)
		}
		return updateBackendOK(ctx, i)
	}
}

func updateBackendError(_ context.Context, _ *fastly.UpdateBackendInput) (*fastly.Backend, error) {
	return nil, errTest
}

func deleteBackendOK(_ context.Context, _ *fastly.DeleteBackendInput) error {
	return nil
}

func deleteBackendError(_ context.Context, _ *fastly.DeleteBackendInput) error {
	return errTest
}
