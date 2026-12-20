package plugins

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/rickmwas/t-aegis/api"
	"github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
	"github.com/rickmwas/t-aegis/controller/pkg/wellknown"
)

const (
	frontendTcpPolicySuffix     = ":frontend-tcp"
	frontendNetworkAuthzSuffix  = ":frontend-network-authz"
	frontendTlsPolicySuffix     = ":frontend-tls"
	frontendHttpPolicySuffix    = ":frontend-http"
	frontendProxyPolicySuffix   = ":frontend-proxy"
	frontendConnectPolicySuffix = ":frontend-connect"
	frontendLoggingPolicySuffix = ":frontend-logging"
	frontendTracingPolicySuffix = ":frontend-tracing"
	frontendMetricsPolicySuffix = ":frontend-metrics"
)

func translateFrontendPolicyToAgw(
	policyCtx PolicyCtx,
	policy *taegis.TaegisPolicy,
) ([]*api.Policy, error) {
	frontend := policy.Spec.Frontend
	if frontend == nil {
		return nil, nil
	}
	agwPolicies := make([]*api.Policy, 0)
	var errs []error

	policyName := getFrontendPolicyName(policy.Namespace, policy.Name)
	appendPolicy := func(kind string) func(*api.Policy, error) {
		return func(p *api.Policy, err error) {
			if err != nil {
				name := fmt.Sprintf("%s %s", kind, policyName)
				logPolicyError(name, err)
				errs = append(errs, err)
			}
			if p != nil {
				agwPolicies = append(agwPolicies, p)
			}
		}
	}

	if s := frontend.HTTP; s != nil {
		appendPolicy("http")(translateFrontendHTTP(policy, policyName), nil)
	}

	if s := frontend.ProxyProtocol; s != nil {
		appendPolicy("proxyProtocol")(translateFrontendProxyProtocol(policy, policyName), nil)
	}

	if s := frontend.Connect; s != nil {
		appendPolicy("connect")(translateFrontendConnect(policy, policyName), nil)
	}

	if s := frontend.TLS; s != nil {
		appendPolicy("tls")(translateFrontendTLS(policy, policyName), nil)
	}

	if s := frontend.TCP; s != nil {
		appendPolicy("tcp")(translateFrontendTCP(policy, policyName), nil)
	}

	if s := frontend.NetworkAuthorization; s != nil {
		appendPolicy("networkAuthorization")(translateFrontendNetworkAuthorization(policy, policyName), nil)
	}

	if s := frontend.AccessLog; s != nil {
		appendPolicy("accessLog")(translateFrontendAccessLog(policyCtx, policy, policyName))
	}

	if s := frontend.Tracing; s != nil {
		appendPolicy("tracing")(translateFrontendTracing(policyCtx, policy, policyName))
	}

	if s := frontend.Metrics; s != nil {
		appendPolicy("metrics")(translateFrontendMetrics(policy, policyName))
	}

	return agwPolicies, errors.Join(errs...)
}

