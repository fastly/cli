package text

import (
	"fmt"
	"io"

	"github.com/segmentio/textio"

	"github.com/fastly/go-fastly/v19/fastly"
)

// PrintBackend pretty prints a fastly.Backend structure in verbose format
// to a given io.Writer. Consumers can provide a prefix string which will
// be used as a prefix to each line, useful for indentation.
func PrintBackend(out io.Writer, prefix string, b *fastly.Backend) {
	out = textio.NewPrefixWriter(out, prefix)

	fmt.Fprintf(out, "Name: %s\n", fastly.ToValue(b.Name))
	fmt.Fprintf(out, "Comment: %v\n", fastly.ToValue(b.Comment))
	fmt.Fprintf(out, "Address: %v\n", fastly.ToValue(b.Address))
	fmt.Fprintf(out, "Port: %v\n", fastly.ToValue(b.Port))
	fmt.Fprintf(out, "Override host: %v\n", fastly.ToValue(b.OverrideHost))
	fmt.Fprintf(out, "Connect timeout: %v\n", fastly.ToValue(b.ConnectTimeout))
	fmt.Fprintf(out, "Max connections: %v\n", fastly.ToValue(b.MaxConn))
	fmt.Fprintf(out, "Max connection use: %v\n", fastly.ToValue(b.MaxUse))
	fmt.Fprintf(out, "Max connection lifetime: %v\n", fastly.ToValue(b.MaxLifetime))
	fmt.Fprintf(out, "First byte timeout: %v\n", fastly.ToValue(b.FirstByteTimeout))
	fmt.Fprintf(out, "Between bytes timeout: %v\n", fastly.ToValue(b.BetweenBytesTimeout))
	fmt.Fprintf(out, "Auto loadbalance: %v\n", fastly.ToValue(b.AutoLoadbalance))
	fmt.Fprintf(out, "Weight: %v\n", fastly.ToValue(b.Weight))
	fmt.Fprintf(out, "Healthcheck: %v\n", fastly.ToValue(b.HealthCheck))
	fmt.Fprintf(out, "Shield: %v\n", fastly.ToValue(b.Shield))
	fmt.Fprintf(out, "Use SSL: %v\n", fastly.ToValue(b.UseSSL))
	fmt.Fprintf(out, "SSL check cert: %v\n", fastly.ToValue(b.SSLCheckCert))
	fmt.Fprintf(out, "SSL CA cert: %v\n", fastly.ToValue(b.SSLCACert))
	fmt.Fprintf(out, "SSL client cert: %v\n", fastly.ToValue(b.SSLClientCert))
	fmt.Fprintf(out, "SSL client key: %v\n", fastly.ToValue(b.SSLClientKey))
	if b.SSLEnablePQKEX == nil {
		fmt.Fprintf(out, "SSL enable PQ KEX: unset\n")
	} else {
		fmt.Fprintf(out, "SSL enable PQ KEX: %v\n", fastly.ToValue(b.SSLEnablePQKEX))
	}
	fmt.Fprintf(out, "SSL cert hostname: %v\n", fastly.ToValue(b.SSLCertHostname))
	fmt.Fprintf(out, "SSL SNI hostname: %v\n", fastly.ToValue(b.SSLSNIHostname))
	fmt.Fprintf(out, "Min TLS version: %v\n", fastly.ToValue(b.MinTLSVersion))
	fmt.Fprintf(out, "Max TLS version: %v\n", fastly.ToValue(b.MaxTLSVersion))
	fmt.Fprintf(out, "SSL ciphers: %v\n", fastly.ToValue(b.SSLCiphers))
	fmt.Fprintf(out, "HTTP KeepAlive Timeout: %v\n", fastly.ToValue(b.KeepAliveTime))
	if b.TCPKeepAliveEnable == nil {
		fmt.Fprintf(out, "TCP KeepAlive Enabled: unset\n")
	} else {
		fmt.Fprintf(out, "TCP KeepAlive Enabled: %v\n", fastly.ToValue(b.TCPKeepAliveEnable))
	}
	fmt.Fprintf(out, "TCP KeepAlive Interval: %v\n", fastly.ToValue(b.TCPKeepAliveIntvl))
	fmt.Fprintf(out, "TCP KeepAlive Probes: %v\n", fastly.ToValue(b.TCPKeepAliveProbes))
	fmt.Fprintf(out, "TCP KeepAlive Timeout: %v\n", fastly.ToValue(b.TCPKeepAliveTime))
	fmt.Fprintf(out, "IAM External ID: %v\n", fastly.ToValue(b.IAMExternalID))
	fmt.Fprintf(out, "IAM Product: %v\n", fastly.ToValue(b.IAMProduct))
	fmt.Fprintf(out, "IAM Region: %v\n", fastly.ToValue(b.IAMRegion))
	fmt.Fprintf(out, "IAM Role: %v\n", fastly.ToValue(b.IAMRole))
	fmt.Fprintf(out, "IAM Vendor: %v\n", fastly.ToValue(b.IAMVendor))
}
