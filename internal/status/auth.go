package status

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// PrintAuthStatus prints Teleport and AWS auth status if their CLIs exist.
func PrintAuthStatus() {
	printTeleportStatus()
	printAWSStatus()
}

func printTeleportStatus() {
	if _, err := exec.LookPath("tsh"); err != nil {
		return
	}

	cmd := exec.Command("tsh", "status")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		fmt.Println("Teleport: not logged in (run Teleport Setup)")
		return
	}

	user := extractTeleportUser(out.String())
	if user != "" {
		fmt.Printf("Teleport: logged in as %s\n", user)
	} else {
		fmt.Println("Teleport: logged in")
	}
}

func extractTeleportUser(status string) string {
	lines := strings.Split(status, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), "user:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return parts[1]
			}
		}
	}
	return ""
}

func printAWSStatus() {
	if _, err := exec.LookPath("aws"); err != nil {
		return
	}

	cmd := exec.Command("aws", "sts", "get-caller-identity")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		fmt.Println("AWS: not authenticated (run aws sso login)")
		return
	}

	acct := extractAWSAccount(out.String())
	if acct != "" {
		fmt.Printf("AWS: authenticated (account %s)\n", acct)
	} else {
		fmt.Println("AWS: authenticated")
	}
}

func extractAWSAccount(json string) string {
	// quick-and-dirty parse
	if strings.Contains(json, "Account") {
		for _, line := range strings.Split(json, "\n") {
			if strings.Contains(line, "Account") {
				fields := strings.FieldsFunc(line, func(r rune) bool { return r == '"' || r == ':' || r == ',' || r == ' ' || r == '\t' })
				for i, f := range fields {
					if f == "Account" && i+1 < len(fields) {
						return fields[i+1]
					}
				}
			}
		}
	}
	return ""
}
