package secret

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	cttypes "github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	secretsmanager "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	smt "github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/manifoldco/promptui"
)

// Run executes the secret-manager CLI logic using the provided args slice.
// Args should not include the top-level binary name.
func Run(argv []string) error {
	args := append([]string{""}, argv...)
	if len(args) < 2 {
		usage()
		return fmt.Errorf("command required")
	}

	cmd := args[1]
	switch cmd {
	case "list":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		fs.SetOutput(os.Stdout)
		var profile, region, output string
		var showPolicy bool
		fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
		fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
		fs.StringVar(&output, "output", "json", "Output format: text|table|json (default: json)")
		fs.BoolVar(&showPolicy, "show-policy", false, "Include full resource policy JSON in JSON output")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		ctx := context.Background()

		cfg, err := ensureCredentials(ctx, profile, region)
		if err != nil {
			return err
		}
		return listSecrets(ctx, cfg, output, showPolicy)
	case "get":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "error: 'get' requires a subcommand: 'secrets' or 'permissions'")
			usage()
			return fmt.Errorf("subcommand required")
		}
		subCmd := args[2]
		if subCmd == "help" || subCmd == "-h" || subCmd == "--help" {
			getUsage()
			return nil
		}
		switch subCmd {
		case "secrets":
			fs := flag.NewFlagSet("get secrets", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID, key, versionStage string
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "json", "Output format: text|table|json (default: json)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.StringVar(&key, "key", "", "If secret is JSON, return value for this key only")
			fs.StringVar(&versionStage, "version-stage", "AWSCURRENT", "Version stage to fetch (default AWSCURRENT)")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || interactive {
				selectedSecret, err := interactiveSelectSecret(ctx, cfg)
				if err != nil {
					return err
				}
				secretID = selectedSecret
			}

			return getSecret(ctx, cfg, secretID, key, versionStage, output, profile, region)
		case "permissions":
			fs := flag.NewFlagSet("get permissions", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "table", "Output format: text|table|json (default: table)")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			return getPermissions(ctx, cfg, output)
		case "history":
			fs := flag.NewFlagSet("get history", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID string
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "table", "Output format: text|table|json (default: table)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || interactive {
				selectedSecret, err := interactiveSelectSecret(ctx, cfg)
				if err != nil {
					return err
				}
				secretID = selectedSecret
			}

			return listSecretVersions(ctx, cfg, secretID, output)
		case "audit":
			fs := flag.NewFlagSet("get audit", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID, eventType string
			var days int
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "table", "Output format: text|table|json (default: table)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.IntVar(&days, "days", 90, "Number of days to look back (max 90)")
			fs.StringVar(&eventType, "event-type", "all", "Event type filter: all|create|update|delete|restore")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || interactive {
				selectedSecret, err := interactiveSelectSecret(ctx, cfg)
				if err != nil {
					return err
				}
				secretID = selectedSecret
			}

			if days < 1 || days > 90 {
				return fmt.Errorf("--days must be between 1 and 90")
			}

			validEventTypes := map[string]bool{
				"all": true, "create": true, "update": true, "delete": true, "restore": true,
			}
			if !validEventTypes[eventType] {
				return fmt.Errorf("--event-type must be one of: all, create, update, delete, restore")
			}

			return getAuditTrail(ctx, cfg, secretID, days, eventType, output)
		default:
			fmt.Fprintf(os.Stderr, "error: unknown subcommand 'get %s'\n\n", subCmd)
			usage()
			return fmt.Errorf("unknown subcommand")
		}
	case "set":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "error: 'set' requires a subcommand: 'secret'")
			usage()
			return fmt.Errorf("subcommand required")
		}
		subCmd := args[2]
		if subCmd == "help" || subCmd == "-h" || subCmd == "--help" {
			setUsage()
			return nil
		}
		switch subCmd {
		case "secret":
			fs := flag.NewFlagSet("set secret", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID, key, value string
			var create, interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "json", "Output format: text|table|json (default: json)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.StringVar(&key, "key", "", "JSON key to set/update (if not provided, interactive mode starts)")
			fs.StringVar(&value, "value", "", "Value to set for the key (if not provided, interactive mode starts)")
			fs.BoolVar(&create, "create", false, "Create the secret if it does not exist")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" || interactive {
				secretID, key, value, create, err = interactiveSetSecret(ctx, cfg, secretID, key, value, create)
				if err != nil {
					return err
				}
			}

			return setSecret(ctx, cfg, secretID, key, value, create, output)
		default:
			fmt.Fprintf(os.Stderr, "error: unknown subcommand 'set %s'. Use 'set secret'\n\n", subCmd)
			usage()
			return fmt.Errorf("unknown subcommand")
		}
	case "create":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "error: 'create' requires a subcommand: 'secret'")
			usage()
			return fmt.Errorf("subcommand required")
		}
		subCmd := args[2]
		if subCmd == "help" || subCmd == "-h" || subCmd == "--help" {
			createUsage()
			return nil
		}
		switch subCmd {
		case "secret":
			fs := flag.NewFlagSet("create secret", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretName string
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "json", "Output format: text|table|json (default: json)")
			fs.StringVar(&secretName, "name", "", "Secret name (if not provided, interactive mode starts)")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			var kvPairs map[string]string
			if strings.TrimSpace(secretName) == "" || interactive {
				secretName, kvPairs, err = interactiveCreateSecret(ctx, cfg)
				if err != nil {
					return err
				}
			} else {
				kvPairs, err = parseKeyValuePairs(fs.Args())
				if err != nil {
					return err
				}
				if len(kvPairs) == 0 {
					return fmt.Errorf("at least one --key/--value pair is required")
				}
			}

			return createSecret(ctx, cfg, secretName, kvPairs, output)
		default:
			fmt.Fprintf(os.Stderr, "error: unknown subcommand 'create %s'\n\n", subCmd)
			usage()
			return fmt.Errorf("unknown subcommand")
		}
	case "unset":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "error: 'unset' requires a subcommand: 'secret'")
			usage()
			return fmt.Errorf("subcommand required")
		}
		subCmd := args[2]
		if subCmd == "help" || subCmd == "-h" || subCmd == "--help" {
			unsetUsage()
			return nil
		}
		switch subCmd {
		case "secret":
			fs := flag.NewFlagSet("unset secret", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID, key string
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "json", "Output format: text|table|json (default: json)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.StringVar(&key, "key", "", "JSON key to delete (if not provided, interactive mode starts)")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || strings.TrimSpace(key) == "" || interactive {
				secretID, key, err = interactiveUnsetSecret(ctx, cfg, secretID, key)
				if err != nil {
					return err
				}
			}

			return unsetSecret(ctx, cfg, secretID, key, output)
		default:
			fmt.Fprintf(os.Stderr, "error: unknown subcommand 'unset %s'. Use 'unset secret'\n\n", subCmd)
			usage()
			return fmt.Errorf("unknown subcommand")
		}
	case "diff":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "error: 'diff' requires a subcommand: 'secret'")
			usage()
			return fmt.Errorf("subcommand required")
		}
		subCmd := args[2]
		if subCmd == "help" || subCmd == "-h" || subCmd == "--help" {
			diffUsage()
			return nil
		}
		switch subCmd {
		case "secret":
			fs := flag.NewFlagSet("diff secret", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID, version1, version2 string
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "table", "Output format: text|table|json (default: table)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.StringVar(&version1, "version1", "", "First version ID or stage (default: AWSPREVIOUS)")
			fs.StringVar(&version2, "version2", "", "Second version ID or stage (default: AWSCURRENT)")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || interactive {
				secretID, version1, version2, err = interactiveDiffSecret(ctx, cfg, secretID, version1, version2)
				if err != nil {
					return err
				}
			}

			if version1 == "" {
				version1 = "AWSPREVIOUS"
			}
			if version2 == "" {
				version2 = "AWSCURRENT"
			}

			return diffSecret(ctx, cfg, secretID, version1, version2, output)
		default:
			fmt.Fprintf(os.Stderr, "error: unknown subcommand 'diff %s'. Use 'diff secret'\n\n", subCmd)
			usage()
			return fmt.Errorf("unknown subcommand")
		}
	case "delete":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "error: 'delete' requires a subcommand: 'secret'")
			usage()
			return fmt.Errorf("subcommand required")
		}
		subCmd := args[2]
		if subCmd == "help" || subCmd == "-h" || subCmd == "--help" {
			deleteUsage()
			return nil
		}
		switch subCmd {
		case "secret":
			fs := flag.NewFlagSet("delete secret", flag.ContinueOnError)
			fs.SetOutput(os.Stdout)
			var profile, region, output string
			var secretID string
			var interactive bool
			fs.StringVar(&profile, "profile", "", "AWS profile to use (overrides AWS_PROFILE)")
			fs.StringVar(&region, "region", "", "AWS region (overrides AWS_REGION)")
			fs.StringVar(&output, "output", "json", "Output format: text|table|json (default: json)")
			fs.StringVar(&secretID, "secret-id", "", "Secret name or ARN (if not provided, interactive mode starts)")
			fs.BoolVar(&interactive, "interactive", false, "Force interactive mode")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}

			ctx := context.Background()
			cfg, err := ensureCredentials(ctx, profile, region)
			if err != nil {
				return err
			}

			if strings.TrimSpace(secretID) == "" || interactive {
				secretID, err = interactiveDeleteSecret(ctx, cfg, secretID)
				if err != nil {
					return err
				}
			}

			return deleteSecret(ctx, cfg, secretID, output)
		default:
			fmt.Fprintf(os.Stderr, "error: unknown subcommand 'delete %s'. Use 'delete secret'\n\n", subCmd)
			usage()
			return fmt.Errorf("unknown subcommand")
		}
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		return fmt.Errorf("unknown command")
	}

	return nil
}

