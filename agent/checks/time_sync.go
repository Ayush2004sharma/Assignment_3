package checks

import (
	"os/exec"
	"strings"

	"agent/models"
)

func CheckTimeSync() models.CISCheck {
	cmd := exec.Command("timedatectl")
	out, err := cmd.Output()
	if err != nil {
		return models.CISCheck{
			Name:     "Time Synchronization",
			Status:   "FAIL",
			Evidence: "timedatectl not available",
		}
	}

	output := string(out)

	if strings.Contains(output, "System clock synchronized: yes") {
		return models.CISCheck{
			Name:     "Time Synchronization",
			Status:   "PASS",
			Evidence: "Clock synchronized",
		}
	}

	return models.CISCheck{
		Name:     "Time Synchronization",
		Status:   "FAIL",
		Evidence: "Clock not synchronized",
	}
}