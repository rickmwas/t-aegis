package deployer

import (
	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/test"
	"istio.io/istio/pkg/test/util/assert"

	apisettings "github.com/rickmwas/t-aegis/controller/api/settings"
	"github.com/rickmwas/t-aegis/controller/pkg/agentgateway/plugins"
	"github.com/rickmwas/t-aegis/controller/pkg/apiclient/fake"
	"github.com/rickmwas/t-aegis/controller/pkg/common"
	"github.com/rickmwas/t-aegis/controller/pkg/pluginsdk/krtutil"
	"github.com/rickmwas/t-aegis/controller/pkg/wellknown"
)

func NewAgwCols(t test.Failer, initObjs ...common.KubeObject) *plugins.AgwCollections {
	return NewAgwColsWithSettings(t, apisettings.Settings{}, initObjs...)
}

// NewAgwColsWithSettings builds collections with explicit control-plane settings. Use this when a
// test needs install-time settings baked in at construction (e.g. IstioRevision/IstioNamespace,
// which the MeshConfig singleton captures when it's built and can't be changed afterward).
func NewAgwColsWithSettings(t test.Failer, settings apisettings.Settings, initObjs ...common.KubeObject) *plugins.AgwCollections {
	ctx := test.NewContext(t)
	krtopts := krtutil.NewKrtOptions(ctx.Done(), nil)
	clt := fake.NewClient(t, initObjs...)
	c, err := plugins.NewAgwCollections(
		krtopts,
		clt,
		wellknown.DefaultAgwControllerName,
		settings,
		"agentgateway-system",
	)
	assert.NoError(t, err)
	clt.RunAndWait(test.NewStop(t))
	kube.WaitForCacheSync("test", test.NewStop(t), c.HasSynced)
	return c
}
