package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"godot-dev-cli/pkg/godot"
	"godot-dev-cli/pkg/tcp"

	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Troubleshoot and verify your Godot development environment",
	Long:  `Checks the availability of the Godot executable, prints its version, validates the current project, and inspects the TCP interaction socket.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		status := "ok"
		issues := []string{}

		// 1. Check Godot Path
		godotPath, err := godot.GetGodotPath(CustomGodotPath)
		godotVersion := "unknown"
		godotPathStatus := "ok"
		if err != nil {
			status = "error"
			godotPathStatus = "error"
			issues = append(issues, fmt.Sprintf("Godot path error: %v", err))
		} else {
			// Get Version
			vCmd := exec.Command(godotPath, "--version")
			if runtime.GOOS == "windows" {
				vCmd.SysProcAttr = getSysProcAttrLocal()
			}
			outBytes, vErr := vCmd.Output()
			if vErr == nil {
				godotVersion = strings.TrimSpace(string(outBytes))
			} else {
				issues = append(issues, fmt.Sprintf("Failed to query Godot version: %v", vErr))
			}
		}

		// 2. Check Project
		projectDotGodot := filepath.Join(ProjectPath, "project.godot")
		projectStatus := "ok"
		if _, err := os.Stat(projectDotGodot); err != nil {
			projectStatus = "error"
			if status == "ok" {
				status = "warning"
			}
			issues = append(issues, fmt.Sprintf("No project.godot found at path %s. Is this a valid Godot project folder?", ProjectPath))
		}

		// 3. Check TCP Socket
		const port = 9090
		portAvailable := tcp.CheckPortAvailable(port)
		portStatus := "available"
		if !portAvailable {
			portStatus = "in-use"
			issues = append(issues, fmt.Sprintf("Port %d is currently occupied. A game instance might be running or another process is using it.", port))
		}

		// Prepare results
		data := map[string]interface{}{
			"status": status,
			"godot": map[string]interface{}{
				"status":  godotPathStatus,
				"path":    godotPath,
				"version": godotVersion,
			},
			"project": map[string]interface{}{
				"status": projectStatus,
				"path":   ProjectPath,
			},
			"interaction_port": map[string]interface{}{
				"status": portStatus,
				"port":   port,
			},
			"issues": issues,
		}

		// Build a human-friendly string for text output
		var text strings.Builder
		text.WriteString("=== Environment Doctor ===\n")
		if godotPathStatus == "ok" {
			text.WriteString(fmt.Sprintf("[SUCCESS] Godot found: %s (version: %s)\n", godotPath, godotVersion))
		} else {
			text.WriteString("[FAILURE] Godot executable not found. Make sure Godot is in PATH or set GODOT_PATH environment variable.\n")
		}

		if projectStatus == "ok" {
			text.WriteString(fmt.Sprintf("[SUCCESS] Valid Godot project detected at: %s\n", ProjectPath))
		} else {
			text.WriteString(fmt.Sprintf("[WARNING] project.godot not found in: %s. Commands depending on a project path may fail.\n", ProjectPath))
		}

		if portAvailable {
			text.WriteString(fmt.Sprintf("[INFO] TCP Port %d is free and ready for runtime game connections.\n", port))
		} else {
			text.WriteString(fmt.Sprintf("[INFO] TCP Port %d is in-use. A game instance is likely running and connected.\n", port))
		}

		if len(issues) > 0 {
			text.WriteString("\nIssues found:\n")
			for _, issue := range issues {
				text.WriteString(fmt.Sprintf(" - %s\n", issue))
			}
		} else {
			text.WriteString("\nEnvironment looks healthy! Go make games!\n")
		}

		PrintResult(text.String(), data)

		if status == "error" {
			return NewExitCodeError(1, fmt.Errorf("environment check failed"))
		}
		return nil
	},
}

func getSysProcAttrLocal() *syscall.SysProcAttr {
	if runtime.GOOS == "windows" {
		return &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: 0x08000000,
		}
	}
	return nil
}

func init() {
	RootCmd.AddCommand(doctorCmd)
}
