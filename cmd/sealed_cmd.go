package cmd

import (
	"github.com/spf13/cobra"

	"heimdall/internal/sealed"
)

func newSealedCommand() *cobra.Command {
	cmd := sealed.NewCommand()
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd
}

func runSealed(ctx any) error {
	return sealed.Run(ctx, sealed.Options{})
}