func translateFrontendTracing(ctx PolicyCtx, policy *taegis.TaegisPolicy, name string) (*api.Policy, error) {
	tracing := policy.Spec.Frontend.Tracing
	var errs []error
	provider, inlinePolicies, parsedURL, err := buildPolicyBackendEndpoint(ctx, tracing.PolicyBackendEndpoint, policy.Namespace)
	if err != nil {
		errs = append(errs, fmt.Errorf("failed to translate tracing backend: %v", err))
	}
	if retry, err := translateBackendRetry(tracing.Retry); err != nil {
		errs = append(errs, fmt.Errorf("failed to translate tracing retry: %v", err))
	} else if retry != nil {
		inlinePolicies = append(inlinePolicies, retry)
	}

	var addAttributes []*api.FrontendPolicySpec_TracingAttribute
	var rmAttributes []string
	if tracing.Attributes != nil {
		for _, add := range tracing.Attributes.Add {
			if !isCEL(add.Expression) {
				errs = append(errs, fmt.Errorf("frontend tracing attribute %q is not a valid CEL expression: %s", add.Name, add.Expression))
			}
			addAttributes = append(addAttributes, &api.FrontendPolicySpec_TracingAttribute{
				Name:  add.Name,
				Value: string(add.Expression),
			})
		}
		for _, rm := range tracing.Attributes.Remove {
			rmAttributes = append(rmAttributes, rm)
		}
	}

	var addResources []*api.FrontendPolicySpec_TracingAttribute
	if tracing.Resources != nil {
		for _, add := range tracing.Resources {
			if !isCEL(add.Expression) {
				errs = append(errs, fmt.Errorf("frontend tracing resource %q is not a valid CEL expression: %s", add.Name, add.Expression))
			}
			addResources = append(addResources, &api.FrontendPolicySpec_TracingAttribute{
				Name:  add.Name,
				Value: string(add.Expression),
			})
		}
	}

	var randomSampling *string
	if tracing.RandomSampling != nil {
		randomSampling = castCELPtr(tracing.RandomSampling, func(expr taegis.CELExpression) {
			errs = append(errs, fmt.Errorf("frontend tracing randomSampling is not a valid CEL expression: %s", expr))
		})
	}

	var clientSampling *string
	if tracing.ClientSampling != nil {
		clientSampling = castCELPtr(tracing.ClientSampling, func(expr taegis.CELExpression) {
			errs = append(errs, fmt.Errorf("frontend tracing clientSampling is not a valid CEL expression: %s", expr))
		})
	}

	var parentNotSampled *string
	if tracing.ParentNotSampled != nil {
		parentNotSampled = castCELPtr(tracing.ParentNotSampled, func(expr taegis.CELExpression) {
			errs = append(errs, fmt.Errorf("frontend tracing parentNotSampled is not a valid CEL expression: %s", expr))
		})
	}

	var filter *string
	if tracing.Filter != nil {
		filter = castCELPtr(tracing.Filter, func(expr taegis.CELExpression) {
			errs = append(errs, fmt.Errorf("frontend tracing filter is not a valid CEL expression: %s", expr))
		})
	}

	var path *string
	if tracing.Path != nil {
		path = new(*tracing.Path)
	} else if parsedURL != nil && parsedURL.EscapedPath() != "" {
		v := parsedURL.EscapedPath()
		path = &v
	}

	var protocol api.FrontendPolicySpec_Tracing_Protocol
	switch tracing.Protocol {
	case taegis.OTLPProtocolGrpc:
		protocol = api.FrontendPolicySpec_Tracing_GRPC
	case taegis.OTLPProtocolHttp:
		protocol = api.FrontendPolicySpec_Tracing_HTTP
	default:
		// Default to GRPC.
		protocol = api.FrontendPolicySpec_Tracing_GRPC
	}
	if parsedURL != nil && parsedURL.EscapedPath() != "" && protocol != api.FrontendPolicySpec_Tracing_HTTP {
		errs = append(errs, fmt.Errorf("frontend tracing url path is only valid with protocol HTTP"))
	}

	tracingPolicy := &api.Policy{
		Key:  name + frontendTracingPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Tracing_{Tracing: &api.FrontendPolicySpec_Tracing{
					ProviderBackend:  provider,
					InlinePolicies:   inlinePolicies,
					Attributes:       addAttributes,
					Remove:           rmAttributes,
					Resources:        addResources,
					Protocol:         protocol,
					Path:             path,
					RandomSampling:   randomSampling,
					ClientSampling:   clientSampling,
					ParentNotSampled: parentNotSampled,
					Filter:           filter,
					Export:           translateOtlpExport(tracing.Export),
				}},
			},
		},
	}

	logger.Debug("generated tracing policy",
		"policy", policy.Name,
		"agentgateway_policy", tracingPolicy.Name)

	return tracingPolicy, errors.Join(errs...)
}

