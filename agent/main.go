package main
import "time"
import (
	"encoding/json"
	"fmt"
	"log"

	"agent/checks"
	"agent/sender"
	"agent/collectors"
	"agent/models"
)

type AgentOutput struct {
	Hostname  string            `json:"hostname"`
	OS        string            `json:"os"`
	Packages  []string          `json:"packages"`
	CISChecks []models.CISCheck `json:"cis_checks"`
	Timestamp string `json:"timestamp"`
}

func main() {
cfg := LoadConfig()
	hostname, err := collectors.GetHostname()
	if err != nil {
		log.Fatal(err)
	}

	osInfo, err := collectors.GetOS()
	if err != nil {
		log.Fatal(err)
	}

	packages, err := collectors.GetPackages()
	if err != nil {
		log.Println("Package collection failed:", err)
	}

checkFunctions := []func() models.CISCheck{
	checks.CheckSSHRootLogin,
	checks.CheckUFWStatus,
	checks.CheckAuditdRunning,
	checks.CheckPasswordPolicy,
	checks.CheckTimeSync,
	checks.CheckWorldWritableFiles,
	checks.CheckAppArmor,
	checks.CheckCramfsDisabled,
	checks.CheckAutoLogin,

	// ✅ NEW (10th check)
	checks.CheckPasswordExpiry,
}
	var results []models.CISCheck

	for _, checkFunc := range checkFunctions {
		result := checkFunc()
		results = append(results, result)
	}

	output := AgentOutput{
		Hostname:  hostname,
		OS:        osInfo,
		Packages:  packages,
		CISChecks: results,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(jsonData))
	err = sender.SendData(cfg.ServerURL, output)
if err != nil {
	log.Println("Failed to send data:", err)
}
}