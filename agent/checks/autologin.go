package checks

import (
	"os"
	"strings"

	"agent/models"
)

func CheckAutoLogin() models.CISCheck {
	data, err := os.ReadFile("/etc/gdm3/custom.conf")

	if err != nil {
		return models.CISCheck{
			Name:     "Auto Login Disabled",
			Status:   "PASS",
			Evidence: "GDM not installed",
		}
	}

	content := string(data)

	if strings.Contains(content, "AutomaticLoginEnable=true") {
		return models.CISCheck{
			Name:     "Auto Login Disabled",
			Status:   "FAIL",
			Evidence: "Auto login enabled",
		}
	}

	return models.CISCheck{
		Name:     "Auto Login Disabled",
		Status:   "PASS",
		Evidence: "Auto login disabled",
	}
}