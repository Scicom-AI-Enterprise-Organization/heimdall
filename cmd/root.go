package cmd

import (
	"context"
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"

	"heimdall/internal/awsconfig"
	ec2wrap "heimdall/internal/ec2"
	"heimdall/internal/secret"
	"heimdall/internal/status"
	"heimdall/internal/teleport"
)

var rootCmd = &cobra.Command{
	Use:   "heimdall",
	Short: "Unified CLI for Teleport and AWS secret management",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runInteractiveRoot(cmd.Context())
	},
}

// Execute runs the root command.
func Execute() error {
	status.PrintAuthStatus()
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(newTeleportCommand())
	rootCmd.AddCommand(newSecretCommand())
	rootCmd.AddCommand(newSealedCommand())
	rootCmd.AddCommand(newEC2Command())
	rootCmd.AddCommand(newAWSConfigCommand())
}

func runInteractiveRoot(ctx context.Context) error {
	for {
		var choice string
		prompt := &survey.Select{
			Message: "Choose a tool:",
			Options: []string{
				"Teleport",
				"Secret Manager",
				"Sealed Secret",
				"EC2",
				"Configure AWS AIES Scicom SSO",
				"Exit",
			},
		}

		if err := survey.AskOne(prompt, &choice); err != nil {
			return nil
		}

		switch choice {
		case "Teleport":
			if err := teleport.RunInteractive(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Secret Manager":
			if err := runSecretInteractive(ctx); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Sealed Secret":
			if err := runSealed(ctx); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "EC2":
			if err := ec2wrap.RunInteractive(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Configure AWS AIES Scicom SSO":
			if err := awsconfig.RunSetup(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Exit":
			return nil
		}
	}
}

func runSecretInteractive(ctx context.Context) error {
	for {
		var choice string
		prompt := &survey.Select{
			Message: "Secret Manager options:",
			Options: []string{
				"List secrets",
				"Get secret (interactive)",
				"Get permissions",
				"Get history (interactive)",
				"Get audit (interactive)",
				"Set secret (interactive)",
				"Create secret (interactive)",
				"Unset secret (interactive)",
				"Delete secret (interactive)",
				"Diff secret (interactive)",
				"Back",
			},
		}

		if err := survey.AskOne(prompt, &choice); err != nil {
			return nil
		}

		var cmdArgs []string
		switch choice {
		case "List secrets":
			cmdArgs = []string{"list"}
		case "Get secret (interactive)":
			cmdArgs = []string{"get", "secrets"}
		case "Get permissions":
			cmdArgs = []string{"get", "permissions"}
		case "Get history (interactive)":
			cmdArgs = []string{"get", "history"}
		case "Get audit (interactive)":
			cmdArgs = []string{"get", "audit"}
		case "Set secret (interactive)":
			cmdArgs = []string{"set", "secret"}
		case "Create secret (interactive)":
			cmdArgs = []string{"create", "secret"}
		case "Unset secret (interactive)":
			cmdArgs = []string{"unset", "secret"}
		case "Delete secret (interactive)":
			cmdArgs = []string{"delete", "secret"}
		case "Diff secret (interactive)":
			cmdArgs = []string{"diff", "secret"}
		case "Back":
			return nil
		}

		if err := secret.Run(cmdArgs); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}
