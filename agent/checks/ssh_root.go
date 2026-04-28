package checks

import (
	"os"
	"strings"

	"agent/models"
)

func CheckSSHRootLogin() models.CISCheck {

	data, err := os.ReadFile("/etc/ssh/sshd_config")
	if err != nil {
		return models.CISCheck{
			Name:     "SSH Root Login Disabled",
			Status:   "FAIL",
			Evidence: "Could not read sshd_config",
		}
	}

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "PermitRootLogin") {
			if strings.Contains(line, "no") {
				return models.CISCheck{
					Name:     "SSH Root Login Disabled",
					Status:   "PASS",
					Evidence: line,
				}
			} else {
				return models.CISCheck{
					Name:     "SSH Root Login Disabled",
					Status:   "FAIL",
					Evidence: line,
				}
			}
		}
	}

	return models.CISCheck{
		Name:     "SSH Root Login Disabled",
		Status:   "FAIL",
		Evidence: "PermitRootLogin not set",
	}
}