package cmd

import (
	"errors"
	"os/exec"

	"github.com/spf13/cobra"

	"heimdall/internal/secret"
)

func newSecretCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "secret",
		Short:              "AWS Secrets Manager wrapper",
		DisableFlagParsing: true,
		SilenceUsage:       true,
		SilenceErrors:      true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAWSCLI(); err != nil {
				return err
			}
			return secret.Run(args)
		},
	}
	return cmd
}

func requireAWSCLI() error {
	if _, err := exec.LookPath("aws"); err != nil {
		return errors.New("aws CLI not found in PATH. Please install AWS CLI v2 before using secrets commands")
	}
	return nil
}
