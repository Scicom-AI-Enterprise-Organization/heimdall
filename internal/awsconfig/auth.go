package awsconfig

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// EnsureConfig loads AWS config for a profile/region and validates credentials.
// If loading or validation fails, it runs `aws sso login --profile <name>` and retries once.
func EnsureConfig(ctx context.Context, profile, region string) (aws.Config, error) {
	load := func() (aws.Config, error) {
		opts := []func(*config.LoadOptions) error{}
		if profile != "" {
			opts = append(opts, config.WithSharedConfigProfile(profile))
		}
		if region != "" {
			opts = append(opts, config.WithRegion(region))
		}
		return config.LoadDefaultConfig(ctx, opts...)
	}

	retryWithLogin := func(prf string) (aws.Config, error) {
		if err := runSSOLogin(ctx, prf); err != nil {
			return aws.Config{}, err
		}
		return load()
	}

	cfg, err := load()
	if err != nil {
		cfg, err = retryWithLogin(profile)
		if err != nil {
			return aws.Config{}, fmt.Errorf("load config failed and SSO login failed: %w", err)
		}
	}

	stsClient := sts.NewFromConfig(cfg)
	if _, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{}); err != nil {
		cfg, err = retryWithLogin(profile)
		if err != nil {
			return aws.Config{}, fmt.Errorf("credentials invalid and SSO login failed: %w", err)
		}
		stsClient = sts.NewFromConfig(cfg)
		if _, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{}); err != nil {
			return aws.Config{}, fmt.Errorf("credentials still invalid after SSO login: %w", err)
		}
	}

	return cfg, nil
}

// runSSOLogin runs 'aws sso login' (optionally with --profile) interactively.
func runSSOLogin(ctx context.Context, profile string) error {
	args := []string{"sso", "login"}
	if p := strings.TrimSpace(profile); p != "" {
		args = append(args, "--profile", p)
	}
	fmt.Fprintln(os.Stderr, "Attempting 'aws "+strings.Join(args, " ")+"' to refresh SSO session...")
	cmd := exec.CommandContext(ctx, "aws", args...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if profile != "" {
		env := os.Environ()
		env = append(env, "AWS_PROFILE="+profile)
		cmd.Env = env
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("'aws %s' failed: %w", strings.Join(args, " "), err)
	}
	return nil
}

// RequireAWSCLI ensures the aws CLI is available.
func RequireAWSCLI() error {
	if _, err := exec.LookPath("aws"); err != nil {
		return errors.New("aws CLI not found in PATH. Please install AWS CLI v2")
	}
	return nil
}
