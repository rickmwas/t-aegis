package jwks

import (
	"fmt"
	"time"

	apiequality "k8s.io/apimachinery/pkg/api/equality"

	"github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
)

type OwnerKind string

const (
	OwnerKindPolicy  OwnerKind = "TaegisPolicy"
	OwnerKindBackend OwnerKind = "TaegisBackend"
)

type JwksOwnerID struct {
	Kind      OwnerKind
	Namespace string
	Name      string
	Path      string
}

func (o JwksOwnerID) String() string {
	return fmt.Sprintf("%s/%s/%s#%s", o.Kind, o.Namespace, o.Name, o.Path)
}

type OwnerKey = JwksOwnerID

type RemoteJwksOwner struct {
	ID               JwksOwnerID
	DefaultNamespace string
	Remote           taegis.RemoteJWKS
	TTL              time.Duration
	DocumentKind     DocumentKind
}

func (o RemoteJwksOwner) ResourceName() string {
	return o.ID.String()
}

func (o RemoteJwksOwner) Equals(other RemoteJwksOwner) bool {
	return o.ID == other.ID &&
		o.DefaultNamespace == other.DefaultNamespace &&
		o.TTL == other.TTL &&
		o.DocumentKind == other.DocumentKind &&
		apiequality.Semantic.DeepEqual(o.Remote, other.Remote)
}

func OwnersFromPolicy(policy *taegis.TaegisPolicy) []RemoteJwksOwner {
	if len(policy.Spec.TargetRefs) == 0 && len(policy.Spec.TargetSelectors) == 0 {
		return nil
	}

	var owners []RemoteJwksOwner

	if policy.Spec.Traffic != nil && policy.Spec.Traffic.JWTAuthentication != nil {
		for providerIdx, provider := range policy.Spec.Traffic.JWTAuthentication.Providers {
			owner, ok := PolicyJWTProviderLookupOwner(policy.Namespace, policy.Name, providerIdx, provider)
			if !ok {
				continue
			}
			owners = append(owners, owner)
		}
	}

	if policy.Spec.Traffic != nil && policy.Spec.Traffic.OIDC != nil {
		provider := policy.Spec.Traffic.OIDC.Provider
		switch {
		case provider.JWKS != nil && provider.JWKS.Remote != nil:
			owners = append(owners, PolicyOIDCLookupOwner(policy.Namespace, policy.Name, *provider.JWKS.Remote))
		case provider.AuthorizationEndpoint == nil && provider.TokenEndpoint == nil && provider.JWKS == nil:
			owners = append(owners, PolicyOIDCDiscoveryLookupOwner(policy.Namespace, policy.Name, provider.Issuer))
		}
	}

	if policy.Spec.Backend != nil && policy.Spec.Backend.MCP != nil && policy.Spec.Backend.MCP.Authentication != nil {
		owners = append(owners, PolicyBackendMCPAuthenticationLookupOwner(
			policy.Namespace,
			policy.Name,
			policy.Spec.Backend.MCP.Authentication.JWKS,
		))
	}

	return owners
}

func OwnersFromBackend(backend *taegis.TaegisBackend) []RemoteJwksOwner {
	if backend.Spec.MCP == nil || backend.Spec.Policies == nil || backend.Spec.Policies.MCP == nil || backend.Spec.Policies.MCP.Authentication == nil {
		return nil
	}

	return []RemoteJwksOwner{backendMCPAuthenticationOwner(
		backend.Namespace,
		backend.Name,
		backend.Spec.Policies.MCP.Authentication.JWKS,
	)}
}

func PolicyJWTProviderLookupOwner(namespace, name string, providerIndex int, provider taegis.JWTProvider) (RemoteJwksOwner, bool) {
	if provider.JWKS.Remote == nil {
		return RemoteJwksOwner{}, false
	}

	return RemoteJwksOwner{
		ID: JwksOwnerID{
			Kind:      OwnerKindPolicy,
			Namespace: namespace,
			Name:      name,
			Path:      fmt.Sprintf("spec.traffic.jwtAuthentication.providers[%d].jwks.remote", providerIndex),
		},
		DefaultNamespace: namespace,
		Remote:           *provider.JWKS.Remote.DeepCopy(),
		TTL:              TTLForRemote(*provider.JWKS.Remote),
	}, true
}

func PolicyOIDCLookupOwner(namespace, name string, remote taegis.RemoteJWKS) RemoteJwksOwner {
	return RemoteJwksOwner{
		ID: JwksOwnerID{
			Kind:      OwnerKindPolicy,
			Namespace: namespace,
			Name:      name,
			Path:      "spec.traffic.oidc.provider.jwks.remote",
		},
		DefaultNamespace: namespace,
		Remote:           *remote.DeepCopy(),
		TTL:              TTLForRemote(remote),
	}
}

// PolicyOIDCDiscoveryLookupOwner fetches the OpenID Connect discovery document of issuer, which is
// used when the provider's endpoints and JWKS are not configured explicitly.
func PolicyOIDCDiscoveryLookupOwner(namespace, name, issuer string) RemoteJwksOwner {
	url := OIDCDiscoveryURL(issuer)
	return RemoteJwksOwner{
		ID: JwksOwnerID{
			Kind:      OwnerKindPolicy,
			Namespace: namespace,
			Name:      name,
			Path:      "spec.traffic.oidc.provider.issuer",
		},
		DefaultNamespace: namespace,
		Remote:           taegis.RemoteJWKS{URL: &url},
		TTL:              TTLForRemote(taegis.RemoteJWKS{}),
		DocumentKind:     DocumentKindOIDCDiscovery,
	}
}

// PolicyOIDCDiscoveredJWKSLookupOwner fetches the JWKS named by the jwks_uri of an OIDC discovery
// document.
func PolicyOIDCDiscoveredJWKSLookupOwner(namespace, name, jwksURI string) RemoteJwksOwner {
	return RemoteJwksOwner{
		ID: JwksOwnerID{
			Kind:      OwnerKindPolicy,
			Namespace: namespace,
			Name:      name,
			Path:      "spec.traffic.oidc.provider.issuer.jwks_uri",
		},
		DefaultNamespace: namespace,
		Remote:           taegis.RemoteJWKS{URL: &jwksURI},
		TTL:              TTLForRemote(taegis.RemoteJWKS{}),
	}
}

func PolicyBackendMCPAuthenticationLookupOwner(namespace, name string, remote taegis.RemoteJWKS) RemoteJwksOwner {
	return RemoteJwksOwner{
		ID: JwksOwnerID{
			Kind:      OwnerKindPolicy,
			Namespace: namespace,
			Name:      name,
			Path:      "spec.backend.mcp.authentication.jwks",
		},
		DefaultNamespace: namespace,
		Remote:           *remote.DeepCopy(),
		TTL:              TTLForRemote(remote),
	}
}

func backendMCPAuthenticationOwner(namespace, name string, remote taegis.RemoteJWKS) RemoteJwksOwner {
	return RemoteJwksOwner{
		ID: JwksOwnerID{
			Kind:      OwnerKindBackend,
			Namespace: namespace,
			Name:      name,
			Path:      "spec.policies.mcp.authentication.jwks",
		},
		DefaultNamespace: namespace,
		Remote:           *remote.DeepCopy(),
		TTL:              TTLForRemote(remote),
	}
}

func TTLForRemote(remote taegis.RemoteJWKS) time.Duration {
	if remote.CacheDuration == nil {
		return 5 * time.Minute
	}
	return remote.CacheDuration.Duration
}
