package checks

import (
	"os/exec"
	"strings"

	"agent/models"
)

func CheckAppArmor() models.CISCheck {
	cmd := exec.Command("systemctl", "is-active", "apparmor")
	out, err := cmd.Output()

	if err != nil {
		return models.CISCheck{
			Name:     "AppArmor Enabled",
			Status:   "FAIL",
			Evidence: "apparmor not installed or systemctl not available",
		}
	}

	status := strings.TrimSpace(string(out))

	if status == "active" {
		return models.CISCheck{
			Name:     "AppArmor Enabled",
			Status:   "PASS",
			Evidence: "apparmor is active",
		}
	}

	return models.CISCheck{
		Name:     "AppArmor Enabled",
		Status:   "FAIL",
		Evidence: "apparmor is not active",
	}
}