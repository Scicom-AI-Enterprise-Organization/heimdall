package sealed

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

// Options configures the sealed-secret command.
type Options struct {
	PublicKeyPath string
	OutputDir     string
	Force         bool
	Yes           bool
}

// NewCommand creates the sealed-secret cobra command.
func NewCommand() *cobra.Command {
	opts := Options{}

	cmd := &cobra.Command{
		Use:   "sealed-secret",
		Short: "Seal *.plain.yaml files into *.sealed.yaml using kubeseal",
		RunE: func(cmd *cobra.Command, args []string) error {
			return Run(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVar(&opts.PublicKeyPath, "public-key", "", "Path to sealed-secrets public key (defaults to bundled key)")
	cmd.Flags().StringVar(&opts.OutputDir, "output-dir", "", "Output directory for sealed files (default: alongside plain file)")
	cmd.Flags().BoolVar(&opts.Force, "force", false, "Overwrite existing *.sealed.yaml files")
	cmd.Flags().BoolVar(&opts.Yes, "yes", false, "Do not prompt before sealing")

	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd
}

// Run executes the sealing workflow.
func Run(_ any, opts Options) error {
	if err := requireKubeseal(); err != nil {
		return err
	}

	files, err := filepath.Glob("*.plain.yaml")
	if err != nil {
		return fmt.Errorf("failed to scan for plain files: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("No *.plain.yaml files found; nothing to seal.")
		return nil
	}

	fmt.Println("Found the following *.plain.yaml files:")
	for _, f := range files {
		fmt.Printf("  - %s\n", f)
	}

	if !opts.Yes {
		proceed := false
		prompt := &survey.Confirm{Message: "Proceed to seal these files?"}
		if err := survey.AskOne(prompt, &proceed); err != nil {
			return fmt.Errorf("confirmation cancelled: %w", err)
		}
		if !proceed {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	keyPath, cleanup, err := resolveKey(opts.PublicKeyPath)
	if err != nil {
		return err
	}
	if cleanup != nil {
		defer cleanup()
	}

	for _, plain := range files {
		sealedPath := destinationPath(plain, opts.OutputDir)
		if !opts.Force {
			if _, err := os.Stat(sealedPath); err == nil {
				overwrite := false
				prompt := &survey.Confirm{Message: fmt.Sprintf("%s already exists. Overwrite?", sealedPath)}
				if err := survey.AskOne(prompt, &overwrite); err != nil {
					return fmt.Errorf("prompt cancelled: %w", err)
				}
				if !overwrite {
					fmt.Printf("Skipping %s\n", sealedPath)
					continue
				}
			}
		}

		if err := sealFile(plain, sealedPath, keyPath); err != nil {
			return err
		}
		fmt.Printf("✓ Sealed %s -> %s\n", plain, sealedPath)
	}

	return nil
}

func requireKubeseal() error {
	if _, err := exec.LookPath("kubeseal"); err != nil {
		return errors.New("kubeseal not found in PATH. Please install sealed-secrets kubeseal CLI.")
	}
	return nil
}

func resolveKey(path string) (string, func(), error) {
	if strings.TrimSpace(path) != "" {
		return path, nil, nil
	}

	tmp, err := os.CreateTemp("", "heimdall-sealed-*.pem")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp key file: %w", err)
	}
	if _, err := tmp.Write(defaultPublicKeyPEM); err != nil {
		tmp.Close()
		return "", nil, fmt.Errorf("failed to write bundled key: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", nil, fmt.Errorf("failed to close key file: %w", err)
	}

	cleanup := func() {
		_ = os.Remove(tmp.Name())
	}
	return tmp.Name(), cleanup, nil
}

func destinationPath(plainPath, outputDir string) string {
	base := filepath.Base(plainPath)
	sealedName := strings.ReplaceAll(base, ".plain.yaml", ".sealed.yaml")
	if sealedName == base {
		sealedName = base + ".sealed.yaml"
	}
	if outputDir == "" {
		return filepath.Join(filepath.Dir(plainPath), sealedName)
	}
	return filepath.Join(outputDir, sealedName)
}

func sealFile(plainPath, sealedPath, keyPath string) error {
	content, err := os.ReadFile(plainPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", plainPath, err)
	}

	cmd := exec.Command("kubeseal", "--cert", keyPath, "--format", "yaml")
	cmd.Stdin = bytes.NewReader(content)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("kubeseal failed for %s: %v: %s", plainPath, err, strings.TrimSpace(stderr.String()))
	}

	if err := os.MkdirAll(filepath.Dir(sealedPath), fs.ModePerm); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	if err := os.WriteFile(sealedPath, out.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", sealedPath, err)
	}

	return nil
}
