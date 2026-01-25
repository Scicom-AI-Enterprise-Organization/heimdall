package cmd

import (
	"github.com/spf13/cobra"

	ec2wrap "heimdall/internal/ec2"
)

func newEC2Command() *cobra.Command {
	var profile string
	var region string

	cmd := &cobra.Command{
		Use:   "ec2",
		Short: "Manage EC2 power states (interactive by default)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ec2wrap.RunInteractive()
		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List EC2 instances",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ec2wrap.ListFlow(ec2wrap.Options{Profile: profile, Region: region})
		},
	}

	startCmd := &cobra.Command{
		Use:   "start",
		Short: "Start stopped instances",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ec2wrap.StartFlow(ec2wrap.Options{Profile: profile, Region: region})
		},
	}

	stopCmd := &cobra.Command{
		Use:   "stop",
		Short: "Stop running instances",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ec2wrap.StopFlow(ec2wrap.Options{Profile: profile, Region: region})
		},
	}

	for _, c := range []*cobra.Command{listCmd, startCmd, stopCmd} {
		c.Flags().StringVar(&profile, "profile", "", "AWS profile to use (default: prompt/auto)")
		c.Flags().StringVar(&region, "region", "", "AWS region (default: ap-southeast-5)")
	}

	cmd.AddCommand(listCmd, startCmd, stopCmd)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd
}
