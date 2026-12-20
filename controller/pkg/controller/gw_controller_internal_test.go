package controller

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"istio.io/istio/pkg/config/schema/gvr"
	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/kclient"
	"istio.io/istio/pkg/kube/krt"
	"istio.io/istio/pkg/test"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	k8sfake "k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
	"k8s.io/client-go/tools/cache"
	gwv1 "sigs.k8s.io/gateway-api/apis/v1"

	"github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"
	agwplugins "github.com/rickmwas/t-aegis/controller/pkg/agentgateway/plugins"
	"github.com/rickmwas/t-aegis/controller/pkg/apiclient/fake"
	"github.com/rickmwas/t-aegis/controller/pkg/common"
	"github.com/rickmwas/t-aegis/controller/pkg/deployer"
	"github.com/rickmwas/t-aegis/controller/pkg/pluginsdk/collections"
	"github.com/rickmwas/t-aegis/controller/pkg/reports"
	"github.com/rickmwas/t-aegis/controller/pkg/schemes"
	"github.com/rickmwas/t-aegis/controller/pkg/wellknown"
)

func TestGatewayReconciler_InvalidWorkloadOverlaySetsInvalidParameters(t *testing.T) {
	const namespace = "default"
	paramsNamespace := gwv1.Namespace(namespace)
	overlay := &taegis.KubernetesResourceOverlay{
		Spec: &apiextensionsv1.JSON{Raw: []byte(`{"replicas": 2}`)},
	}
	gw := &gwv1.Gateway{
		Name:       "gw",
		Namespace:  namespace,
		Generation: 7,
		Spec: gwv1.GatewaySpec{
			GatewayClassName: gwv1.ObjectName(wellknown.DefaultAgwClassName),
			Infrastructure: &gwv1.GatewayInfrastructure{
				ParametersRef: &gwv1.LocalParametersReference{
					Group: taegis.GroupName,
					Kind:  gwv1.Kind(wellknown.TaegisParametersGVK.Kind),
					Name:  "gateway-params",
				},
			},
		},
	}
	gwc := &gwv1.GatewayClass{
		Name: wellknown.DefaultAgwClassName,
		Spec: gwv1.GatewayClassSpec{
			ControllerName: gwv1.GatewayController(wellknown.DefaultAgwControllerName),
			ParametersRef: &gwv1.ParametersReference{
				Group:     taegis.GroupName,
				Kind:      gwv1.Kind(wellknown.TaegisParametersGVK.Kind),
				Name:      "class-params",
				Namespace: &paramsNamespace,
			},
		},
	}
	classParams := &taegis.TaegisParameters{
		Name: "class-params", Namespace: namespace,
		Spec: taegis.TaegisParametersSpec{
			TaegisParametersOverlays: taegis.TaegisParametersOverlays{
				Deployment: overlay,
			},
		},
	}
	gatewayParams := &taegis.TaegisParameters{
		Name: "gateway-params", Namespace: namespace,
		Spec: taegis.TaegisParametersSpec{
			TaegisParametersConfigs: taegis.TaegisParametersConfigs{
				Workload: &taegis.TaegisParametersWorkload{
					Kind: taegis.TaegisParametersWorkloadDaemonSet,
				},
			},
		},
	}
	fakeClient := fake.NewClient(t, gw, gwc, classParams, gatewayParams)
	gwParams := deployer.NewGatewayParameters(fakeClient, &deployer.Inputs{})
	d, err := deployer.NewGatewayDeployer(
		wellknown.DefaultAgwControllerName,
		wellknown.DefaultAgwClassName,
		schemes.DefaultScheme(),
		fakeClient,
		gwParams,
	)
	require.NoError(t, err)
	filter := kclient.Filter{ObjectFilter: fakeClient.ObjectFilter()}
	reconciler := &gatewayReconciler{
		deployer:          d,
		gwParams:          gwParams,
		agwControllerName: wellknown.DefaultAgwControllerName,
		gwClient:          kclient.NewFilteredDelayed[*gwv1.Gateway](fakeClient, gvr.KubernetesGateway, filter),
		gwClassClient:     kclient.NewFilteredDelayed[*gwv1.GatewayClass](fakeClient, gvr.GatewayClass, filter),
	}
	stop := test.NewStop(t)
	fakeClient.RunAndWait(stop)
	hasSynced := []cache.InformerSynced{
		reconciler.gwClient.HasSynced,
		reconciler.gwClassClient.HasSynced,
	}
	for _, handler := range gwParams.GetCacheSyncHandlers() {
		hasSynced = append(hasSynced, handler)
	}
	kube.WaitForCacheSync("test-gateway-reconciler", stop, hasSynced...)

	err = reconciler.Reconcile(types.NamespacedName{Name: gw.Name, Namespace: gw.Namespace})
	require.Error(t, err)
	var accepted *metav1.Condition
	assert.EventuallyWithT(t, func(c *assert.CollectT) {
		updated := reconciler.gwClient.Get(gw.Name, gw.Namespace)
		require.NotNil(c, updated)
		accepted = meta.FindStatusCondition(updated.Status.Conditions, string(gwv1.GatewayConditionAccepted))
		assert.NotNil(c, accepted)
	}, time.Second, 10*time.Millisecond)
	require.NotNil(t, accepted)
	assert.Equal(t, metav1.ConditionFalse, accepted.Status)
	assert.Equal(t, string(gwv1.GatewayReasonInvalidParameters), accepted.Reason)
	assert.Equal(t, gw.Generation, accepted.ObservedGeneration)
	assert.Contains(t, accepted.Message, "deployment")
	assert.Contains(t, accepted.Message, "DaemonSet")
}

