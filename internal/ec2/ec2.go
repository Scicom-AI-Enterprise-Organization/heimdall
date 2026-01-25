package ec2wrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/AlecAivazis/survey/v2"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

const (
	defaultRegion      = "ap-southeast-5"
	defaultAccountID   = "865626945255"
	defaultRoleName    = "AdministratorAccess"
	defaultStartURL    = "https://aies.awsapps.com/start"
	defaultSessionName = "default"
)

// Options for EC2 operations.
type Options struct {
	Profile string
	Region  string
}

// InstanceSummary is a simplified view of an EC2 instance.
type InstanceSummary struct {
	ID    string
	Name  string
	State string
	Type  string
	AZ    string
}

// Interactive entrypoint when no subcommand is provided.
func RunInteractive() error {
	opts := Options{}
	for {
		var choice string
		prompt := &survey.Select{
			Message: "EC2 options:",
			Options: []string{
				"List instances",
				"Start instances",
				"Stop instances",
				"Exit",
			},
		}
		if err := survey.AskOne(prompt, &choice); err != nil {
			return nil
		}

		switch choice {
		case "List instances":
			if err := ListFlow(opts); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Start instances":
			if err := StartFlow(opts); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Stop instances":
			if err := StopFlow(opts); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "Exit":
			return nil
		}
	}
}

// ListFlow lists instances with optional profile/region selection.
func ListFlow(opts Options) error {
	cfg, profile, err := loadConfigWithSSO(opts)
	if err != nil {
		return err
	}

	fmt.Println("Fetching regions...")
	regions, err := listRegions(cfg)
	if err != nil {
		return fmt.Errorf("failed to list regions: %w", err)
	}

	fmt.Println("Fetching instances across regions...")
	results, err := FetchInstancesAcrossRegions(cfg, regions, "")
	if err != nil {
		return err
	}
	printInstancesByRegion(results, profile)
	return nil
}

// StartFlow interactively starts stopped instances.
func StartFlow(opts Options) error {
	cfg, profile, err := loadConfigWithSSO(opts)
	if err != nil {
		return err
	}

	regions, err := listRegions(cfg)
	if err != nil {
		return fmt.Errorf("failed to list regions: %w", err)
	}

	results, err := FetchInstancesAcrossRegions(cfg, regions, "stopped")
	if err != nil {
		return err
	}

	choices, mapping := buildRegionChoices(results)
	if len(choices) == 0 {
		fmt.Println("No stopped instances found across regions.")
		return nil
	}

	var selected []string
	prompt := &survey.MultiSelect{
		Message: "Select instances to start:",
		Options: choices,
	}
	if err := survey.AskOne(prompt, &selected); err != nil {
		return err
	}
	if len(selected) == 0 {
		fmt.Println("No instances selected.")
		return nil
	}

	regionIDs := extractRegionIDs(selected, mapping)
	if err := startInstancesByRegion(cfg, regionIDs); err != nil {
		return err
	}
	fmt.Printf("Started %d instance(s) (profile=%s).\n", len(selected), profile)
	return nil
}

// StopFlow interactively stops running instances.
func StopFlow(opts Options) error {
	cfg, profile, err := loadConfigWithSSO(opts)
	if err != nil {
		return err
	}

	regions, err := listRegions(cfg)
	if err != nil {
		return fmt.Errorf("failed to list regions: %w", err)
	}

	running, err := FetchInstancesAcrossRegions(cfg, regions, "running")
	if err != nil {
		return err
	}

	choices, mapping := buildRegionChoices(running)
	if len(choices) == 0 {
		fmt.Println("No running instances found across regions.")
		return nil
	}

	var selected []string
	prompt := &survey.MultiSelect{Message: "Select instances to stop:", Options: choices}
	if err := survey.AskOne(prompt, &selected); err != nil {
		return err
	}
	if len(selected) == 0 {
		fmt.Println("No instances selected.")
		return nil
	}

	confirm := false
	if err := survey.AskOne(&survey.Confirm{Message: "Confirm stop for selected instances?"}, &confirm); err != nil {
		return err
	}
	if !confirm {
		fmt.Println("Cancelled.")
		return nil
	}

	regionIDs := extractRegionIDs(selected, mapping)
	if err := stopInstancesByRegion(cfg, regionIDs); err != nil {
		return err
	}
	fmt.Printf("Stopped %d instance(s) (profile=%s).\n", len(selected), profile)
	return nil
}

