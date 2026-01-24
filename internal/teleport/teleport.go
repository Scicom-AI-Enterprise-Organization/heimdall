package teleport

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

const (
	teleportProxy = "teleport-iam.aies.scicom.dev"
	githubAuth    = "github-connector"
)

// NewCommand builds the teleport subcommand with individual actions and an interactive default.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "teleport",
		Short: "Teleport access helper (interactive by default)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunInteractive()
		},
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "setup-github",
		Short: "Login via GitHub SSO",
		RunE:  func(cmd *cobra.Command, args []string) error { return setupTeleportGitHub() },
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "setup-local",
		Short: "Login with local Teleport credentials",
		RunE:  func(cmd *cobra.Command, args []string) error { return setupTeleportLocal() },
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "update-nodes",
		Short: "Fetch Teleport nodes and update SSH config",
		RunE:  func(cmd *cobra.Command, args []string) error { return updateNodes() },
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "configure-vscode",
		Short: "Configure VS Code/Cursor for Teleport",
		RunE:  func(cmd *cobra.Command, args []string) error { return configureVSCode() },
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "ssh",
		Short: "Select a node and connect over SSH",
		RunE:  func(cmd *cobra.Command, args []string) error { return sshToNode() },
	})

	return cmd
}

// RunInteractive shows the teleport menu and executes the selected action.
func RunInteractive() error {
	if !isTshInstalled() {
		fmt.Println("Error: tsh (Teleport CLI) is not installed")
		fmt.Println("Please install from: https://goteleport.com/download")
		return fmt.Errorf("tsh not installed")
	}

	for {
		var choice string
		prompt := &survey.Select{
			Message: "What would you like to do?",
			Options: []string{
				"Teleport Setup (GitHub SSO)",
				"Teleport Setup (Local Account)",
				"Teleport Update Nodes (Update SSH config)",
				"Configure VS Code for Teleport",
				"Teleport SSH (Connect to a node)",
				"Exit",
			},
		}

		err := survey.AskOne(prompt, &choice)
		if err != nil {
			fmt.Println("Exiting...")
			return nil
		}

		switch choice {
		case "Teleport Setup (GitHub SSO)":
			if err := setupTeleportGitHub(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Teleport Setup (Local Account)":
			if err := setupTeleportLocal(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Teleport Update Nodes (Update SSH config)":
			if err := updateNodes(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Configure VS Code for Teleport":
			if err := configureVSCode(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Teleport SSH (Connect to a node)":
			if err := sshToNode(); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Exit":
			fmt.Println("Goodbye!")
			return nil
		}

		fmt.Println()
	}
}
