package checks

import (
	"os"
	"strings"

	"agent/models"
)

func CheckPasswordExpiry() models.CISCheck {

	data, err := os.ReadFile("/etc/login.defs")
	if err != nil {
		return models.CISCheck{
			Name:     "Password Expiration Policy",
			Status:   "FAIL",
			Evidence: "Could not read /etc/login.defs",
		}
	}

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "PASS_MAX_DAYS") {
			if strings.Contains(line, "90") || strings.Contains(line, "60") {
				return models.CISCheck{
					Name:     "Password Expiration Policy",
					Status:   "PASS",
					Evidence: line,
				}
			} else {
				return models.CISCheck{
					Name:     "Password Expiration Policy",
					Status:   "FAIL",
					Evidence: line,
				}
			}
		}
	}

	return models.CISCheck{
		Name:     "Password Expiration Policy",
		Status:   "FAIL",
		Evidence: "PASS_MAX_DAYS not set",
	}
}