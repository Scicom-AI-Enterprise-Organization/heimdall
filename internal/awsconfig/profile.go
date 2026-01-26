package awsconfig

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

// ListProfiles returns AWS profiles discovered in ~/.aws/config.
func ListProfiles() ([]string, error) {
	configPath := filepath.Join(os.Getenv("HOME"), ".aws", "config")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("unable to read %s: %w", configPath, err)
	}

	profiles := []string{}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSuffix(strings.TrimPrefix(line, "["), "]")
			name = strings.TrimSpace(strings.TrimPrefix(name, "profile "))
			if name == "" {
				continue
			}
			profiles = append(profiles, name)
		}
	}

	if len(profiles) == 0 {
		return nil, fmt.Errorf("no AWS profiles found in %s; run 'heimdall aws-sso' to configure", configPath)
	}

	return profiles, nil
}

// SelectProfile prompts the user to pick a profile; if preferred is set and present, it is used.
func SelectProfile(preferred string, profiles []string) (string, error) {
	p := strings.TrimSpace(preferred)
	if p != "" {
		for _, prof := range profiles {
			if prof == p {
				return p, nil
			}
		}
		return "", fmt.Errorf("profile '%s' not found in ~/.aws/config", p)
	}

	var choice string
	prompt := &survey.Select{Message: "Select AWS profile:", Options: profiles, Default: profiles[0]}
	if err := survey.AskOne(prompt, &choice); err != nil {
		return "", err
	}
	return choice, nil
}