func usage() {
	fmt.Println(`secret-manager: AWS Secrets Manager CLI wrapper with SSO auto-login

Usage:
  secret-manager list                 [--profile P] [--region R] [--output text|table|json] [--show-policy]
  secret-manager get secrets          [--secret-id ID] [--key K] [--version-stage STAGE] [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager get permissions      [--profile P] [--region R] [--output text|table|json]
  secret-manager get history          [--secret-id ID] [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager get audit            [--secret-id ID] [--days N] [--event-type TYPE] [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager set secret           [--secret-id ID] [--key K] [--value V] [--create] [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager create secret        [--secret-name NAME] [--key K --value V]... [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager unset secret         [--secret-id ID] [--key K] [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager delete secret        [--secret-id ID] [--profile P] [--region R] [--output text|table|json] [--interactive]
  secret-manager diff secret          [--secret-id ID] [--version1 V1] [--version2 V2] [--profile P] [--region R] [--output text|table|json] [--interactive]

Commands:
  list                 List all secrets in the region
  get secrets          Retrieve a secret value
  get permissions      Check your read/write permissions for each secret and create permission (default: table output)
  get history          Show version history of a secret (interactive mode available)
  get audit            View audit trail of who created/updated/deleted a secret (interactive mode available)
  set secret           Create or update a secret value
  create secret        Create a new secret with one or more key-value pairs
  unset secret         Delete a key from a secret (interactive mode available)
  delete secret        Delete an entire secret (interactive mode available)
  diff secret          Compare two versions of a secret (interactive mode available)

Output formats:
  text   - Raw values only (for scripting)
  table  - Formatted grid layout (for viewing, default for 'get permissions')
  json   - JSON with metadata (default for other commands)

Interactive mode (get secrets):
  Run 'secret-manager get secrets' without --secret-id to interactively select a secret using arrow keys.

Interactive mode (set secret):
  Run 'secret-manager set secret' without required parameters for guided workflow:
  - Select existing secret or create new one
  - Choose to create new key or update existing key
  - Enter key name and value with prompts (values are masked)

Interactive mode (create secret):
  Run 'secret-manager create secret' without parameters for guided workflow:
  - Enter secret name
  - Enter key-value pairs with prompts (values are masked)
  - Choose whether to add more keys

Interactive mode (unset secret):
  Run 'secret-manager unset secret' without parameters for guided workflow:
  - Select a secret from the list
  - Select a key to delete from that secret

Interactive mode (delete secret):
  Run 'secret-manager delete secret' without parameters for guided workflow:
  - Select a secret from the list
  - Confirm deletion (secret is scheduled for deletion with 30-day recovery window)

Interactive mode (get history):
  Run 'secret-manager get history' without parameters for guided workflow:
  - Select a secret from the list
  - View all versions with version IDs, stages, and creation dates

Interactive mode (diff secret):
  Run 'secret-manager diff secret' without parameters for guided workflow:
  - Select a secret from the list
  - Select first version to compare (older)
  - Select second version to compare (newer)
  - View differences between the two versions

Interactive mode (get audit):
  Run 'secret-manager get audit' without parameters for guided workflow:
  - Select a secret from the list
  - View CloudTrail audit events showing who created/updated/deleted the secret

Global options are per-subcommand. Authentication uses 'aws sso login' automatically if needed.
`)
}

func getUsage() {
	fmt.Println(`secret-manager get: Retrieve secrets, check permissions, view version history, and audit trail

Usage:
  secret-manager get secrets          [OPTIONS]
  secret-manager get permissions      [OPTIONS]
  secret-manager get history          [OPTIONS]
  secret-manager get audit            [OPTIONS]

Subcommands:
  secrets          Retrieve a secret value (supports interactive mode)
  permissions      Check your read/write permissions for all secrets
  history          Show version history of a secret (supports interactive mode)
  audit            View audit trail from CloudTrail events (supports interactive mode)

OPTIONS for 'get secrets':
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --key KEY            Extract specific JSON key from the secret
  --version-stage VER  Version stage to fetch (default: AWSCURRENT)
  --interactive        Force interactive mode even if --secret-id is provided
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: json)

OPTIONS for 'get permissions':
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: table)

OPTIONS for 'get history':
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --interactive        Force interactive mode even if --secret-id is provided
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: table)

OPTIONS for 'get audit':
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --days N             Number of days to look back (1-90, default: 90)
  --event-type TYPE    Filter by event type: all|create|update|delete|restore (default: all)
  --interactive        Force interactive mode even if --secret-id is provided
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: table)

Interactive Mode:
  Run 'secret-manager get secrets' without --secret-id to browse and select
  secrets interactively using arrow keys. Use '/' to search/filter by name.

  Run 'secret-manager get history' without --secret-id to select a secret and
  view its version history with version IDs, stages, and creation dates.

  Run 'secret-manager get audit' without --secret-id to select a secret and
  view CloudTrail audit events showing who created/updated/deleted the secret.

Examples:
  # Interactive: Browse and select with arrow keys
  secret-manager get secrets --region us-east-1 --profile my-sso

  # Direct: Get entire secret as JSON
  secret-manager get secrets --secret-id my-app/database --region us-east-1 --profile my-sso

  # Extract a single key
  secret-manager get secrets --secret-id my-app/database --key PASSWORD --region us-east-1 --profile my-sso

  # Check your permissions (displays formatted table by default)
  secret-manager get permissions --region us-east-1 --profile my-sso

  # View version history interactively
  secret-manager get history --region us-east-1 --profile my-sso

  # View version history for specific secret
  secret-manager get history --secret-id my-app/database --region us-east-1 --profile my-sso

  # View audit trail interactively
  secret-manager get audit --region us-east-1 --profile my-sso

  # View audit trail for specific secret (last 90 days)
  secret-manager get audit --secret-id my-app/database --region us-east-1 --profile my-sso

  # View only update events for last 30 days
  secret-manager get audit --secret-id my-app/database --days 30 --event-type update --region us-east-1 --profile my-sso
`)
}

func setUsage() {
	fmt.Println(`secret-manager set: Create or update secret values

Usage:
  secret-manager set secret [OPTIONS]

Subcommands:
  secret           Create or update a secret value (supports interactive mode)

OPTIONS:
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --key KEY            JSON key to set/update (omit for interactive input)
  --value VALUE        Value to set for the key (omit for masked input)
  --create             Create the secret if it doesn't exist
  --interactive        Force interactive mode
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: json)

Interactive Mode:
  Run 'secret-manager set secret' without required parameters for a guided workflow:
  1. Select existing secret or create new one
  2. Choose to create new key or update existing key
  3. Enter key name and value (values are masked with *)

Examples:
  # Interactive: Guided workflow with prompts
  secret-manager set secret --region us-east-1 --profile my-sso

  # Direct: Update a specific key
  secret-manager set secret --secret-id my-app/config --key API_KEY --value "new-key" --region us-east-1 --profile my-sso

  # Create new secret with a key
  secret-manager set secret --secret-id my-app/new-secret --key USER --value alice --create --region us-east-1 --profile my-sso
`)
}

func createUsage() {
	fmt.Println(`secret-manager create: Create new secrets with key-value pairs

Usage:
  secret-manager create secret [OPTIONS]

Subcommands:
  secret           Create a new secret with one or more key-value pairs (supports interactive mode)

OPTIONS:
  --name NAME          Secret name (omit for interactive mode)
  --key KEY            JSON key to set (pair with --value, can be repeated)
  --value VALUE        Value for the corresponding key
  --interactive        Force interactive mode
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: json)

Interactive Mode:
  Run 'secret-manager create secret' without parameters for a guided workflow:
  1. Permission check - Verifies you have CreateSecret permission
  2. Enter secret name
  3. Enter key-value pairs (values are masked with *)
  4. Choose whether to add more keys (repeat until done)

Examples:
  # Interactive: Guided workflow with prompts
  secret-manager create secret --region us-east-1 --profile my-sso

  # Direct: Create secret with single key-value pair
  secret-manager create secret --name my-app/api --key API_KEY --value "secret-key-123" --region us-east-1 --profile my-sso

  # Direct: Create secret with multiple key-value pairs
  secret-manager create secret --name my-app/database --key HOST --value "db.example.com" --key PORT --value "5432" --key USER --value "admin" --region us-east-1 --profile my-sso

Note:
  The command checks for CreateSecret permission before proceeding.
  The secret is created with JSON format containing all specified key-value pairs.
`)
}

func unsetUsage() {
	fmt.Println(`secret-manager unset: Delete a key from a secret

Usage:
  secret-manager unset secret [OPTIONS]

Subcommands:
  secret           Delete a key from a secret (supports interactive mode)

OPTIONS:
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --key KEY            JSON key to delete (omit for interactive selection)
  --interactive        Force interactive mode
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: json)

Interactive Mode:
  Run 'secret-manager unset secret' without parameters for a guided workflow:
  1. Select a secret from the list
  2. Select a key to delete from that secret
  3. Confirm by re-typing the key name

Examples:
  # Interactive: Guided workflow with prompts and confirmation
  secret-manager unset secret --region us-east-1 --profile my-sso

  # Direct: Delete a specific key
  secret-manager unset secret --secret-id my-app/config --key OLD_API_KEY --region us-east-1 --profile my-sso

Note:
  This removes the specified key from the secret's JSON. The secret itself remains.
  Interactive mode requires you to re-type the key name to confirm deletion.
  If you want to delete the entire secret, use 'delete secret' instead.
`)
}

func deleteUsage() {
	fmt.Println(`secret-manager delete: Delete an entire secret

Usage:
  secret-manager delete secret [OPTIONS]

Subcommands:
  secret           Delete an entire secret (supports interactive mode)

OPTIONS:
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --interactive        Force interactive mode
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: json)

Interactive Mode:
  Run 'secret-manager delete secret' without parameters for a guided workflow:
  1. Select a secret from the list
  2. Confirm deletion

Examples:
  # Interactive: Guided workflow with prompts
  secret-manager delete secret --region us-east-1 --profile my-sso

  # Direct: Delete a specific secret
  secret-manager delete secret --secret-id my-app/old-config --region us-east-1 --profile my-sso

WARNING:
  This permanently deletes the entire secret and all its keys.
  AWS schedules the secret for deletion (default 30 days recovery window).
  If you only want to remove a specific key, use 'unset secret' instead.
`)
}

func diffUsage() {
	fmt.Println(`secret-manager diff: Compare two versions of a secret

Usage:
  secret-manager diff secret [OPTIONS]

Subcommands:
  secret           Compare two versions of a secret (supports interactive mode)

OPTIONS:
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --version1 VER       First version ID or stage (default: AWSPREVIOUS)
  --version2 VER       Second version ID or stage (default: AWSCURRENT)
  --interactive        Force interactive mode
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: table)

Interactive Mode:
  Run 'secret-manager diff secret' without parameters for a guided workflow:
  1. Select a secret from the list
  2. Select first version to compare
  3. Select second version to compare
  4. View differences

Examples:
  # Interactive: Guided workflow with version selection
  secret-manager diff secret --region us-east-1 --profile my-sso

  # Direct: Compare current with previous version
  secret-manager diff secret --secret-id my-app/config --region us-east-1 --profile my-sso

  # Direct: Compare specific versions
  secret-manager diff secret --secret-id my-app/config --version1 abc123 --version2 def456 --region us-east-1 --profile my-sso

  # Direct: Compare version stages
  secret-manager diff secret --secret-id my-app/config --version1 AWSPREVIOUS --version2 AWSCURRENT --region us-east-1 --profile my-sso

Note:
  For JSON secrets, diff shows key-by-key changes (added, removed, modified).
  For non-JSON secrets, diff shows line-by-line unified diff.
  Output symbols: + (added), - (removed), ~ (modified)
`)
}

