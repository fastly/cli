package text

import (
	"fmt"
	"io"
	"strconv"

	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/session"
)

// PrintSessionsTbl displays AI Runtime Control session logs in a table format.
func PrintSessionsTbl(out io.Writer, sessionsToPrint []session.Session) {
	tbl := NewTable(out)
	tbl.AddHeader("ID", "Virtual Key", "Model", "Provider", "Failover", "Requests", "Input Tokens", "Output Tokens", "Violations", "Created At")

	if sessionsToPrint == nil {
		tbl.Print()
		return
	}

	for _, s := range sessionsToPrint {
		tbl.AddLine(
			s.ID,
			s.VirtualKeyName,
			s.Model,
			s.Provider,
			failoverLabel(s.PrimaryProvider, s.ProviderConnectionID),
			strconv.Itoa(s.Requests),
			strconv.Itoa(s.InputTokens),
			strconv.Itoa(s.OutputTokens),
			strconv.Itoa(s.Violations),
			s.CreatedAt,
		)
	}
	tbl.Print()
}

// PrintSessions displays detailed information for each AI Runtime Control
// session log.
func PrintSessions(out io.Writer, sessionsToPrint []session.Session) {
	for i, s := range sessionsToPrint {
		fmt.Fprintf(out, "\nSession %d/%d\n", i+1, len(sessionsToPrint))
		fmt.Fprintf(out, "\tID: %s\n", s.ID)
		fmt.Fprintf(out, "\tVirtual Key ID: %s\n", s.VirtualKeyID)
		fmt.Fprintf(out, "\tVirtual Key Name: %s\n", s.VirtualKeyName)
		fmt.Fprintf(out, "\tModel: %s\n", s.Model)
		fmt.Fprintf(out, "\tProvider: %s\n", s.Provider)
		fmt.Fprintf(out, "\tProvider Connection ID: %s\n", s.ProviderConnectionID)
		fmt.Fprintf(out, "\tPrimary Provider: %s\n", s.PrimaryProvider)
		fmt.Fprintf(out, "\tFailover: %s\n", failoverLabel(s.PrimaryProvider, s.ProviderConnectionID))
		fmt.Fprintf(out, "\tRequests: %d\n", s.Requests)
		fmt.Fprintf(out, "\tInput Tokens: %d\n", s.InputTokens)
		fmt.Fprintf(out, "\tOutput Tokens: %d\n", s.OutputTokens)
		fmt.Fprintf(out, "\tViolations: %d\n", s.Violations)
		fmt.Fprintf(out, "\tFirewall Enabled: %t\n", s.FirewallEnabled)
		if s.FirewallOutcome != "" {
			fmt.Fprintf(out, "\tFirewall Outcome: %s\n", s.FirewallOutcome)
		}
		if s.FirewallStage != "" {
			fmt.Fprintf(out, "\tFirewall Stage: %s\n", s.FirewallStage)
		}
		if s.FirewallPolicy != "" {
			fmt.Fprintf(out, "\tFirewall Policy: %s\n", s.FirewallPolicy)
		}
		if s.FirewallIncompleteReason != "" {
			fmt.Fprintf(out, "\tFirewall Incomplete Reason: %s\n", s.FirewallIncompleteReason)
		}
		fmt.Fprintf(out, "\tCreated At: %s\n", s.CreatedAt)
		fmt.Fprintf(out, "\tUpdated At: %s\n", s.UpdatedAt)
	}
	fmt.Fprintln(out)
}

// failoverLabel reports whether a request failed over, meaning it was served
// by a different provider connection than the one originally requested.
func failoverLabel(primaryProvider, providerConnectionID string) string {
	if primaryProvider != "" && primaryProvider != providerConnectionID {
		return "yes"
	}
	return "no"
}
