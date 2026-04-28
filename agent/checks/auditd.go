package checks

import (
	"os/exec"
	"strings"

	"agent/models"
)

func CheckAuditdRunning() models.CISCheck {

	cmd := exec.Command("systemctl", "is-active", "auditd")
	output, err := cmd.Output()
	if err != nil {
		return models.CISCheck{
			Name:     "Auditd Service Running",
			Status:   "FAIL",
			Evidence: "systemctl not available or auditd not installed",
		}
	}

	status := strings.TrimSpace(string(output))

	if status == "active" {
		return models.CISCheck{
			Name:     "Auditd Service Running",
			Status:   "PASS",
			Evidence: "auditd is active",
		}
	}

	return models.CISCheck{
		Name:     "Auditd Service Running",
		Status:   "FAIL",
		Evidence: status,
	}
}