func translateFrontendAccessLog(ctx PolicyCtx, policy *taegis.TaegisPolicy, name string) (*api.Policy, error) {
	logging := policy.Spec.Frontend.AccessLog
	spec := &api.FrontendPolicySpec_Logging{}
	var errs []error
	if preset := logging.Preset; preset != nil {
		switch *preset {
		case taegis.AccessLogPresetOtel:
			spec.Preset = api.FrontendPolicySpec_Logging_OTEL
		}
	}
	if f := logging.Filter; f != nil {
		spec.Filter = castCELPtr(f, func(expr taegis.CELExpression) {
			errs = append(errs, fmt.Errorf("frontend accessLog filter is not a valid CEL expression: %s", expr))
		})
	}
	if a := logging.Attributes; a != nil {
		fields := make([]*api.FrontendPolicySpec_Logging_Field, 0, len(a.Add))
		for _, add := range a.Add {
			if !isCEL(add.Expression) {
				errs = append(errs, fmt.Errorf("frontend accessLog field %q is not a valid CEL expression: %s", add.Name, add.Expression))
			}
			fields = append(fields, &api.FrontendPolicySpec_Logging_Field{
				Name:       add.Name,
				Expression: string(add.Expression),
			})
		}
		f := &api.FrontendPolicySpec_Logging_Fields{
			Remove: a.Remove,
			Add:    fields,
		}
		spec.Fields = f
	}
	if otlp := logging.Otlp; otlp != nil {
		provider, inlinePolicies, parsedURL, err := buildPolicyBackendEndpoint(ctx, otlp.PolicyBackendEndpoint, policy.Namespace)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to translate access log OTLP backend: %v", err))
		}
		if retry, err := translateBackendRetry(otlp.Retry); err != nil {
			errs = append(errs, fmt.Errorf("failed to translate access log OTLP retry: %v", err))
		} else if retry != nil {
			inlinePolicies = append(inlinePolicies, retry)
		}

		var protocol api.FrontendPolicySpec_Logging_OtlpAccessLog_Protocol
		switch otlp.Protocol {
		case taegis.OTLPProtocolGrpc:
			protocol = api.FrontendPolicySpec_Logging_OtlpAccessLog_GRPC
		case taegis.OTLPProtocolHttp:
			protocol = api.FrontendPolicySpec_Logging_OtlpAccessLog_HTTP
		default:
			protocol = api.FrontendPolicySpec_Logging_OtlpAccessLog_GRPC
		}
		if parsedURL != nil && parsedURL.EscapedPath() != "" && protocol != api.FrontendPolicySpec_Logging_OtlpAccessLog_HTTP {
			errs = append(errs, fmt.Errorf("frontend accessLog OTLP url path is only valid with protocol HTTP"))
		}

		var path *string
		if otlp.Path != nil {
			path = new(*otlp.Path)
		} else if parsedURL != nil && parsedURL.EscapedPath() != "" {
			v := parsedURL.EscapedPath()
			path = &v
		}

		var filter *string
		if f := otlp.Filter; f != nil {
			filter = castCELPtr(f, func(expr taegis.CELExpression) {
				errs = append(errs, fmt.Errorf("frontend accessLog OTLP filter is not a valid CEL expression: %s", expr))
			})
		}

		var fields *api.FrontendPolicySpec_Logging_Fields
		if a := otlp.Attributes; a != nil {
			addedFields := make([]*api.FrontendPolicySpec_Logging_Field, 0, len(a.Add))
			for _, add := range a.Add {
				if !isCEL(add.Expression) {
					errs = append(errs, fmt.Errorf("frontend accessLog OTLP field %q is not a valid CEL expression: %s", add.Name, add.Expression))
				}
				addedFields = append(addedFields, &api.FrontendPolicySpec_Logging_Field{
					Name:       add.Name,
					Expression: string(add.Expression),
				})
			}
			fields = &api.FrontendPolicySpec_Logging_Fields{
				Remove: a.Remove,
				Add:    addedFields,
			}
		}

		spec.OtlpAccessLog = &api.FrontendPolicySpec_Logging_OtlpAccessLog{
			ProviderBackend: provider,
			InlinePolicies:  inlinePolicies,
			Protocol:        protocol,
			Path:            path,
			Filter:          filter,
			Fields:          fields,
			Export:          translateOtlpExport(otlp.Export),
		}
	}

	loggingPolicy := &api.Policy{
		Key:  name + frontendLoggingPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Logging_{
					Logging: spec,
				},
			},
		},
	}

	logger.Debug("generated logging policy",
		"policy", policy.Name,
		"agentgateway_policy", loggingPolicy.Name)

	return loggingPolicy, errors.Join(errs...)
}

