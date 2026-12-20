package jwks

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
)

func TestOwnersFromPolicyUseCanonicalSpecScopedPaths(t *testing.T) {
	policy := &taegis.TaegisPolicy{}
	policy.Namespace = "default"
	policy.Name = "example"
	policy.Spec.TargetRefs = make([]taegis.LocalPolicyTargetReferenceWithSectionName, 4)
	policy.Spec.Traffic = &taegis.Traffic{
		JWTAuthentication: &taegis.JWTAuthentication{
			Providers: []taegis.JWTProvider{
				{},
				{
					JWKS: taegis.JWKS{Remote: &taegis.RemoteJWKS{}},
				},
			},
		},
	}
	policy.Spec.Backend = &taegis.BackendFull{
		MCP: &taegis.BackendMCP{
			Authentication: &taegis.MCPAuthentication{
				JWKS: taegis.RemoteJWKS{},
			},
		},
	}

	owners := OwnersFromPolicy(policy)
	assert.Len(t, owners, 2)
	assert.Equal(t, "TaegisPolicy/default/example#spec.traffic.jwtAuthentication.providers[1].jwks.remote", owners[0].ID.String())
	assert.Equal(t, "TaegisPolicy/default/example#spec.backend.mcp.authentication.jwks", owners[1].ID.String())
	owner, ok := PolicyJWTProviderLookupOwner(policy.Namespace, policy.Name, 1, policy.Spec.Traffic.JWTAuthentication.Providers[1])
	assert.True(t, ok)
	assert.Equal(t, owner, owners[0])
	assert.Equal(t, PolicyBackendMCPAuthenticationLookupOwner(policy.Namespace, policy.Name, policy.Spec.Backend.MCP.Authentication.JWKS), owners[1])
}

func TestOwnersFromPolicyRequireAtLeastOneTarget(t *testing.T) {
	policy := &taegis.TaegisPolicy{}
	policy.Namespace = "default"
	policy.Name = "example"
	policy.Spec.Traffic = &taegis.Traffic{
		JWTAuthentication: &taegis.JWTAuthentication{
			Providers: []taegis.JWTProvider{{
				JWKS: taegis.JWKS{Remote: &taegis.RemoteJWKS{}},
			}},
		},
	}

	assert.Nil(t, OwnersFromPolicy(policy))
}

func TestOwnersFromPolicyWithTargetSelectors(t *testing.T) {
	policy := &taegis.TaegisPolicy{}
	policy.Namespace = "default"
	policy.Name = "example"
	policy.Spec.TargetSelectors = make([]taegis.LocalPolicyTargetSelectorWithSectionName, 1)
	policy.Spec.Traffic = &taegis.Traffic{
		JWTAuthentication: &taegis.JWTAuthentication{
			Providers: []taegis.JWTProvider{{
				JWKS: taegis.JWKS{Remote: &taegis.RemoteJWKS{}},
			}},
		},
	}

	owners := OwnersFromPolicy(policy)
	assert.Len(t, owners, 1)
	assert.Equal(t, "TaegisPolicy/default/example#spec.traffic.jwtAuthentication.providers[0].jwks.remote", owners[0].ID.String())
}
