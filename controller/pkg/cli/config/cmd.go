package config

import (
	"github.com/rickmwas/t-aegis/controller/pkg/cli/flag"
	proxyconfig "github.com/rickmwas/t-aegis/controller/pkg/cli/proxy/config"
)

func Command() flag.Command {
	cmd := proxyconfig.Command()
	cmd.Deprecated = `use "agctl proxy config" instead`
	cmd.Hidden = true
	return cmd
}