func translateFrontendTCP(policy *taegis.TaegisPolicy, name string) *api.Policy {
	tcp := policy.Spec.Frontend.TCP
	spec := &api.FrontendPolicySpec_TCP{}
	if ka := tcp.KeepAlive; ka != nil {
		spec.Keepalives = &api.KeepaliveConfig{
			Time:     durationToProto(ka.Time),
			Interval: durationToProto(ka.Interval),
		}
		if ka.Retries != nil {
			spec.Keepalives.Retries = castUint32(ka.Retries) //nolint:gosec // G115: kubebuilder validation ensures safe for uint32
		}
	}
	if tcp.MaxConnections != nil {
		spec.MaxConnections = castUint32(tcp.MaxConnections) //nolint:gosec // G115: kubebuilder validation ensures safe for uint32
	}

	tcpPolicy := &api.Policy{
		Key:  name + frontendTcpPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Tcp{
					Tcp: spec,
				},
			},
		},
	}

	logger.Debug("generated tcp policy",
		"policy", policy.Name,
		"agentgateway_policy", tcpPolicy.Name)

	return tcpPolicy
}

func translateFrontendProxyProtocol(policy *taegis.TaegisPolicy, name string) *api.Policy {
	proxy := policy.Spec.Frontend.ProxyProtocol
	version := api.FrontendPolicySpec_ProxyProtocol_V2
	switch proxy.Version {
	case taegis.ProxyProtocolVersionV1:
		version = api.FrontendPolicySpec_ProxyProtocol_V1
	case taegis.ProxyProtocolVersionAll:
		version = api.FrontendPolicySpec_ProxyProtocol_ALL
	case taegis.ProxyProtocolVersionV2, "":
		version = api.FrontendPolicySpec_ProxyProtocol_V2
	default:
		logger.Warn("unknown proxy protocol version", "version", proxy.Version)
	}

	mode := api.FrontendPolicySpec_ProxyProtocol_STRICT
	switch proxy.Mode {
	case taegis.ProxyProtocolModeOptional:
		mode = api.FrontendPolicySpec_ProxyProtocol_OPTIONAL
	case taegis.ProxyProtocolModeStrict, "":
		mode = api.FrontendPolicySpec_ProxyProtocol_STRICT
	default:
		logger.Warn("unknown proxy protocol mode", "mode", proxy.Mode)
	}

	proxyPolicy := &api.Policy{
		Key:  name + frontendProxyPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_ProxyProtocol_{
					ProxyProtocol: &api.FrontendPolicySpec_ProxyProtocol{
						Version: version,
						Mode:    mode,
					},
				},
			},
		},
	}

	logger.Debug("generated proxy policy",
		"policy", policy.Name,
		"agentgateway_policy", proxyPolicy.Name)

	return proxyPolicy
}

func translateFrontendConnect(policy *taegis.TaegisPolicy, name string) *api.Policy {
	mode := api.FrontendPolicySpec_Connect_DENY
	switch policy.Spec.Frontend.Connect.Mode {
	case taegis.FrontendConnectModeRoute:
		mode = api.FrontendPolicySpec_Connect_ROUTE
	case taegis.FrontendConnectModeTunnel:
		mode = api.FrontendPolicySpec_Connect_TUNNEL
	case taegis.FrontendConnectModeDeny:
		mode = api.FrontendPolicySpec_Connect_DENY
	}
	connectPolicy := &api.Policy{
		Key:  name + frontendConnectPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Connect_{
					Connect: &api.FrontendPolicySpec_Connect{
						Mode: mode,
					},
				},
			},
		},
	}

	logger.Debug("generated frontend connect policy",
		"policy", policy.Name,
		"agentgateway_policy", connectPolicy.Name)

	return connectPolicy
}

