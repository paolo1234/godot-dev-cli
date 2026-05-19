package cmd

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"godot-dev-cli/pkg/godot"
	"godot-dev-cli/pkg/tcp"

	"github.com/spf13/cobra"
)

// Helper to run a headless operation and print results
func executeHeadlessOp(operation string, params interface{}) error {
	godotPath, err := godot.GetGodotPath(CustomGodotPath)
	if err != nil {
		return NewExitCodeError(1, err)
	}

	paramsBytes, err := json.Marshal(params)
	if err != nil {
		return NewExitCodeError(2, fmt.Errorf("failed to marshal params: %w", err))
	}

	if DryRun {
		fmt.Printf("[DRY-RUN] Headless operation: %s\nParams: %s\n", operation, string(paramsBytes))
		return nil
	}

	stdout, stderr, err := godot.ExecuteHeadless(godotPath, ProjectPath, operation, string(paramsBytes))

	// Collect output details for result printing
	resMap := map[string]interface{}{
		"status":    "success",
		"operation": operation,
		"stdout":    stdout,
		"stderr":    stderr,
	}

	if err != nil {
		resMap["status"] = "error"
		resMap["error"] = err.Error()
		PrintResult(fmt.Sprintf("Headless operation %s failed: %v\nStderr: %s", operation, err, stderr), resMap)
		return NewExitCodeError(5, err)
	}

	PrintResult(fmt.Sprintf("Headless operation %s completed successfully.\nOutput:\n%s", operation, stdout), resMap)
	return nil
}

// Helper to run a TCP game command and print results
func executeTcpCommand(command string, params interface{}) error {
	if DryRun {
		paramsBytes, _ := json.Marshal(params)
		fmt.Printf("[DRY-RUN] TCP Game command: %s\nParams: %s\n", command, string(paramsBytes))
		return nil
	}

	respStr, err := tcp.SendCommand(9090, command, params, 10*time.Second)
	if err != nil {
		return NewExitCodeError(4, err)
	}

	// Try to parse response as JSON
	var respMap map[string]interface{}
	if err := json.Unmarshal([]byte(respStr), &respMap); err == nil {
		PrintResult(respStr, respMap)
		if errMsg, exists := respMap["error"]; exists {
			return NewExitCodeError(5, fmt.Errorf("game runtime error: %v", errMsg))
		}
	} else {
		// Fallback for non-JSON or raw output
		resMap := map[string]interface{}{
			"status":   "success",
			"response": strings.TrimSpace(respStr),
		}
		PrintResult(respStr, resMap)
	}

	return nil
}

// Custom INI Parser for project.godot
func readProjectGodotSettings() (map[string]map[string]string, error) {
	projectFile := filepath.Join(ProjectPath, "project.godot")
	contentBytes, err := ioutil.ReadFile(projectFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read project.godot: %w", err)
	}

	lines := strings.Split(string(contentBytes), "\n")
	settings := make(map[string]map[string]string)
	currentSection := "root"

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = line[1 : len(line)-1]
			continue
		}

		if idx := strings.Index(line, "="); idx != -1 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			if settings[currentSection] == nil {
				settings[currentSection] = make(map[string]string)
			}
			settings[currentSection][key] = val
		}
	}

	return settings, nil
}

func writeProjectGodotSettings(section, key, value string) error {
	projectFile := filepath.Join(ProjectPath, "project.godot")
	contentBytes, err := ioutil.ReadFile(projectFile)
	if err != nil {
		return fmt.Errorf("failed to read project.godot: %w", err)
	}

	lines := strings.Split(string(contentBytes), "\n")
	outputLines := []string{}
	foundSection := false
	foundKey := false
	currentSection := ""

	// Normalize section and key
	targetLine := fmt.Sprintf("%s=%s", key, value)

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			currentSection = trimmed[1 : len(trimmed)-1]
			if currentSection == section {
				foundSection = true
			} else if foundSection && !foundKey {
				// We exited the target section without finding the key. Insert it now.
				outputLines = append(outputLines, targetLine)
				foundKey = true
			}
		} else if currentSection == section && strings.HasPrefix(trimmed, key+"=") {
			line = targetLine
			foundKey = true
		}
		outputLines = append(outputLines, line)
	}

	if !foundSection {
		outputLines = append(outputLines, "", fmt.Sprintf("[%s]", section), targetLine)
	} else if !foundKey {
		// Target section was found, but key was not. Find where the section started and insert or append at end of file.
		outputLines = append(outputLines, targetLine)
	}

	if DryRun {
		fmt.Printf("[DRY-RUN] Modifying project.godot:\nSection: %s\nKey: %s\nValue: %s\n", section, key, value)
		return nil
	}

	outputContent := strings.Join(outputLines, "\n")
	return ioutil.WriteFile(projectFile, []byte(outputContent), 0644)
}

// ----------------------------------------------------
// Subcommands Definitions
// ----------------------------------------------------

