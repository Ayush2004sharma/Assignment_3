package checks

import (
	"os/exec"
	"strings"

	"agent/models"
)

func CheckUFWStatus() models.CISCheck {

	cmd := exec.Command("ufw", "status")
	output, err := cmd.Output()
	if err != nil {
		return models.CISCheck{
			Name:     "Firewall Enabled (UFW)",
			Status:   "FAIL",
			Evidence: "ufw command not found or failed",
		}
	}

	result := string(output)

	if strings.Contains(result, "Status: active") {
		return models.CISCheck{
			Name:     "Firewall Enabled (UFW)",
			Status:   "PASS",
			Evidence: "UFW is active",
		}
	}

	return models.CISCheck{
		Name:     "Firewall Enabled (UFW)",
		Status:   "FAIL",
		Evidence: result,
	}
}