func auditUsage() {
	fmt.Println(`secret-manager get audit: View audit trail from CloudTrail events

Usage:
  secret-manager get audit [OPTIONS]

Description:
  Shows who created, updated, or deleted a secret by querying AWS CloudTrail events.
  Displays the user/role, action performed, timestamp, source IP, and success status.

OPTIONS:
  --secret-id ID       Secret name or ARN (omit for interactive selection)
  --days N             Number of days to look back (1-90, default: 90)
  --event-type TYPE    Filter by event type: all|create|update|delete|restore (default: all)
  --interactive        Force interactive mode
  --profile PROFILE    AWS SSO profile name
  --region REGION      AWS region
  --output FORMAT      Output format: text|table|json (default: table)

Event Types:
  create    - CreateSecret events only
  update    - PutSecretValue and UpdateSecret events
  delete    - DeleteSecret events only
  restore   - RestoreSecret events only
  all       - All secret-related events (default)

Interactive Mode:
  Run 'secret-manager get audit' without --secret-id to select a secret
  interactively and view its audit trail.

Examples:
  # Interactive: Select a secret and view audit trail
  secret-manager get audit --region us-east-1 --profile my-sso

  # Direct: View all events for last 90 days (default)
  secret-manager get audit --secret-id my-app/config --region us-east-1 --profile my-sso

  # View only update events for last 30 days
  secret-manager get audit --secret-id my-app/config --days 30 --event-type update --region us-east-1 --profile my-sso

  # JSON output for programmatic parsing
  secret-manager get audit --secret-id my-app/config --output json --region us-east-1 --profile my-sso

Required Permissions:
  - cloudtrail:LookupEvents (to query CloudTrail events)
  - secretsmanager:DescribeSecret (to get secret ARN)

Note:
  CloudTrail events are retained for 90 days by default. For longer retention,
  configure a CloudTrail trail with S3 storage. Events show who performed actions,
  not the actual secret values (which are never logged in CloudTrail).
`)
}

func fatal(err error) error {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	return err
}

// ensureCredentials loads AWS config and validates with STS GetCallerIdentity.
// If credentials are missing/expired (e.g., SSO), it will run 'aws sso login' automatically and retry.
func ensureCredentials(ctx context.Context, profile, region string) (aws.Config, error) {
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

	cfg, err := load()
	if err != nil {
		// If loading failed, try SSO login then retry
		if err2 := runSSOLogin(ctx, profile); err2 != nil {
			return aws.Config{}, fmt.Errorf("load config failed: %w; SSO login also failed: %v", err, err2)
		}
		cfg, err = load()
		if err != nil {
			return aws.Config{}, fmt.Errorf("load config after SSO login failed: %w", err)
		}
	}

	// Validate credentials
	stsClient := sts.NewFromConfig(cfg)
	_, err = stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err == nil {
		return cfg, nil
	}

	// Attempt SSO login then retry once
	if err2 := runSSOLogin(ctx, profile); err2 != nil {
		return aws.Config{}, fmt.Errorf("credentials validation failed: %w; SSO login failed: %v", err, err2)
	}
	cfg, err = load()
	if err != nil {
		return aws.Config{}, fmt.Errorf("reload config after SSO login failed: %w", err)
	}
	// Recreate STS client with refreshed config
	stsClient = sts.NewFromConfig(cfg)
	_, err = stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return aws.Config{}, fmt.Errorf("credentials still invalid after SSO login: %w", err)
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
	// Ensure env propagates profile if provided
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

// listSecrets lists secrets and summarizes access based on resource policy principals.
func listSecrets(ctx context.Context, cfg aws.Config, output string, includePolicy bool) error {
	svc := secretsmanager.NewFromConfig(cfg)
	p := secretsmanager.NewListSecretsPaginator(svc, &secretsmanager.ListSecretsInput{})

	type item struct {
		Name             string     `json:"name"`
		ARN              string     `json:"arn"`
		RotationEnabled  bool       `json:"rotationEnabled"`
		KMSKeyID         string     `json:"kmsKeyId,omitempty"`
		AccessPrincipals []string   `json:"accessPrincipals,omitempty"`
		HasPolicy        bool       `json:"hasPolicy"`
		ResourcePolicy   string     `json:"resourcePolicy,omitempty"`
		UpdatedDate      *time.Time `json:"updatedDate,omitempty"`
		CreatedDate      *time.Time `json:"createdDate,omitempty"`
	}
	var rows []item

	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("list secrets failed: %w", err)
		}
		for _, s := range page.SecretList {
			it := item{
				Name:            aws.ToString(s.Name),
				ARN:             aws.ToString(s.ARN),
				RotationEnabled: s.RotationEnabled != nil && *s.RotationEnabled,
				KMSKeyID:        aws.ToString(s.KmsKeyId),
				UpdatedDate:     s.LastChangedDate,
				CreatedDate:     s.CreatedDate,
			}
			// Access policy
			polOut, err := svc.GetResourcePolicy(ctx, &secretsmanager.GetResourcePolicyInput{
				SecretId: s.ARN,
			})
			if err == nil && polOut.ResourcePolicy != nil && len(*polOut.ResourcePolicy) > 0 {
				it.HasPolicy = true
				if output == "json" && includePolicy {
					it.ResourcePolicy = *polOut.ResourcePolicy
				}
				it.AccessPrincipals = parsePrincipalsFromPolicy(*polOut.ResourcePolicy)
			}
			rows = append(rows, it)
		}
	}

	switch strings.ToLower(output) {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	case "table":
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tARN(suffix)\tROTATION\tKMS KEY(suffix)\tACCESS PRINCIPALS")
		for _, r := range rows {
			arnShort := shortArn(r.ARN)
			kmsShort := shortKMS(r.KMSKeyID)
			access := "none"
			if len(r.AccessPrincipals) > 0 {
				access = strings.Join(r.AccessPrincipals, ",")
			}
			fmt.Fprintf(w, "%s\t%s\t%t\t%s\t%s\n", r.Name, arnShort, r.RotationEnabled, kmsShort, access)
		}
		_ = w.Flush()
		return nil
	case "text":
		// Simple text list of secret names
		for _, r := range rows {
			fmt.Println(r.Name)
		}
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

func getSecret(ctx context.Context, cfg aws.Config, secretID, key, versionStage, output, profile, region string) error {
	svc := secretsmanager.NewFromConfig(cfg)
	in := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	}
	if strings.TrimSpace(versionStage) != "" {
		in.VersionStage = aws.String(versionStage)
	}
	out, err := svc.GetSecretValue(ctx, in)
	if err != nil {
		return fmt.Errorf("get secret value failed: %w", err)
	}

	// Build sharable command
	sharableCmd := "./secret-manager get secrets --secret-id " + secretID
	if key != "" {
		sharableCmd += " --key " + key
	}
	if versionStage != "" && versionStage != "AWSCURRENT" {
		sharableCmd += " --version-stage " + versionStage
	}
	if region != "" {
		sharableCmd += " --region " + region
	}
	if profile != "" {
		sharableCmd += " --profile " + profile
	}

	// Prefer SecretString
	if out.SecretString != nil {
		s := *out.SecretString
		if key != "" {
			var m map[string]interface{}
			if err := json.Unmarshal([]byte(s), &m); err != nil {
				return fmt.Errorf("secret is not valid JSON, cannot select key %q", key)
			}
			val, ok := m[key]
			if !ok {
				return fmt.Errorf("key %q not found", key)
			}
			switch strings.ToLower(output) {
			case "json":
				resp := map[string]interface{}{
					"secretId":        secretID,
					"key":             key,
					"value":           val,
					"sharableCommand": sharableCmd,
				}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(resp)
			case "table":
				// Formatted table output
				fmt.Println("┌─────────────────────────────────────────")
				fmt.Printf("│ Secret ID: %s\n", secretID)
				fmt.Printf("│ Key:       %s\n", key)
				fmt.Print("│ Value:     ")
				if str, ok := val.(string); ok {
					fmt.Println(str)
				} else {
					b, _ := json.Marshal(val)
					fmt.Println(string(b))
				}
				fmt.Println("├─────────────────────────────────────────")
				fmt.Printf("│ 📋 Sharable command:\n")
				fmt.Printf("│ %s\n", sharableCmd)
				fmt.Println("└─────────────────────────────────────────")
				return nil
			case "text":
				// Raw value only
				if str, ok := val.(string); ok {
					fmt.Println(str)
				} else {
					b, _ := json.Marshal(val)
					fmt.Println(string(b))
				}
				fmt.Fprintf(os.Stderr, "\n# Sharable command: %s\n", sharableCmd)
				return nil
			default:
				return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
			}
		}
		// No key, print entire secret
		switch strings.ToLower(output) {
		case "json":
			resp := map[string]interface{}{
				"secretId":        secretID,
				"value":           tryParseJSON(s),
				"sharableCommand": sharableCmd,
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp)
		case "table":
			// Formatted table output
			fmt.Println("┌─────────────────────────────────────────")
			fmt.Printf("│ Secret ID: %s\n", secretID)
			fmt.Println("│ Value:")
			// Indent the value for readability
			lines := strings.Split(s, "\n")
			for _, line := range lines {
				fmt.Printf("│   %s\n", line)
			}
			fmt.Println("├─────────────────────────────────────────")
			fmt.Printf("│ 📋 Sharable command:\n")
			fmt.Printf("│ %s\n", sharableCmd)
			fmt.Println("└─────────────────────────────────────────")
			return nil
		case "text":
			// Raw value only
			fmt.Println(s)
			fmt.Fprintf(os.Stderr, "\n# Sharable command: %s\n", sharableCmd)
			return nil
		default:
			return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
		}
	}

	// Binary secret
	if len(out.SecretBinary) > 0 {
		encoded := base64.StdEncoding.EncodeToString(out.SecretBinary)
		switch strings.ToLower(output) {
		case "json":
			resp := map[string]interface{}{
				"secretId":        secretID,
				"binaryBase64":    encoded,
				"length":          len(out.SecretBinary),
				"sharableCommand": sharableCmd,
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp)
		case "table":
			// Formatted table output for binary
			fmt.Println("┌─────────────────────────────────────────")
			fmt.Printf("│ Secret ID: %s\n", secretID)
			fmt.Printf("│ Type:      Binary\n")
			fmt.Printf("│ Length:    %d bytes\n", len(out.SecretBinary))
			fmt.Printf("│ Base64:    %s\n", encoded)
			fmt.Println("├─────────────────────────────────────────")
			fmt.Printf("│ 📋 Sharable command:\n")
			fmt.Printf("│ %s\n", sharableCmd)
			fmt.Println("└─────────────────────────────────────────")
			return nil
		case "text":
			// Raw base64 value only
			fmt.Println(encoded)
			fmt.Fprintf(os.Stderr, "\n# Sharable command: %s\n", sharableCmd)
			return nil
		default:
			return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
		}
	}

	fmt.Println("")
	return nil
}

