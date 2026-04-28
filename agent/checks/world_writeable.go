package checks

import (
	"os/exec"
	"strings"

	"agent/models"
)

func CheckWorldWritableFiles() models.CISCheck {
	cmd := exec.Command("bash", "-c", "find / -xdev -type f -perm -0002 2>/dev/null | head -n 5")
	out, _ := cmd.Output()

	files := strings.TrimSpace(string(out))

	if files == "" {
		return models.CISCheck{
			Name:     "World Writable Files",
			Status:   "PASS",
			Evidence: "No world-writable files found",
		}
	}

	return models.CISCheck{
		Name:     "World Writable Files",
		Status:   "FAIL",
		Evidence: files,
	}
}