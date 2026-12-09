package text

import (
	"fmt"
	"io"
	"strconv"

	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/usagemetrics"
)

// PrintUsageMetricsTbl displays AI Runtime Control usage metrics in a table format.
func PrintUsageMetricsTbl(out io.Writer, metricsToPrint []usagemetrics.UsageMetric) {
	tbl := NewTable(out)
	tbl.AddHeader("Date", "Usage Type", "Quantity", "Virtual Key", "Provider", "Failover", "Model")

	if metricsToPrint == nil {
		tbl.Print()
		return
	}

	for _, m := range metricsToPrint {
		tbl.AddLine(m.Date, m.UsageType, strconv.Itoa(m.Quantity), m.VirtualKeyName, m.Provider, failoverLabel(m.PrimaryProvider, m.ProviderConnectionID), m.Model)
	}
	tbl.Print()
}

// PrintUsageMetrics displays detailed information for each AI Runtime Control
// usage metric.
func PrintUsageMetrics(out io.Writer, metricsToPrint []usagemetrics.UsageMetric) {
	for i, m := range metricsToPrint {
		fmt.Fprintf(out, "\nUsage Metric %d/%d\n", i+1, len(metricsToPrint))
		fmt.Fprintf(out, "\tDate: %s\n", m.Date)
		fmt.Fprintf(out, "\tUsage Type: %s\n", m.UsageType)
		fmt.Fprintf(out, "\tQuantity: %d\n", m.Quantity)
		fmt.Fprintf(out, "\tVirtual Key ID: %s\n", m.VirtualKeyID)
		fmt.Fprintf(out, "\tVirtual Key Name: %s\n", m.VirtualKeyName)
		fmt.Fprintf(out, "\tProvider: %s\n", m.Provider)
		fmt.Fprintf(out, "\tProvider Connection ID: %s\n", m.ProviderConnectionID)
		fmt.Fprintf(out, "\tPrimary Provider: %s\n", m.PrimaryProvider)
		fmt.Fprintf(out, "\tFailover: %s\n", failoverLabel(m.PrimaryProvider, m.ProviderConnectionID))
		fmt.Fprintf(out, "\tModel: %s\n", m.Model)
	}
	fmt.Fprintln(out)
}