func setSecret(ctx context.Context, cfg aws.Config, secretID, key, value string, create bool, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)

	// Try to get current secret
	current, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		// If not found and create requested, create secret
		var rnfe *smt.ResourceNotFoundException
		if errors.As(err, &rnfe) || strings.Contains(strings.ToLower(err.Error()), "resource not found") {
			if !create {
				return fmt.Errorf("secret %q does not exist (use --create to create it)", secretID)
			}
			initial := map[string]string{key: value}
			b, _ := json.Marshal(initial)
			out, err2 := svc.CreateSecret(ctx, &secretsmanager.CreateSecretInput{
				Name:         aws.String(secretID),
				SecretString: aws.String(string(b)),
			})
			if err2 != nil {
				return fmt.Errorf("create secret failed: %w", err2)
			}
			switch strings.ToLower(output) {
			case "json":
				resp := map[string]interface{}{
					"secretId":  secretID,
					"arn":       aws.ToString(out.ARN),
					"versionId": aws.ToString(out.VersionId),
					"created":   true,
				}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(resp)
			case "table":
				// Formatted table output
				fmt.Println("┌─────────────────────────────────────────")
				fmt.Printf("│ ✓ Created secret: %s\n", secretID)
				fmt.Printf("│ ARN:        %s\n", aws.ToString(out.ARN))
				fmt.Printf("│ Version ID: %s\n", aws.ToString(out.VersionId))
				fmt.Println("└─────────────────────────────────────────")
				return nil
			case "text":
				// Simple confirmation
				fmt.Printf("Created secret %s\n", secretID)
				return nil
			default:
				return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
			}
		}
		// Other error
		return fmt.Errorf("get secret value failed: %w", err)
	}

	if current.SecretString == nil {
		return fmt.Errorf("secret %q does not contain a JSON string; refusing to overwrite binary/empty secret", secretID)
	}

	// Parse existing JSON, or initialize empty map if invalid
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(*current.SecretString), &m); err != nil || m == nil {
		m = map[string]interface{}{}
	}
	m[key] = value

	newValBytes, _ := json.Marshal(m)
	putOut, err := svc.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:     aws.String(secretID),
		SecretString: aws.String(string(newValBytes)),
	})
	if err != nil {
		return fmt.Errorf("put secret value failed: %w", err)
	}

	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"secretId":   secretID,
			"versionId":  aws.ToString(putOut.VersionId),
			"updatedKey": key,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	case "table":
		// Formatted table output
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ ✓ Updated secret: %s\n", secretID)
		fmt.Printf("│ Key:        %s\n", key)
		fmt.Printf("│ Version ID: %s\n", aws.ToString(putOut.VersionId))
		fmt.Println("└─────────────────────────────────────────")
		return nil
	case "text":
		// Simple confirmation
		fmt.Printf("Updated %s: set %s\n", secretID, key)
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// createSecret creates a new secret with multiple key-value pairs
func createSecret(ctx context.Context, cfg aws.Config, secretName string, kvPairs map[string]string, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)
	iamClient := iam.NewFromConfig(cfg)
	stsClient := sts.NewFromConfig(cfg)

	// Get current identity for permission check
	identity, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return fmt.Errorf("failed to get caller identity: %w", err)
	}

	currentUserArn := aws.ToString(identity.Arn)
	currentAccount := aws.ToString(identity.Account)

	// Convert assumed-role ARN to role ARN for policy simulator
	policySourceArn := currentUserArn
	if strings.Contains(currentUserArn, "assumed-role") {
		parts := strings.Split(currentUserArn, "/")
		if len(parts) >= 2 {
			roleName := parts[1]
			policySourceArn = fmt.Sprintf("arn:aws:iam::%s:role/%s", currentAccount, roleName)
		}
	}

	// Check if user has permission to create secrets
	canCreate, err := simulatePermission(ctx, iamClient, policySourceArn, "secretsmanager:CreateSecret", "*")
	if err != nil || !canCreate {
		return fmt.Errorf("you do not have permission to create secrets. Please check your IAM permissions")
	}

	// Convert key-value pairs to JSON
	secretData, err := json.Marshal(kvPairs)
	if err != nil {
		return fmt.Errorf("failed to marshal secret data: %w", err)
	}

	// Create the secret
	result, err := svc.CreateSecret(ctx, &secretsmanager.CreateSecretInput{
		Name:         aws.String(secretName),
		SecretString: aws.String(string(secretData)),
	})
	if err != nil {
		return fmt.Errorf("create secret failed: %w", err)
	}

	// Output results
	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"secretName": secretName,
			"arn":        aws.ToString(result.ARN),
			"versionId":  aws.ToString(result.VersionId),
			"keys":       getKeys(kvPairs),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	case "table":
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ ✓ Created secret: %s\n", secretName)
		fmt.Printf("│ ARN:        %s\n", aws.ToString(result.ARN))
		fmt.Printf("│ Version ID: %s\n", aws.ToString(result.VersionId))
		fmt.Printf("│ Keys:       %s\n", strings.Join(getKeys(kvPairs), ", "))
		fmt.Println("└─────────────────────────────────────────")
		return nil
	case "text":
		fmt.Printf("Created secret %s with %d keys\n", secretName, len(kvPairs))
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// parseKeyValuePairs parses --key and --value pairs from command line args
func parseKeyValuePairs(args []string) (map[string]string, error) {
	kvPairs := make(map[string]string)

	for i := 0; i < len(args); i++ {
		if args[i] == "--key" {
			if i+3 >= len(args) || args[i+2] != "--value" {
				return nil, fmt.Errorf("--key must be followed by a key name and --value <value>")
			}
			key := args[i+1]
			value := args[i+3]
			kvPairs[key] = value
			i += 3 // Skip key name, --value, and value
		}
	}

	return kvPairs, nil
}

// interactiveCreateSecret provides interactive workflow for creating a new secret
func interactiveCreateSecret(ctx context.Context, cfg aws.Config) (string, map[string]string, error) {
	iamClient := iam.NewFromConfig(cfg)
	stsClient := sts.NewFromConfig(cfg)

	// Get current identity for permission check
	identity, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", nil, fmt.Errorf("failed to get caller identity: %w", err)
	}

	currentUserArn := aws.ToString(identity.Arn)
	currentAccount := aws.ToString(identity.Account)

	// Convert assumed-role ARN to role ARN for policy simulator
	policySourceArn := currentUserArn
	if strings.Contains(currentUserArn, "assumed-role") {
		parts := strings.Split(currentUserArn, "/")
		if len(parts) >= 2 {
			roleName := parts[1]
			policySourceArn = fmt.Sprintf("arn:aws:iam::%s:role/%s", currentAccount, roleName)
		}
	}

	// Check if user has permission to create secrets
	canCreate, err := simulatePermission(ctx, iamClient, policySourceArn, "secretsmanager:CreateSecret", "*")
	if err != nil || !canCreate {
		return "", nil, fmt.Errorf("you do not have permission to create secrets. Please check your IAM permissions")
	}

	// State machine for steps
	step := 1
	var secretName string
	kvPairs := make(map[string]string)
	var lastKey string

	for {
		switch step {
		case 1: // Prompt for secret name
			secretName, err = promptForInput("Enter secret name (leave empty to cancel)", false)
			if err != nil {
				return "", nil, err
			}
			if strings.TrimSpace(secretName) == "" {
				return "", nil, fmt.Errorf("secret creation cancelled")
			}
			step = 2

		case 2: // Prompt for key
			key, err := promptForInput("Enter key name (leave empty to go back)", false)
			if err != nil {
				return "", nil, err
			}
			if strings.TrimSpace(key) == "" {
				if len(kvPairs) == 0 {
					step = 1 // Go back to secret name
					continue
				} else {
					// Go back to "add another?" prompt
					step = 4
					continue
				}
			}
			lastKey = key
			step = 3

		case 3: // Prompt for value
			value, err := promptForInput(fmt.Sprintf("Enter value for '%s' (leave empty to go back)", lastKey), true)
			if err != nil {
				return "", nil, err
			}
			if strings.TrimSpace(value) == "" {
				step = 2 // Go back to key entry
				continue
			}
			kvPairs[lastKey] = value
			step = 4

		case 4: // Ask if user wants to add more keys
			if len(kvPairs) == 0 {
				step = 2 // Need at least one key
				continue
			}

			addMore := promptui.Select{
				Label: "Add another key?",
				Items: []string{"Yes", "No", "← Go Back"},
			}

			idx, _, err := addMore.Run()
			if err != nil {
				return "", nil, fmt.Errorf("selection cancelled: %w", err)
			}

			if idx == 0 { // Yes
				step = 2
			} else if idx == 1 { // No - done!
				return secretName, kvPairs, nil
			} else { // Go back
				// Remove last key and go back to key entry
				if len(kvPairs) > 0 {
					delete(kvPairs, lastKey)
				}
				step = 2
			}
		}
	}
}

