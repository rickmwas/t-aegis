package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/rickmwas/t-aegis/controller/pkg/cli/bugreport"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/catalog"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/config"
	controllercmd "github.com/rickmwas/t-aegis/controller/pkg/cli/controller"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/costs"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/flag"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/migrate"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/profile"
	proxycmd "github.com/rickmwas/t-aegis/controller/pkg/cli/proxy"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/standalone"
	"github.com/rickmwas/t-aegis/controller/pkg/cli/trace"
	cliversion "github.com/rickmwas/t-aegis/controller/pkg/cli/version"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "taegisctl",
		Short: "taegisctl controls and inspects T-Aegis resources",
	}

	flag.AttachGlobalFlags(rootCmd)
	rootCmd.AddCommand(flag.BuildCobra(cliversion.Command))
	rootCmd.AddCommand(flag.BuildCobra(bugreport.Command))
	rootCmd.AddCommand(proxycmd.Command())
	rootCmd.AddCommand(controllercmd.Command())
	rootCmd.AddCommand(catalog.Command())
	rootCmd.AddCommand(costs.Command())
	rootCmd.AddCommand(migrate.Command())
	rootCmd.AddCommand(standalone.Command())
	rootCmd.AddCommand(flag.BuildCobra(config.Command))
	rootCmd.AddCommand(flag.BuildCobra(profile.Command))
	rootCmd.AddCommand(flag.BuildCobra(trace.Command))

	return rootCmd
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
