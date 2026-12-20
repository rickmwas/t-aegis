package taegisbackend_test

import (
	"fmt"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"istio.io/istio/pkg/slices"
	"istio.io/istio/pkg/test/util/assert"
	"istio.io/istio/pkg/util/protomarshal"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	inf "sigs.k8s.io/gateway-api-inference-extension/api/v1"
	gwv1b1 "sigs.k8s.io/gateway-api/apis/v1beta1"
	"sigs.k8s.io/yaml"

	"github.com/rickmwas/t-aegis/api"
	apiannotations "github.com/rickmwas/t-aegis/controller/api/annotations"
	"github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
	"github.com/rickmwas/t-aegis/controller/pkg/agentgateway/plugins"
	"github.com/rickmwas/t-aegis/controller/pkg/agentgateway/testutils"
	taegisbackend "github.com/rickmwas/t-aegis/controller/pkg/syncer/backend"
	"github.com/rickmwas/t-aegis/controller/pkg/utils/kubeutils"
	"github.com/rickmwas/t-aegis/controller/pkg/wellknown"
)

func TestBuildMCP(t *testing.T) {
	tests := []struct {
		name          string
		backend       *taegis.TaegisBackend
		expectError   bool
		errorContains string
		// partial compares golden output even when an error is expected.
		partial bool
		inputs  []any
	}{
		{
			name: "Static MCPBackend target backend",
			backend: &taegis.TaegisBackend{
				Name:      "static-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Name: "static-target",
								Static: &taegis.McpTarget{
									Host:     shortStringPtr("mcp-server.example.com"),
									Port:     8080,
									Path:     new("override-sse"),
									Protocol: new(taegis.MCPProtocolSSE),
								},
							},
						},
					},
				},
			},
		},
		{
			name: "Static MCPBackend target with invalid condition",
			backend: &taegis.TaegisBackend{
				Name:      "static-mcp-backend-invalid-condition",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Name:      "static-target",
								Condition: new(taegis.CELExpression(`request.headers["x-team"] ==`)),
								Static: &taegis.McpTarget{
									Host: shortStringPtr("mcp-server.example.com"),
									Port: 8080,
								},
							},
						},
					},
				},
			},
			expectError:   true,
			errorContains: `MCP target condition is not a valid CEL expression: request.headers["x-team"] ==`,
		},
		{
			name: "Static MCPBackend backend with prefixMode Never",
			backend: &taegis.TaegisBackend{
				Name:      "never-prefix-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						PrefixMode: taegis.PrefixNever,
						Targets: []taegis.McpTargetSelector{
							{
								Name: "static-target",
								Static: &taegis.McpTarget{
									Host: shortStringPtr("mcp-server.example.com"),
									Port: 8080,
								},
							},
						},
					},
				},
			},
		},
		{
			name: "Service selector MCPBackend backend - same namespace",
			backend: &taegis.TaegisBackend{
				Name:      "service-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"app": "mcp-server",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockMCPService("test-ns", "mcp-service", "app=mcp-server")},
		},
		{
			name: "Namespace selector MCPBackend backend",
			backend: &taegis.TaegisBackend{
				Name:      "namespace-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Namespace: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"environment": "production",
										},
									},
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"type": "mcp",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: append(
				append(createMockMultipleNamespaceServices(), createMockNamespaceCollectionWithLabels()...),
				mcpServiceGrant("prod-ns"),
			),
		},
		{
			name: "Namespace selector MCPBackend backend - no ReferenceGrant",
			backend: &taegis.TaegisBackend{
				Name:      "namespace-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Namespace: &metav1.LabelSelector{},
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"type": "mcp",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: append(createMockMultipleNamespaceServices(), createMockNamespaceCollectionWithLabels()...),
		},
		{
			name: "Service selector MCPBackend backend - taegis.dev appProtocol",
			backend: &taegis.TaegisBackend{
				Name:      "service-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"app": "mcp-server",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockMCPServiceWithProtocol("test-ns", "mcp-service", "app=mcp-server", "taegis.dev/mcp")},
		},
		{
			name: "Service selector MCPBackend backend - legacy annotation path",
			backend: &taegis.TaegisBackend{
				Name:      "service-mcp-backend-legacy",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"app": "mcp-server-legacy",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockMCPServiceWithLegacyAnnotation("test-ns", "mcp-service-legacy", "app=mcp-server-legacy", "/legacy/mcp/path")},
		},
		{
			name: "Service selector MCPBackend backend - new annotation takes precedence",
			backend: &taegis.TaegisBackend{
				Name:      "service-mcp-backend-precedence",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"app": "mcp-server-both",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockMCPServiceWithBothAnnotations("test-ns", "mcp-service-both", "app=mcp-server-both", "/new/path", "/legacy/path")},
		},
		{
			name: "Service selector MCPBackend backend - target name annotation",
			backend: &taegis.TaegisBackend{
				Name:      "service-mcp-backend-target-name",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"app": "mcp-server-target-name",
										},
									},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockMCPServiceWithTargetNameAnnotation("test-ns", "mcp-service-target-name", "custom-mcp-target")},
		},
		{
			name: "Service selector MCPBackend backend - invalid target name annotation",
			backend: &taegis.TaegisBackend{
				Name:      "service-mcp-backend-invalid-target-name",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchLabels: map[string]string{
											"app": "mcp-server-target-name",
										},
									},
								},
							},
						},
					},
				},
			},
			expectError:   true,
			errorContains: `invalid Service test-ns/mcp-service-invalid-target-name annotation taegis.dev/mcp-target-name value "invalid_target"`,
			inputs:        []any{createMockMCPServiceWithTargetNameAnnotation("test-ns", "mcp-service-invalid-target-name", "invalid_target")},
		},
		{
			name: "Service selector MCPBackend backend - target name conflicts",
			backend: &taegis.TaegisBackend{
				Name:      "conflict-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Name:   "trusted",
								Static: &taegis.McpTarget{Host: shortStringPtr("trusted.example.com"), Port: 8080},
							},
							{
								Selector: &taegis.McpSelector{
									Namespace: &metav1.LabelSelector{MatchLabels: map[string]string{"mcp": "shared"}},
									Service:   &metav1.LabelSelector{MatchLabels: map[string]string{"app": "mcp-server"}},
								},
							},
						},
					},
				},
			},
			expectError:   true,
			errorContains: `MCP target "trusted" from Service other-ns/renamed conflicts with static target; ignored`,
			partial:       true,
			inputs: func() []any {
				renamed := createMockMCPService("other-ns", "renamed", "app=mcp-server")
				renamed.Annotations = map[string]string{apiannotations.MCPServiceTargetName: "trusted"}
				older := createMockMCPService("other-ns", "dup", "app=mcp-server")
				older.CreationTimestamp = metav1.Unix(1, 0)
				local := createMockMCPService("test-ns", "dup", "app=mcp-server")
				local.CreationTimestamp = metav1.Unix(2, 0)
				return []any{
					&corev1.Namespace{Name: "test-ns", Labels: map[string]string{"mcp": "shared"}},
					&corev1.Namespace{Name: "other-ns", Labels: map[string]string{"mcp": "shared"}},
					renamed, older, local, mcpServiceGrant("other-ns"),
				}
			}(),
		},
		{
			name: "Service backendRef MCPBackend backend - same namespace",
			backend: &taegis.TaegisBackend{
				Name:      "service-ref-mcp-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Name: "service-ref-target",
								Static: &taegis.McpTarget{
									BackendRef: &corev1.LocalObjectReference{
										Name: "mcp-service",
									},
									Port: 8080,
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockMCPService("test-ns", "mcp-service", "app=mcp-server")},
		},
		{
			name: "Error case - invalid service selector",
			backend: &taegis.TaegisBackend{
				Name:      "invalid-selector-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					MCP: &taegis.MCPBackend{
						Targets: []taegis.McpTargetSelector{
							{
								Selector: &taegis.McpSelector{
									Service: &metav1.LabelSelector{
										MatchExpressions: []metav1.LabelSelectorRequirement{
											{
												Key:      "invalid",
												Operator: "InvalidOperator",
												Values:   []string{"value"},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testutils.BuildMockPolicyContext(t, tt.inputs)
			result, err := taegisbackend.BuildAgwBackend(ctx, tt.backend)
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorContains != "" && !strings.Contains(err.Error(), tt.errorContains) {
					t.Fatalf("expected error to contain %q, got %v", tt.errorContains, err)
				}
				if !tt.partial {
					return
				}
			} else {
				assert.NoError(t, err)
			}

			b, err := yaml.Marshal(slices.Map(result, func(e *api.Backend) jsonMarshalProto {
				return jsonMarshalProto{e}
			}))
			assert.NoError(t, err)
			testutils.CompareGolden(t, b, fmt.Sprintf("testdata/%v.yaml", tt.name))
		})
	}
}

func TestBuildAIBackend(t *testing.T) {
	tests := []struct {
		name    string
		backend *taegis.TaegisBackend
		inputs  []any
	}{
		{
			name: "Valid OpenAI backend with inline auth",
			backend: &taegis.TaegisBackend{
				Name:      "openai-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Policies: &taegis.BackendFull{
						Auth: &taegis.BackendAuth{InlineKey: new("sk-test-token")},
					},
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							OpenAI: &taegis.OpenAIConfig{
								Model: new("gpt-4"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid OpenAI backend with inline moderation",
			backend: &taegis.TaegisBackend{
				Name:      "openai-moderation-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							OpenAI: &taegis.OpenAIConfig{
								Model: new("gpt-5"),
								Moderation: &taegis.OpenAIInlineModeration{
									Policy: &taegis.OpenAIInlineModerationPolicy{
										Input: &taegis.OpenAIInlineModerationConfig{
											Mode: taegis.OpenAIInlineModerationModeBlock,
										},
										Output: &taegis.OpenAIInlineModerationConfig{
											Mode: taegis.OpenAIInlineModerationModeScore,
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Azure OpenAI backend",
			backend: &taegis.TaegisBackend{
				Name:      "azure-openai-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							AzureOpenAI: &taegis.AzureOpenAIConfig{
								Endpoint:       "endpoint-123.openai.azure.com",
								DeploymentName: new("my-deployment"),
								ApiVersion:     new("2024-02-15-preview"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Azure Foundry backend",
			backend: &taegis.TaegisBackend{
				Name:      "azure-foundry-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Azure: &taegis.AzureConfig{
								ResourceName: "my-foundry-resource",
								ResourceType: taegis.AzureResourceTypeFoundry,
								ApiVersion:   new("2024-12-01-preview"),
								ProjectName:  new("my-project"),
								Model:        new("gpt-4o-mini"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Anthropic backend with model",
			backend: &taegis.TaegisBackend{
				Name:      "anthropic-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Anthropic: &taegis.AnthropicConfig{
								Model: new("claude-3-sonnet"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Gemini backend",
			backend: &taegis.TaegisBackend{
				Name:      "gemini-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Gemini: &taegis.GeminiConfig{
								Model: new("gemini-pro"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid VertexAI backend",
			backend: &taegis.TaegisBackend{
				Name:      "vertex-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							VertexAI: &taegis.VertexAIConfig{
								Model: new("gemini-pro"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid custom backend with host target",
			backend: &taegis.TaegisBackend{
				Name:      "custom-host-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Custom: &taegis.CustomProvider{
								ProviderOverride: new("team-a"),
								Formats: []taegis.ProviderFormatConfig{
									{Type: taegis.ProviderFormatCompletions},
									{Type: taegis.ProviderFormatResponses, Path: "/v1/responses"},
								},
							},
							Host: "llm.example.com",
							Port: 443,
						},
					},
				},
			},
		},
		{
			name: "Valid custom backend with Service backendRef",
			backend: &taegis.TaegisBackend{
				Name:      "custom-service-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Custom: &taegis.CustomProvider{
								BackendRef: &taegis.LocalBackendObjectReference{
									Name: "llm-service",
									Port: new(int32(8080)),
								},
								Formats: []taegis.ProviderFormatConfig{
									{Type: taegis.ProviderFormatCompletions},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockService("test-ns", "llm-service", 8080)},
		},
		{
			name: "Valid custom backend with InferencePool backendRef",
			backend: &taegis.TaegisBackend{
				Name:      "custom-inferencepool-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Custom: &taegis.CustomProvider{
								BackendRef: &taegis.LocalBackendObjectReference{
									Group: new(wellknown.InferencePoolGVK.Group),
									Kind:  new(wellknown.InferencePoolGVK.Kind),
									Name:  "llm-pool",
								},
								Formats: []taegis.ProviderFormatConfig{
									{Type: taegis.ProviderFormatMessages, Path: "/api/messages"},
								},
							},
						},
					},
				},
			},
			inputs: []any{createMockInferencePool("test-ns", "llm-pool", 8000)},
		},
		{
			name: "Valid Bedrock backend with custom region and guardrail",
			backend: &taegis.TaegisBackend{
				Name:      "bedrock-backend-custom",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					// TODO: Add AWS auth
					//Policies: &v1alpha1.BackendFull{
					//	BackendSimple: v1alpha1.BackendSimple{
					//		Auth: &v1alpha1.BackendAuth{},
					//	},
					//},
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Bedrock: &taegis.BedrockConfig{
								Region: "eu-west-1",
								Guardrail: &taegis.AWSGuardrailConfig{
									GuardrailIdentifier: "test-guardrail",
									GuardrailVersion:    "1.0",
								},
								Model: new("anthropic.claude-3-haiku-20240307-v1:0"),
							},
						},
					},
				},
			},
			inputs: []any{
				createMockSecret("test-ns", "aws-secret-custom", map[string]string{
					"accessKey":    "AKIACUSTOM",
					"secretKey":    "secretcustom",
					"sessionToken": "token123",
				}),
			},
		},
		{
			name: "Valid Bedrock backend with MantleOnly endpoint preference",
			backend: &taegis.TaegisBackend{
				Name:      "bedrock-mantle-only",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Bedrock: &taegis.BedrockConfig{
								Model:              new("anthropic.claude-3-5-sonnet-20241022-v2:0"),
								Region:             "us-east-1",
								EndpointPreference: taegis.BedrockEndpointPreferenceMantleOnly,
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Bedrock backend with MantlePreferred endpoint preference",
			backend: &taegis.TaegisBackend{
				Name:      "bedrock-mantle-preferred",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Bedrock: &taegis.BedrockConfig{
								Model:              new("anthropic.claude-3-5-sonnet-20241022-v2:0"),
								Region:             "us-east-1",
								EndpointPreference: taegis.BedrockEndpointPreferenceMantlePreferred,
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Bedrock backend with RuntimeOnly endpoint preference",
			backend: &taegis.TaegisBackend{
				Name:      "bedrock-runtime-only",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Bedrock: &taegis.BedrockConfig{
								Model:              new("anthropic.claude-3-5-sonnet-20241022-v2:0"),
								Region:             "us-east-1",
								EndpointPreference: taegis.BedrockEndpointPreferenceRuntimeOnly,
							},
						},
					},
				},
			},
		},
		{
			name: "Valid Bedrock backend with default endpoint preference",
			backend: &taegis.TaegisBackend{
				Name:      "bedrock-default",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Bedrock: &taegis.BedrockConfig{
								Model: new("anthropic.claude-3-5-sonnet-20241022-v2:0"),
							},
						},
					},
				},
			},
		},
		{
			name: "OpenAI backend with secret reference auth",
			backend: &taegis.TaegisBackend{
				Name:      "openai-secret-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Policies: &taegis.BackendFull{
						Auth: &taegis.BackendAuth{SecretRef: &taegis.LocalSecretKeyRef{
							Name: "openai-secret",
						}},
					},
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							OpenAI: &taegis.OpenAIConfig{
								Model: new("gpt-3.5-turbo"),
							},
						},
					},
				},
			},
			inputs: []any{
				createMockSecret("test-ns", "openai-secret", map[string]string{
					"Authorization": "Bearer sk-secret-token",
				}),
			},
		},
		{
			name: "MultiPool backend - translates all providers for failover",
			backend: &taegis.TaegisBackend{
				Name:      "multipool-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						PriorityGroups: []taegis.PriorityGroup{
							{
								Providers: []taegis.NamedLLMProvider{
									{
										Name: "openai",
										Policies: &taegis.BackendWithAI{
											Auth: &taegis.BackendAuth{InlineKey: new("first-token")},
											Authorization: &taegis.Authorization{
												Policy: taegis.AuthorizationPolicy{
													MatchExpressions: []taegis.CELExpression{`request.headers["x-tenant"] == "acme"`},
												},
											},
										},
										OpenAI: &taegis.OpenAIConfig{
											Model: new("gpt-4"),
										},
									},
									{
										Name: "anthropic",
										Policies: &taegis.BackendWithAI{
											Auth: &taegis.BackendAuth{InlineKey: new("second-token")},
										},
										Anthropic: &taegis.AnthropicConfig{
											Model: new("claude-3"),
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "MultiPool backend with multiple priority levels - creates separate provider groups",
			backend: &taegis.TaegisBackend{
				Name:      "multipool-priority-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					AI: &taegis.AIBackend{
						PriorityGroups: []taegis.PriorityGroup{
							{
								Providers: []taegis.NamedLLMProvider{
									{
										Name: "openai",
										Policies: &taegis.BackendWithAI{
											Auth: &taegis.BackendAuth{InlineKey: new("openai-primary")},
										},
										OpenAI: &taegis.OpenAIConfig{
											Model: new("gpt-4"),
										},
									},
									{
										Name: "anthropic",
										Policies: &taegis.BackendWithAI{
											Auth: &taegis.BackendAuth{InlineKey: new("anthropic-primary")},
										},
										Anthropic: &taegis.AnthropicConfig{
											Model: new("claude-3-opus"),
										},
									},
								},
							},
							{
								Providers: []taegis.NamedLLMProvider{
									{
										Name: "gemini",
										Policies: &taegis.BackendWithAI{
											Auth: &taegis.BackendAuth{InlineKey: new("gemini-fallback")},
										},
										Gemini: &taegis.GeminiConfig{
											Model: new("gemini-pro"),
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "OpenAI backend with routes configuration",
			backend: &taegis.TaegisBackend{
				Name:      "openai-with-routes",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Policies: &taegis.BackendFull{
						AI: &taegis.BackendAI{
							Routes: map[string]taegis.RouteType{
								"/v1/chat/completions": taegis.RouteTypeCompletions,
								"/v1/messages":         taegis.RouteTypeMessages,
								"/v1/models":           taegis.RouteTypeModels,
								"*":                    taegis.RouteTypePassthrough,
							},
						},
					},
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							OpenAI: &taegis.OpenAIConfig{
								Model: new("gpt-4o-mini"),
							},
						},
					},
				},
			},
		},
		{
			name: "Valid AWS AgentCore backend",
			backend: &taegis.TaegisBackend{
				Name:      "aws-agentcore-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Aws: &taegis.AwsBackend{
						AgentCore: &taegis.AwsAgentCoreBackend{
							AgentRuntimeArn: "arn:aws:bedrock-agentcore:us-east-1:123456789012:runtime/abc123",
							Qualifier:       new("v1"),
						},
					},
				},
			},
		},
		{
			name: "Bedrock backend with new route types (responses and anthropic_token_count)",
			backend: &taegis.TaegisBackend{
				Name:      "bedrock-with-new-routes",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Policies: &taegis.BackendFull{
						AI: &taegis.BackendAI{
							Routes: map[string]taegis.RouteType{
								"/v1/chat/completions":      taegis.RouteTypeCompletions,
								"/v1/messages":              taegis.RouteTypeMessages,
								"/v1/responses":             taegis.RouteTypeResponses,
								"/v1/messages/count_tokens": taegis.RouteTypeAnthropicTokenCount,
								"/v1/embeddings":            taegis.RouteTypeEmbeddings,
								"/v1/realtime":              taegis.RouteTypeRealtime,
								"/v1/models":                taegis.RouteTypeModels,
								"/v1/rerank":                taegis.RouteTypeRerank,
							},
						},
					},
					AI: &taegis.AIBackend{
						LLM: &taegis.LLMProvider{
							Bedrock: &taegis.BedrockConfig{
								Region: "us-east-1",
							},
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testutils.BuildMockPolicyContext(t, tt.inputs)
			result, err := taegisbackend.BuildAgwBackend(ctx, tt.backend)
			assert.NoError(t, err)

			b, err := protomarshal.ToYAML(result[0])
			assert.NoError(t, err)
			testutils.CompareGolden(t, []byte(b), fmt.Sprintf("testdata/%v.yaml", tt.name))
		})
	}
}

func TestBuildAgwBackendReferencesIncludesCustomProviderBackendRefs(t *testing.T) {
	backend := &taegis.TaegisBackend{
		Name:      "custom-backend",
		Namespace: "test-ns",
		Spec: taegis.TaegisBackendSpec{
			AI: &taegis.AIBackend{
				LLM: &taegis.LLMProvider{
					Custom: &taegis.CustomProvider{
						BackendRef: &taegis.LocalBackendObjectReference{
							Name: "llm-service",
							Port: new(int32(8080)),
						},
						Formats: []taegis.ProviderFormatConfig{
							{Type: taegis.ProviderFormatCompletions},
						},
					},
				},
				PriorityGroups: []taegis.PriorityGroup{
					{
						Providers: []taegis.NamedLLMProvider{
							{
								Name: "pool-provider",
								Custom: &taegis.CustomProvider{
									BackendRef: &taegis.LocalBackendObjectReference{
										Group: new(wellknown.InferencePoolGVK.Group),
										Kind:  new(wellknown.InferencePoolGVK.Kind),
										Name:  "llm-pool",
									},
									Formats: []taegis.ProviderFormatConfig{
										{Type: taegis.ProviderFormatMessages},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	var got []string
	for _, ref := range taegisbackend.BuildAgwBackendReferences(plugins.PolicyCtx{}, backend) {
		got = append(got, ref.ResourceName())
	}
	slices.Sort(got)

	assert.Equal(t, got, []string{
		"TaegisBackend/test-ns/custom-backend/TaegisBackend/test-ns/custom-backend/InferencePool/test-ns/llm-pool",
		"TaegisBackend/test-ns/custom-backend/TaegisBackend/test-ns/custom-backend/Service/test-ns/llm-service",
	})
}

func shortStringPtr(s string) *taegis.ShortString {
	v := s
	return &v
}

// Helper function to create a mock SecretIndex for testing
func createMockSecret(namespace, name string, data map[string]string) *corev1.Secret {
	// Create mock secret data
	secretData := make(map[string][]byte)
	for k, v := range data {
		secretData[k] = []byte(v)
	}

	// Create a mock Secret object for KRT
	mockSecret := &corev1.Secret{
		Name:      name,
		Namespace: namespace,
		Data:      secretData,
	}

	return mockSecret
}

func createMockService(namespace, serviceName string, port int32) *corev1.Service {
	return &corev1.Service{
		Name:      serviceName,
		Namespace: namespace,
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name: "llm",
					Port: port,
				},
			},
		},
	}
}

func createMockInferencePool(namespace, poolName string, port int32) *inf.InferencePool {
	return &inf.InferencePool{
		Name:      poolName,
		Namespace: namespace,
		Spec: inf.InferencePoolSpec{
			Selector: inf.LabelSelector{
				MatchLabels: map[inf.LabelKey]inf.LabelValue{"app": "llm"},
			},
			TargetPorts: []inf.Port{
				{Number: inf.PortNumber(port)},
			},
			EndpointPickerRef: &inf.EndpointPickerRef{
				Name: "epp",
				Port: &inf.Port{Number: 9002},
			},
		},
	}
}

func TestBuildStaticIr(t *testing.T) {
	tests := []struct {
		name        string
		backend     *taegis.TaegisBackend
		expectError bool
		inputs      []any
		validate    func(backend *api.Backend) bool
	}{
		{
			name: "Valid single host backend",
			backend: &taegis.TaegisBackend{
				Name:      "test-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Static: &taegis.StaticBackend{
						Host: "api.example.com", Port: 443,
					},
				},
			},
			validate: func(backend *api.Backend) bool {
				return backend != nil &&
					backend.Key == "test-ns/test-backend" &&
					backend.GetStatic().Host == "api.example.com" &&
					backend.GetStatic().Port == 443
			},
		},
		{
			name: "Valid unix socket backend",
			backend: &taegis.TaegisBackend{
				Name:      "uds-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					Static: &taegis.StaticBackend{
						UnixPath: new("/shared/agent/agent.sock"),
					},
				},
			},
			validate: func(backend *api.Backend) bool {
				return backend != nil &&
					backend.Key == "test-ns/uds-backend" &&
					backend.GetStatic().UnixPath == "/shared/agent/agent.sock"
			},
		},
		{
			name: "Valid A2A host backend",
			backend: &taegis.TaegisBackend{
				Name:      "a2a-backend",
				Namespace: "test-ns",
				Spec: taegis.TaegisBackendSpec{
					A2A: &taegis.A2ABackend{
						Host: "a2a.example.com", Port: 9090,
					},
				},
			},
			validate: func(backend *api.Backend) bool {
				return backend != nil &&
					backend.Key == "test-ns/a2a-backend" &&
					backend.GetStatic().Host == "a2a.example.com" &&
					backend.GetStatic().Port == 9090 &&
					len(backend.InlinePolicies) == 1 &&
					backend.InlinePolicies[0].GetA2A() != nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testutils.BuildMockPolicyContext(t, tt.inputs)
			result, err := taegisbackend.BuildAgwBackend(ctx, tt.backend)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error = %v", err)
				return
			}

			if tt.validate != nil && !tt.validate(result[0]) {
				t.Errorf("validation failed")
			}
		})
	}
}

func TestGetSecretValue(t *testing.T) {
	tests := []struct {
		name         string
		secret       *corev1.Secret
		key          string
		expectedVal  string
		expectedBool bool
	}{
		{
			name: "Valid secret value",
			secret: &corev1.Secret{
				Namespace: "test-ns",
				Name:      "test-secret",
				Data: map[string][]byte{
					"key1": []byte("value1"),
				},
			},
			key:          "key1",
			expectedVal:  "value1",
			expectedBool: true,
		},
		{
			name: "Secret value with spaces",
			secret: &corev1.Secret{
				Namespace: "test-ns",
				Name:      "test-secret",
				Data: map[string][]byte{
					"key1": []byte("  value with spaces  "),
				},
			},
			key:          "key1",
			expectedVal:  "value with spaces",
			expectedBool: true,
		},
		{
			name: "Key not found",
			secret: &corev1.Secret{
				Namespace: "test-ns",
				Name:      "test-secret",
				Data: map[string][]byte{
					"other-key": []byte("value"),
				},
			},
			key:          "missing-key",
			expectedVal:  "",
			expectedBool: false,
		},
		{
			name: "Invalid UTF-8",
			secret: &corev1.Secret{
				Namespace: "test-ns",
				Name:      "test-secret",
				Data: map[string][]byte{
					"key1": {0xff, 0xfe, 0xfd},
				},
			},
			key:          "key1",
			expectedVal:  "",
			expectedBool: false,
		},
		{
			name: "Empty secret data",
			secret: &corev1.Secret{
				Namespace: "test-ns",
				Name:      "test-secret",
				Data:      map[string][]byte{},
			},
			key:          "key1",
			expectedVal:  "",
			expectedBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, found := kubeutils.GetSecretValue(tt.secret, tt.key)

			if found != tt.expectedBool {
				t.Errorf("found = %v, expected %v", found, tt.expectedBool)
			}

			if val != tt.expectedVal {
				t.Errorf("value = %v, expected %v", val, tt.expectedVal)
			}
		})
	}
}

func createMockMCPServiceWithTargetNameAnnotation(namespace, serviceName, targetName string) *corev1.Service {
	return &corev1.Service{
		Name:      serviceName,
		Namespace: namespace,
		Labels:    map[string]string{"app": "mcp-server-target-name"},
		Annotations: map[string]string{
			apiannotations.MCPServiceTargetName: targetName,
		},
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name:        "mcp",
					Port:        8080,
					AppProtocol: new("taegis.dev/mcp"),
				},
			},
		},
	}
}

// createMockMCPServiceWithProtocol creates a mock service with a configurable appProtocol
func createMockMCPServiceWithProtocol(namespace, serviceName, _ /* labels */, appProtocol string) *corev1.Service {
	return &corev1.Service{
		Name:      serviceName,
		Namespace: namespace,
		Labels:    map[string]string{"app": "mcp-server"},
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name:        "mcp",
					Port:        8080,
					AppProtocol: new(appProtocol),
				},
			},
		},
	}
}

// createMockMCPServiceWithLegacyAnnotation creates a mock service with the legacy t-aegis.terraseptsolutions.com/legacy-mcp-path annotation
func createMockMCPServiceWithLegacyAnnotation(namespace, serviceName, labels, legacyPath string) *corev1.Service {
	// Parse labels
	labelsMap := make(map[string]string)
	if labels != "" {
		// Simple parsing for "key=value" format
		for _, label := range []string{labels} {
			if len(label) > 0 {
				parts := []string{"app", "mcp-server-legacy"} // hardcoded for test
				if len(parts) == 2 {
					labelsMap[parts[0]] = parts[1]
				}
			}
		}
	}

	return &corev1.Service{
		Name:      serviceName,
		Namespace: namespace,
		Labels:    labelsMap,
		Annotations: map[string]string{
			"t-aegis.terraseptsolutions.com/legacy-mcp-path": legacyPath,
		},
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name:        "mcp",
					Port:        8080,
					AppProtocol: new("taegis.dev/mcp"),
				},
			},
		},
	}
}

// createMockMCPServiceWithBothAnnotations creates a mock service with both new and legacy annotations to test precedence
func createMockMCPServiceWithBothAnnotations(namespace, serviceName, labels, newPath, legacyPath string) *corev1.Service {
	// Parse labels
	labelsMap := make(map[string]string)
	if labels != "" {
		// Simple parsing for "key=value" format
		for _, label := range []string{labels} {
			if len(label) > 0 {
				parts := []string{"app", "mcp-server-both"} // hardcoded for test
				if len(parts) == 2 {
					labelsMap[parts[0]] = parts[1]
				}
			}
		}
	}

	return &corev1.Service{
		Name:      serviceName,
		Namespace: namespace,
		Labels:    labelsMap,
		Annotations: map[string]string{
			"taegis.dev/mcp-path": newPath,
			"t-aegis.terraseptsolutions.com/legacy-mcp-path":     legacyPath,
		},
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name:        "mcp",
					Port:        8080,
					AppProtocol: new("taegis.dev/mcp"),
				},
			},
		},
	}
}

