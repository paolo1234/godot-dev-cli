package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	CustomGodotPath string
	ProjectPath     string
	OutputJSON      bool
	SelectField     string
	CompactOutput   bool
	AutoConfirm     bool
	DryRun          bool
)

// ExitCodeError represents an error that dictates a specific process exit code.
type ExitCodeError struct {
	Code int
	Err  error
}

func (e *ExitCodeError) Error() string {
	return e.Err.Error()
}

func NewExitCodeError(code int, err error) error {
	return &ExitCodeError{Code: code, Err: err}
}

var RootCmd = &cobra.Command{
	Use:   "godot-dev-cli",
	Short: "godot-dev-cli is an agent-native CLI for Godot development and testing",
	Long: `A high-performance standalone developer tool that integrates traditional Godot CLI operations
with advanced MCP-style scene parsing and live TCP runtime interactions. Built for agents and human developers alike.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	RootCmd.PersistentFlags().StringVar(&CustomGodotPath, "godot-path", "", "Custom path to the Godot executable")
	RootCmd.PersistentFlags().StringVar(&ProjectPath, "project-path", ".", "Path to the Godot project folder")
	RootCmd.PersistentFlags().BoolVar(&OutputJSON, "json", false, "Output structured JSON data")
	RootCmd.PersistentFlags().StringVar(&SelectField, "select", "", "Filter/select a specific field from the JSON output (e.g. 'status' or 'pid')")
	RootCmd.PersistentFlags().BoolVar(&CompactOutput, "compact", false, "Output compact JSON (no indentation/whitespace)")
	RootCmd.PersistentFlags().BoolVar(&AutoConfirm, "yes", false, "Automatically answer 'yes' to confirmation prompts")
	RootCmd.PersistentFlags().BoolVar(&DryRun, "dry-run", false, "Show the commands and operations that would be executed without running them")
}

// Execute runs the root command and exits with the correct exit code on failure.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		code := 1
		if exitErr, ok := err.(*ExitCodeError); ok {
			code = exitErr.Code
		}

		if OutputJSON || isPiped() {
			errMap := map[string]interface{}{
				"status": "error",
				"code":   code,
				"error":  err.Error(),
			}
			var b []byte
			if CompactOutput {
				b, _ = json.Marshal(errMap)
			} else {
				b, _ = json.MarshalIndent(errMap, "", "  ")
			}
			fmt.Fprintln(os.Stderr, string(b))
		} else {
			fmt.Fprintf(os.Stderr, "Error (Exit %d): %v\n", code, err)
		}
		os.Exit(code)
	}
}

// PrintResult prints the result either as formatted JSON or human-readable text.
func PrintResult(textMsg string, dataMap map[string]interface{}) {
	if OutputJSON || isPiped() {
		var output interface{} = dataMap

		// Handle selection filter
		if SelectField != "" {
			selected, err := selectPath(dataMap, SelectField)
			if err != nil {
				// Fallback to null or print selection error
				output = nil
			} else {
				output = selected
			}
		}

		var b []byte
		var err error
		if CompactOutput {
			b, err = json.Marshal(output)
		} else {
			b, err = json.MarshalIndent(output, "", "  ")
		}

		if err != nil {
			fmt.Printf(`{"error": "%s"}`+"\n", err.Error())
		} else {
			fmt.Println(string(b))
		}
	} else {
		// Non-agent human readable representation
		fmt.Println(textMsg)
	}
}

// isPiped checks if standard output is being piped to another process (e.g. jq).
func isPiped() bool {
	stat, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) == 0
}

// selectPath resolves a simple dotted path query on maps/slices (e.g. "node.name" or "items.0.title")
func selectPath(data interface{}, path string) (interface{}, error) {
	parts := strings.Split(path, ".")
	current := data

	for _, part := range parts {
		if part == "" {
			continue
		}

		switch m := current.(type) {
		case map[string]interface{}:
			var ok bool
			current, ok = m[part]
			if !ok {
				return nil, fmt.Errorf("field %q not found", part)
			}
		default:
			return nil, fmt.Errorf("cannot select field %q on non-object value", part)
		}
	}

	return current, nil
}
