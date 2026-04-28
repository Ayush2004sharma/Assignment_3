package checks

import (
	"os"
	"strings"

	"agent/models"
)

func CheckPasswordPolicy() models.CISCheck {

	data, err := os.ReadFile("/etc/login.defs")
	if err != nil {
		return models.CISCheck{
			Name:     "Password Policy (login.defs)",
			Status:   "FAIL",
			Evidence: "Could not read /etc/login.defs",
		}
	}

	content := string(data)
	lines := strings.Split(content, "\n")

	var minLen string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "PASS_MIN_LEN") {
			minLen = line
			break
		}
	}

	if minLen != "" && strings.Contains(minLen, "8") {
		return models.CISCheck{
			Name:     "Password Policy (login.defs)",
			Status:   "PASS",
			Evidence: minLen,
		}
	}

	return models.CISCheck{
		Name:     "Password Policy (login.defs)",
		Status:   "FAIL",
		Evidence: "PASS_MIN_LEN not set properly",
	}
}