package cmd

import (
	"github.com/spf13/cobra"

	"heimdall/internal/awsconfig"
)

func newAWSConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "aws-sso",
		Short: "Configure AWS AIES Scicom SSO and run aws sso login",
		RunE: func(cmd *cobra.Command, args []string) error {
			return awsconfig.RunSetup()
		},
	}

	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd
}
