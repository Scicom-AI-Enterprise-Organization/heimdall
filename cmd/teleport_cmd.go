package cmd

import (
	"github.com/spf13/cobra"

	"heimdall/internal/teleport"
)

func newTeleportCommand() *cobra.Command {
	cmd := teleport.NewCommand()
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd
}
