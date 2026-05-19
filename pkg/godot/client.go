package godot

import (
	_ "embed"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
)

//go:embed scripts/godot_operations.gd
var EmbeddedOperationsGD []byte

//go:embed scripts/mcp_interaction_server.gd
var EmbeddedServerGD []byte

const AutoloadLine = `McpInteractionServer="*res://mcp_interaction_server.gd"`

// GetGodotPath locates the Godot executable.
// If customPath is provided, it validates it. Otherwise, it searches the environment and common paths.
func GetGodotPath(customPath string) (string, error) {
	if customPath != "" {
		if err := validateGodotPath(customPath); err == nil {
			return customPath, nil
		}
		return "", fmt.Errorf("custom Godot path is invalid or not executable: %s", customPath)
	}

	// 1. Check environment variable
	if envPath := os.Getenv("GODOT_PATH"); envPath != "" {
		if err := validateGodotPath(envPath); err == nil {
			return envPath, nil
		}
	}

	// 2. Check system PATH
	for _, name := range []string{"godot", "godot4", "godot.exe", "godot4.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			if err := validateGodotPath(path); err == nil {
				return path, nil
			}
		}
	}

	// 3. Search common platform-specific locations
	var possiblePaths []string
	if runtime.GOOS == "windows" {
		userProfile := os.Getenv("USERPROFILE")
		programFiles := os.Getenv("PROGRAMFILES")
		programFilesX86 := os.Getenv("PROGRAMFILES(X86)")

		possiblePaths = []string{
			filepath.Join(programFiles, "Godot", "Godot.exe"),
			filepath.Join(programFilesX86, "Godot", "Godot.exe"),
			filepath.Join(programFiles, "Godot_4", "Godot.exe"),
			filepath.Join(programFilesX86, "Godot_4", "Godot.exe"),
			filepath.Join(userProfile, "Godot", "Godot.exe"),
		}

		// Also check Downloads and Desktop with wildcard matches for version numbers
		if userProfile != "" {
			downloads := filepath.Join(userProfile, "Downloads")
			if files, err := filepath.Glob(filepath.Join(downloads, "Godot_v*_win64.exe")); err == nil && len(files) > 0 {
				possiblePaths = append(possiblePaths, files...)
			}
			if files, err := filepath.Glob(filepath.Join(downloads, "Godot_v*.exe")); err == nil && len(files) > 0 {
				possiblePaths = append(possiblePaths, files...)
			}
			desktop := filepath.Join(userProfile, "Desktop")
			if files, err := filepath.Glob(filepath.Join(desktop, "Godot_v*_win64.exe")); err == nil && len(files) > 0 {
				possiblePaths = append(possiblePaths, files...)
			}
		}
	} else if runtime.GOOS == "darwin" {
		home := os.Getenv("HOME")
		possiblePaths = []string{
			"/Applications/Godot.app/Contents/MacOS/Godot",
			"/Applications/Godot_4.app/Contents/MacOS/Godot",
			filepath.Join(home, "Applications", "Godot.app", "Contents", "MacOS", "Godot"),
			filepath.Join(home, "Applications", "Godot_4.app", "Contents", "MacOS", "Godot"),
		}
	} else { // Linux/BSD
		home := os.Getenv("HOME")
		possiblePaths = []string{
			"/usr/bin/godot",
			"/usr/local/bin/godot",
			"/snap/bin/godot",
			filepath.Join(home, ".local", "bin", "godot"),
		}
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			if err := validateGodotPath(path); err == nil {
				return path, nil
			}
		}
	}

	return "", errors.New("could not find a valid Godot executable. Set GODOT_PATH or make sure godot is in your PATH")
}

// validateGodotPath checks if the file exists and can print a version.
func validateGodotPath(path string) error {
	cmd := exec.Command(path, "--version")
	// Hide window on Windows
	cmd.SysProcAttr = getSysProcAttr()
	return cmd.Run()
}

// ExecuteHeadless extracts the operations script and runs a command in Godot headless mode.
func ExecuteHeadless(godotPath, projectPath, operation, paramsJson string) (string, string, error) {
	// Create temporary operations file
	tmpFile, err := ioutil.TempFile("", "godot_operations_*.gd")
	if err != nil {
		return "", "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(EmbeddedOperationsGD); err != nil {
		tmpFile.Close()
		return "", "", fmt.Errorf("failed to write temp operations script: %w", err)
	}
	tmpFile.Close()

	// Assemble args
	args := []string{
		"--headless",
		"--path", projectPath,
		"--script", tmpFile.Name(),
		operation,
		paramsJson,
		"--debug-godot",
	}

	cmd := exec.Command(godotPath, args...)
	cmd.SysProcAttr = getSysProcAttr()

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	return stdout.String(), stderr.String(), err
}

// InjectInteractionServer copies the interaction server script into the game project
// and registers it as an Autoload in project.godot.
func InjectInteractionServer(projectPath string) error {
	destScript := filepath.Join(projectPath, "mcp_interaction_server.gd")
	projectFile := filepath.Join(projectPath, "project.godot")

	// 1. Copy the script file
	if err := ioutil.WriteFile(destScript, EmbeddedServerGD, 0644); err != nil {
		return fmt.Errorf("failed to copy interaction script to project: %w", err)
	}

	// 2. Read and modify project.godot
	contentBytes, err := ioutil.ReadFile(projectFile)
	if err != nil {
		return fmt.Errorf("failed to read project.godot: %w", err)
	}
	content := string(contentBytes)

	// Check if already injected
	if strings.Contains(content, "McpInteractionServer") {
		return nil
	}

	// Inject the autoload entry
	if strings.Contains(content, "[autoload]") {
		// Insert after the [autoload] section header
		content = strings.Replace(content, "[autoload]", "[autoload]\n\n"+AutoloadLine, 1)
	} else {
		// Add autoload section to the end
		content += "\n[autoload]\n\n" + AutoloadLine + "\n"
	}

	if err := ioutil.WriteFile(projectFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write project.godot: %w", err)
	}

	return nil
}

// RemoveInteractionServer cleans up the interaction server files and project.godot registration.
func RemoveInteractionServer(projectPath string) error {
	destScript := filepath.Join(projectPath, "mcp_interaction_server.gd")
	uidFile := destScript + ".uid"
	projectFile := filepath.Join(projectPath, "project.godot")

	// Remove files
	os.Remove(destScript)
	os.Remove(uidFile)

	// Remove Autoload entry from project.godot
	if _, err := os.Stat(projectFile); err == nil {
		contentBytes, err := ioutil.ReadFile(projectFile)
		if err != nil {
			return fmt.Errorf("failed to read project.godot for cleanup: %w", err)
		}
		content := string(contentBytes)

		// Regex to remove the autoload line (and optional surrounding blank lines)
		re := regexp.MustCompile(`\r?\n?` + regexp.QuoteMeta(AutoloadLine) + `\r?\n?`)
		content = re.ReplaceAllString(content, "\n")

		if err := ioutil.WriteFile(projectFile, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write project.godot after cleanup: %w", err)
		}
	}

	return nil
}

// Helper to hide console windows on Windows
func getSysProcAttr() *syscall.SysProcAttr {
	if runtime.GOOS == "windows" {
		return &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: 0x08000000, // CREATE_NO_WINDOW
		}
	}
	return nil
}