// createMockMCPService creates a mock service collection with a specific MCPBackend service
func createMockMCPService(namespace, serviceName, labels string) *corev1.Service { //nolint:unparam
	// Parse labels
	labelsMap := make(map[string]string)
	if labels != "" {
		// Simple parsing for "key=value" format
		for _, label := range []string{labels} {
			if len(label) > 0 {
				parts := []string{"app", "mcp-server"} // hardcoded for test
				if len(parts) == 2 {
					labelsMap[parts[0]] = parts[1]
				}
			}
		}
	}

	mockService := &corev1.Service{
		Name:      serviceName,
		Namespace: namespace,
		Labels:    labelsMap,
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name:        "mcp",
					Port:        8080,
					AppProtocol: new("taegis.dev/mcp"),
				},
			},
		},
	}
	return mockService
}

// createMockMultipleNamespaceServices creates a mock service collection with services in multiple namespaces
func createMockMultipleNamespaceServices() []any {
	services := []any{
		&corev1.Service{
			Name:      "test",
			Namespace: "test-ns",
			Labels: map[string]string{
				"type": "mcp",
			},
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Name:        "mcp",
						Port:        8080,
						AppProtocol: new("taegis.dev/mcp"),
					},
				},
			},
		},
		&corev1.Service{
			Name:      "prod",
			Namespace: "prod-ns",
			Labels: map[string]string{
				"type": "mcp",
			},
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Name:        "mcp",
						Port:        8080,
						AppProtocol: new("taegis.dev/mcp"),
					},
				},
			},
		},
		&corev1.Service{
			Name:      "dev",
			Namespace: "dev-ns",
			Labels: map[string]string{
				"type": "mcp",
			},
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Name:        "mcp",
						Port:        8080,
						AppProtocol: new("taegis.dev/mcp"),
					},
				},
			},
		},
	}
	return services
}