func extractIDs(selected []string) []string {
	ids := make([]string, 0, len(selected))
	for _, s := range selected {
		parts := strings.Split(s, "|")
		if len(parts) > 0 {
			ids = append(ids, strings.TrimSpace(parts[0]))
		}
	}
	return ids
}

// FetchInstances returns EC2 instances, optionally filtered by state ("running" or "stopped" or "").
func FetchInstances(cfg aws.Config, stateFilter string) ([]InstanceSummary, error) {
	client := ec2.NewFromConfig(cfg)
	input := &ec2.DescribeInstancesInput{}
	if stateFilter != "" {
		input.Filters = []ec2types.Filter{
			{
				Name:   aws.String("instance-state-name"),
				Values: []string{stateFilter},
			},
		}
	}

	resp, err := client.DescribeInstances(context.Background(), input)
	if err != nil {
		return nil, err
	}

	var instances []InstanceSummary
	for _, res := range resp.Reservations {
		for _, inst := range res.Instances {
			if inst.State == nil || inst.InstanceId == nil {
				continue
			}
			if inst.State.Name == ec2types.InstanceStateNameTerminated || inst.State.Name == ec2types.InstanceStateNameShuttingDown {
				continue
			}
			instances = append(instances, InstanceSummary{
				ID:    aws.ToString(inst.InstanceId),
				Name:  instanceName(inst.Tags),
				State: string(inst.State.Name),
				Type:  string(inst.InstanceType),
				AZ:    aws.ToString(inst.Placement.AvailabilityZone),
			})
		}
	}
	return instances, nil
}

// FetchInstancesAcrossRegions lists instances for a set of regions.
func FetchInstancesAcrossRegions(baseCfg aws.Config, regions []string, stateFilter string) (map[string][]InstanceSummary, error) {
	results := make(map[string][]InstanceSummary)
	errCh := make(chan error, len(regions))
	resCh := make(chan struct {
		region    string
		instances []InstanceSummary
	}, len(regions))

	for _, r := range regions {
		region := r
		go func() {
			cfg := baseCfg
			cfg.Region = region
			instances, err := FetchInstances(cfg, stateFilter)
			if err != nil {
				errCh <- fmt.Errorf("region %s: %w", region, err)
				return
			}
			resCh <- struct {
				region    string
				instances []InstanceSummary
			}{region: region, instances: instances}
		}()
	}

	var firstErr error
	for i := 0; i < len(regions); i++ {
		select {
		case e := <-errCh:
			if firstErr == nil {
				firstErr = e
			}
		case r := <-resCh:
			results[r.region] = r.instances
		}
	}

	if firstErr != nil {
		return results, firstErr
	}
	return results, nil
}

func listRegions(cfg aws.Config) ([]string, error) {
	client := ec2.NewFromConfig(cfg)
	resp, err := client.DescribeRegions(context.Background(), &ec2.DescribeRegionsInput{})
	if err != nil {
		return nil, err
	}

	regions := make([]string, 0, len(resp.Regions))
	for _, r := range resp.Regions {
		name := aws.ToString(r.RegionName)
		if name != "" {
			regions = append(regions, name)
		}
	}
	return regions, nil
}

func buildRegionChoices(results map[string][]InstanceSummary) ([]string, map[string]regionSelection) {
	choices := []string{}
	mapping := make(map[string]regionSelection)
	for region, instances := range results {
		for _, inst := range instances {
			choice := fmt.Sprintf("%s | %s | %s | %s", region, inst.ID, inst.Name, inst.AZ)
			choices = append(choices, choice)
			mapping[choice] = regionSelection{Region: region, ID: inst.ID}
		}
	}
	return choices, mapping
}

func extractRegionIDs(selected []string, mapping map[string]regionSelection) map[string][]string {
	regionIDs := make(map[string][]string)
	for _, sel := range selected {
		if m, ok := mapping[sel]; ok {
			regionIDs[m.Region] = append(regionIDs[m.Region], m.ID)
		}
	}
	return regionIDs
}