func translateFrontendNetworkAuthorization(policy *taegis.TaegisPolicy, name string) *api.Policy {
	auth := policy.Spec.Frontend.NetworkAuthorization
	var allowPolicies, denyPolicies, requirePolicies []string
	if auth.Action == taegis.AuthorizationPolicyActionDeny {
		denyPolicies = append(denyPolicies, cast(auth.Policy.MatchExpressions)...)
	} else if auth.Action == taegis.AuthorizationPolicyActionRequire {
		requirePolicies = append(requirePolicies, cast(auth.Policy.MatchExpressions)...)
	} else {
		allowPolicies = append(allowPolicies, cast(auth.Policy.MatchExpressions)...)
	}

	pol := &api.Policy{
		Key:  name + frontendNetworkAuthzSuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_NetworkAuthorization_{
					NetworkAuthorization: &api.FrontendPolicySpec_NetworkAuthorization{
						Allow:   allowPolicies,
						Deny:    denyPolicies,
						Require: requirePolicies,
					},
				},
			},
		},
	}

	logger.Debug("generated frontend network authorization policy",
		"policy", policy.Name,
		"agentgateway_policy", pol.Name)

	return pol
}

func translateOtlpExport(e *taegis.OtlpExport) *api.FrontendPolicySpec_OtlpExport {
	if e == nil {
		return nil
	}
	out := &api.FrontendPolicySpec_OtlpExport{}
	if e.Concurrency != nil {
		out.Concurrency = castUint32(e.Concurrency)
	}
	if b := e.Batch; b != nil {
		out.Batch = &api.FrontendPolicySpec_OtlpExport_Batch{
			MaxBytes: quantityUint64(b.MaxBytes),
		}
		if b.MaxRecords != nil {
			out.Batch.MaxRecords = castUint32(b.MaxRecords)
		}
		if b.Interval != nil {
			out.Batch.Interval = durationpb.New(b.Interval.Duration)
		}
	}
	if q := e.Queue; q != nil {
		out.Queue = &api.FrontendPolicySpec_OtlpExport_Queue{
			MaxBytes: quantityUint64(q.MaxBytes),
		}
		if q.MaxRecords != nil {
			out.Queue.MaxRecords = castUint32(q.MaxRecords)
		}
	}
	return out
}

func quantityUint64(ka *taegis.ByteSize) *uint64 {
	v := ka.ClampedValue()
	if v == nil {
		return nil
	}
	return new(uint64(*v))
}

func castUint32[T ~int32](ka *T) *uint32 {
	return new((uint32)(*ka))
}

func quantityUint32(ka *taegis.ByteSize) *uint32 {
	return ka.ClampedValue()
}

