package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type DynamicArg struct {
	Name     string
	Type     string // "string", "int", "bool", "float", "json"
	Desc     string
	Required bool
}

type DynamicCmdDef struct {
	Use        string
	Short      string
	OpName     string
	IsHeadless bool
	Args       []DynamicArg
}

func init() {
	defs := []DynamicCmdDef{
		// ==========================================
		// 1. SCENE HEADLESS OPERATIONS
		// ==========================================
		{
			Use:        "scene-load-sprite",
			Short:      "Load a sprite texture into a Sprite2D/TextureRect node (headless)",
			OpName:     "load_sprite",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path to the scene file (e.g. res://main.tscn)", Required: true},
				{Name: "texture-path", Type: "string", Desc: "Resource path to the texture file (e.g. res://icon.svg)", Required: true},
				{Name: "node-path", Type: "string", Desc: "Path to the Sprite2D or TextureRect node in the scene", Required: true},
			},
		},
		{
			Use:        "scene-export-mesh-library",
			Short:      "Export a scene as a MeshLibrary resource (headless)",
			OpName:     "export_mesh_library",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path of the scene containing 3D meshes", Required: true},
				{Name: "output-path", Type: "string", Desc: "Resource path for the output .meshlib file", Required: true},
				{Name: "mesh-item-names", Type: "json", Desc: "Optional JSON list of item names to export", Required: false},
			},
		},
		{
			Use:        "scene-save",
			Short:      "Save or resave a scene to force serialization (headless)",
			OpName:     "save_scene",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path to the scene", Required: true},
			},
		},
		{
			Use:        "scene-get-uid",
			Short:      "Get UID for a specific file resource (headless)",
			OpName:     "get_uid",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "file-path", Type: "string", Desc: "Resource path of the file (e.g. res://main.tscn)", Required: true},
			},
		},
		{
			Use:        "scene-resave-resources",
			Short:      "Resave resources to update project UIDs (headless)",
			OpName:     "resave_resources",
			IsHeadless: true,
			Args:       []DynamicArg{},
		},
		{
			Use:        "scene-attach-script",
			Short:      "Attach a GDScript script to a node inside a scene (headless)",
			OpName:     "attach_script",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path of the scene file", Required: true},
				{Name: "node-path", Type: "string", Desc: "Path of target node in the scene", Required: true},
				{Name: "script-path", Type: "string", Desc: "Resource path of the GDScript to attach", Required: true},
			},
		},
		{
			Use:        "scene-create-resource",
			Short:      "Create a new resource file of specific type (headless)",
			OpName:     "create_resource",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "resource-path", Type: "string", Desc: "Resource path to save (e.g. res://mat.tres)", Required: true},
				{Name: "resource-type", Type: "string", Desc: "Type of resource to create (e.g. StandardMaterial3D)", Required: true},
				{Name: "properties", Type: "json", Desc: "JSON of properties to set on resource", Required: true},
			},
		},
		{
			Use:        "scene-manage-resource",
			Short:      "Set properties on an existing resource file (headless)",
			OpName:     "manage_resource",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "resource-path", Type: "string", Desc: "Resource path of target resource", Required: true},
				{Name: "properties", Type: "json", Desc: "JSON of properties to set on resource", Required: true},
			},
		},
		{
			Use:        "scene-manage-signals",
			Short:      "Manage scene node signal connections offline (headless)",
			OpName:     "manage_scene_signals",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path to the scene file", Required: true},
				{Name: "action", Type: "string", Desc: "Action: connect or disconnect", Required: true},
				{Name: "from-node", Type: "string", Desc: "Source node path relative to root", Required: true},
				{Name: "signal-name", Type: "string", Desc: "Name of the signal (e.g. pressed)", Required: true},
				{Name: "to-node", Type: "string", Desc: "Target node path relative to root", Required: true},
				{Name: "method-name", Type: "string", Desc: "Method to connect signal to", Required: true},
			},
		},
		{
			Use:        "scene-manage-theme-resource",
			Short:      "Modify theme resources in a .theme file (headless)",
			OpName:     "manage_theme_resource",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "theme-path", Type: "string", Desc: "Resource path to the theme file", Required: true},
				{Name: "action", Type: "string", Desc: "Action: set_color, clear_color, set_constant, etc.", Required: true},
				{Name: "theme-item", Type: "string", Desc: "Name of the theme item to modify", Required: true},
				{Name: "theme-type", Type: "string", Desc: "Type of theme component (e.g. Label)", Required: true},
				{Name: "value", Type: "json", Desc: "JSON representation of the new value", Required: true},
			},
		},
		{
			Use:        "scene-manage-structure",
			Short:      "Rename nodes or restructure hierarchy in scene (headless)",
			OpName:     "manage_scene_structure",
			IsHeadless: true,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path to the scene file", Required: true},
				{Name: "action", Type: "string", Desc: "Action: rename, reparent, or remove", Required: true},
				{Name: "node-path", Type: "string", Desc: "Target node path relative to root", Required: true},
				{Name: "new-name", Type: "string", Desc: "New node name (for rename action)", Required: false},
			},
		},

		// ==========================================
		// 2. RUNTIME INPUT SIMULATION & CONTROLS
		// ==========================================
		{
			Use:        "game-click",
			Short:      "Simulate mouse click in the running game",
			OpName:     "click",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "x", Type: "float", Desc: "X coordinate inside window", Required: true},
				{Name: "y", Type: "float", Desc: "Y coordinate inside window", Required: true},
				{Name: "button", Type: "int", Desc: "Mouse button index (1=Left, 2=Right, etc.)", Required: false},
			},
		},
		{
			Use:        "game-key-press",
			Short:      "Simulate key press or release event in the running game",
			OpName:     "key_press",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "key", Type: "string", Desc: "Key name (e.g. SPACE, ESCAPE, A)", Required: false},
				{Name: "pressed", Type: "bool", Desc: "True to press key, false to release", Required: false},
				{Name: "action", Type: "string", Desc: "Input Map action name to trigger directly", Required: false},
			},
		},
		{
			Use:        "game-key-hold",
			Short:      "Hold a key down continuously in the running game",
			OpName:     "key_hold",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "key", Type: "string", Desc: "Key name (e.g. W)", Required: true},
			},
		},
		{
			Use:        "game-key-release",
			Short:      "Release a key that was held down in the running game",
			OpName:     "key_release",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "key", Type: "string", Desc: "Key name (e.g. W)", Required: true},
			},
		},
		{
			Use:        "game-mouse-move",
			Short:      "Simulate mouse motion in the running game",
			OpName:     "mouse_move",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "x", Type: "float", Desc: "Target global X coordinate", Required: true},
				{Name: "y", Type: "float", Desc: "Target global Y coordinate", Required: true},
				{Name: "relative-x", Type: "float", Desc: "Relative X movement since last frame", Required: false},
				{Name: "relative-y", Type: "float", Desc: "Relative Y movement since last frame", Required: false},
			},
		},
		{
			Use:        "game-mouse-drag",
			Short:      "Simulate click and drag mouse operation in running game",
			OpName:     "mouse_drag",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "from-x", Type: "float", Desc: "Starting X coordinate", Required: true},
				{Name: "from-y", Type: "float", Desc: "Starting Y coordinate", Required: true},
				{Name: "to-x", Type: "float", Desc: "Ending X coordinate", Required: true},
				{Name: "to-y", Type: "float", Desc: "Ending Y coordinate", Required: true},
				{Name: "duration", Type: "float", Desc: "Drag duration in seconds", Required: false},
			},
		},
		{
			Use:        "game-scroll",
			Short:      "Simulate mouse wheel scrolling inside the running game",
			OpName:     "scroll",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "x", Type: "float", Desc: "Horizontal scroll amount", Required: false},
				{Name: "y", Type: "float", Desc: "Vertical scroll amount", Required: false},
				{Name: "factor", Type: "float", Desc: "Scroll multiplier factor", Required: false},
			},
		},
		{
			Use:        "game-gamepad",
			Short:      "Simulate gamepad input event in the running game",
			OpName:     "gamepad",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "device", Type: "int", Desc: "Gamepad device index", Required: true},
				{Name: "button", Type: "int", Desc: "Gamepad button index", Required: true},
				{Name: "pressed", Type: "bool", Desc: "True to press button, false to release", Required: true},
			},
		},
		{
			Use:        "game-touch",
			Short:      "Simulate screen touch event in the running game",
			OpName:     "touch",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "x", Type: "float", Desc: "X coordinate of touch", Required: true},
				{Name: "y", Type: "float", Desc: "Y coordinate of touch", Required: true},
				{Name: "pressed", Type: "bool", Desc: "True for touch start, false for touch release", Required: true},
				{Name: "index", Type: "int", Desc: "Touch pointer index for multi-touch", Required: false},
			},
		},
		{
			Use:        "game-input-state",
			Short:      "Get current state of all keys, buttons and mouse in game",
			OpName:     "input_state",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
		{
			Use:        "game-input-action",
			Short:      "Trigger an Input Map action programmatically in game",
			OpName:     "input_action",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action-name", Type: "string", Desc: "Action name (e.g. jump)", Required: true},
				{Name: "strength", Type: "float", Desc: "Analog strength (0.0 to 1.0)", Required: false},
			},
		},

		// ==========================================
		// 3. RUNTIME INSPECTION & HIERARCHY
		// ==========================================
		{
			Use:        "game-get-ui",
			Short:      "Retrieve information about active GUI control nodes in game",
			OpName:     "get_ui_elements",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
		{
			Use:        "game-get-node-info",
			Short:      "Get detailed introspection (properties, signals, methods, children) for runtime node",
			OpName:     "get_node_info",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Absolute node path in scene tree (e.g. /root/Player)", Required: true},
			},
		},
		{
			Use:        "game-instantiate-scene",
			Short:      "Instantiate a packed scene file dynamically in running game",
			OpName:     "instantiate_scene",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path of the scene to spawn", Required: true},
				{Name: "parent-path", Type: "string", Desc: "Path to parent node in tree (default: /root)", Required: false},
			},
		},
		{
			Use:        "game-spawn-node",
			Short:      "Create a simple built-in Node type dynamically in running game",
			OpName:     "spawn_node",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "type", Type: "string", Desc: "Built-in Node class name (e.g. Node2D, Timer)", Required: true},
				{Name: "name", Type: "string", Desc: "Name for the new node", Required: true},
				{Name: "parent", Type: "string", Desc: "Path to parent node in tree (default: /root)", Required: false},
			},
		},
		{
			Use:        "game-remove-node",
			Short:      "Queue free / remove a node at runtime by path",
			OpName:     "remove_node",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to node in scene tree to remove", Required: true},
			},
		},
		{
			Use:        "game-reparent-node",
			Short:      "Reparent a node to another parent node in the scene tree",
			OpName:     "reparent_node",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to node to move", Required: true},
				{Name: "new-parent-path", Type: "string", Desc: "Path to new parent node in scene tree", Required: true},
			},
		},
		{
			Use:        "game-change-scene",
			Short:      "Switch scene tree at runtime to a different scene file",
			OpName:     "change_scene",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "scene-path", Type: "string", Desc: "Resource path of the scene file (e.g. res://levels/level2.tscn)", Required: true},
			},
		},
		{
			Use:        "game-serialize-state",
			Short:      "Serialize the entire state of active nodes in game",
			OpName:     "serialize_state",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},

		// ==========================================
		// 4. RUNTIME SIGNALS & TIMING
		// ==========================================
		{
			Use:        "game-connect-signal",
			Short:      "Dynamically connect a signal on a node in game",
			OpName:     "connect_signal",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of source node containing the signal", Required: true},
				{Name: "signal-name", Type: "string", Desc: "Name of the signal (e.g. area_entered)", Required: true},
				{Name: "target-node-path", Type: "string", Desc: "Path of target node containing slot method", Required: true},
				{Name: "method-name", Type: "string", Desc: "Name of slot method to connect signal to", Required: true},
			},
		},
		{
			Use:        "game-disconnect-signal",
			Short:      "Disconnect a dynamically created signal on node in game",
			OpName:     "disconnect_signal",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of source node containing signal", Required: true},
				{Name: "signal-name", Type: "string", Desc: "Name of signal", Required: true},
				{Name: "target-node-path", Type: "string", Desc: "Path of connected target node", Required: true},
				{Name: "method-name", Type: "string", Desc: "Name of connected slot method", Required: true},
			},
		},
		{
			Use:        "game-emit-signal",
			Short:      "Emit any signal from a node in game programmatically",
			OpName:     "emit_signal",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of node emitting signal", Required: true},
				{Name: "signal-name", Type: "string", Desc: "Name of signal", Required: true},
				{Name: "args", Type: "json", Desc: "JSON array of arguments to pass with signal", Required: false},
			},
		},
		{
			Use:        "game-list-signals",
			Short:      "List all available signals for a node by path",
			OpName:     "list_signals",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to node in tree", Required: true},
			},
		},
		{
			Use:        "game-await-signal",
			Short:      "Block and wait until signal is emitted or timeout hits",
			OpName:     "await_signal",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of node emitting signal", Required: true},
				{Name: "signal-name", Type: "string", Desc: "Name of signal to wait for", Required: true},
				{Name: "timeout", Type: "float", Desc: "Wait timeout in seconds", Required: false},
			},
		},
		{
			Use:        "game-create-timer",
			Short:      "Dynamically spawn a Timer node in game",
			OpName:     "create_timer",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "parent-path", Type: "string", Desc: "Path to parent node in tree", Required: false},
				{Name: "wait-time", Type: "float", Desc: "Timer interval in seconds", Required: true},
			},
		},
		{
			Use:        "game-wait",
			Short:      "Wait for specified number of frames before returning",
			OpName:     "wait",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "frames", Type: "int", Desc: "Frames to wait (60 frames ~ 1s)", Required: true},
			},
		},

		// ==========================================
		// 5. ANIMATIONS & GRAPHICS
		// ==========================================
		{
			Use:        "game-play-animation",
			Short:      "Play/control AnimationPlayer animations at runtime",
			OpName:     "play_animation",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of AnimationPlayer node", Required: true},
				{Name: "animation-name", Type: "string", Desc: "Name of animation to play", Required: true},
				{Name: "action", Type: "string", Desc: "Action: play, stop, pause, queue", Required: false},
			},
		},
		{
			Use:        "game-tween-property",
			Short:      "Animate property on a node at runtime using Tweens",
			OpName:     "tween_property",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of node to animate", Required: true},
				{Name: "property", Type: "string", Desc: "Property name to animate", Required: true},
				{Name: "value", Type: "json", Desc: "JSON of target value to tween to", Required: true},
				{Name: "duration", Type: "float", Desc: "Animation duration in seconds", Required: true},
			},
		},
		{
			Use:        "game-create-animation",
			Short:      "Create a new animation track in AnimationPlayer",
			OpName:     "create_animation",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of AnimationPlayer node", Required: true},
				{Name: "animation-name", Type: "string", Desc: "Name for the new animation", Required: true},
			},
		},
		{
			Use:        "game-animation-tree",
			Short:      "Get/Set property states in AnimationTree node",
			OpName:     "animation_tree",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of AnimationTree node", Required: true},
			},
		},
		{
			Use:        "game-animation-control",
			Short:      "General parameters adjustment for animations",
			OpName:     "animation_control",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path of target Node", Required: true},
			},
		},

		// ==========================================
		// 6. RUNTIME UTILITIES & SCENE MANAGEMENT
		// ==========================================
		{
			Use:        "game-pause",
			Short:      "Pause or resume the active SceneTree",
			OpName:     "pause",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "paused", Type: "bool", Desc: "True to pause, false to resume", Required: false},
			},
		},
		{
			Use:        "game-performance",
			Short:      "Retrieve engine performance monitors (FPS, memory, draw calls)",
			OpName:     "get_performance",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
		{
			Use:        "game-get-nodes-in-group",
			Short:      "List all node paths registered inside a group",
			OpName:     "get_nodes_in_group",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "group-name", Type: "string", Desc: "Name of target group", Required: true},
			},
		},
		{
			Use:        "game-find-nodes-by-class",
			Short:      "Find node paths in active tree matching specific class",
			OpName:     "find_nodes_by_class",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "class-name", Type: "string", Desc: "Class name to filter by (e.g. Sprite2D)", Required: true},
			},
		},
		{
			Use:        "game-manage-group",
			Short:      "Add/remove nodes to groups dynamically in game",
			OpName:     "manage_group",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to target node", Required: true},
				{Name: "group-name", Type: "string", Desc: "Name of the group", Required: true},
				{Name: "action", Type: "string", Desc: "Action: add or remove", Required: true},
			},
		},

		// ==========================================
		// 7. PHYSICS & AUDIO
		// ==========================================
		{
			Use:        "game-raycast",
			Short:      "Perform a 3D raycast query inside running game",
			OpName:     "raycast",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "from", Type: "json", Desc: "Starting point Vector3 (JSON: {'x':0, 'y':0, 'z':0})", Required: true},
				{Name: "to", Type: "json", Desc: "Ending point Vector3 (JSON: {'x':0, 'y':0, 'z':-10})", Required: true},
			},
		},
		{
			Use:        "game-add-collision",
			Short:      "Dynamically create collision shape on static body node",
			OpName:     "add_collision",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to CollisionObject2D/3D node", Required: true},
				{Name: "shape-type", Type: "string", Desc: "Shape type (e.g. RectangleShape2D, BoxShape3D)", Required: true},
				{Name: "extents", Type: "json", Desc: "JSON geometry variables (e.g. {'x':10,'y':10})", Required: false},
			},
		},
		{
			Use:        "game-physics-body",
			Short:      "Set velocities and physical attributes on rigid body nodes",
			OpName:     "physics_body",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to RigidBody2D/3D node", Required: true},
				{Name: "mass", Type: "float", Desc: "Physical mass value", Required: false},
				{Name: "linear-velocity", Type: "json", Desc: "Vector velocity JSON (e.g. {'x':0,'y':10})", Required: false},
			},
		},
		{
			Use:        "game-create-joint",
			Short:      "Create a physical joint connection between rigid bodies",
			OpName:     "create_joint",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "type", Type: "string", Desc: "Joint type (e.g. PinJoint2D, HingeJoint3D)", Required: true},
				{Name: "node-a", Type: "string", Desc: "Path to first rigid body node", Required: true},
				{Name: "node-b", Type: "string", Desc: "Path to second rigid body node", Required: true},
			},
		},
		{
			Use:        "game-bone-pose",
			Short:      "Inspect or modify bone poses on Skeleton nodes",
			OpName:     "bone_pose",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Skeleton3D node", Required: true},
				{Name: "bone-idx", Type: "int", Desc: "Integer index of bone", Required: true},
				{Name: "pose", Type: "json", Desc: "Pose Transform3D JSON representation", Required: true},
			},
		},
		{
			Use:        "game-audio-play",
			Short:      "Trigger play, pause or stop actions on audio stream nodes",
			OpName:     "audio_play",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to AudioStreamPlayer/2D/3D node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: play, pause, stop", Required: true},
			},
		},
		{
			Use:        "game-audio-bus",
			Short:      "Adjust master volume and mute state for an audio bus",
			OpName:     "audio_bus",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "bus-name", Type: "string", Desc: "Name of the target audio bus (e.g. Master)", Required: true},
				{Name: "volume", Type: "float", Desc: "Volume decibels offset (dB)", Required: false},
				{Name: "mute", Type: "bool", Desc: "True to mute, false to unmute", Required: false},
			},
		},
		{
			Use:        "game-audio-effect",
			Short:      "Modify or insert audio effects into bus layout",
			OpName:     "audio_effect",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "bus-name", Type: "string", Desc: "Name of audio bus", Required: true},
				{Name: "action", Type: "string", Desc: "Action: add, remove, enable", Required: true},
				{Name: "effect-type", Type: "string", Desc: "Type of effect (e.g. AudioEffectReverb)", Required: false},
			},
		},
		{
			Use:        "game-audio-bus-layout",
			Short:      "Configure audio bus connections and channels layout",
			OpName:     "audio_bus_layout",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action to perform on bus structure", Required: true},
				{Name: "bus-name", Type: "string", Desc: "Name of audio bus affected", Required: true},
			},
		},
		{
			Use:        "game-audio-spatial",
			Short:      "Tweak 3D sound positioning variables",
			OpName:     "audio_spatial",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to AudioStreamPlayer3D node", Required: true},
				{Name: "max-distance", Type: "float", Desc: "Max distance bounds for volume attenuation", Required: false},
			},
		},

		// ==========================================
		// 8. CAMERA & RENDER OPTIONS
		// ==========================================
		{
			Use:        "game-get-camera",
			Short:      "Get details about active viewport camera",
			OpName:     "get_camera",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
		{
			Use:        "game-set-camera",
			Short:      "Reposition active camera node or alter camera parameters",
			OpName:     "set_camera",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Camera2D/3D node", Required: true},
				{Name: "position", Type: "json", Desc: "Position coordinates Vector2/3 JSON", Required: true},
			},
		},
		{
			Use:        "game-set-particles",
			Short:      "Control emitting status on particle nodes",
			OpName:     "set_particles",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to CPUParticles2D/3D or GPUParticles", Required: true},
				{Name: "emitting", Type: "bool", Desc: "True to start emitting, false to stop", Required: true},
			},
		},
		{
			Use:        "game-viewport",
			Short:      "Modify active viewport size and stretch properties",
			OpName:     "viewport",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to SubViewport node", Required: true},
				{Name: "size", Type: "json", Desc: "JSON of Vector2 size (e.g. {'x':800,'y':600})", Required: true},
			},
		},
		{
			Use:        "game-debug-draw",
			Short:      "Draw primitive shapes in 3D scene for visual debugging",
			OpName:     "debug_draw",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "type", Type: "string", Desc: "Shape type: line, sphere, box", Required: true},
				{Name: "start", Type: "json", Desc: "Vector3 coordinates start point", Required: true},
				{Name: "end", Type: "json", Desc: "Vector3 coordinates end point / size", Required: true},
				{Name: "color", Type: "json", Desc: "Color JSON: {'r':1,'g':0,'b':0,'a':1}", Required: false},
			},
		},
		{
			Use:        "game-environment",
			Short:      "Modify rendering attributes on WorldEnvironment node",
			OpName:     "environment",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "glow-enabled", Type: "bool", Desc: "True to enable bloom/glow, false to disable", Required: false},
			},
		},
		{
			Use:        "game-tilemap",
			Short:      "Read or paint cells on a TileMap node at runtime",
			OpName:     "tilemap",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to TileMap node", Required: true},
				{Name: "coords", Type: "json", Desc: "Vector2 cell coordinates JSON (e.g. {'x':1,'y':2})", Required: true},
				{Name: "source-id", Type: "int", Desc: "TileMap source atlas ID", Required: true},
			},
		},
		{
			Use:        "game-navigate-path",
			Short:      "Calculate path array using NavigationAgent/NavigationServer",
			OpName:     "navigate_path",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "from", Type: "json", Desc: "Vector2/3 coordinates starting point JSON", Required: true},
				{Name: "to", Type: "json", Desc: "Vector2/3 coordinates destination point JSON", Required: true},
			},
		},

		// ==========================================
		// 9. 3D RENDERING & GEOMETRY
		// ==========================================
		{
			Use:        "game-csg",
			Short:      "Perform boolean geometry operations on CSG nodes at runtime",
			OpName:     "csg",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to CSGShape3D node", Required: true},
				{Name: "operation", Type: "int", Desc: "CSG operation index (0=Union, 1=Intersection, 2=Subtraction)", Required: true},
			},
		},
		{
			Use:        "game-multimesh",
			Short:      "Create and set transform instances on MultiMeshInstance3D",
			OpName:     "multimesh",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to MultiMeshInstance3D node", Required: true},
				{Name: "instance-count", Type: "int", Desc: "Total instances count allocated", Required: true},
			},
		},
		{
			Use:        "game-procedural-mesh",
			Short:      "Generate a procedural mesh on ArrayMesh dynamically",
			OpName:     "procedural_mesh",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to MeshInstance3D node", Required: true},
				{Name: "vertices", Type: "json", Desc: "JSON array of Vector3 vertices positions", Required: true},
			},
		},
		{
			Use:        "game-light-3d",
			Short:      "Alter energy and shadows on Light3D nodes",
			OpName:     "light_3d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Directional/Omni/SpotLight3D node", Required: true},
				{Name: "light-energy", Type: "float", Desc: "Multiplier light energy value", Required: true},
			},
		},
		{
			Use:        "game-mesh-instance",
			Short:      "Assign primitive meshes to MeshInstance3D at runtime",
			OpName:     "mesh_instance",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to MeshInstance3D node", Required: true},
				{Name: "primitive", Type: "string", Desc: "Primitive mesh shape name (BoxMesh, SphereMesh, etc.)", Required: true},
			},
		},
		{
			Use:        "game-gridmap",
			Short:      "Place cells on GridMap nodes in 3D space",
			OpName:     "gridmap",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to GridMap node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: set_cell or get_cell", Required: true},
				{Name: "coords", Type: "json", Desc: "Vector3 coordinates grid position JSON", Required: true},
				{Name: "item", Type: "int", Desc: "Mesh index ID to place (for set_cell action)", Required: false},
			},
		},
		{
			Use:        "game-3d-effects",
			Short:      "Spawn 3D Decal or screen particles effect dynamically",
			OpName:     "3d_effects",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "type", Type: "string", Desc: "Effect type: Decal, Particles", Required: true},
				{Name: "texture-path", Type: "string", Desc: "Resource path of decal texture", Required: true},
			},
		},
		{
			Use:        "game-gi",
			Short:      "Modify settings on VoxelGI nodes for global illumination",
			OpName:     "gi",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to VoxelGI node", Required: true},
				{Name: "subdiv", Type: "int", Desc: "GI subdivision index", Required: true},
			},
		},
		{
			Use:        "game-path-3d",
			Short:      "Generate Curve3D points on Path3D nodes at runtime",
			OpName:     "path_3d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Path3D node", Required: true},
				{Name: "points", Type: "json", Desc: "JSON list of Vector3 points representing curve path", Required: true},
			},
		},
		{
			Use:        "game-sky",
			Short:      "Change background Sky resource in WorldEnvironment",
			OpName:     "sky",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to WorldEnvironment node", Required: true},
				{Name: "sky-material", Type: "string", Desc: "Type of sky material (e.g. PanoramaSkyMaterial)", Required: true},
			},
		},
		{
			Use:        "game-camera-attributes",
			Short:      "Enable depth of field (DoF) and camera post process filters",
			OpName:     "camera_attributes",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Camera3D node", Required: true},
				{Name: "dof-blur-far-enabled", Type: "bool", Desc: "True to enable Far blur, false to disable", Required: true},
			},
		},
		{
			Use:        "game-navigation-3d",
			Short:      "Trigger NavMesh baking or update navigators positions in 3D",
			OpName:     "navigation_3d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action: bake, rebuild", Required: true},
			},
		},
		{
			Use:        "game-physics-3d",
			Short:      "Execute low-level 3D physics queries (intersect ray, collision check)",
			OpName:     "physics_3d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action: intersect_ray, intersect_shape", Required: true},
			},
		},

		// ==========================================
		// 10. 2D SYSTEMS
		// ==========================================
		{
			Use:        "game-canvas",
			Short:      "Reorder draw layers on CanvasLayer nodes",
			OpName:     "canvas",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to CanvasLayer node", Required: true},
				{Name: "layer", Type: "int", Desc: "Drawing priority layer index", Required: true},
			},
		},
		{
			Use:        "game-canvas-draw",
			Short:      "Perform draw operations dynamically (draw rect, circle, line) in custom node",
			OpName:     "canvas_draw",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to node overriding _draw()", Required: true},
				{Name: "type", Type: "string", Desc: "Primitive shape: rect, line, circle", Required: true},
				{Name: "rect", Type: "json", Desc: "JSON configuration coordinates of shape", Required: true},
				{Name: "color", Type: "json", Desc: "Color RGBA dictionary JSON", Required: false},
			},
		},
		{
			Use:        "game-light-2d",
			Short:      "Change lighting variables on Light2D nodes",
			OpName:     "light_2d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Light2D node", Required: true},
				{Name: "energy", Type: "float", Desc: "Light multiplier energy intensity", Required: true},
			},
		},
		{
			Use:        "game-parallax",
			Short:      "Change mirroring offsets on ParallaxLayer nodes",
			OpName:     "parallax",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to ParallaxLayer node", Required: true},
				{Name: "motion-mirroring", Type: "json", Desc: "Vector2 mirroring size boundaries JSON", Required: true},
			},
		},
		{
			Use:        "game-shape-2d",
			Short:      "Set points dynamically on CollisionPolygon2D/Line2D nodes",
			OpName:     "shape_2d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Line2D or CollisionPolygon2D node", Required: true},
				{Name: "points", Type: "json", Desc: "JSON array of Vector2 coordinates", Required: true},
			},
		},
		{
			Use:        "game-path-2d",
			Short:      "Alter curve points on Path2D nodes at runtime",
			OpName:     "path_2d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Path2D node", Required: true},
				{Name: "points", Type: "json", Desc: "JSON array of Vector2 points defining the path", Required: true},
			},
		},
		{
			Use:        "game-physics-2d",
			Short:      "Perform low-level 2D physics queries (intersect ray, collision check)",
			OpName:     "physics_2d",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action: intersect_ray, intersect_point", Required: true},
			},
		},

		// ==========================================
		// 11. NETWORKING & RPC
		// ==========================================
		{
			Use:        "game-http-request",
			Short:      "Execute HTTP client request dynamically inside game",
			OpName:     "http_request",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "url", Type: "string", Desc: "Web URL target endpoint", Required: true},
				{Name: "method", Type: "string", Desc: "HTTP Method (GET, POST, etc.)", Required: false},
			},
		},
		{
			Use:        "game-websocket",
			Short:      "Control WebSocket client connections",
			OpName:     "websocket",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "url", Type: "string", Desc: "WebSocket Server URL (e.g. ws://127.0.0.1:8080)", Required: true},
				{Name: "action", Type: "string", Desc: "Action: connect or disconnect", Required: true},
			},
		},
		{
			Use:        "game-multiplayer",
			Short:      "Manage ENetMultiplayerPeer setup (hosts server, client connect)",
			OpName:     "multiplayer",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action: create_server, create_client", Required: true},
				{Name: "port", Type: "int", Desc: "Network connection port number", Required: false},
			},
		},
		{
			Use:        "game-rpc",
			Short:      "Invoke RPC (Remote Procedure Call) functions programmatically",
			OpName:     "rpc",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to target node", Required: true},
				{Name: "method", Type: "string", Desc: "Name of RPC registered method", Required: true},
				{Name: "args", Type: "json", Desc: "JSON array of parameters for method", Required: false},
			},
		},

		// ==========================================
		// 12. WINDOW, OS & SYSTEM COMMANDS
		// ==========================================
		{
			Use:        "game-window",
			Short:      "Set resolution size or window title",
			OpName:     "window",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "size", Type: "json", Desc: "Vector2 size resolution JSON (e.g. {'x':1024,'y':768})", Required: false},
				{Name: "title", Type: "string", Desc: "New title text for the window", Required: false},
			},
		},
		{
			Use:        "game-os-info",
			Short:      "Get operating system details from running environment",
			OpName:     "os_info",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
		{
			Use:        "game-time-scale",
			Short:      "Adjust game speed multiplier Engine.time_scale",
			OpName:     "time_scale",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "scale", Type: "float", Desc: "Speed factor multiplier (e.g. 0.5 for slow motion)", Required: true},
			},
		},
		{
			Use:        "game-process-mode",
			Short:      "Change process mode (pause behavior) on nodes",
			OpName:     "process_mode",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to node in tree", Required: true},
				{Name: "mode", Type: "int", Desc: "Process mode integer (0=Inherit, 1=Always, 2=WhenPaused, 3=Paused, 4=Disabled)", Required: true},
			},
		},
		{
			Use:        "game-world-settings",
			Short:      "Change global physics settings (gravity multiplier, time step)",
			OpName:     "world_settings",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "gravity", Type: "float", Desc: "Default physics gravity value", Required: false},
			},
		},
		{
			Use:        "game-locale",
			Short:      "Read or write system language localization",
			OpName:     "locale",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action: set or get", Required: true},
				{Name: "locale", Type: "string", Desc: "Language locale code (e.g. it, en)", Required: false},
			},
		},

		// ==========================================
		// 13. UI CONTROLS & COMPONENT INTERACTIONS
		// ==========================================
		{
			Use:        "game-ui-control",
			Short:      "Alter mouse filter on UI control nodes",
			OpName:     "ui_control",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Control node", Required: true},
				{Name: "mouse-filter", Type: "int", Desc: "Filter value (0=Stop, 1=Pass, 2=Ignore)", Required: true},
			},
		},
		{
			Use:        "game-ui-text",
			Short:      "Manipulate string contents inside LineEdit/TextEdit",
			OpName:     "ui_text",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to LineEdit/TextEdit node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: set_text, get_text, append_text", Required: true},
				{Name: "text", Type: "string", Desc: "Value of string to set/append", Required: false},
			},
		},
		{
			Use:        "game-ui-popup",
			Short:      "Trigger popups, dialog boxes or hide menus",
			OpName:     "ui_popup",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to PopupMenu/AcceptDialog node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: popup, hide, close", Required: true},
			},
		},
		{
			Use:        "game-ui-tree",
			Short:      "Select or inspect hierarchical items inside Tree node",
			OpName:     "ui_tree",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Tree node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: select_item, clear, get_selected", Required: true},
				{Name: "item-path", Type: "string", Desc: "Path to Tree item", Required: false},
			},
		},
		{
			Use:        "game-ui-item-list",
			Short:      "Select or query elements inside ItemList nodes",
			OpName:     "ui_item_list",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to ItemList node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: select, deselect, get_selected", Required: true},
				{Name: "index", Type: "int", Desc: "Item index position to act on", Required: false},
			},
		},
		{
			Use:        "game-ui-tabs",
			Short:      "Switch or query active tab inside TabContainer",
			OpName:     "ui_tabs",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to TabContainer/TabBar node", Required: true},
				{Name: "current-tab", Type: "int", Desc: "Tab index to activate", Required: true},
			},
		},
		{
			Use:        "game-ui-menu",
			Short:      "Choose item and click on option within Menus",
			OpName:     "ui_menu",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to MenuButton/OptionButton node", Required: true},
				{Name: "action", Type: "string", Desc: "Action: click_item, clear, get_item_count", Required: true},
				{Name: "index", Type: "int", Desc: "Index ID of menu option to select", Required: false},
			},
		},
		{
			Use:        "game-ui-range",
			Short:      "Adjust numerical values on HSlider/VSlider/ProgressBar",
			OpName:     "ui_range",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "node-path", Type: "string", Desc: "Path to Slider/ProgressBar/SpinBox node", Required: true},
				{Name: "value", Type: "float", Desc: "Numeric float value to assign", Required: true},
			},
		},

		// ==========================================
		// 14. RENDERING & RESOURCES
		// ==========================================
		{
			Use:        "game-render-settings",
			Short:      "Change rendering pipeline features (MSAA, anti-aliasing)",
			OpName:     "render_settings",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "msaa-3d", Type: "int", Desc: "MSAA 3D quality level (0=Disabled, 1=2x, 2=4x, 3=8x)", Required: false},
			},
		},
		{
			Use:        "game-resource",
			Short:      "Read resource data variables inside game",
			OpName:     "resource",
			IsHeadless: false,
			Args: []DynamicArg{
				{Name: "action", Type: "string", Desc: "Action to perform on target resource", Required: true},
			},
		},

		// ==========================================
		// 15. ERRORS & LOGS
		// ==========================================
		{
			Use:        "game-get-errors",
			Short:      "Retrieve errors reported in Godot logs",
			OpName:     "game_get_errors",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
		{
			Use:        "game-get-logs",
			Short:      "Retrieve runtime print logs from active game",
			OpName:     "game_get_logs",
			IsHeadless: false,
			Args:       []DynamicArg{},
		},
	}

	for _, def := range defs {
		d := def
		c := &cobra.Command{
			Use:   d.Use,
			Short: d.Short,
			RunE: func(cmd *cobra.Command, args []string) error {
				params := make(map[string]interface{})
				for _, arg := range d.Args {
					var val interface{}
					var err error

					if cmd.Flags().Changed(arg.Name) {
						switch arg.Type {
						case "string":
							val, err = cmd.Flags().GetString(arg.Name)
						case "int":
							val, err = cmd.Flags().GetInt(arg.Name)
						case "bool":
							val, err = cmd.Flags().GetBool(arg.Name)
						case "float":
							val, err = cmd.Flags().GetFloat64(arg.Name)
						case "json":
							var jsonStr string
							jsonStr, err = cmd.Flags().GetString(arg.Name)
							if err == nil && jsonStr != "" {
								var parsed interface{}
								if errJson := json.Unmarshal([]byte(jsonStr), &parsed); errJson == nil {
									val = parsed
								} else {
									val = jsonStr
								}
							}
						}
						if err != nil {
							return NewExitCodeError(2, err)
						}
						godotKey := strings.ReplaceAll(arg.Name, "-", "_")
						params[godotKey] = val
					} else if arg.Required {
						return NewExitCodeError(2, fmt.Errorf("--%s is required", arg.Name))
					}
				}

				if d.IsHeadless {
					return executeHeadlessOp(d.OpName, params)
				} else {
					return executeTcpCommand(d.OpName, params)
				}
			},
		}

		for _, arg := range d.Args {
			switch arg.Type {
			case "string", "json":
				c.Flags().String(arg.Name, "", arg.Desc)
			case "int":
				c.Flags().Int(arg.Name, 0, arg.Desc)
			case "bool":
				c.Flags().Bool(arg.Name, false, arg.Desc)
			case "float":
				c.Flags().Float64(arg.Name, 0.0, arg.Desc)
			}
			if arg.Required {
				_ = c.MarkFlagRequired(arg.Name)
			}
		}

		RootCmd.AddCommand(c)
	}
}