func TestGatewayReconciler_SessionKeySecretFailureSetsDeploymentFailed(t *testing.T) {
	testGatewayDeploymentFailure(t, nil, deployer.ErrManagedKey, "api server unavailable")
}

type unavailableResourcePostProcessor struct {
	deployer.HelmValuesGenerator
	err error
}

func (p unavailableResourcePostProcessor) PostProcessObjects(context.Context, common.KubeObject, []common.KubeObject) ([]common.KubeObject, error) {
	return nil, p.err
}

func TestGatewayReconciler_PostProcessorResourceUnavailableSetsDeploymentFailed(t *testing.T) {
	err := fmt.Errorf("%w: waiting for ConfigMap settings", deployer.ErrResourceUnavailable)
	testGatewayDeploymentFailure(t, err, deployer.ErrResourceUnavailable, "waiting for ConfigMap settings")
}

func testGatewayDeploymentFailure(t *testing.T, postProcessErr, wantErr error, wantMessage string) {
	t.Helper()
	gw := &gwv1.Gateway{
		Name:       "gw",
		Namespace:  "default",
		Generation: 3,
		Spec: gwv1.GatewaySpec{
			GatewayClassName: gwv1.ObjectName(wellknown.DefaultAgwClassName),
			Listeners: []gwv1.Listener{{
				Name:     "http",
				Port:     8080,
				Protocol: gwv1.HTTPProtocolType,
			}},
		},
	}
	gwc := &gwv1.GatewayClass{
		Name: wellknown.DefaultAgwClassName,
		Spec: gwv1.GatewayClassSpec{
			ControllerName: gwv1.GatewayController(wellknown.DefaultAgwControllerName),
		},
	}
	fakeClient := fake.NewClient(t, gw, gwc)
	fakeClient.Kube().(*k8sfake.Clientset).PrependReactor("create", "secrets",
		func(k8stesting.Action) (bool, runtime.Object, error) {
			return true, nil, errors.New("api server unavailable")
		})
	inputs := &deployer.Inputs{
		ImageDefaults: &taegis.Image{
			Registry:   new("cr.taegis.dev"),
			Repository: new("agentgateway"),
			Tag:        new("latest"),
		},
		ControlPlane: deployer.ControlPlaneInfo{
			XdsHost:          "agentgateway",
			AgwXdsPort:       15000,
			XdsTLSSecretName: "xds-tls",
			ControlPlaneNs:   "agentgateway-system",
		},
		NoListenersDummyPort:       15021,
		AgentgatewayClassName:      wellknown.DefaultAgwClassName,
		AgentgatewayControllerName: wellknown.DefaultAgwControllerName,
		AgwCollections: &agwplugins.AgwCollections{
			ControllerName:      wellknown.DefaultAgwControllerName,
			GatewaysForDeployer: krt.NewStaticCollection[collections.GatewayForDeployer](nil, nil),
		},
	}
	gwParams := deployer.NewGatewayParameters(fakeClient, inputs)
	if postProcessErr != nil {
		gwParams.WithHelmValuesGeneratorOverride(unavailableResourcePostProcessor{
			HelmValuesGenerator: deployer.NewGatewayParameters(fakeClient, inputs),
			err:                 postProcessErr,
		})
	}
	d, err := deployer.NewGatewayDeployer(
		wellknown.DefaultAgwControllerName,
		wellknown.DefaultAgwClassName,
		schemes.DefaultScheme(),
		fakeClient,
		gwParams,
	)
	require.NoError(t, err)
	filter := kclient.Filter{ObjectFilter: fakeClient.ObjectFilter()}
	reconciler := &gatewayReconciler{
		deployer:          d,
		gwParams:          gwParams,
		agwControllerName: wellknown.DefaultAgwControllerName,
		gwClient:          kclient.NewFilteredDelayed[*gwv1.Gateway](fakeClient, gvr.KubernetesGateway, filter),
		gwClassClient:     kclient.NewFilteredDelayed[*gwv1.GatewayClass](fakeClient, gvr.GatewayClass, filter),
	}
	stop := test.NewStop(t)
	fakeClient.RunAndWait(stop)
	hasSynced := []cache.InformerSynced{
		reconciler.gwClient.HasSynced,
		reconciler.gwClassClient.HasSynced,
	}
	for _, handler := range gwParams.GetCacheSyncHandlers() {
		hasSynced = append(hasSynced, handler)
	}
	kube.WaitForCacheSync("test-gateway-reconciler", stop, hasSynced...)

	err = reconciler.Reconcile(types.NamespacedName{Name: gw.Name, Namespace: gw.Namespace})
	require.ErrorIs(t, err, wantErr)
	var programmed *metav1.Condition
	assert.EventuallyWithT(t, func(c *assert.CollectT) {
		updated := reconciler.gwClient.Get(gw.Name, gw.Namespace)
		require.NotNil(c, updated)
		programmed = meta.FindStatusCondition(updated.Status.Conditions, string(gwv1.GatewayConditionProgrammed))
		assert.NotNil(c, programmed)
	}, time.Second, 10*time.Millisecond)
	require.NotNil(t, programmed)
	assert.Equal(t, metav1.ConditionFalse, programmed.Status)
	assert.Equal(t, string(reports.GatewayReasonDeploymentFailed), programmed.Reason)
	assert.Equal(t, gw.Generation, programmed.ObservedGeneration)
	assert.Contains(t, programmed.Message, wantMessage)

	updated := reconciler.gwClient.Get(gw.Name, gw.Namespace)
	require.NotNil(t, updated)
	assert.Nil(t, meta.FindStatusCondition(updated.Status.Conditions, string(gwv1.GatewayConditionAccepted)))
}
