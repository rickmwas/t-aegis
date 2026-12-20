package proxy

import (
	"github.com/spf13/cobra"

	"github.com/rickmwas/t-aegis/controller/pkg/cli/flag"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/proxy/config"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/proxy/log"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/proxy/profile"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/proxy/trace"
)

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proxy",
		Short: "Inspect and manage the agentgateway proxy",
		Long:  "Inspect and manage the agentgateway proxy admin API.",
	}

	cmd.AddCommand(flag.BuildCobra(config.Command))
	cmd.AddCommand(flag.BuildCobra(profile.Command))
	cmd.AddCommand(flag.BuildCobra(trace.Command))
	cmd.AddCommand(log.Command())

	return cmd
}
