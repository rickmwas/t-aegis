package wellknown

import (
	"fmt"

	"istio.io/istio/pkg/config"
	istiogvk "istio.io/istio/pkg/config/schema/gvk"
	"k8s.io/apimachinery/pkg/runtime/schema"

	agwv1alpha1 "github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
)

var (
	TaegisBackendGVK    = buildAgwGvk("TaegisBackend")
	TaegisModelGVK      = buildAgwGvk("TaegisModel")
	TaegisParametersGVK = buildAgwGvk("TaegisParameters")
	TaegisPolicyGVK     = buildAgwGvk("TaegisPolicy")
	TaegisBackendGVR    = TaegisBackendGVK.GroupVersion().WithResource("taegisbackends")
	TaegisModelGVR      = TaegisModelGVK.GroupVersion().WithResource("taegismodels")
	TaegisParametersGVR = TaegisParametersGVK.GroupVersion().WithResource("taegisparameters")
	TaegisPolicyGVR     = TaegisPolicyGVK.GroupVersion().WithResource("taegispolicies")
)

func buildAgwGvk(kind string) schema.GroupVersionKind {
	return schema.GroupVersionKind{
		Group:   agwv1alpha1.GroupName,
		Version: agwv1alpha1.GroupVersion.Version,
		Kind:    kind,
	}
}

// GVKToGVR maps a known agentgateway GVK to its corresponding GVR
func GVKToGVR(gvk schema.GroupVersionKind) (schema.GroupVersionResource, error) {
	// Try Istio lib to resolve common GVKs
	istioGVK := config.GroupVersionKind{
		Group:   gvk.Group,
		Version: gvk.Version,
		Kind:    gvk.Kind,
	}
	gvr, found := istiogvk.ToGVR(istioGVK)
	if found {
		return gvr, nil
	}

	// Try agentgateway types
	switch gvk {
	case DeploymentGVK:
		return DeploymentGVK.GroupVersion().WithResource("deployments"), nil
	case DaemonSetGVK:
		return DaemonSetGVK.GroupVersion().WithResource("daemonsets"), nil
	case TaegisParametersGVK:
		return TaegisParametersGVR, nil
	case TaegisPolicyGVK:
		return TaegisPolicyGVR, nil
	case TaegisBackendGVK:
		return TaegisBackendGVR, nil
	case TaegisModelGVK:
		return TaegisModelGVR, nil
	default:
		return schema.GroupVersionResource{}, fmt.Errorf("unknown GVK: %v", gvk)
	}
}
