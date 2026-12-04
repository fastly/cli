package backend

import (
	"context"
	"io"
	"net"

	"github.com/fastly/go-fastly/v19/fastly"

	"4d63.com/optional"

	"github.com/fastly/cli/pkg/argparser"
	fsterr "github.com/fastly/cli/pkg/errors"
	"github.com/fastly/cli/pkg/global"
	"github.com/fastly/cli/pkg/text"
)

// CreateCommand calls the Fastly API to create backends.
type CreateCommand struct {
	argparser.Base

	// Required.
	serviceVersion argparser.OptionalServiceVersion

	// Optional.
	address             argparser.OptionalString
	autoClone           argparser.OptionalAutoClone
	autoLoadBalance     argparser.OptionalBool
	betweenBytesTimeout argparser.OptionalInt
	comment             argparser.OptionalString
	connectTimeout      argparser.OptionalInt
	firstByteTimeout    argparser.OptionalInt
	healthCheck         argparser.OptionalString
	iamExternalID       argparser.OptionalString
	iamProduct          argparser.OptionalString
	iamRegion           argparser.OptionalString
	iamRole             argparser.OptionalString
	iamVendor           argparser.OptionalString
	maxConn             argparser.OptionalInt
	maxUse              argparser.OptionalInt
	maxLifetime         argparser.OptionalInt
	maxTLSVersion       argparser.OptionalString
	minTLSVersion       argparser.OptionalString
	name                argparser.OptionalString
	noSSLCheckCert      argparser.OptionalBool
	overrideHost        argparser.OptionalString
	port                argparser.OptionalInt
	preferIPv6          argparser.OptionalString
	requestCondition    argparser.OptionalString
	serviceName         argparser.OptionalServiceNameID
	shield              argparser.OptionalString
	sslCACert           argparser.OptionalString
	sslCertHostname     argparser.OptionalString
	sslCheckCert        argparser.OptionalBool
	sslCiphers          argparser.OptionalString
	sslClientCert       argparser.OptionalString
	sslClientKey        argparser.OptionalString
	sslEnablePQKEX      argparser.OptionalString
	sslSNIHostname      argparser.OptionalString
	tcpKaEnable         argparser.OptionalString
	tcpKaInterval       argparser.OptionalInt
	tcpKaProbes         argparser.OptionalInt
	tcpKaTime           argparser.OptionalInt
	httpKaTime          argparser.OptionalInt
	useSSL              argparser.OptionalBool
	weight              argparser.OptionalInt
}