func init() {
	// ==========================================
	// 1. STANDARD WRAPPERS
	// ==========================================

	// VERSION
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print the Godot executable version",
		RunE: func(cmd *cobra.Command, args []string) error {
			godotPath, err := godot.GetGodotPath(CustomGodotPath)
			if err != nil {
				return NewExitCodeError(1, err)
			}
			vCmd := exec.Command(godotPath, "--version")
			outBytes, err := vCmd.Output()
			if err != nil {
				return NewExitCodeError(1, fmt.Errorf("failed to get version: %w", err))
			}
			vStr := strings.TrimSpace(string(outBytes))
			PrintResult(fmt.Sprintf("Godot version: %s", vStr), map[string]interface{}{"version": vStr})
			return nil
		},
	}
	RootCmd.AddCommand(versionCmd)

	// EDITOR
	editorCmd := &cobra.Command{
		Use:   "editor",
		Short: "Open the Godot project in the editor",
		RunE: func(cmd *cobra.Command, args []string) error {
			godotPath, err := godot.GetGodotPath(CustomGodotPath)
			if err != nil {
				return NewExitCodeError(1, err)
			}
			eArgs := []string{"-e", "--path", ProjectPath}
			if DryRun {
				fmt.Printf("[DRY-RUN] Executing: %s %s\n", godotPath, strings.Join(eArgs, " "))
				return nil
			}
			runCmd := exec.Command(godotPath, eArgs...)
			if err := runCmd.Start(); err != nil {
				return NewExitCodeError(1, fmt.Errorf("failed to launch editor: %w", err))
			}
			PrintResult("Godot editor launched successfully", map[string]interface{}{"status": "launched", "pid": runCmd.Process.Pid})
			return nil
		},
	}
	RootCmd.AddCommand(editorCmd)

	// RUN
	var runScene string
	var persistServer bool
	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Run the Godot game and inject live TCP interaction server",
		RunE: func(cmd *cobra.Command, args []string) error {
			godotPath, err := godot.GetGodotPath(CustomGodotPath)
			if err != nil {
				return NewExitCodeError(1, err)
			}

			// Validate project folder
			projectFile := filepath.Join(ProjectPath, "project.godot")
			if _, err := os.Stat(projectFile); err != nil {
				return NewExitCodeError(2, fmt.Errorf("invalid project path: %s. Missing project.godot", ProjectPath))
			}

			if !DryRun {
				if err := godot.InjectInteractionServer(ProjectPath); err != nil {
					return NewExitCodeError(1, fmt.Errorf("failed to inject autoload: %w", err))
				}
			}

			rArgs := []string{"--path", ProjectPath}
			if runScene != "" {
				rArgs = append(rArgs, runScene)
			}

			if DryRun {
				fmt.Printf("[DRY-RUN] Executing: %s %s\n", godotPath, strings.Join(rArgs, " "))
				return nil
			}

			pCmd := exec.Command(godotPath, rArgs...)
			if err := pCmd.Start(); err != nil {
				_ = godot.RemoveInteractionServer(ProjectPath)
				return NewExitCodeError(1, fmt.Errorf("failed to start project: %w", err))
			}

			PrintResult(fmt.Sprintf("Game running. Connected to process PID %d", pCmd.Process.Pid), map[string]interface{}{
				"status": "running",
				"pid":    pCmd.Process.Pid,
			})

			// Wait for the process to exit in a goroutine
			done := make(chan error, 1)
			go func() {
				done <- pCmd.Wait()
			}()

			// Catch interrupt signals to perform clean-up
			sigs := make(chan os.Signal, 1)
			signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

			select {
			case sig := <-sigs:
				fmt.Printf("\nSignal received: %s. Terminating game...\n", sig)
				_ = pCmd.Process.Kill()
			case err := <-done:
				if err != nil {
					fmt.Printf("Game process exited with error: %v\n", err)
				}
			}

			if !persistServer {
				if err := godot.RemoveInteractionServer(ProjectPath); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: failed to clean up interaction server autoload: %v\n", err)
				}
			}

			return nil
		},
	}
	runCmd.Flags().StringVar(&runScene, "scene", "", "Specific scene file path to run (relative to project, e.g. res://main.tscn)")
	runCmd.Flags().BoolVar(&persistServer, "persist", false, "Do not remove the Autoload script and registration from project.godot after exit")
	RootCmd.AddCommand(runCmd)

	// EXPORT
	var exportPreset string
	var exportOutput string
	var exportDebug bool
	exportCmd := &cobra.Command{
		Use:   "export",
		Short: "Export the Godot project into a binary bundle",
		RunE: func(cmd *cobra.Command, args []string) error {
			if exportPreset == "" || exportOutput == "" {
				return NewExitCodeError(2, fmt.Errorf("both --preset and --output flags are required"))
			}
			godotPath, err := godot.GetGodotPath(CustomGodotPath)
			if err != nil {
				return NewExitCodeError(1, err)
			}

			exArg := "--export-release"
			if exportDebug {
				exArg = "--export-debug"
			}

			exArgs := []string{"--path", ProjectPath, exArg, exportPreset, exportOutput}
			if DryRun {
				fmt.Printf("[DRY-RUN] Executing: %s %s\n", godotPath, strings.Join(exArgs, " "))
				return nil
			}

			runCmd := exec.Command(godotPath, exArgs...)
			outBytes, err := runCmd.CombinedOutput()
			if err != nil {
				resMap := map[string]interface{}{"status": "error", "error": err.Error(), "output": string(outBytes)}
				PrintResult(string(outBytes), resMap)
				return NewExitCodeError(5, fmt.Errorf("export failed: %w", err))
			}

			PrintResult("Export completed successfully", map[string]interface{}{"status": "exported", "output": string(outBytes)})
			return nil
		},
	}
	exportCmd.Flags().StringVar(&exportPreset, "preset", "", "The target export preset name configured in Godot (e.g. Windows Desktop)")
	exportCmd.Flags().StringVar(&exportOutput, "output", "", "The path to save the exported executable/bundle")
	exportCmd.Flags().BoolVar(&exportDebug, "debug", false, "Export in debug mode instead of release mode")
	RootCmd.AddCommand(exportCmd)

	// ==========================================
	// 2. HEADLESS OPERATIONS (OFFLINE COMMANDS)
	// ==========================================

	// SCENE CREATE
	var scPath string
	var scRootType string
	scCmd := &cobra.Command{
		Use:   "scene-create",
		Short: "Create a new scene file with a specific root node (headless)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if scPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--scene-path is required"))
			}
			params := map[string]string{
				"scene_path":     scPath,
				"root_node_type": scRootType,
			}
			return executeHeadlessOp("create_scene", params)
		},
	}
	scCmd.Flags().StringVar(&scPath, "scene-path", "", "Target resource path of the scene (e.g. res://levels/level1.tscn)")
	scCmd.Flags().StringVar(&scRootType, "root-node-type", "Node2D", "The type of the root node (e.g. Node2D, Node3D, Control)")
	RootCmd.AddCommand(scCmd)

	// SCENE READ
	var srPath string
	srCmd := &cobra.Command{
		Use:   "scene-read",
		Short: "Read scene file as a JSON node tree structure (headless)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if srPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--scene-path is required"))
			}
			params := map[string]string{
				"scene_path": srPath,
			}
			return executeHeadlessOp("read_scene", params)
		},
	}
	srCmd.Flags().StringVar(&srPath, "scene-path", "", "Target resource path of the scene (e.g. res://levels/level1.tscn)")
	RootCmd.AddCommand(srCmd)

	// SCENE MODIFY NODE
	var smPath string
	var smNodePath string
	var smProperties string
	smCmd := &cobra.Command{
		Use:   "scene-modify-node",
		Short: "Modify properties of a node within a scene file (headless)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if smPath == "" || smNodePath == "" || smProperties == "" {
				return NewExitCodeError(2, fmt.Errorf("--scene-path, --node-path and --properties are all required"))
			}
			var props map[string]interface{}
			if err := json.Unmarshal([]byte(smProperties), &props); err != nil {
				return NewExitCodeError(2, fmt.Errorf("invalid json in --properties: %w", err))
			}
			params := map[string]interface{}{
				"scene_path": smPath,
				"node_path":  smNodePath,
				"properties": props,
			}
			return executeHeadlessOp("modify_node", params)
		},
	}
	smCmd.Flags().StringVar(&smPath, "scene-path", "", "Target resource path of the scene (e.g. res://levels/level1.tscn)")
	smCmd.Flags().StringVar(&smNodePath, "node-path", "", "Path to the node in the scene tree (relative to root, e.g. Sprite2D)")
	smCmd.Flags().StringVar(&smProperties, "properties", "", "JSON string representing properties to modify (e.g. '{\"position\":{\"x\":10,\"y\":20}}')")
	RootCmd.AddCommand(smCmd)

	// SCENE ADD NODE
	var saPath string
	var saParentPath string
	var saNodeType string
	var saNodeName string
	var saProperties string
	saCmd := &cobra.Command{
		Use:   "scene-add-node",
		Short: "Add a new node to an existing scene (headless)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if saPath == "" || saNodeType == "" || saNodeName == "" {
				return NewExitCodeError(2, fmt.Errorf("--scene-path, --node-type and --node-name are required"))
			}
			params := map[string]interface{}{
				"scene_path":       saPath,
				"parent_node_path": saParentPath,
				"node_type":        saNodeType,
				"node_name":        saNodeName,
			}
			if saProperties != "" {
				var props map[string]interface{}
				if err := json.Unmarshal([]byte(saProperties), &props); err != nil {
					return NewExitCodeError(2, fmt.Errorf("invalid json in --properties: %w", err))
				}
				params["properties"] = props
			}
			return executeHeadlessOp("add_node", params)
		},
	}
	saCmd.Flags().StringVar(&saPath, "scene-path", "", "Target resource path of the scene")
	saCmd.Flags().StringVar(&saParentPath, "parent-node-path", "root", "Path to the parent node inside the scene tree")
	saCmd.Flags().StringVar(&saNodeType, "node-type", "", "Type of node to add (e.g. CollisionShape2D)")
	saCmd.Flags().StringVar(&saNodeName, "node-name", "", "Name of the new node")
	saCmd.Flags().StringVar(&saProperties, "properties", "", "JSON string representing properties to initialize")
	RootCmd.AddCommand(saCmd)

	// SCENE REMOVE NODE
	var srmPath string
	var srmNodePath string
	srmCmd := &cobra.Command{
		Use:   "scene-remove-node",
		Short: "Remove a node from a scene file (headless)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if srmPath == "" || srmNodePath == "" {
				return NewExitCodeError(2, fmt.Errorf("--scene-path and --node-path are required"))
			}
			params := map[string]string{
				"scene_path": srmPath,
				"node_path":  srmNodePath,
			}
			return executeHeadlessOp("remove_node", params)
		},
	}
	srmCmd.Flags().StringVar(&srmPath, "scene-path", "", "Target resource path of the scene")
	srmCmd.Flags().StringVar(&srmNodePath, "node-path", "", "Path to the node to remove")
	RootCmd.AddCommand(srmCmd)

	// PROJECT SETTINGS READ
	var psKey string
	psReadCmd := &cobra.Command{
		Use:   "project-settings-read",
		Short: "Read project.godot settings",
		RunE: func(cmd *cobra.Command, args []string) error {
			settings, err := readProjectGodotSettings()
			if err != nil {
				return NewExitCodeError(1, err)
			}

			// Format settings map for printing
			textMsg := "=== project.godot Settings ===\n"
			data := make(map[string]interface{})
			for sec, kv := range settings {
				data[sec] = make(map[string]interface{})
				for k, v := range kv {
					data[sec].(map[string]interface{})[k] = v
					if psKey == "" || strings.Contains(k, psKey) || strings.Contains(sec, psKey) {
						textMsg += fmt.Sprintf("[%s] %s = %s\n", sec, k, v)
					}
				}
			}

			PrintResult(textMsg, data)
			return nil
		},
	}
	psReadCmd.Flags().StringVar(&psKey, "key", "", "Filter settings by key or section search term")
	RootCmd.AddCommand(psReadCmd)

	// PROJECT SETTINGS MODIFY
	var psSection string
	var psKeyName string
	var psValue string
	psModifyCmd := &cobra.Command{
		Use:   "project-settings-modify",
		Short: "Modify a setting in project.godot",
		RunE: func(cmd *cobra.Command, args []string) error {
			if psSection == "" || psKeyName == "" || psValue == "" {
				return NewExitCodeError(2, fmt.Errorf("--section, --key, and --value are required"))
			}
			if err := writeProjectGodotSettings(psSection, psKeyName, psValue); err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult("Project setting updated successfully", map[string]interface{}{"status": "updated", "section": psSection, "key": psKeyName, "value": psValue})
			return nil
		},
	}
	psModifyCmd.Flags().StringVar(&psSection, "section", "", "Section in project.godot (e.g. application)")
	psModifyCmd.Flags().StringVar(&psKeyName, "key", "", "Key to modify (e.g. config/name)")
	psModifyCmd.Flags().StringVar(&psValue, "value", "", "Value to set (write exactly as it should appear in the ini, e.g. '\"MyGame\"')")
	RootCmd.AddCommand(psModifyCmd)

	// ==========================================
	// 3. LIVE RUNTIME INTERACTIONS (TCP CLIENT)
	// ==========================================

	// GAME EVAL
	var geCode string
	geCmd := &cobra.Command{
		Use:   "game-eval",
		Short: "Execute GDScript in the running game via TCP",
		RunE: func(cmd *cobra.Command, args []string) error {
			if geCode == "" {
				return NewExitCodeError(2, fmt.Errorf("--code is required"))
			}
			params := map[string]string{
				"code": geCode,
			}
			return executeTcpCommand("game_eval", params)
		},
	}
	geCmd.Flags().StringVar(&geCode, "code", "", "GDScript source code to execute (use 'return' to pass output back)")
	RootCmd.AddCommand(geCmd)

	// GAME PROPERTY GET
	var gpgNodePath string
	var gpgProperty string
	gpgCmd := &cobra.Command{
		Use:   "game-property-get",
		Short: "Retrieve a property value from a node in the running game",
		RunE: func(cmd *cobra.Command, args []string) error {
			if gpgNodePath == "" || gpgProperty == "" {
				return NewExitCodeError(2, fmt.Errorf("--node-path and --property are required"))
			}
			params := map[string]string{
				"node_path": gpgNodePath,
				"property":  gpgProperty,
			}
			return executeTcpCommand("game_get_property", params)
		},
	}
	gpgCmd.Flags().StringVar(&gpgNodePath, "node-path", "", "Path to the node in the scene tree (e.g. /root/Player)")
	gpgCmd.Flags().StringVar(&gpgProperty, "property", "", "Property name to query (e.g. position)")
	RootCmd.AddCommand(gpgCmd)

	// GAME PROPERTY SET
	var gpsNodePath string
	var gpsProperty string
	var gpsValue string
	var gpsTypeHint string
	gpsCmd := &cobra.Command{
		Use:   "game-property-set",
		Short: "Set a property value on a node in the running game",
		RunE: func(cmd *cobra.Command, args []string) error {
			if gpsNodePath == "" || gpsProperty == "" || gpsValue == "" {
				return NewExitCodeError(2, fmt.Errorf("--node-path, --property and --value are required"))
			}

			// Try parsing value as JSON if it represents vectors or colors, otherwise send raw string
			var parsedVal interface{}
			if err := json.Unmarshal([]byte(gpsValue), &parsedVal); err != nil {
				parsedVal = gpsValue
			}

			params := map[string]interface{}{
				"node_path": gpsNodePath,
				"property":  gpsProperty,
				"value":     parsedVal,
			}
			if gpsTypeHint != "" {
				params["type_hint"] = gpsTypeHint
			}
			return executeTcpCommand("game_set_property", params)
		},
	}
	gpsCmd.Flags().StringVar(&gpsNodePath, "node-path", "", "Path to the node in the scene tree")
	gpsCmd.Flags().StringVar(&gpsProperty, "property", "", "Property name to change")
	gpsCmd.Flags().StringVar(&gpsValue, "value", "", "Value to set (JSON or string representation, e.g. '{\"x\":100,\"y\":150}' for Vector2)")
	gpsCmd.Flags().StringVar(&gpsTypeHint, "type-hint", "", "Optional type hint (Vector2, Vector3, Color)")
	RootCmd.AddCommand(gpsCmd)

	// GAME METHOD CALL
	var gmcNodePath string
	var gmcMethod string
	var gmcArgs string
	gmcCmd := &cobra.Command{
		Use:   "game-method-call",
		Short: "Call a method on a node in the running game",
		RunE: func(cmd *cobra.Command, args []string) error {
			if gmcNodePath == "" || gmcMethod == "" {
				return NewExitCodeError(2, fmt.Errorf("--node-path and --method are required"))
			}
			params := map[string]interface{}{
				"node_path": gmcNodePath,
				"method":    gmcMethod,
			}
			if gmcArgs != "" {
				var parsedArgs []interface{}
				if err := json.Unmarshal([]byte(gmcArgs), &parsedArgs); err != nil {
					// Fallback to splitting by comma if not valid JSON array
					stringArgs := strings.Split(gmcArgs, ",")
					parsedArgs = make([]interface{}, len(stringArgs))
					for i, arg := range stringArgs {
						parsedArgs[i] = strings.TrimSpace(arg)
					}
				}
				params["args"] = parsedArgs
			}
			return executeTcpCommand("game_call_method", params)
		},
	}
	gmcCmd.Flags().StringVar(&gmcNodePath, "node-path", "", "Path to the node in the scene tree")
	gmcCmd.Flags().StringVar(&gmcMethod, "method", "", "Method name to call")
	gmcCmd.Flags().StringVar(&gmcArgs, "args", "", "Arguments as a JSON array (e.g. '[\"test\", 123]') or comma-separated string")
	RootCmd.AddCommand(gmcCmd)

	// GAME SCREENSHOT
	gsCmd := &cobra.Command{
		Use:   "game-screenshot",
		Short: "Capture a screenshot of the running game window (returns base64 PNG)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeTcpCommand("game_screenshot", map[string]interface{}{})
		},
	}
	RootCmd.AddCommand(gsCmd)

	// GAME SCENE TREE
	gstCmd := &cobra.Command{
		Use:   "game-scene-tree",
		Short: "Print the current active scene tree of the running game",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeTcpCommand("game_get_scene_tree", map[string]interface{}{})
		},
	}
	RootCmd.AddCommand(gstCmd)

	// ==========================================
	// 4. DYNAMIC MCP-STYLE EXECUTION & PARITY
	// ==========================================

	// EXEC-HEADLESS
	var ehOp string
	var ehParams string
	ehCmd := &cobra.Command{
		Use:   "exec-headless",
		Short: "Execute any headless operation on the project (for all 149 tools parity)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if ehOp == "" {
				return NewExitCodeError(2, fmt.Errorf("--op is required"))
			}
			var params interface{}
			if ehParams != "" {
				if err := json.Unmarshal([]byte(ehParams), &params); err != nil {
					return NewExitCodeError(2, fmt.Errorf("invalid json in --params: %w", err))
				}
			} else {
				params = map[string]interface{}{}
			}
			return executeHeadlessOp(ehOp, params)
		},
	}
	ehCmd.Flags().StringVar(&ehOp, "op", "", "Operation name (e.g. create_scene, add_node, attach_script, etc.)")
	ehCmd.Flags().StringVar(&ehParams, "params", "", "JSON parameters for the operation")
	RootCmd.AddCommand(ehCmd)

	// EXEC-GAME
	var egOp string
	var egParams string
	egCmd := &cobra.Command{
		Use:   "exec-game",
		Short: "Execute any runtime command on the running game via TCP (for all 149 tools parity)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if egOp == "" {
				return NewExitCodeError(2, fmt.Errorf("--command is required"))
			}
			var params interface{}
			if egParams != "" {
				if err := json.Unmarshal([]byte(egParams), &params); err != nil {
					return NewExitCodeError(2, fmt.Errorf("invalid json in --params: %w", err))
				}
			} else {
				params = map[string]interface{}{}
			}
			return executeTcpCommand(egOp, params)
		},
	}
	egCmd.Flags().StringVar(&egOp, "command", "", "Command name (e.g. game_eval, game_get_property, game_play_animation, etc.)")
	egCmd.Flags().StringVar(&egParams, "params", "", "JSON parameters for the command")
	RootCmd.AddCommand(egCmd)

	// LIST-PROJECTS
	var lpDir string
	var lpRecursive bool
	lpCmd := &cobra.Command{
		Use:   "list-projects",
		Short: "List Godot projects in a directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := lpDir
			if dir == "" {
				dir = "."
			}
			absDir, err := filepath.Abs(dir)
			if err != nil {
				return NewExitCodeError(1, err)
			}
			projects := []map[string]string{}
			err = filepath.Walk(absDir, func(path string, info os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return nil // Ignore path errors to continue walk
				}
				if !lpRecursive && path != absDir && info.IsDir() && filepath.Dir(path) != absDir {
					return filepath.SkipDir
				}
				if !info.IsDir() && info.Name() == "project.godot" {
					projectDir := filepath.Dir(path)
					projects = append(projects, map[string]string{
						"name": filepath.Base(projectDir),
						"path": projectDir,
					})
				}
				return nil
			})
			if err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult(fmt.Sprintf("Found %d projects.", len(projects)), map[string]interface{}{"projects": projects})
			return nil
		},
	}
	lpCmd.Flags().StringVar(&lpDir, "dir", ".", "Directory to search")
	lpCmd.Flags().BoolVar(&lpRecursive, "recursive", false, "Search recursively")
	RootCmd.AddCommand(lpCmd)

	// GET-PROJECT-INFO
	piCmd := &cobra.Command{
		Use:   "get-project-info",
		Short: "Get metadata for the current project",
		RunE: func(cmd *cobra.Command, args []string) error {
			settings, err := readProjectGodotSettings()
			if err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult("Project Info Retrieved", map[string]interface{}{
				"path":     ProjectPath,
				"settings": settings,
			})
			return nil
		},
	}
	RootCmd.AddCommand(piCmd)

	// LIST-PROJECT-FILES
	var lpfExtensions []string
	var lpfSubdir string
	lpfCmd := &cobra.Command{
		Use:   "list-project-files",
		Short: "List project files filtered by extension",
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := ProjectPath
			if lpfSubdir != "" {
				dir = filepath.Join(ProjectPath, lpfSubdir)
			}
			files := []string{}
			err := filepath.Walk(dir, func(path string, info os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return nil
				}
				if info.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(ProjectPath, path)
				if err != nil {
					return nil
				}
				if len(lpfExtensions) > 0 {
					ext := filepath.Ext(path)
					matched := false
					for _, target := range lpfExtensions {
						targetExt := target
						if !strings.HasPrefix(targetExt, ".") {
							targetExt = "." + targetExt
						}
						if strings.EqualFold(ext, targetExt) {
							matched = true
							break
						}
					}
					if !matched {
						return nil
					}
				}
				files = append(files, rel)
				return nil
			})
			if err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult(fmt.Sprintf("Found %d files", len(files)), map[string]interface{}{"files": files})
			return nil
		},
	}
	lpfCmd.Flags().StringSliceVar(&lpfExtensions, "extensions", []string{}, "Comma-separated list of extensions (e.g. gd,tscn)")
	lpfCmd.Flags().StringVar(&lpfSubdir, "subdir", "", "Optional subdirectory to search in")
	RootCmd.AddCommand(lpfCmd)

	// FILE-READ
	var frPath string
	frFileCmd := &cobra.Command{
		Use:   "file-read",
		Short: "Read a file from the project",
		RunE: func(cmd *cobra.Command, args []string) error {
			if frPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--path is required"))
			}
			fullPath := filepath.Join(ProjectPath, frPath)
			bytes, err := ioutil.ReadFile(fullPath)
			if err != nil {
				return NewExitCodeError(3, err)
			}
			content := string(bytes)
			PrintResult(content, map[string]interface{}{"status": "success", "file": frPath, "content": content})
			return nil
		},
	}
	frFileCmd.Flags().StringVar(&frPath, "path", "", "Path to the file relative to project root")
	RootCmd.AddCommand(frFileCmd)

	// FILE-WRITE
	var fwPath string
	var fwContent string
	fwFileCmd := &cobra.Command{
		Use:   "file-write",
		Short: "Create or overwrite a file in the project",
		RunE: func(cmd *cobra.Command, args []string) error {
			if fwPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--path is required"))
			}
			fullPath := filepath.Join(ProjectPath, fwPath)
			if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				return NewExitCodeError(1, err)
			}
			if err := ioutil.WriteFile(fullPath, []byte(fwContent), 0644); err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult(fmt.Sprintf("File written: %s", fwPath), map[string]interface{}{"status": "success", "file": fwPath})
			return nil
		},
	}
	fwFileCmd.Flags().StringVar(&fwPath, "path", "", "Path to the file relative to project root")
	fwFileCmd.Flags().StringVar(&fwContent, "content", "", "Text content to write to the file")
	RootCmd.AddCommand(fwFileCmd)

	// FILE-DELETE
	var fdPath string
	fdFileCmd := &cobra.Command{
		Use:   "file-delete",
		Short: "Delete a file from the project",
		RunE: func(cmd *cobra.Command, args []string) error {
			if fdPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--path is required"))
			}
			fullPath := filepath.Join(ProjectPath, fdPath)
			if err := os.Remove(fullPath); err != nil {
				return NewExitCodeError(3, err)
			}
			PrintResult(fmt.Sprintf("File deleted: %s", fdPath), map[string]interface{}{"status": "success", "file": fdPath})
			return nil
		},
	}
	fdFileCmd.Flags().StringVar(&fdPath, "path", "", "Path to the file relative to project root")
	RootCmd.AddCommand(fdFileCmd)

	// DIR-CREATE
	var dcPath string
	dcDirCmd := &cobra.Command{
		Use:   "dir-create",
		Short: "Create a directory inside the project",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dcPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--path is required"))
			}
			fullPath := filepath.Join(ProjectPath, dcPath)
			if err := os.MkdirAll(fullPath, 0755); err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult(fmt.Sprintf("Directory created: %s", dcPath), map[string]interface{}{"status": "success", "directory": dcPath})
			return nil
		},
	}
	dcDirCmd.Flags().StringVar(&dcPath, "path", "", "Path to the directory relative to project root")
	RootCmd.AddCommand(dcDirCmd)

	// FILE-RENAME
	var rnfFrom string
	var rnfTo string
	rnfFileCmd := &cobra.Command{
		Use:   "file-rename",
		Short: "Rename or move a file within the project",
		RunE: func(cmd *cobra.Command, args []string) error {
			if rnfFrom == "" || rnfTo == "" {
				return NewExitCodeError(2, fmt.Errorf("both --from and --to are required"))
			}
			oldPath := filepath.Join(ProjectPath, rnfFrom)
			newPath := filepath.Join(ProjectPath, rnfTo)
			if err := os.MkdirAll(filepath.Dir(newPath), 0755); err != nil {
				return NewExitCodeError(1, err)
			}
			if err := os.Rename(oldPath, newPath); err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult(fmt.Sprintf("Renamed %s to %s", rnfFrom, rnfTo), map[string]interface{}{"status": "success", "from": rnfFrom, "to": rnfTo})
			return nil
		},
	}
	rnfFileCmd.Flags().StringVar(&rnfFrom, "from", "", "Source path relative to project root")
	rnfFileCmd.Flags().StringVar(&rnfTo, "to", "", "Destination path relative to project root")
	RootCmd.AddCommand(rnfFileCmd)

	// MANAGE-AUTOLOADS
	var maAction string
	var maName string
	var maPath string
	maCmd := &cobra.Command{
		Use:   "manage-autoloads",
		Short: "Add, remove, or list autoloads in project.godot",
		RunE: func(cmd *cobra.Command, args []string) error {
			if maAction == "" {
				return NewExitCodeError(2, fmt.Errorf("--action is required"))
			}
			projectFile := filepath.Join(ProjectPath, "project.godot")
			contentBytes, err := ioutil.ReadFile(projectFile)
			if err != nil {
				return NewExitCodeError(1, err)
			}
			content := string(contentBytes)
			if maAction == "list" {
				autoloads := make(map[string]string)
				idx := strings.Index(content, "[autoload]")
				if idx != -1 {
					sectionText := content[idx+10:]
					nextSectionIdx := strings.Index(sectionText, "\n[")
					if nextSectionIdx != -1 {
						sectionText = sectionText[:nextSectionIdx]
					}
					lines := strings.Split(sectionText, "\n")
					for _, line := range lines {
						line = strings.TrimSpace(line)
						if line == "" || strings.HasPrefix(line, ";") {
							continue
						}
						eqIdx := strings.Index(line, "=")
						if eqIdx != -1 {
							k := strings.TrimSpace(line[:eqIdx])
							v := strings.TrimSpace(line[eqIdx+1:])
							autoloads[k] = v
						}
					}
				}
				PrintResult("Autoloads list", map[string]interface{}{"autoloads": autoloads})
				return nil
			} else if maAction == "add" {
				if maName == "" || maPath == "" {
					return NewExitCodeError(2, fmt.Errorf("--name and --path are required for add action"))
				}
				line := fmt.Sprintf("%s=\"*%s\"", maName, maPath)
				if strings.Contains(content, "[autoload]") {
					content = strings.Replace(content, "[autoload]", "[autoload]\n"+line, 1)
				} else {
					content += "\n[autoload]\n" + line + "\n"
				}
				if err := ioutil.WriteFile(projectFile, []byte(content), 0644); err != nil {
					return NewExitCodeError(1, err)
				}
				PrintResult(fmt.Sprintf("Autoload %s added", maName), map[string]interface{}{"status": "success"})
				return nil
			} else if maAction == "remove" {
				if maName == "" {
					return NewExitCodeError(2, fmt.Errorf("--name is required for remove action"))
				}
				lines := strings.Split(content, "\n")
				newLines := []string{}
				inAutoload := false
				for _, line := range lines {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "[") {
						inAutoload = (trimmed == "[autoload]")
					}
					if inAutoload && strings.HasPrefix(trimmed, maName+"=") {
						continue
					}
					newLines = append(newLines, line)
				}
				if err := ioutil.WriteFile(projectFile, []byte(strings.Join(newLines, "\n")), 0644); err != nil {
					return NewExitCodeError(1, err)
				}
				PrintResult(fmt.Sprintf("Autoload %s removed", maName), map[string]interface{}{"status": "success"})
				return nil
			}
			return NewExitCodeError(2, fmt.Errorf("invalid action: %s", maAction))
		},
	}
	maCmd.Flags().StringVar(&maAction, "action", "", "Action: list, add, remove")
	maCmd.Flags().StringVar(&maName, "name", "", "Autoload name")
	maCmd.Flags().StringVar(&maPath, "path", "", "Autoload script path (e.g. res://my_autoload.gd)")
	RootCmd.AddCommand(maCmd)

	// MANAGE-INPUT-MAP
	var mimAction string
	var mimActionName string
	var mimKey string
	var mimDeadzone float64
	mimCmd := &cobra.Command{
		Use:   "manage-input-map",
		Short: "Add, remove, or list input actions in project.godot",
		RunE: func(cmd *cobra.Command, args []string) error {
			if mimAction == "" {
				return NewExitCodeError(2, fmt.Errorf("--action is required"))
			}
			projectFile := filepath.Join(ProjectPath, "project.godot")
			contentBytes, err := ioutil.ReadFile(projectFile)
			if err != nil {
				return NewExitCodeError(1, err)
			}
			content := string(contentBytes)
			if mimAction == "list" {
				actions := make(map[string]string)
				idx := strings.Index(content, "[input]")
				if idx != -1 {
					sectionText := content[idx+7:]
					nextSectionIdx := strings.Index(sectionText, "\n[")
					if nextSectionIdx != -1 {
						sectionText = sectionText[:nextSectionIdx]
					}
					lines := strings.Split(sectionText, "\n")
					for _, line := range lines {
						line = strings.TrimSpace(line)
						if line == "" || strings.HasPrefix(line, ";") {
							continue
						}
						eqIdx := strings.Index(line, "=")
						if eqIdx != -1 {
							k := strings.TrimSpace(line[:eqIdx])
							v := strings.TrimSpace(line[eqIdx+1:])
							actions[k] = v
						}
					}
				}
				PrintResult("Input map list", map[string]interface{}{"actions": actions})
				return nil
			} else if mimAction == "add" {
				if mimActionName == "" {
					return NewExitCodeError(2, fmt.Errorf("--action-name is required for add action"))
				}
				scancode := func(k string) int {
					m := map[string]int{
						"A": 65, "B": 66, "C": 67, "D": 68, "E": 69, "F": 70, "G": 71, "H": 72,
						"I": 73, "J": 74, "K": 75, "L": 76, "M": 77, "N": 78, "O": 79, "P": 80,
						"Q": 81, "R": 82, "S": 83, "T": 84, "U": 85, "V": 86, "W": 87, "X": 88,
						"Y": 89, "Z": 90, "SPACE": 32, "ENTER": 16777221, "ESCAPE": 16777217,
						"TAB": 16777218, "BACKSPACE": 16777220, "UP": 16777232, "DOWN": 16777234,
						"LEFT": 16777231, "RIGHT": 16777233, "SHIFT": 16777237, "CTRL": 16777238,
						"ALT": 16777240, "F1": 16777244, "F2": 16777245, "F3": 16777246,
						"F4": 16777247, "F5": 16777248, "F6": 16777249, "F7": 16777250,
						"F8": 16777251, "F9": 16777252, "F10": 16777253, "F11": 16777254,
						"F12": 16777255,
					}
					val, ok := m[strings.ToUpper(k)]
					if ok {
						return val
					}
					if len(k) == 1 {
						return int(k[0])
					}
					return 0
				}
				events := ""
				if mimKey != "" {
					events = fmt.Sprintf(`, "events": [Object(InputEventKey,"resource_local_to_scene":false,"resource_name":"","device":-1,"window_id":0,"alt_pressed":false,"shift_pressed":false,"ctrl_pressed":false,"meta_pressed":false,"pressed":false,"keycode":0,"physical_keycode":%d,"key_label":0,"unicode":0,"location":0,"echo":false,"script":null)]`, scancode(mimKey))
				}
				line := fmt.Sprintf("%s={\"deadzone\": %f%s}", mimActionName, mimDeadzone, events)
				if strings.Contains(content, "[input]") {
					content = strings.Replace(content, "[input]", "[input]\n"+line, 1)
				} else {
					content += "\n[input]\n" + line + "\n"
				}
				if err := ioutil.WriteFile(projectFile, []byte(content), 0644); err != nil {
					return NewExitCodeError(1, err)
				}
				PrintResult(fmt.Sprintf("Input action %s added", mimActionName), map[string]interface{}{"status": "success"})
				return nil
			} else if mimAction == "remove" {
				if mimActionName == "" {
					return NewExitCodeError(2, fmt.Errorf("--action-name is required for remove action"))
				}
				lines := strings.Split(content, "\n")
				newLines := []string{}
				inInput := false
				for _, line := range lines {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "[") {
						inInput = (trimmed == "[input]")
					}
					if inInput && strings.HasPrefix(trimmed, mimActionName+"=") {
						continue
					}
					newLines = append(newLines, line)
				}
				if err := ioutil.WriteFile(projectFile, []byte(strings.Join(newLines, "\n")), 0644); err != nil {
					return NewExitCodeError(1, err)
				}
				PrintResult(fmt.Sprintf("Input action %s removed", mimActionName), map[string]interface{}{"status": "success"})
				return nil
			}
			return NewExitCodeError(2, fmt.Errorf("invalid action: %s", mimAction))
		},
	}
	mimCmd.Flags().StringVar(&mimAction, "action", "", "Action: list, add, remove")
	mimCmd.Flags().StringVar(&mimActionName, "action-name", "", "Action name (e.g. move_left)")
	mimCmd.Flags().StringVar(&mimKey, "key", "", "Optional key (e.g. A, SPACE, LEFT)")
	mimCmd.Flags().Float64Var(&mimDeadzone, "deadzone", 0.5, "Input deadzone")
	RootCmd.AddCommand(mimCmd)

	// MANAGE-EXPORT-PRESETS
	var mepAction string
	var mepName string
	var mepPlatform string
	var mepRunnable bool
	mepCmd := &cobra.Command{
		Use:   "manage-export-presets",
		Short: "Add, remove, or list export presets in export_presets.cfg",
		RunE: func(cmd *cobra.Command, args []string) error {
			if mepAction == "" {
				return NewExitCodeError(2, fmt.Errorf("--action is required"))
			}
			presetsFile := filepath.Join(ProjectPath, "export_presets.cfg")
			if mepAction == "list" {
				if _, err := os.Stat(presetsFile); os.IsNotExist(err) {
					PrintResult("No export presets found", map[string]interface{}{"presets": []interface{}{}})
					return nil
				}
				contentBytes, err := ioutil.ReadFile(presetsFile)
				if err != nil {
					return NewExitCodeError(1, err)
				}
				content := string(contentBytes)
				presets := []map[string]string{}
				lines := strings.Split(content, "\n")
				var curPreset map[string]string
				for _, line := range lines {
					line = strings.TrimSpace(line)
					if strings.HasPrefix(line, "[preset.") {
						if curPreset != nil {
							presets = append(presets, curPreset)
						}
						curPreset = make(map[string]string)
					} else if curPreset != nil {
						idx := strings.Index(line, "=")
						if idx != -1 {
							k := strings.TrimSpace(line[:idx])
							v := strings.Trim(strings.TrimSpace(line[idx+1:]), "\"")
							if k == "name" || k == "platform" {
								curPreset[k] = v
							}
						}
					}
				}
				if curPreset != nil {
					presets = append(presets, curPreset)
				}
				PrintResult("Export presets list", map[string]interface{}{"presets": presets})
				return nil
			} else if mepAction == "add" {
				if mepName == "" || mepPlatform == "" {
					return NewExitCodeError(2, fmt.Errorf("--name and --platform are required for add action"))
				}
				runnableStr := "false"
				if mepRunnable {
					runnableStr = "true"
				}
				presetBlock := fmt.Sprintf("\n[preset.%d]\n\nname=\"%s\"\nplatform=\"%s\"\nrunnable=%s\n", time.Now().UnixNano(), mepName, mepPlatform, runnableStr)
				f, err := os.OpenFile(presetsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				if err != nil {
					return NewExitCodeError(1, err)
				}
				defer f.Close()
				if _, err := f.WriteString(presetBlock); err != nil {
					return NewExitCodeError(1, err)
				}
				PrintResult(fmt.Sprintf("Export preset %s added", mepName), map[string]interface{}{"status": "success"})
				return nil
			} else if mepAction == "remove" {
				if mepName == "" {
					return NewExitCodeError(2, fmt.Errorf("--name is required for remove action"))
				}
				if _, err := os.Stat(presetsFile); os.IsNotExist(err) {
					return NewExitCodeError(3, fmt.Errorf("export_presets.cfg not found"))
				}
				contentBytes, err := ioutil.ReadFile(presetsFile)
				if err != nil {
					return NewExitCodeError(1, err)
				}
				content := string(contentBytes)
				blocks := strings.Split(content, "[preset.")
				newBlocks := []string{}
				if len(blocks) > 0 {
					newBlocks = append(newBlocks, blocks[0])
				}
				for _, block := range blocks[1:] {
					if strings.Contains(block, fmt.Sprintf("name=\"%s\"", mepName)) {
						continue
					}
					newBlocks = append(newBlocks, "[preset."+block)
				}
				if err := ioutil.WriteFile(presetsFile, []byte(strings.Join(newBlocks, "")), 0644); err != nil {
					return NewExitCodeError(1, err)
				}
				PrintResult(fmt.Sprintf("Export preset %s removed", mepName), map[string]interface{}{"status": "success"})
				return nil
			}
			return NewExitCodeError(2, fmt.Errorf("invalid action: %s", mepAction))
		},
	}
	mepCmd.Flags().StringVar(&mepAction, "action", "", "Action: list, add, remove")
	mepCmd.Flags().StringVar(&mepName, "name", "", "Preset name")
	mepCmd.Flags().StringVar(&mepPlatform, "platform", "", "Platform name (e.g. Windows Desktop, macOS, Linux/X11)")
	mepCmd.Flags().BoolVar(&mepRunnable, "runnable", false, "Is preset runnable")
	RootCmd.AddCommand(mepCmd)

	// CREATE-PROJECT
	var cpName string
	var cpPath string
	cpCmd := &cobra.Command{
		Use:   "create-project",
		Short: "Create a new Godot project from scratch",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cpName == "" || cpPath == "" {
				return NewExitCodeError(2, fmt.Errorf("--name and --path are required"))
			}
			if err := os.MkdirAll(cpPath, 0755); err != nil {
				return NewExitCodeError(1, err)
			}
			projectFile := filepath.Join(cpPath, "project.godot")
			if _, err := os.Stat(projectFile); err == nil {
				return NewExitCodeError(1, fmt.Errorf("project.godot already exists at %s", cpPath))
			}
			content := fmt.Sprintf(`; Engine configuration file.
; Generated by Godot Dev CLI.

config_version=5

[application]

config/name="%s"
config/features=PackedStringArray("4.3")
`, cpName)
			if err := ioutil.WriteFile(projectFile, []byte(content), 0644); err != nil {
				return NewExitCodeError(1, err)
			}
			PrintResult(fmt.Sprintf("Project %s created successfully at %s", cpName, cpPath), map[string]interface{}{"status": "success", "path": cpPath})
			return nil
		},
	}
	cpCmd.Flags().StringVar(&cpName, "name", "", "Project name")
	cpCmd.Flags().StringVar(&cpPath, "path", "", "Directory path where project should be created")
	RootCmd.AddCommand(cpCmd)
}
