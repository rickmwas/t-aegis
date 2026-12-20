package plugins

import (
	"testing"

	"istio.io/istio/pkg/kube/krt"
	gwxv1a1 "sigs.k8s.io/gateway-api/apisx/v1alpha1"

	"github.com/rickmwas/t-aegis/api"
	apisettings "github.com/rickmwas/t-aegis/controller/api/settings"
	"github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
	"github.com/rickmwas/t-aegis/controller/pkg/wellknown"
)

func TestBackendKindsUseDistinctKeys(t *testing.T) {
	backend := &gwxv1a1.XBackend{
		Name: "shared", Namespace: "default",
		Spec: gwxv1a1.BackendSpec{
			Type: gwxv1a1.BackendTypeExternalHostname,
			Port: gwxv1a1.BackendPort{Number: 8443},
			ExternalHostname: &gwxv1a1.ExternalHostnameBackend{
				Hostname: "api.example.com",
			},
		},
	}
	backends := krt.NewStaticCollection(nil, []*gwxv1a1.XBackend{backend}, krt.WithName("plugins/TestResolveExternalHostnameXBackend"))
	agw := &AgwCollections{
		Settings:  apisettings.Settings{EnableXBackend: true},
		XBackends: backends,
		Backends: krt.NewStaticCollection(nil, []*taegis.TaegisBackend{{
			Name: "shared", Namespace: "default",
		}}, krt.WithName("plugins/TestBackendKindsUseDistinctKeys")),
	}

	xBackendRef, err := DefaultRouteBackend(
		krt.TestingDummyContext{},
		agw,
		"default",
		wellknown.XBackendGVK.GroupKind(),
		"shared",
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	resolvedXBackend, ok := xBackendRef.Kind.(*api.BackendReference_Backend)
	if !ok {
		t.Fatalf("XBackend reference kind = %T, want backend", xBackendRef.Kind)
	}
	if resolvedXBackend.Backend != "gateway.networking.x-k8s.io/XBackend/default/shared" {
		t.Fatalf("unexpected XBackend reference: %+v", xBackendRef)
	}

	agwBackendRef, err := DefaultRouteBackend(
		krt.TestingDummyContext{},
		agw,
		"default",
		wellknown.TaegisBackendGVK.GroupKind(),
		"shared",
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	resolvedAgwBackend, ok := agwBackendRef.Kind.(*api.BackendReference_Backend)
	if !ok {
		t.Fatalf("TaegisBackend reference kind = %T, want backend", agwBackendRef.Kind)
	}
	if resolvedAgwBackend.Backend != "default/shared" {
		t.Fatalf("unexpected TaegisBackend reference: %+v", agwBackendRef)
	}
	if resolvedXBackend.Backend == resolvedAgwBackend.Backend {
		t.Fatalf("backend references collide at %q", resolvedXBackend.Backend)
	}
}