// createMockNamespaceCollectionWithLabels creates a mock namespace collection with labeled namespaces
func createMockNamespaceCollectionWithLabels() []any {
	namespaces := []any{
		&corev1.Namespace{
			Name: "test-ns",
			Labels: map[string]string{
				"environment": "test",
			},
		},
		&corev1.Namespace{
			Name: "prod-ns",
			Labels: map[string]string{
				"environment": "production",
			},
		},
		&corev1.Namespace{
			Name: "dev-ns",
			Labels: map[string]string{
				"environment": "development",
			},
		},
	}
	return namespaces
}

// jsonMarshalProto wraps a proto.Message so it can be marshaled with the standard encoding/json library
type jsonMarshalProto struct {
	proto.Message
}

func (p jsonMarshalProto) MarshalJSON() ([]byte, error) {
	return protomarshal.Marshal(p.Message)
}

func mcpServiceGrant(namespace string) *gwv1b1.ReferenceGrant {
	return &gwv1b1.ReferenceGrant{
		Name: "allow-mcp", Namespace: namespace,
		Spec: gwv1b1.ReferenceGrantSpec{
			From: []gwv1b1.ReferenceGrantFrom{{
				Group:     gwv1b1.Group(wellknown.TaegisBackendGVK.Group),
				Kind:      gwv1b1.Kind(wellknown.TaegisBackendGVK.Kind),
				Namespace: "test-ns",
			}},
			To: []gwv1b1.ReferenceGrantTo{{Kind: "Service"}},
		},
	}
}
