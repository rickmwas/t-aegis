package trace

import (
	"github.com/rickmwas/t-aegis/controller/pkg/cli/flag"
	proxytrace "github.com/rickmwas/t-aegis/controller/pkg/cli/proxy/trace"
)

func Command() flag.Command {
	cmd := proxytrace.Command()
	cmd.Deprecated = `use "agctl proxy trace" instead`
	cmd.Hidden = true
	return cmd
}