func startInstancesByRegion(baseCfg aws.Config, regionIDs map[string][]string) error {
	for region, ids := range regionIDs {
		cfg := baseCfg
		cfg.Region = region
		if err := StartInstances(cfg, ids); err != nil {
			return fmt.Errorf("region %s: %w", region, err)
		}
	}
	return nil
}

func stopInstancesByRegion(baseCfg aws.Config, regionIDs map[string][]string) error {
	for region, ids := range regionIDs {
		cfg := baseCfg
		cfg.Region = region
		if err := StopInstances(cfg, ids); err != nil {
			return fmt.Errorf("region %s: %w", region, err)
		}
	}
	return nil
}

type regionSelection struct {
	Region string
	ID     string
}

func instanceName(tags []ec2types.Tag) string {
	for _, t := range tags {
		if aws.ToString(t.Key) == "Name" {
			return aws.ToString(t.Value)
		}
	}
	return "(no-name)"
}

// StartInstances starts the given instance IDs.
func StartInstances(cfg aws.Config, ids []string) error {
	client := ec2.NewFromConfig(cfg)
	_, err := client.StartInstances(context.Background(), &ec2.StartInstancesInput{
		InstanceIds: ids,
	})
	return err
}

// StopInstances stops the given instance IDs.
func StopInstances(cfg aws.Config, ids []string) error {
	client := ec2.NewFromConfig(cfg)
	_, err := client.StopInstances(context.Background(), &ec2.StopInstancesInput{
		InstanceIds: ids,
	})
	return err
}

// loadConfigWithSSO ensures aws CLI exists, config is present, and SSO login is attempted if needed.
func loadConfigWithSSO(opts Options) (aws.Config, string, error) {
	if err := requireAWSCLI(); err != nil {
		return aws.Config{}, "", err
	}

	profile, err := chooseProfile(opts.Profile)
	if err != nil {
		return aws.Config{}, "", err
	}

	region := opts.Region
	if strings.TrimSpace(region) == "" {
		region = defaultRegion
	}

	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
		config.WithSharedConfigProfile(profile),
	)
	if err != nil {
		return aws.Config{}, "", fmt.Errorf("failed to load AWS config (profile=%s). Run 'heimdall aws-sso' to configure SSO: %w", profile, err)
	}

	return cfg, profile, nil
}

func requireAWSCLI() error {
	if _, err := exec.LookPath("aws"); err != nil {
		return errors.New("aws CLI not found in PATH. Please install AWS CLI v2")
	}
	return nil
}

func chooseProfile(current string) (string, error) {
	if strings.TrimSpace(current) != "" {
		return current, nil
	}

	options := []string{"Use default profile", "Use custom profile"}
	var choice string
	prompt := &survey.Select{Message: "Select AWS profile setup:", Options: options, Default: options[0]}
	if err := survey.AskOne(prompt, &choice); err != nil {
		return "", err
	}

	if choice == options[0] {
		return "default", nil
	}

	name := "scicom"
	if err := survey.AskOne(&survey.Input{Message: "Profile name", Default: "scicom"}, &name); err != nil {
		return "", err
	}
	return strings.TrimSpace(name), nil
}

func printInstancesByRegion(results map[string][]InstanceSummary, profile string) {
	if len(results) == 0 {
		fmt.Printf("No instances found (profile=%s).\n", profile)
		return
	}

	regions := make([]string, 0, len(results))
	for r, instances := range results {
		if len(instances) > 0 {
			regions = append(regions, r)
		}
	}
	if len(regions) == 0 {
		fmt.Printf("No instances found (profile=%s).\n", profile)
		return
	}
	fmt.Printf("\nInstances (profile=%s)\n", profile)

	sort.Strings(regions)
	for _, region := range regions {
		instances := results[region]
		fmt.Printf("\nRegion: %s\n", region)
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATE\tTYPE\tAZ\tNAME")
		for _, inst := range instances {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", inst.ID, inst.State, inst.Type, inst.AZ, inst.Name)
		}
		w.Flush()
	}
	fmt.Println()
}