// NewCreateCommand returns a usable command registered under the parent.
func NewCreateCommand(parent argparser.Registerer, g *global.Data) *CreateCommand {
	c := CreateCommand{
		Base: argparser.Base{
			Globals: g,
		},
	}
	c.CmdClause = parent.Command("create", "Create a backend on a Fastly service version").Alias("add")

	// Required.
	c.RegisterFlag(argparser.StringFlagOpts{
		Name:        argparser.FlagVersionName,
		Description: argparser.FlagVersionDesc,
		Dst:         &c.serviceVersion.Value,
		Required:    true,
	})

	// Optional.

	c.CmdClause.Flag("address", "A hostname, IPv4, or IPv6 address for the backend").Action(c.address.Set).StringVar(&c.address.Value)
	c.RegisterAutoCloneFlag(argparser.AutoCloneFlagOpts{
		Action: c.autoClone.Set,
		Dst:    &c.autoClone.Value,
	})
	c.CmdClause.Flag("auto-loadbalance", "Whether or not this backend should be automatically load balanced").Action(c.autoLoadBalance.Set).BoolVar(&c.autoLoadBalance.Value)
	c.CmdClause.Flag("between-bytes-timeout", "How long to wait between bytes in milliseconds").Action(c.betweenBytesTimeout.Set).IntVar(&c.betweenBytesTimeout.Value)
	c.CmdClause.Flag("comment", "A descriptive note").Action(c.comment.Set).StringVar(&c.comment.Value)
	c.CmdClause.Flag("connect-timeout", "How long to wait for a timeout in milliseconds").Action(c.connectTimeout.Set).IntVar(&c.connectTimeout.Value)
	c.CmdClause.Flag("first-byte-timeout", "How long to wait for the first bytes in milliseconds").Action(c.firstByteTimeout.Set).IntVar(&c.firstByteTimeout.Value)
	c.CmdClause.Flag("healthcheck", "The name of the healthcheck to use with this backend").Action(c.healthCheck.Set).StringVar(&c.healthCheck.Value)
	c.CmdClause.Flag("iam-external-id", "If the backend is using IAM authentication and the IAM system policy requires a matching external identifier, it should match this value (your Fastly customer ID will be used if this is not set)").Action(c.iamExternalID.Set).StringVar(&c.iamExternalID.Value)
	c.CmdClause.Flag("iam-product", "If the backend is using IAM authentication, the IAM signature will use this as the product element").Action(c.iamProduct.Set).StringVar(&c.iamProduct.Value)
	c.CmdClause.Flag("iam-region", "If the backend is using IAM authentication, this region will be used for signing and access").Action(c.iamRegion.Set).StringVar(&c.iamRegion.Value)
	c.CmdClause.Flag("iam-role", "If the backend is using IAM authentication, the fully qualified role string supplied by the storage vendor").Action(c.iamRole.Set).StringVar(&c.iamRole.Value)
	c.CmdClause.Flag("iam-vendor", "A label that identifies the storage vendor. Providing a value enables IAM usage").Action(c.iamVendor.Set).StringVar(&c.iamVendor.Value)
	c.CmdClause.Flag("max-conn", "Maximum number of connections").Action(c.maxConn.Set).IntVar(&c.maxConn.Value)
	c.CmdClause.Flag("max-use", "Maximum number of requests allowed over a single, pooled HTTP keepalive connection to this backend; 0 is treated as unlimited.").Action(c.maxUse.Set).IntVar(&c.maxUse.Value)
	c.CmdClause.Flag("max-lifetime", "Maximum time from creation (in milliseconds) that a pooled HTTP keepalive connection will be eligible for reuse; 0 is treated as unlimited.").Action(c.maxLifetime.Set).IntVar(&c.maxLifetime.Value)
	c.CmdClause.Flag("max-tls-version", "Maximum allowed TLS version on SSL connections to this backend").Action(c.maxTLSVersion.Set).StringVar(&c.maxTLSVersion.Value)
	c.CmdClause.Flag("min-tls-version", "Minimum allowed TLS version on SSL connections to this backend").Action(c.minTLSVersion.Set).StringVar(&c.minTLSVersion.Value)
	c.CmdClause.Flag("name", "Backend name").Short('n').Action(c.name.Set).StringVar(&c.name.Value)
	c.CmdClause.Flag("no-ssl-check-cert", "Skip checking SSL certs").Action(c.noSSLCheckCert.Set).BoolVar(&c.noSSLCheckCert.Value)
	c.CmdClause.Flag("override-host", "The hostname to override the Host header").Action(c.overrideHost.Set).StringVar(&c.overrideHost.Value)
	c.CmdClause.Flag("port", "Port number of the address").Action(c.port.Set).IntVar(&c.port.Value)
	c.CmdClause.Flag("prefer-ipv6", "Prefer IPv6 connections [true, false]").Action(c.preferIPv6.Set).StringVar(&c.preferIPv6.Value)
	c.CmdClause.Flag("request-condition", "Condition, which if met, will select this backend during a request").Action(c.requestCondition.Set).StringVar(&c.requestCondition.Value)
	c.RegisterFlag(argparser.StringFlagOpts{
		Name:        argparser.FlagServiceIDName,
		Description: argparser.FlagServiceIDDesc,
		Dst:         &g.Manifest.Flag.ServiceID,
		Short:       's',
	})
	c.RegisterFlag(argparser.StringFlagOpts{
		Action:      c.serviceName.Set,
		Name:        argparser.FlagServiceName,
		Description: argparser.FlagServiceNameDesc,
		Dst:         &c.serviceName.Value,
	})
	c.CmdClause.Flag("shield", "The shield POP designated to reduce inbound load on this origin by serving the cached data to the rest of the network").Action(c.shield.Set).StringVar(&c.shield.Value)
	c.CmdClause.Flag("ssl-ca-cert", "CA certificate attached to origin").Action(c.sslCACert.Set).StringVar(&c.sslCACert.Value)
	c.CmdClause.Flag("ssl-cert-hostname", "Overrides ssl_hostname, but only for cert verification. Does not affect SNI at all.").Action(c.sslCertHostname.Set).StringVar(&c.sslCertHostname.Value)
	c.CmdClause.Flag("ssl-check-cert", "Be strict on checking SSL certs").Action(c.sslCheckCert.Set).BoolVar(&c.sslCheckCert.Value)
	c.CmdClause.Flag("ssl-ciphers", "List of OpenSSL ciphers (https://www.openssl.org/docs/man1.0.2/man1/ciphers)").Action(c.sslCiphers.Set).StringVar(&c.sslCiphers.Value)
	c.CmdClause.Flag("ssl-client-cert", "Client certificate attached to origin").Action(c.sslClientCert.Set).StringVar(&c.sslClientCert.Value)
	c.CmdClause.Flag("ssl-client-key", "Client key attached to origin").Action(c.sslClientKey.Set).StringVar(&c.sslClientKey.Value)
	c.CmdClause.Flag("ssl-enable-pq-kex", "Whether to offer post-quantum key exchange for TLS 1.3 connections to this backend. CDN services only; Compute services offer it by default. Use default to follow the platform default (currently disabled) [default, true, false]").Action(c.sslEnablePQKEX.Set).StringVar(&c.sslEnablePQKEX.Value)
	c.CmdClause.Flag("ssl-sni-hostname", "Overrides ssl_hostname, but only for SNI in the handshake. Does not affect cert validation at all.").Action(c.sslSNIHostname.Set).StringVar(&c.sslSNIHostname.Value)
	c.CmdClause.Flag("tcp-ka-enabled", "Enable TCP keepalive probes [true, false]").Action(c.tcpKaEnable.Set).StringVar(&c.tcpKaEnable.Value)
	c.CmdClause.Flag("tcp-ka-interval", "Configure how long to wait between sending each TCP keepalive probe.").Action(c.tcpKaInterval.Set).IntVar(&c.tcpKaInterval.Value)
	c.CmdClause.Flag("tcp-ka-probes", "Configure how many unacknowledged TCP keepalive probes to send before considering the connection dead.").Action(c.tcpKaProbes.Set).IntVar(&c.tcpKaProbes.Value)
	c.CmdClause.Flag("tcp-ka-time", "Configure how long to wait after the last sent data before sending TCP keepalive probes.").Action(c.tcpKaTime.Set).IntVar(&c.tcpKaTime.Value)
	c.CmdClause.Flag("http-ka-time", "Configure how long to keep idle HTTP keepalive connections in the connection pool.").Action(c.httpKaTime.Set).IntVar(&c.httpKaTime.Value)
	c.CmdClause.Flag("use-ssl", "Whether or not to use SSL to reach the backend").Action(c.useSSL.Set).BoolVar(&c.useSSL.Value)
	c.CmdClause.Flag("weight", "Weight used to load balance this backend against others").Action(c.weight.Set).IntVar(&c.weight.Value)

	return &c
}

