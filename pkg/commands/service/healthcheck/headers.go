package healthcheck

import (
	"fmt"
	"strings"

	fsterr "github.com/fastly/cli/pkg/errors"
)

// headerFlagDesc is the description for the repeatable --header flag.
const headerFlagDesc = "A custom header to send with each healthcheck probe, in 'Name: value' format (repeatable)"

// validateHeaders checks that each --header value is in 'Name: value' format.
func validateHeaders(headers []string) error {
	for _, h := range headers {
		name, _, ok := strings.Cut(h, ":")
		if !ok || strings.TrimSpace(name) == "" {
			return fsterr.RemediationError{
				Inner:       fmt.Errorf("invalid --header value %q", h),
				Remediation: "Use the format 'Name: value', for example --header 'Authorization: Bearer token'.",
			}
		}
	}
	return nil
}