func translateFrontendTLS(policy *taegis.TaegisPolicy, name string) *api.Policy {
	tls := policy.Spec.Frontend.TLS
	spec := &api.FrontendPolicySpec_TLS{
		HandshakeTimeout: durationToProto(tls.HandshakeTimeout),
	}

	if tls.AlpnProtocols != nil {
		spec.Alpn = &api.Alpn{Protocols: *tls.AlpnProtocols}
	}

	if tls.MaxTLSVersion != nil {
		switch *tls.MaxTLSVersion {
		case taegis.TLSVersion1_2:
			spec.MaxVersion = new(api.TLSConfig_TLS_V1_2)
		case taegis.TLSVersion1_3:
			spec.MaxVersion = new(api.TLSConfig_TLS_V1_3)
		default:
			logger.Warn("unknown tls version for max", "version", tls.MaxTLSVersion)
			spec.MaxVersion = nil
		}
	}

	if tls.MinTLSVersion != nil {
		switch *tls.MinTLSVersion {
		case taegis.TLSVersion1_2:
			spec.MinVersion = new(api.TLSConfig_TLS_V1_2)
		case taegis.TLSVersion1_3:
			spec.MinVersion = new(api.TLSConfig_TLS_V1_3)
		default:
			logger.Warn("unknown tls version for min", "version", tls.MinTLSVersion)
			spec.MinVersion = nil
		}
	}

	var agwCipherSuites []api.TLSConfig_CipherSuite
	for _, cs := range tls.CipherSuites {
		switch cs {
		case taegis.CipherSuiteTLS13_AES_256_GCM_SHA384:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_AES_256_GCM_SHA384)
		case taegis.CipherSuiteTLS13_AES_128_GCM_SHA256:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_AES_128_GCM_SHA256)
		case taegis.CipherSuiteTLS13_CHACHA20_POLY1305_SHA256:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_CHACHA20_POLY1305_SHA256)
		case taegis.CipherSuiteTLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384)
		case taegis.CipherSuiteTLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256)
		case taegis.CipherSuiteTLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256)
		case taegis.CipherSuiteTLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384)
		case taegis.CipherSuiteTLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256)
		case taegis.CipherSuiteTLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256:
			agwCipherSuites = append(agwCipherSuites, api.TLSConfig_TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256)
		default:
			logger.Warn("unknown tls cipher suite", "cipher_suite", cs)
			continue
		}
	}
	if len(agwCipherSuites) > 0 {
		spec.CipherSuites = agwCipherSuites
	}
	spec.KeyExchangeGroups = convertTLSKeyExchangeGroups(tls.KeyExchangeGroups)

	tlsPolicy := &api.Policy{
		Key:  name + frontendTlsPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Tls{
					Tls: spec,
				},
			},
		},
	}

	logger.Debug("generated tls policy",
		"policy", policy.Name,
		"agentgateway_policy", tlsPolicy.Name)

	return tlsPolicy
}

func convertTLSKeyExchangeGroups(groups []taegis.KeyExchangeGroup) []api.TLSConfig_KeyExchangeGroup {
	var out []api.TLSConfig_KeyExchangeGroup
	for _, group := range groups {
		switch group {
		case taegis.KeyExchangeGroupX25519:
			out = append(out, api.TLSConfig_X25519)
		case taegis.KeyExchangeGroupP256:
			out = append(out, api.TLSConfig_P256)
		case taegis.KeyExchangeGroupP384:
			out = append(out, api.TLSConfig_P384)
		case taegis.KeyExchangeGroupX25519MLKEM768:
			out = append(out, api.TLSConfig_X25519_MLKEM768)
		case taegis.KeyExchangeGroupMLKEM1024:
			out = append(out, api.TLSConfig_MLKEM1024)
		default:
			logger.Warn("unknown tls key exchange group", "key_exchange_group", group)
			continue
		}
	}
	return out
}

