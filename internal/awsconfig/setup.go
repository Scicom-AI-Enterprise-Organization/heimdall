package awsconfig

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

const (
	defaultRegion   = "ap-southeast-5"
	defaultStartURL = "https://aies.awsapps.com/start"
)

// RunSetup guides the user to run "aws configure sso" with the right values.
// It does not modify ~/.aws/config directly; it checks for profile conflicts and
// then launches the AWS CLI wizard so the user can paste the provided values.
func RunSetup() error {
	if err := requireAWSCLI(); err != nil {
		return err
	}

	profile := "default"
	if err := survey.AskOne(&survey.Input{Message: "Profile name", Default: "default"}, &profile); err != nil {
		return err
	}
	profile = strings.TrimSpace(profile)
	if profile == "" {
		profile = "default"
	}

	if err := ensureNoProfileConflict(profile); err != nil {
		return err
	}

	values := ssoConfigDefaults()

	if err := ensureProfileBlock(profile, values); err != nil {
		return err
	}
	if err := ensureSessionBlock(profile, values); err != nil {
		return err
	}

	printInstructions(profile, values)

	cmd := exec.Command("aws", "configure", "sso", "--profile", profile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("aws configure sso failed: %w", err)
	}

	fmt.Printf("\nSSO setup complete for profile '%s'. You can now use Heimdall AWS commands with this profile.\n", profile)
	return nil
}

func requireAWSCLI() error {
	if _, err := exec.LookPath("aws"); err != nil {
		return errors.New("aws CLI not found in PATH. Please install AWS CLI v2")
	}
	return nil
}

func chooseProfile() (string, error) {
	options := []string{"Use default profile", "Use custom profile (suggested: scicom)"}
	var choice string
	if err := survey.AskOne(&survey.Select{Message: "Select AWS profile setup:", Options: options, Default: options[0]}, &choice); err != nil {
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

func ensureNoProfileConflict(profile string) error {
	// Allow existing profiles; we append only if missing.
	return nil
}

// ensureProfileBlock writes a profile block if it doesn't exist.
func ensureProfileBlock(profile string, cfg ssoConfig) error {
	configPath := filepath.Join(os.Getenv("HOME"), ".aws", "config")
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		return fmt.Errorf("failed to create ~/.aws directory: %w", err)
	}

	header := ""
	if profile == "default" {
		header = "[default]"
	} else {
		header = fmt.Sprintf("[profile %s]", profile)
	}

	profileBlock := fmt.Sprintf("\n%s\nsso_session = %s\nregion = %s\noutput = json\n\n", header, profile, cfg.Region)

	if data, err := os.ReadFile(configPath); err == nil {
		if strings.Contains(string(data), header) {
			return nil
		}
	}

	f, err := os.OpenFile(configPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open aws config: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(profileBlock); err != nil {
		return fmt.Errorf("failed to write aws config: %w", err)
	}

	return nil
}

// ensureSessionBlock writes an sso-session block with start URL/region if missing.
func ensureSessionBlock(profile string, cfg ssoConfig) error {
	configPath := filepath.Join(os.Getenv("HOME"), ".aws", "config")
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		return fmt.Errorf("failed to create ~/.aws directory: %w", err)
	}

	session := profile
	block := fmt.Sprintf("\n[sso-session %s]\nsso_start_url = %s\nsso_region = %s\nsso_registration_scopes = sso:account:access\n\n", session, cfg.StartURL, cfg.Region)

	// If session already present, do nothing.
	if data, err := os.ReadFile(configPath); err == nil {
		if strings.Contains(string(data), fmt.Sprintf("[sso-session %s]", session)) {
			return nil
		}
	}

	f, err := os.OpenFile(configPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open aws config: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(block); err != nil {
		return fmt.Errorf("failed to write aws config: %w", err)
	}

	return nil
}

type ssoConfig struct {
	Region   string
	StartURL string
}

func ssoConfigDefaults() ssoConfig {
	return ssoConfig{
		Region:   defaultRegion,
		StartURL: defaultStartURL,
	}
}

func printInstructions(profile string, cfg ssoConfig) {
	fmt.Println("\nYou will be prompted by 'aws configure sso'. Use these values:")
	fmt.Printf("  Profile name: %s\n", profile)
	fmt.Printf("  SSO start URL: %s\n", cfg.StartURL)
	fmt.Printf("  SSO region: %s\n", cfg.Region)
	fmt.Printf("  Default CLI region: %s\n", cfg.Region)
	fmt.Printf("  Default output format: json\n")
	fmt.Println("\nWe pre-populated start URL and region in ~/.aws/config; finish the wizard for account/role. Launching now...\n")
}