// Exec invokes the application logic for the command.
func (c *CreateCommand) Exec(_ io.Reader, out io.Writer) error {
	serviceID, serviceVersion, err := argparser.ServiceDetails(argparser.ServiceDetailsOpts{
		Active:             optional.Of(false),
		Locked:             optional.Of(false),
		AutoCloneFlag:      c.autoClone,
		APIClient:          c.Globals.APIClient,
		Manifest:           *c.Globals.Manifest,
		Out:                out,
		ServiceNameFlag:    c.serviceName,
		ServiceVersionFlag: c.serviceVersion,
		VerboseMode:        c.Globals.Flags.Verbose,
	})
	if err != nil {
		c.Globals.ErrLog.AddWithContext(err, map[string]any{
			"Service ID":      serviceID,
			"Service Version": fsterr.ServiceVersion(serviceVersion),
		})
		return err
	}
	input := fastly.CreateBackendInput{
		ServiceID:      serviceID,
		ServiceVersion: fastly.ToValue(serviceVersion.Number),
	}

	if c.name.WasSet {
		input.Name = &c.name.Value
	}
	if c.address.WasSet {
		input.Address = &c.address.Value
	}
	if c.autoLoadBalance.WasSet {
		input.AutoLoadbalance = new(fastly.Compatibool(c.autoLoadBalance.Value))
	}
	if c.betweenBytesTimeout.WasSet {
		input.BetweenBytesTimeout = &c.betweenBytesTimeout.Value
	}
	if c.comment.WasSet {
		input.Comment = &c.comment.Value
	}
	if c.connectTimeout.WasSet {
		input.ConnectTimeout = &c.connectTimeout.Value
	}
	if c.firstByteTimeout.WasSet {
		input.FirstByteTimeout = &c.firstByteTimeout.Value
	}
	if c.healthCheck.WasSet {
		input.HealthCheck = &c.healthCheck.Value
	}
	if c.maxConn.WasSet {
		input.MaxConn = &c.maxConn.Value
	}
	if c.maxUse.WasSet {
		input.MaxUse = &c.maxUse.Value
	}
	if c.maxLifetime.WasSet {
		input.MaxLifetime = &c.maxLifetime.Value
	}
	if c.maxTLSVersion.WasSet {
		input.MaxTLSVersion = &c.maxTLSVersion.Value
	}
	if c.minTLSVersion.WasSet {
		input.MinTLSVersion = &c.minTLSVersion.Value
	}
	if c.noSSLCheckCert.WasSet {
		input.SSLCheckCert = new(fastly.Compatibool(false))
	}
	if c.overrideHost.WasSet {
		input.OverrideHost = &c.overrideHost.Value
	}
	if c.preferIPv6.WasSet {
		preferIPv6, err := argparser.ConvertBoolFromStringFlag(c.preferIPv6.Value, "prefer-ipv6")
		if err != nil {
			c.Globals.ErrLog.Add(err)
			return err
		}

		input.PreferIPv6 = new(fastly.Compatibool(*preferIPv6))
	}
	if c.requestCondition.WasSet {
		input.RequestCondition = &c.requestCondition.Value
	}
	if c.shield.WasSet {
		input.Shield = &c.shield.Value
	}
	if c.sslCACert.WasSet {
		input.SSLCACert = &c.sslCACert.Value
	}
	if c.sslCertHostname.WasSet {
		input.SSLCertHostname = &c.sslCertHostname.Value
	}
	if c.sslCheckCert.WasSet {
		text.Deprecated("The Fastly API defaults `ssl_check_cert` to true. Use `--no-ssl-check-cert` to disable this setting.\n\n")
		input.SSLCheckCert = new(fastly.Compatibool(c.sslCheckCert.Value))
	}
	if c.sslCiphers.WasSet {
		input.SSLCiphers = &c.sslCiphers.Value
	}
	if c.sslClientCert.WasSet {
		input.SSLClientCert = &c.sslClientCert.Value
	}
	if c.sslClientKey.WasSet {
		input.SSLClientKey = &c.sslClientKey.Value
	}
	if c.sslEnablePQKEX.WasSet {
		sslEnablePQKEX, err := argparser.ConvertNullableBoolFromStringFlag(c.sslEnablePQKEX.Value, "ssl-enable-pq-kex")
		if err != nil {
			c.Globals.ErrLog.Add(err)
			return err
		}

		input.SSLEnablePQKEX = sslEnablePQKEX
	}
	if c.sslSNIHostname.WasSet {
		input.SSLSNIHostname = &c.sslSNIHostname.Value
	}
	if c.tcpKaEnable.WasSet {
		tcpKaEnable, err := argparser.ConvertBoolFromStringFlag(c.tcpKaEnable.Value, "tcp-ka-enabled")
		if err != nil {
			c.Globals.ErrLog.Add(err)
			return err
		}

		input.TCPKeepAliveEnable = tcpKaEnable
	}
	if c.tcpKaInterval.WasSet {
		input.TCPKeepAliveIntvl = &c.tcpKaInterval.Value
	}
	if c.tcpKaProbes.WasSet {
		input.TCPKeepAliveProbes = &c.tcpKaProbes.Value
	}
	if c.tcpKaTime.WasSet {
		input.TCPKeepAliveTime = &c.tcpKaTime.Value
	}
	if c.httpKaTime.WasSet {
		input.KeepAliveTime = &c.httpKaTime.Value
	}
	if c.weight.WasSet {
		input.Weight = &c.weight.Value
	}

	switch {
	case c.port.WasSet:
		input.Port = &c.port.Value
	case c.useSSL.WasSet && c.useSSL.Value:
		if c.Globals.Flags.Verbose {
			text.Warning(out, "Use-ssl was set but no port was specified, using default port 443\n\n")
		}
		input.Port = new(443)
	}

	if input.Address != nil && !c.overrideHost.WasSet && !c.sslCertHostname.WasSet && !c.sslSNIHostname.WasSet {
		overrideHost, sslSNIHostname, sslCertHostname := SetBackendHostDefaults(*input.Address)
		if overrideHost != "" {
			input.OverrideHost = &overrideHost
		}
		input.SSLSNIHostname = &sslSNIHostname
		input.SSLCertHostname = &sslCertHostname
	} else {
		if c.overrideHost.WasSet {
			input.OverrideHost = &c.overrideHost.Value
		}
		if c.sslCertHostname.WasSet {
			input.SSLCertHostname = &c.sslCertHostname.Value
		}
		if c.sslSNIHostname.WasSet {
			input.SSLSNIHostname = &c.sslSNIHostname.Value
		}
	}

	if c.iamExternalID.WasSet {
		input.IAMExternalID = &c.iamExternalID.Value
	}
	if c.iamProduct.WasSet {
		input.IAMProduct = &c.iamProduct.Value
	}
	if c.iamRegion.WasSet {
		input.IAMRegion = &c.iamRegion.Value
	}
	if c.iamRole.WasSet {
		input.IAMRole = &c.iamRole.Value
	}
	if c.iamVendor.WasSet {
		input.IAMVendor = &c.iamVendor.Value
	}

	b, err := c.Globals.APIClient.CreateBackend(context.TODO(), &input)
	if err != nil {
		c.Globals.ErrLog.AddWithContext(err, map[string]any{
			"Service ID":      serviceID,
			"Service Version": serviceVersion.Number,
		})
		return err
	}

	text.Success(out, "Created backend %s (service %s version %d)", fastly.ToValue(b.Name), fastly.ToValue(b.ServiceID), fastly.ToValue(b.ServiceVersion))
	return nil
}

// SetBackendHostDefaults configures the OverrideHost and SSLSNIHostname fields.
//
// By default we set the override_host and ssl_sni_hostname properties of the
// Backend object to the hostname, unless the given input is an IP.
func SetBackendHostDefaults(address string) (overrideHost, sslSNIHostname, sslCertHostname string) {
	if _, err := net.LookupAddr(address); err != nil {
		overrideHost = address
	}
	if overrideHost != "" {
		sslSNIHostname = overrideHost
		sslCertHostname = overrideHost
	}
	return overrideHost, sslSNIHostname, sslCertHostname
}