// getKeys returns sorted list of keys from a map
func getKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// getPermissions checks and displays permissions for secrets
func getPermissions(ctx context.Context, cfg aws.Config, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)
	stsClient := sts.NewFromConfig(cfg)
	iamClient := iam.NewFromConfig(cfg)

	// Get current identity
	identity, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return fmt.Errorf("failed to get caller identity: %w", err)
	}

	currentUserArn := aws.ToString(identity.Arn)
	currentAccount := aws.ToString(identity.Account)

	// Convert assumed-role ARN to role ARN for policy simulator
	// Assumed role ARN: arn:aws:sts::123456789012:assumed-role/RoleName/session-name
	// Role ARN:         arn:aws:iam::123456789012:role/RoleName
	policySourceArn := currentUserArn
	if strings.Contains(currentUserArn, "assumed-role") {
		parts := strings.Split(currentUserArn, "/")
		if len(parts) >= 2 {
			roleName := parts[1]
			// Convert from sts assumed-role to iam role ARN
			policySourceArn = fmt.Sprintf("arn:aws:iam::%s:role/%s", currentAccount, roleName)
		}
	}

	// List all secrets
	p := secretsmanager.NewListSecretsPaginator(svc, &secretsmanager.ListSecretsInput{})

	type permissionInfo struct {
		SecretName     string `json:"secretName"`
		SecretARN      string `json:"secretArn"`
		CanRead        bool   `json:"canRead"`
		CanWrite       bool   `json:"canWrite"`
		ReadError      string `json:"readError,omitempty"`
		ResourcePolicy bool   `json:"hasResourcePolicy"`
	}

	var results []permissionInfo
	canCreate := false

	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("list secrets failed: %w", err)
		}

		for _, s := range page.SecretList {
			info := permissionInfo{
				SecretName: aws.ToString(s.Name),
				SecretARN:  aws.ToString(s.ARN),
				CanRead:    false,
				CanWrite:   false,
			}

			// Test read access
			_, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: s.ARN,
			})
			if err == nil {
				info.CanRead = true
			} else {
				info.ReadError = err.Error()
			}

			// Check for resource policy
			polOut, err := svc.GetResourcePolicy(ctx, &secretsmanager.GetResourcePolicyInput{
				SecretId: s.ARN,
			})
			if err == nil && polOut.ResourcePolicy != nil && len(*polOut.ResourcePolicy) > 0 {
				info.ResourcePolicy = true
			}

			// Use IAM Policy Simulator to check write permission
			writeAllowed, err := simulatePermission(ctx, iamClient, policySourceArn, "secretsmanager:PutSecretValue", info.SecretARN)
			if err == nil {
				info.CanWrite = writeAllowed
			}

			results = append(results, info)
		}
	}

	// Use IAM Policy Simulator to check create permission
	// Simulate against a wildcard resource since CreateSecret doesn't require a specific ARN
	createAllowed, err := simulatePermission(ctx, iamClient, policySourceArn, "secretsmanager:CreateSecret", "*")
	if err == nil {
		canCreate = createAllowed
	}

	// Output results
	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"identity":      currentUserArn,
			"account":       currentAccount,
			"canCreate":     canCreate,
			"secretsAccess": results,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	case "table":
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ Identity: %s\n", currentUserArn)
		fmt.Printf("│ Account:  %s\n", currentAccount)
		fmt.Printf("│ Can Create Secrets: %v\n", canCreate)
		fmt.Println("├─────────────────────────────────────────")
		fmt.Println("│ Secret Permissions:")
		fmt.Println("└─────────────────────────────────────────")
		fmt.Println()

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "SECRET NAME\tCAN READ\tCAN WRITE\tNOTES")
		for _, r := range results {
			read := "✓"
			if !r.CanRead {
				read = "✗"
			}
			write := "✓"
			if !r.CanWrite {
				write = "✗"
			}
			notes := ""
			if r.ResourcePolicy {
				notes = "has policy"
			}
			if r.ReadError != "" {
				notes = "access denied"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.SecretName, read, write, notes)
		}
		_ = w.Flush()
		return nil
	case "text":
		// Simple text output
		fmt.Printf("Identity: %s\n", currentUserArn)
		fmt.Printf("Can create secrets: %v\n", canCreate)
		fmt.Println("\nSecrets:")
		for _, r := range results {
			read := "no"
			if r.CanRead {
				read = "yes"
			}
			write := "no"
			if r.CanWrite {
				write = "yes"
			}
			fmt.Printf("%s - read:%s write:%s\n", r.SecretName, read, write)
		}
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// simulatePermission uses IAM Policy Simulator to check if a principal has a specific permission
// Note: Policy Simulator has limitations with assumed roles and temporary credentials
func simulatePermission(ctx context.Context, iamClient *iam.Client, principalArn, action, resourceArn string) (bool, error) {
	input := &iam.SimulatePrincipalPolicyInput{
		PolicySourceArn: aws.String(principalArn),
		ActionNames:     []string{action},
		ResourceArns:    []string{resourceArn},
	}

	result, err := iamClient.SimulatePrincipalPolicy(ctx, input)
	if err != nil {
		// Policy simulator often fails with assumed roles - this is a known AWS limitation
		// Return error so caller can handle gracefully
		return false, fmt.Errorf("policy simulation failed (common with SSO/assumed roles): %w", err)
	}

	if len(result.EvaluationResults) == 0 {
		return false, nil
	}

	// Check if the action is allowed
	evalResult := result.EvaluationResults[0]

	// For debugging: check why it was denied
	if evalResult.EvalDecision != iamtypes.PolicyEvaluationDecisionTypeAllowed {
		// Decision could be: allowed, explicitDeny, implicitDeny
		// With assumed roles, we often get implicitDeny even when actual permissions exist
		return false, nil
	}

	return true, nil
}

// parsePrincipalsFromPolicy extracts a short list of principal identifiers from a resource policy JSON.
func parsePrincipalsFromPolicy(policy string) []string {
	type statement struct {
		Effect    any `json:"Effect"`
		Principal any `json:"Principal"`
	}
	type policyDoc struct {
		Version   string      `json:"Version"`
		Statement interface{} `json:"Statement"`
	}
	var doc policyDoc
	_ = json.Unmarshal([]byte(policy), &doc)

	var stmts []statement
	switch v := doc.Statement.(type) {
	case []interface{}:
		for _, s := range v {
			if m, ok := s.(map[string]interface{}); ok {
				stmts = append(stmts, statement{Effect: m["Effect"], Principal: m["Principal"]})
			}
		}
	case map[string]interface{}:
		stmts = append(stmts, statement{Effect: v["Effect"], Principal: v["Principal"]})
	}

	seen := map[string]struct{}{}
	var out []string
	for _, st := range stmts {
		for _, p := range extractPrincipals(st.Principal) {
			if _, ok := seen[p]; !ok {
				seen[p] = struct{}{}
				out = append(out, p)
			}
		}
	}
	if len(out) == 0 {
		return out
	}
	// Limit to a handful to keep table concise
	if len(out) > 6 {
		return append(out[:6], "…")
	}
	return out
}

func extractPrincipals(p any) []string {
	var out []string
	switch v := p.(type) {
	case string:
		out = append(out, v)
	case map[string]interface{}:
		for k, vv := range v {
			switch vv2 := vv.(type) {
			case string:
				out = append(out, fmt.Sprintf("%s:%s", k, vv2))
			case []interface{}:
				for _, it := range vv2 {
					if s, ok := it.(string); ok {
						out = append(out, fmt.Sprintf("%s:%s", k, s))
					}
				}
			}
		}
	case []interface{}:
		for _, it := range v {
			if s, ok := it.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

func shortArn(arn string) string {
	if arn == "" {
		return ""
	}
	parts := strings.Split(arn, ":")
	last := parts[len(parts)-1]
	if i := strings.LastIndex(last, "-"); i >= 0 && len(last) > i+1 {
		last = last[i+1:]
	}
	if len(last) > 12 {
		return last[len(last)-12:]
	}
	return last
}

func shortKMS(k string) string {
	if k == "" {
		return ""
	}
	if i := strings.LastIndex(k, "/"); i >= 0 && len(k) > i+1 {
		k = k[i+1:]
	}
	if len(k) > 8 {
		return k[len(k)-8:]
	}
	return k
}

func tryParseJSON(s string) interface{} {
	var v interface{}
	if json.Unmarshal([]byte(s), &v) == nil {
		return v
	}
	return s
}

// interactiveSelectSecret fetches secrets and presents an interactive list for selection
func interactiveSelectSecret(ctx context.Context, cfg aws.Config) (string, error) {
	svc := secretsmanager.NewFromConfig(cfg)
	p := secretsmanager.NewListSecretsPaginator(svc, &secretsmanager.ListSecretsInput{})

	type secretItem struct {
		Name string
		ARN  string
	}
	var secrets []secretItem

	fmt.Fprintln(os.Stderr, "Loading secrets...")
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return "", fmt.Errorf("list secrets failed: %w", err)
		}
		for _, s := range page.SecretList {
			secrets = append(secrets, secretItem{
				Name: aws.ToString(s.Name),
				ARN:  aws.ToString(s.ARN),
			})
		}
	}

	if len(secrets) == 0 {
		return "", fmt.Errorf("no secrets found in the region")
	}

	// Create templates for the prompt
	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}",
		Active:   "\U0001F449 {{ .Name | cyan }}",
		Inactive: "  {{ .Name | white }}",
		Selected: "\U00002705 {{ .Name | green }}",
		Details: `
--------- Secret Details ----------
{{ "Name:" | faint }}	{{ .Name }}
{{ "ARN:" | faint }}	{{ .ARN }}`,
	}

	searcher := func(input string, index int) bool {
		secret := secrets[index]
		name := strings.Replace(strings.ToLower(secret.Name), " ", "", -1)
		input = strings.Replace(strings.ToLower(input), " ", "", -1)
		return strings.Contains(name, input)
	}

	prompt := promptui.Select{
		Label:     "Select a secret (use ↑↓ arrows, / to search)",
		Items:     secrets,
		Templates: templates,
		Size:      10,
		Searcher:  searcher,
	}

	i, _, err := prompt.Run()
	if err != nil {
		return "", fmt.Errorf("selection cancelled or failed: %w", err)
	}

	return secrets[i].Name, nil
}