func translateFrontendHTTP(policy *taegis.TaegisPolicy, name string) *api.Policy {
	http := policy.Spec.Frontend.HTTP
	spec := &api.FrontendPolicySpec_HTTP{}
	if v := http.MaxBufferSize; v != nil {
		spec.MaxBufferSize = quantityUint32(v)
	}
	if v := http.HTTP1MaxHeaders; v != nil {
		spec.Http1MaxHeaders = castUint32(v) //nolint:gosec // G115: kubebuilder validation ensures safe for uint32
	}
	spec.Http1IdleTimeout = durationToProto(http.HTTP1IdleTimeout)
	if v := http.HTTP1HeaderCase; v != nil {
		switch *v {
		case taegis.HTTPHeaderCasePreserve:
			spec.Http1HeaderCase = api.FrontendPolicySpec_HTTP_PRESERVE
		case taegis.HTTPHeaderCaseLowercase:
			spec.Http1HeaderCase = api.FrontendPolicySpec_HTTP_LOWERCASE
		}
	}
	if v := http.HTTP2WindowSize; v != nil {
		spec.Http2WindowSize = quantityUint32(v)
	}
	if v := http.HTTP2ConnectionWindowSize; v != nil {
		spec.Http2ConnectionWindowSize = quantityUint32(v)
	}
	if v := http.HTTP2FrameSize; v != nil {
		spec.Http2FrameSize = quantityUint32(v)
	}
	if v := http.HTTP2MaxHeaderSize; v != nil {
		spec.Http2MaxHeaderSize = quantityUint32(v)
	}
	spec.Http2KeepaliveInterval = durationToProto(http.HTTP2KeepaliveInterval)
	spec.Http2KeepaliveTimeout = durationToProto(http.HTTP2KeepaliveTimeout)
	spec.MaxConnectionDuration = durationToProto(http.MaxConnectionDuration)
	if v := http.MaxConcurrentRequests; v != nil {
		spec.MaxConcurrentRequests = castUint32(v) //nolint:gosec // G115: kubebuilder validation ensures safe for uint32
	}
	for _, normalize := range http.Normalize {
		switch normalize {
		case taegis.FrontendHTTPNormalizeMergeSlash:
			spec.Normalize = append(spec.Normalize, api.FrontendPolicySpec_HTTP_MERGE_SLASH)
		case taegis.FrontendHTTPNormalizeDotSegment:
			spec.Normalize = append(spec.Normalize, api.FrontendPolicySpec_HTTP_DOT_SEGMENT)
		case taegis.FrontendHTTPNormalizeDecodeUnreserved:
			spec.Normalize = append(spec.Normalize, api.FrontendPolicySpec_HTTP_DECODE_UNRESERVED)
		case taegis.FrontendHTTPNormalizeRejectEscapedSlash:
			spec.Normalize = append(spec.Normalize, api.FrontendPolicySpec_HTTP_REJECT_ESCAPED_SLASH)
		case taegis.FrontendHTTPNormalizeUnescapeSlash:
			spec.Normalize = append(spec.Normalize, api.FrontendPolicySpec_HTTP_UNESCAPE_SLASH)
		default:
			logger.Warn("unknown http normalization rule", "normalize", normalize)
		}
	}

	httpPolicy := &api.Policy{
		Key:  name + frontendHttpPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Http{
					Http: spec,
				},
			},
		},
	}

	logger.Debug("generated http policy",
		"policy", policy.Name,
		"agentgateway_policy", httpPolicy.Name)

	return httpPolicy
}

func translateFrontendMetrics(policy *taegis.TaegisPolicy, name string) (*api.Policy, error) {
	metricsSpec := policy.Spec.Frontend.Metrics
	spec := &api.FrontendPolicySpec_Metrics{}
	var errs []error

	fields := make([]*api.FrontendPolicySpec_Metrics_Field, 0, len(metricsSpec.Attributes.Add))
	for _, add := range metricsSpec.Attributes.Add {
		if !isCEL(add.Expression) {
			errs = append(errs, fmt.Errorf("frontend metrics field %q is not a valid CEL expression: %s", add.Name, add.Expression))
		}
		fields = append(fields, &api.FrontendPolicySpec_Metrics_Field{
			Name:       add.Name,
			Expression: string(add.Expression),
		})
	}
	spec.Fields = &api.FrontendPolicySpec_Metrics_Fields{
		Add: fields,
	}

	metricsPolicy := &api.Policy{
		Key:  name + frontendMetricsPolicySuffix,
		Name: TypedResourceName(wellknown.TaegisPolicyGVK.Kind, policy),
		Kind: &api.Policy_Frontend{
			Frontend: &api.FrontendPolicySpec{
				Kind: &api.FrontendPolicySpec_Metrics_{
					Metrics: spec,
				},
			},
		},
	}

	logger.Debug("generated metrics policy",
		"policy", policy.Name,
		"agentgateway_policy", metricsPolicy.Name)

	return metricsPolicy, errors.Join(errs...)
}
