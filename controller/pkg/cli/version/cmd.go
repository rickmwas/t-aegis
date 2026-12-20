package version

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/rickmwas/t-aegis/controller/pkg/cli/flag"
	pkgversion "github.com/rickmwas/t-aegis/controller/pkg/version"
)

func Command() flag.Command {
	return flag.Command{
		Use:   "version",
		Short: "Print agctl version information",
		Long:  "Print information for agctl, such as the version and build date.",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), pkgversion.String())
			return nil
		},
	}
}