// interactiveSetSecret provides an interactive flow for setting secret values
func interactiveSetSecret(ctx context.Context, cfg aws.Config, secretID, key, value string, createSecret bool) (string, string, string, bool, error) {
	svc := secretsmanager.NewFromConfig(cfg)

	// State machine for steps
	step := 1
	if strings.TrimSpace(secretID) != "" {
		step = 2 // Skip step 1 if secret already provided
	}

	var existingKeys []string
	var secretExists bool

	for {
		switch step {
		case 1: // Select or create secret
			secretID, createSecret = interactiveSelectOrCreateSecret(ctx, cfg)
			if secretID == "" {
				return "", "", "", false, fmt.Errorf("no secret selected")
			}
			step = 2

		case 2: // Fetch existing keys and determine action
			existingKeys = nil
			secretExists = false

			if !createSecret {
				current, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
					SecretId: aws.String(secretID),
				})
				if err == nil && current.SecretString != nil {
					secretExists = true
					var m map[string]interface{}
					if json.Unmarshal([]byte(*current.SecretString), &m) == nil {
						for k := range m {
							existingKeys = append(existingKeys, k)
						}
					}
				}
			}
			step = 3

		case 3: // Select action or key
			if secretExists && len(existingKeys) > 0 {
				// Ask: create new or update existing
				actionItems := []string{"Create a new key", "Update an existing key", "← Go Back"}
				actionPrompt := promptui.Select{
					Label: "What would you like to do?",
					Items: actionItems,
				}
				actionIdx, _, err := actionPrompt.Run()
				if err != nil {
					return "", "", "", false, fmt.Errorf("action selection cancelled: %w", err)
				}

				if actionIdx == 2 { // Go back
					step = 1
					secretID = ""
					continue
				}

				if actionIdx == 0 {
					// Create new key
					key, err = promptForInput("Enter new key name (leave empty to go back)", false)
					if err != nil {
						return "", "", "", false, err
					}
					if strings.TrimSpace(key) == "" {
						continue // Stay on step 3
					}
				} else {
					// Update existing key
					keyItems := append(existingKeys, "← Go Back")
					keyPrompt := promptui.Select{
						Label: "Select key to update",
						Items: keyItems,
					}
					keyIdx, _, err := keyPrompt.Run()
					if err != nil {
						return "", "", "", false, fmt.Errorf("key selection cancelled: %w", err)
					}
					if keyIdx == len(existingKeys) { // Go back
						continue // Stay on step 3
					}
					key = existingKeys[keyIdx]
				}
			} else {
				// Secret doesn't exist or has no keys, prompt for new key name
				key, err := promptForInput("Enter key name (leave empty to go back)", false)
				if err != nil {
					return "", "", "", false, err
				}
				if strings.TrimSpace(key) == "" {
					step = 1
					secretID = ""
					continue
				}
				if !secretExists {
					createSecret = true
				}
			}
			step = 4

		case 4: // Get the value
			value, err := promptForInput(fmt.Sprintf("Enter value for key '%s' (leave empty to go back)", key), true)
			if err != nil {
				return "", "", "", false, err
			}
			if strings.TrimSpace(value) == "" {
				step = 3
				key = ""
				continue
			}
			// Done!
			return secretID, key, value, createSecret, nil
		}
	}
}

// ErrGoBack is returned when user wants to go back in interactive flow
var ErrGoBack = fmt.Errorf("go back")

// interactiveSelectOrCreateSecret allows selecting an existing secret or creating a new one
func interactiveSelectOrCreateSecret(ctx context.Context, cfg aws.Config) (string, bool) {
	svc := secretsmanager.NewFromConfig(cfg)
	p := secretsmanager.NewListSecretsPaginator(svc, &secretsmanager.ListSecretsInput{})

	type secretItem struct {
		Name       string
		IsNewItem  bool
		IsBackItem bool
	}
	var secrets []secretItem

	// Add "Create new secret" option
	secrets = append(secrets, secretItem{Name: "➕ Create a new secret", IsNewItem: true})

	fmt.Fprintln(os.Stderr, "Loading secrets...")
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to load secrets: %v\n", err)
			break
		}
		for _, s := range page.SecretList {
			secrets = append(secrets, secretItem{
				Name:      aws.ToString(s.Name),
				IsNewItem: false,
			})
		}
	}

	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}",
		Active:   "\U0001F449 {{ .Name | cyan }}",
		Inactive: "  {{ .Name | white }}",
		Selected: "\U00002705 {{ .Name | green }}",
	}

	prompt := promptui.Select{
		Label:     "Select a secret or create new (use ↑↓ arrows, Ctrl+C to cancel)",
		Items:     secrets,
		Templates: templates,
		Size:      10,
	}

	i, _, err := prompt.Run()
	if err != nil {
		return "", false
	}

	if secrets[i].IsNewItem {
		// Create new secret
		newName, err := promptForInput("Enter new secret name (leave empty to go back)", false)
		if err != nil {
			return "", false
		}
		if strings.TrimSpace(newName) == "" {
			// Go back
			return interactiveSelectOrCreateSecret(ctx, cfg)
		}
		return newName, true
	}

	return secrets[i].Name, false
}

// promptForInput prompts user for text input
func promptForInput(label string, isSensitive bool) (string, error) {
	prompt := promptui.Prompt{
		Label: label,
	}

	if isSensitive {
		prompt.Mask = '*'
	}

	result, err := prompt.Run()
	if err != nil {
		return "", fmt.Errorf("input cancelled: %w", err)
	}

	return strings.TrimSpace(result), nil
}

// interactiveUnsetSecret provides an interactive flow for unsetting (deleting) a key from a secret
func interactiveUnsetSecret(ctx context.Context, cfg aws.Config, secretID, key string) (string, string, error) {
	svc := secretsmanager.NewFromConfig(cfg)

	// State machine for steps
	step := 1
	if strings.TrimSpace(secretID) != "" {
		step = 2 // Skip step 1 if secret already provided
	}

	var existingKeys []string

	for {
		switch step {
		case 1: // Select secret
			selectedSecret, err := interactiveSelectSecret(ctx, cfg)
			if err != nil {
				return "", "", err
			}
			secretID = selectedSecret
			step = 2

		case 2: // Fetch existing keys
			current, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(secretID),
			})
			if err != nil {
				return "", "", fmt.Errorf("failed to get secret value: %w", err)
			}

			if current.SecretString == nil {
				return "", "", fmt.Errorf("secret %q does not contain a JSON string; cannot unset keys from binary/empty secret", secretID)
			}

			var m map[string]interface{}
			if err := json.Unmarshal([]byte(*current.SecretString), &m); err != nil {
				return "", "", fmt.Errorf("secret is not valid JSON: %w", err)
			}

			existingKeys = nil
			for k := range m {
				existingKeys = append(existingKeys, k)
			}

			if len(existingKeys) == 0 {
				return "", "", fmt.Errorf("secret %q has no keys to delete", secretID)
			}

			step = 3

		case 3: // Select key to delete
			keyItems := append(existingKeys, "← Go Back")
			keyPrompt := promptui.Select{
				Label: "Select key to delete",
				Items: keyItems,
			}
			keyIdx, _, err := keyPrompt.Run()
			if err != nil {
				return "", "", fmt.Errorf("key selection cancelled: %w", err)
			}

			if keyIdx == len(existingKeys) { // Go back
				step = 1
				secretID = ""
				continue
			}

			key = existingKeys[keyIdx]

			// Check if this is the last key
			if len(existingKeys) == 1 {
				return "", "", fmt.Errorf("cannot delete the last key from secret %q. Use 'delete secret' to delete the entire secret", secretID)
			}

			step = 4

		case 4: // Confirm by re-typing the key name
			confirmation, err := promptForInput(fmt.Sprintf("⚠️  To confirm deletion, re-type the key name '%s' (leave empty to go back)", key), false)
			if err != nil {
				return "", "", err
			}

			if strings.TrimSpace(confirmation) == "" {
				// Go back to key selection
				step = 3
				key = ""
				continue
			}

			if confirmation != key {
				fmt.Fprintln(os.Stderr, "✗ Key name does not match. Please try again.")
				// Stay on step 4 to retry
				continue
			}

			// Confirmed! Done!
			return secretID, key, nil
		}
	}
}

// interactiveDeleteSecret provides an interactive flow for deleting an entire secret
func interactiveDeleteSecret(ctx context.Context, cfg aws.Config, secretID string) (string, error) {
	// State machine for steps
	step := 1
	if strings.TrimSpace(secretID) != "" {
		step = 2 // Skip step 1 if secret already provided
	}

	for {
		switch step {
		case 1: // Select secret
			selectedSecret, err := interactiveSelectSecret(ctx, cfg)
			if err != nil {
				return "", err
			}
			secretID = selectedSecret
			step = 2

		case 2: // Confirm deletion
			confirmItems := []string{
				fmt.Sprintf("Yes, delete secret '%s'", secretID),
				"No, cancel",
				"← Go Back",
			}
			confirmPrompt := promptui.Select{
				Label: fmt.Sprintf("⚠️  Are you sure you want to delete the entire secret '%s'?", secretID),
				Items: confirmItems,
			}
			confirmIdx, _, err := confirmPrompt.Run()
			if err != nil {
				return "", fmt.Errorf("confirmation cancelled: %w", err)
			}

			if confirmIdx == 0 { // Yes, delete
				return secretID, nil
			} else if confirmIdx == 1 { // No, cancel
				return "", fmt.Errorf("secret deletion cancelled by user")
			} else { // Go back
				step = 1
				secretID = ""
				continue
			}
		}
	}
}

