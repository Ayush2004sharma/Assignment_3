package checks

import (
	"os"
	"strings"

	"agent/models"
)

func CheckCramfsDisabled() models.CISCheck {
	data, err := os.ReadFile("/etc/modprobe.d/cramfs.conf")

	if err != nil {
		return models.CISCheck{
			Name:     "Cramfs Filesystem Disabled",
			Status:   "FAIL",
			Evidence: "cramfs config not found",
		}
	}

	content := string(data)

	if strings.Contains(content, "install cramfs /bin/true") {
		return models.CISCheck{
			Name:     "Cramfs Filesystem Disabled",
			Status:   "PASS",
			Evidence: "cramfs disabled",
		}
	}

	return models.CISCheck{
		Name:     "Cramfs Filesystem Disabled",
		Status:   "FAIL",
		Evidence: "cramfs not disabled",
	}
}