package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/spf13/cobra"

	"github.com/rickmwas/t-aegis/controller/pkg/setup"
	"github.com/rickmwas/t-aegis/controller/pkg/version"
)

func main() {
	var showVersion bool
	cmd := &cobra.Command{
		Use:          "t-aegis-controller",
		Short:        "Runs the T-Aegis Kubernetes controller",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if showVersion {
				fmt.Println(version.String())
				return nil
			}
			s, err := setup.New(setup.Options{})
			if err != nil {
				return fmt.Errorf("error setting up t-aegis-controller: %w", err)
			}
			if err := s.Start(cmd.Context()); err != nil {
				return fmt.Errorf("err in main: %w", err)
			}

			return nil
		},
	}
	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "Print the version of t-aegis-controller")

	if flag.Lookup("kubeconfig") == nil {
		flag.String("kubeconfig", "", "Path to a kubeconfig file")
	}
	cmd.Flags().AddGoFlag(flag.Lookup("kubeconfig"))

	if err := cmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