// unsetSecret removes a key from a secret
func unsetSecret(ctx context.Context, cfg aws.Config, secretID, key string, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)

	// Get current secret value
	current, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return fmt.Errorf("get secret value failed: %w", err)
	}

	if current.SecretString == nil {
		return fmt.Errorf("secret %q does not contain a JSON string; cannot unset keys from binary/empty secret", secretID)
	}

	// Parse existing JSON
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(*current.SecretString), &m); err != nil {
		return fmt.Errorf("secret is not valid JSON: %w", err)
	}

	// Check if key exists
	if _, exists := m[key]; !exists {
		return fmt.Errorf("key %q not found in secret %q", key, secretID)
	}

	// Remove the key
	delete(m, key)

	// Check if there are remaining keys
	if len(m) == 0 {
		return fmt.Errorf("cannot remove last key from secret. Use 'delete secret' to delete the entire secret")
	}

	// Update secret with modified JSON
	newValBytes, _ := json.Marshal(m)
	putOut, err := svc.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:     aws.String(secretID),
		SecretString: aws.String(string(newValBytes)),
	})
	if err != nil {
		return fmt.Errorf("put secret value failed: %w", err)
	}

	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"secretId":   secretID,
			"versionId":  aws.ToString(putOut.VersionId),
			"deletedKey": key,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	case "table":
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ ✓ Deleted key from secret: %s\n", secretID)
		fmt.Printf("│ Key:        %s\n", key)
		fmt.Printf("│ Version ID: %s\n", aws.ToString(putOut.VersionId))
		fmt.Println("└─────────────────────────────────────────")
		return nil
	case "text":
		fmt.Printf("Deleted key %s from secret %s\n", key, secretID)
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// deleteSecret deletes an entire secret
func deleteSecret(ctx context.Context, cfg aws.Config, secretID string, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)

	// Delete the secret (with default 30-day recovery window)
	result, err := svc.DeleteSecret(ctx, &secretsmanager.DeleteSecretInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return fmt.Errorf("delete secret failed: %w", err)
	}

	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"secretId":     secretID,
			"arn":          aws.ToString(result.ARN),
			"deletionDate": result.DeletionDate,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	case "table":
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ ✓ Scheduled secret for deletion: %s\n", secretID)
		fmt.Printf("│ ARN:           %s\n", aws.ToString(result.ARN))
		if result.DeletionDate != nil {
			fmt.Printf("│ Deletion Date: %s\n", result.DeletionDate.Format(time.RFC3339))
		}
		fmt.Println("│")
		fmt.Println("│ Note: Secret will be permanently deleted after the recovery window (default 30 days)")
		fmt.Println("└─────────────────────────────────────────")
		return nil
	case "text":
		fmt.Printf("Scheduled secret %s for deletion\n", secretID)
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// listSecretVersions lists all versions of a secret
func listSecretVersions(ctx context.Context, cfg aws.Config, secretID string, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)

	result, err := svc.ListSecretVersionIds(ctx, &secretsmanager.ListSecretVersionIdsInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return fmt.Errorf("list secret versions failed: %w", err)
	}

	type versionInfo struct {
		VersionID    string     `json:"versionId"`
		Stages       []string   `json:"versionStages"`
		CreatedDate  time.Time  `json:"createdDate"`
		LastAccessed *time.Time `json:"lastAccessedDate,omitempty"`
	}

	var versions []versionInfo
	for _, vmeta := range result.Versions {
		stages := make([]string, len(vmeta.VersionStages))
		for i, stage := range vmeta.VersionStages {
			stages[i] = stage
		}

		versions = append(versions, versionInfo{
			VersionID:    aws.ToString(vmeta.VersionId),
			Stages:       stages,
			CreatedDate:  *vmeta.CreatedDate,
			LastAccessed: vmeta.LastAccessedDate,
		})
	}

	// Sort by creation date (newest first)
	for i := 0; i < len(versions)-1; i++ {
		for j := i + 1; j < len(versions); j++ {
			if versions[j].CreatedDate.After(versions[i].CreatedDate) {
				versions[i], versions[j] = versions[j], versions[i]
			}
		}
	}

	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"secretId": secretID,
			"versions": versions,
			"total":    len(versions),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	case "table":
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ Secret: %s\n", secretID)
		fmt.Printf("│ Total Versions: %d\n", len(versions))
		fmt.Println("├─────────────────────────────────────────")

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "VERSION ID (last 12)\tSTAGES\tCREATED")
		for _, v := range versions {
			versionShort := v.VersionID
			if len(versionShort) > 12 {
				versionShort = versionShort[len(versionShort)-12:]
			}
			stagesStr := strings.Join(v.Stages, ", ")
			if stagesStr == "" {
				stagesStr = "-"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n",
				versionShort,
				stagesStr,
				v.CreatedDate.Format("2006-01-02 15:04:05"))
		}
		_ = w.Flush()
		fmt.Println("└─────────────────────────────────────────")
		return nil
	case "text":
		for _, v := range versions {
			stages := strings.Join(v.Stages, ",")
			if stages == "" {
				stages = "none"
			}
			fmt.Printf("%s\t%s\t%s\n", v.VersionID, stages, v.CreatedDate.Format(time.RFC3339))
		}
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// diffSecret compares two versions of a secret
func diffSecret(ctx context.Context, cfg aws.Config, secretID, version1, version2 string, output string) error {
	svc := secretsmanager.NewFromConfig(cfg)

	// Fetch both versions
	getVersion := func(versionSpec string) (string, string, error) {
		input := &secretsmanager.GetSecretValueInput{
			SecretId: aws.String(secretID),
		}

		// Determine if it's a version ID or stage
		if strings.HasPrefix(versionSpec, "AWSCURRENT") || strings.HasPrefix(versionSpec, "AWSPREVIOUS") || strings.HasPrefix(versionSpec, "AWSPENDING") {
			input.VersionStage = aws.String(versionSpec)
		} else {
			input.VersionId = aws.String(versionSpec)
		}

		result, err := svc.GetSecretValue(ctx, input)
		if err != nil {
			return "", "", fmt.Errorf("failed to get version %s: %w", versionSpec, err)
		}

		value := ""
		if result.SecretString != nil {
			value = *result.SecretString
		} else if len(result.SecretBinary) > 0 {
			value = base64.StdEncoding.EncodeToString(result.SecretBinary)
		}

		return value, aws.ToString(result.VersionId), nil
	}

	value1, versionId1, err := getVersion(version1)
	if err != nil {
		return err
	}

	value2, versionId2, err := getVersion(version2)
	if err != nil {
		return err
	}

	// Try to parse as JSON for better diff
	var json1, json2 map[string]interface{}
	isJSON1 := json.Unmarshal([]byte(value1), &json1) == nil
	isJSON2 := json.Unmarshal([]byte(value2), &json2) == nil

	switch strings.ToLower(output) {
	case "json":
		resp := map[string]interface{}{
			"secretId": secretID,
			"version1": map[string]interface{}{
				"spec":      version1,
				"versionId": versionId1,
				"value":     tryParseJSON(value1),
			},
			"version2": map[string]interface{}{
				"spec":      version2,
				"versionId": versionId2,
				"value":     tryParseJSON(value2),
			},
			"identical": value1 == value2,
		}

		if isJSON1 && isJSON2 {
			// Add key-by-key diff for JSON
			changes := make(map[string]interface{})
			allKeys := make(map[string]bool)
			for k := range json1 {
				allKeys[k] = true
			}
			for k := range json2 {
				allKeys[k] = true
			}

			for k := range allKeys {
				val1, exists1 := json1[k]
				val2, exists2 := json2[k]

				if !exists1 {
					changes[k] = map[string]interface{}{"status": "added", "value": val2}
				} else if !exists2 {
					changes[k] = map[string]interface{}{"status": "removed", "value": val1}
				} else if fmt.Sprint(val1) != fmt.Sprint(val2) {
					changes[k] = map[string]interface{}{
						"status": "modified",
						"old":    val1,
						"new":    val2,
					}
				}
			}
			resp["changes"] = changes
		}

		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)

	case "table":
		fmt.Println("┌─────────────────────────────────────────")
		fmt.Printf("│ Secret: %s\n", secretID)
		fmt.Println("├─────────────────────────────────────────")
		fmt.Printf("│ Version 1: %s (ID: %s)\n", version1, versionId1[:12])
		fmt.Printf("│ Version 2: %s (ID: %s)\n", version2, versionId2[:12])
		fmt.Println("├─────────────────────────────────────────")

		if value1 == value2 {
			fmt.Println("│ ✓ Versions are identical")
			fmt.Println("└─────────────────────────────────────────")
			return nil
		}

		if isJSON1 && isJSON2 {
			// Key-by-key diff for JSON secrets
			allKeys := make(map[string]bool)
			for k := range json1 {
				allKeys[k] = true
			}
			for k := range json2 {
				allKeys[k] = true
			}

			hasChanges := false
			for k := range allKeys {
				val1, exists1 := json1[k]
				val2, exists2 := json2[k]

				if !exists1 {
					if !hasChanges {
						fmt.Println("│ Changes:")
						hasChanges = true
					}
					fmt.Printf("│ + %s: %v (added)\n", k, val2)
				} else if !exists2 {
					if !hasChanges {
						fmt.Println("│ Changes:")
						hasChanges = true
					}
					fmt.Printf("│ - %s: %v (removed)\n", k, val1)
				} else if fmt.Sprint(val1) != fmt.Sprint(val2) {
					if !hasChanges {
						fmt.Println("│ Changes:")
						hasChanges = true
					}
					fmt.Printf("│ ~ %s:\n", k)
					fmt.Printf("│   - %v\n", val1)
					fmt.Printf("│   + %v\n", val2)
				}
			}
		} else {
			// Show unified diff for non-JSON
			fmt.Println("│ Diff:")
			lines1 := strings.Split(value1, "\n")
			lines2 := strings.Split(value2, "\n")

			maxLines := len(lines1)
			if len(lines2) > maxLines {
				maxLines = len(lines2)
			}

			for i := 0; i < maxLines; i++ {
				line1 := ""
				line2 := ""
				if i < len(lines1) {
					line1 = lines1[i]
				}
				if i < len(lines2) {
					line2 = lines2[i]
				}

				if line1 != line2 {
					if line1 != "" {
						fmt.Printf("│ - %s\n", line1)
					}
					if line2 != "" {
						fmt.Printf("│ + %s\n", line2)
					}
				}
			}
		}

		fmt.Println("└─────────────────────────────────────────")
		return nil

	case "text":
		if value1 == value2 {
			fmt.Println("Versions are identical")
			return nil
		}

		if isJSON1 && isJSON2 {
			// Key-by-key diff
			allKeys := make(map[string]bool)
			for k := range json1 {
				allKeys[k] = true
			}
			for k := range json2 {
				allKeys[k] = true
			}

			for k := range allKeys {
				val1, exists1 := json1[k]
				val2, exists2 := json2[k]

				if !exists1 {
					fmt.Printf("+ %s: %v\n", k, val2)
				} else if !exists2 {
					fmt.Printf("- %s: %v\n", k, val1)
				} else if fmt.Sprint(val1) != fmt.Sprint(val2) {
					fmt.Printf("~ %s: %v -> %v\n", k, val1, val2)
				}
			}
		} else {
			// Unified diff
			lines1 := strings.Split(value1, "\n")
			lines2 := strings.Split(value2, "\n")

			maxLines := len(lines1)
			if len(lines2) > maxLines {
				maxLines = len(lines2)
			}

			for i := 0; i < maxLines; i++ {
				line1 := ""
				line2 := ""
				if i < len(lines1) {
					line1 = lines1[i]
				}
				if i < len(lines2) {
					line2 = lines2[i]
				}

				if line1 == line2 {
					fmt.Printf("  %s\n", line1)
				} else {
					if line1 != "" {
						fmt.Printf("- %s\n", line1)
					}
					if line2 != "" {
						fmt.Printf("+ %s\n", line2)
					}
				}
			}
		}
		return nil

	default:
		return fmt.Errorf("invalid output format: %s (use 'text', 'table', or 'json')", output)
	}
}

