package errors

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/fastly/go-fastly/v19/fastly"

	"github.com/fastly/cli/pkg/autoclonectx"
)

// httpStatusError is satisfied by any error that carries an HTTP status code.
// This avoids importing concrete types (like undocumented.APIError) and the
// import cycles that would create.
type httpStatusError interface {
	error
	HTTPStatusCode() int
}

// Deduce attempts to deduce a RemediationError from a plain error. If the error
// is already a RemediationError it is returned directly. Certain deep error
// types, like a Fastly SDK HTTPError, are detected and converted in appropriate
// cases to e.g. AuthRemediation. If no specific remediation can be suggested, a
// remediation to file a bug is used.
func Deduce(err error) RemediationError {
	var re RemediationError
	if errors.As(err, &re) {
		re.Remediation = withAutoCloneRemediation(re.Remediation)
		return re
	}

	var httpError *fastly.HTTPError
	if errors.As(err, &httpError) {
		remediation := withAutoCloneRemediation(BugRemediation)
		switch httpError.StatusCode {
		case http.StatusUnauthorized:
			remediation = withAutoCloneRemediation(AuthRemediation())
		case http.StatusForbidden:
			remediation = withAutoCloneRemediation(ForbiddenRemediation())
		}
		return RemediationError{Inner: SimplifyFastlyError(*httpError), Remediation: remediation}
	}

	var statusErr httpStatusError
	if errors.As(err, &statusErr) {
		remediation := withAutoCloneRemediation(BugRemediation)
		switch statusErr.HTTPStatusCode() {
		case http.StatusUnauthorized:
			remediation = withAutoCloneRemediation(AuthRemediation())
		case http.StatusForbidden:
			remediation = withAutoCloneRemediation(ForbiddenRemediation())
		}
		return RemediationError{Inner: err, Remediation: remediation}
	}

	if errors.Is(err, os.ErrNotExist) {
		return RemediationError{Inner: err, Remediation: withAutoCloneRemediation(HostRemediation)}
	}

	if t, ok := err.(interface{ Temporary() bool }); ok && t.Temporary() {
		return RemediationError{Inner: err, Remediation: withAutoCloneRemediation(NetworkRemediation)}
	}

	return RemediationError{Inner: err, Remediation: withAutoCloneRemediation(BugRemediation)}
}

func withAutoCloneRemediation(base string) string {
	draft, ok := autoclonectx.Get()
	if !ok {
		return base
	}
	extra := AutoCloneFailureRemediation(draft.SourceVersion, draft.DraftVersion)
	if base == "" || base == BugRemediation {
		return extra
	}
	return base + "\n\n" + extra
}

// SimplifyFastlyError reduces the potentially complex and multi-line Error
// rendering of a fastly.HTTPError to something more palatable for a CLI.
func SimplifyFastlyError(httpError fastly.HTTPError) error {
	switch len(httpError.Errors) {
	case 1:
		s := fmt.Sprintf(
			"the Fastly API returned %d %s: %s",
			httpError.StatusCode,
			http.StatusText(httpError.StatusCode),
			strings.TrimSpace(httpError.Errors[0].Title),
		)
		if detail := httpError.Errors[0].Detail; detail != "" {
			s += fmt.Sprintf(" (%s)", detail)
		}
		return errors.New(s)

	default:
		return fmt.Errorf(
			"the Fastly API returned %d %s",
			httpError.StatusCode,
			http.StatusText(httpError.StatusCode),
		)
	}
}
