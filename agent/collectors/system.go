package collectors

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Hostname
func GetHostname() (string, error) {
	return os.Hostname()
}

// OS Info (works for Linux + fallback for macOS)
func GetOS() (string, error) {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return runtime.GOOS, nil
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(line[13:], `"`), nil
		}
	}

	return "Unknown OS", nil
}

// Packages using dpkg (Linux only)
func GetPackages() ([]string, error) {
	cmd := exec.Command("dpkg", "-l")
	output, err := cmd.Output()
	if err != nil {
		return []string{}, nil // avoid crash on mac
	}

	lines := strings.Split(string(output), "\n")
	var packages []string

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 1 && fields[0] == "ii" {
			packages = append(packages, fields[1])
		}
	}

	return packages, nil
}