// interactiveDiffSecret provides interactive workflow for comparing versions
func interactiveDiffSecret(ctx context.Context, cfg aws.Config, secretID, version1, version2 string) (string, string, string, error) {
	svc := secretsmanager.NewFromConfig(cfg)

	// Step 1: Select secret if not provided
	if strings.TrimSpace(secretID) == "" {
		selectedSecret, err := interactiveSelectSecret(ctx, cfg)
		if err != nil {
			return "", "", "", err
		}
		secretID = selectedSecret
	}

	// Step 2: Get version list
	result, err := svc.ListSecretVersionIds(ctx, &secretsmanager.ListSecretVersionIdsInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return "", "", "", fmt.Errorf("failed to list versions: %w", err)
	}

	type versionChoice struct {
		Display string
		Value   string
	}

	var versionChoices []versionChoice
	for _, vmeta := range result.Versions {
		versionId := aws.ToString(vmeta.VersionId)
		stages := strings.Join(vmeta.VersionStages, ", ")
		display := versionId
		if len(display) > 12 {
			display = display[len(display)-12:]
		}
		if stages != "" {
			display = display + " (" + stages + ")"
		}
		versionChoices = append(versionChoices, versionChoice{
			Display: display,
			Value:   versionId,
		})
	}

	if len(versionChoices) < 2 {
		return "", "", "", fmt.Errorf("secret must have at least 2 versions to compare")
	}

	// Step 3: Select first version
	var displayChoices []string
	for _, vc := range versionChoices {
		displayChoices = append(displayChoices, vc.Display)
	}

	prompt1 := promptui.Select{
		Label: "Select first version (older)",
		Items: displayChoices,
	}
	idx1, _, err := prompt1.Run()
	if err != nil {
		return "", "", "", fmt.Errorf("version selection cancelled: %w", err)
	}
	version1 = versionChoices[idx1].Value

	// Step 4: Select second version
	prompt2 := promptui.Select{
		Label: "Select second version (newer)",
		Items: displayChoices,
	}
	idx2, _, err := prompt2.Run()
	if err != nil {
		return "", "", "", fmt.Errorf("version selection cancelled: %w", err)
	}
	version2 = versionChoices[idx2].Value

	return secretID, version1, version2, nil
}

// getAuditTrail retrieves CloudTrail audit events for a secret
func getAuditTrail(ctx context.Context, cfg aws.Config, secretID string, days int, eventType string, output string) error {
	// Get secret ARN for CloudTrail lookup
	smClient := secretsmanager.NewFromConfig(cfg)
	describeResult, err := smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return fmt.Errorf("failed to describe secret: %w", err)
	}
	secretARN := aws.ToString(describeResult.ARN)

	// Set up CloudTrail client
	ctClient := cloudtrail.NewFromConfig(cfg)

	// Calculate start time (days ago)
	startTime := time.Now().AddDate(0, 0, -days)

	// Map event type filter to CloudTrail event names
	var eventNames []string
	switch eventType {
	case "create":
		eventNames = []string{"CreateSecret"}
	case "update":
		eventNames = []string{"PutSecretValue", "UpdateSecret"}
	case "delete":
		eventNames = []string{"DeleteSecret"}
	case "restore":
		eventNames = []string{"RestoreSecret"}
	case "all":
		eventNames = []string{"CreateSecret", "PutSecretValue", "UpdateSecret", "DeleteSecret", "RestoreSecret"}
	}

	// Lookup events
	type auditEvent struct {
		EventTime    time.Time `json:"eventTime"`
		EventName    string    `json:"eventName"`
		Username     string    `json:"username"`
		UserARN      string    `json:"userArn"`
		SourceIP     string    `json:"sourceIp"`
		UserAgent    string    `json:"userAgent,omitempty"`
		EventID      string    `json:"eventId"`
		ErrorCode    string    `json:"errorCode,omitempty"`
		ErrorMessage string    `json:"errorMessage,omitempty"`
	}

	var allEvents []auditEvent

	// CloudTrail pagination - query by event source for Secrets Manager
	var nextToken *string
	for {
		input := &cloudtrail.LookupEventsInput{
			StartTime: &startTime,
			LookupAttributes: []cttypes.LookupAttribute{
				{
					AttributeKey:   cttypes.LookupAttributeKeyEventSource,
					AttributeValue: aws.String("secretsmanager.amazonaws.com"),
				},
			},
		}
		if nextToken != nil {
			input.NextToken = nextToken
		}

		result, err := ctClient.LookupEvents(ctx, input)
		if err != nil {
			return fmt.Errorf("failed to lookup CloudTrail events: %w", err)
		}

		// Process events
		for _, event := range result.Events {
			eventName := aws.ToString(event.EventName)

			// Filter by event type (event name)
			eventMatched := false
			for _, en := range eventNames {
				if eventName == en {
					eventMatched = true
					break
				}
			}
			if !eventMatched {
				continue
			}

			// Parse CloudTrail event to check if it's for our specific secret
			if event.CloudTrailEvent == nil {
				continue
			}

			var ctEvent map[string]interface{}
			if err := json.Unmarshal([]byte(*event.CloudTrailEvent), &ctEvent); err != nil {
				continue
			}

			// Check if this event is for our secret by looking at resources or requestParameters
			isOurSecret := false

			// Method 1: Check resources array
			if resources, ok := ctEvent["resources"].([]interface{}); ok {
				for _, res := range resources {
					if resMap, ok := res.(map[string]interface{}); ok {
						if arn, ok := resMap["ARN"].(string); ok {
							if arn == secretARN {
								isOurSecret = true
								break
							}
						}
					}
				}
			}

			// Method 2: Check requestParameters (for operations that use secretId)
			if !isOurSecret {
				if reqParams, ok := ctEvent["requestParameters"].(map[string]interface{}); ok {
					if secretId, ok := reqParams["secretId"].(string); ok {
						// secretId can be name or ARN
						if secretId == secretARN || secretId == secretID || secretId == aws.ToString(describeResult.Name) {
							isOurSecret = true
						}
					}
				}
			}

			// Method 3: Check responseElements for CreateSecret
			if !isOurSecret && eventName == "CreateSecret" {
				if respElements, ok := ctEvent["responseElements"].(map[string]interface{}); ok {
					if arn, ok := respElements["aRN"].(string); ok {
						if arn == secretARN {
							isOurSecret = true
						}
					}
				}
			}

			if !isOurSecret {
				continue
			}

			// Extract details from the already-parsed CloudTrail event
			username := aws.ToString(event.Username)
			userARN := ""
			sourceIP := ""
			userAgent := ""
			errorCode := ""
			errorMessage := ""

			// Extract user identity
			if userIdentity, ok := ctEvent["userIdentity"].(map[string]interface{}); ok {
				if arn, ok := userIdentity["arn"].(string); ok {
					userARN = arn
				}
				if principalID, ok := userIdentity["principalId"].(string); ok && username == "" {
					username = principalID
				}
			}

			// Extract source IP
			if sip, ok := ctEvent["sourceIPAddress"].(string); ok {
				sourceIP = sip
			}

			// Extract user agent
			if ua, ok := ctEvent["userAgent"].(string); ok {
				userAgent = ua
			}

			// Extract error info
			if errCode, ok := ctEvent["errorCode"].(string); ok {
				errorCode = errCode
			}
			if errMsg, ok := ctEvent["errorMessage"].(string); ok {
				errorMessage = errMsg
			}

			allEvents = append(allEvents, auditEvent{
				EventTime:    aws.ToTime(event.EventTime),
				EventName:    eventName,
				Username:     username,
				UserARN:      userARN,
				SourceIP:     sourceIP,
				UserAgent:    userAgent,
				EventID:      aws.ToString(event.EventId),
				ErrorCode:    errorCode,
				ErrorMessage: errorMessage,
			})
		}

		// Check for more pages
		if result.NextToken == nil {
			break
		}
		nextToken = result.NextToken
	}

	// Sort events by time (newest first)
	for i := 0; i < len(allEvents)-1; i++ {
		for j := i + 1; j < len(allEvents); j++ {
			if allEvents[j].EventTime.After(allEvents[i].EventTime) {
				allEvents[i], allEvents[j] = allEvents[j], allEvents[i]
			}
		}
	}

	// Output formatting
	switch output {
	case "json":
		type jsonOutput struct {
			SecretID   string       `json:"secretId"`
			SecretARN  string       `json:"secretArn"`
			DaysBack   int          `json:"daysBack"`
			EventCount int          `json:"eventCount"`
			Events     []auditEvent `json:"events"`
		}
		out := jsonOutput{
			SecretID:   secretID,
			SecretARN:  secretARN,
			DaysBack:   days,
			EventCount: len(allEvents),
			Events:     allEvents,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return fmt.Errorf("failed to encode JSON: %w", err)
		}

	case "table":
		if len(allEvents) == 0 {
			fmt.Println("No audit events found for this secret in the last", days, "days")
			return nil
		}

		fmt.Printf("Audit Trail for Secret: %s\n", secretID)
		fmt.Printf("CloudTrail Events (last %d days)\n\n", days)

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "Time\tAction\tUser\tSource IP\tStatus")
		fmt.Fprintln(w, "────────────────────\t──────────────────\t─────────────────────────────\t────────────────\t──────────")

		for _, evt := range allEvents {
			timeStr := evt.EventTime.Format("2006-01-02 15:04:05")
			user := evt.Username
			if len(user) > 28 {
				user = "..." + user[len(user)-25:]
			}
			status := "Success"
			if evt.ErrorCode != "" {
				status = "Failed"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
				timeStr,
				evt.EventName,
				user,
				evt.SourceIP,
				status,
			)
		}
		w.Flush()

		fmt.Printf("\nTotal Events: %d\n", len(allEvents))

	case "text":
		if len(allEvents) == 0 {
			fmt.Println("No audit events found")
			return nil
		}

		for _, evt := range allEvents {
			status := "Success"
			if evt.ErrorCode != "" {
				status = fmt.Sprintf("Failed (%s)", evt.ErrorCode)
			}
			fmt.Printf("%s | %s | %s | %s | %s\n",
				evt.EventTime.Format("2006-01-02 15:04:05"),
				evt.EventName,
				evt.Username,
				evt.SourceIP,
				status,
			)
		}

	default:
		return fmt.Errorf("invalid output format: %s", output)
	}

	return nil
}
