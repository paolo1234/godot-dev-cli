# Indice di Mappatura Completo: 149 Strumenti e Integrazione CLI

Questo documento descrive come mappare ed eseguire ciascuno dei **149 strumenti** ereditati dal vecchio sistema MCP utilizzando la nuova CLI autonoma `godot-dev-cli`.

---

## 💡 Regola d'Oro per la Mappatura

Tutte le 149 funzionalità possono essere invocate in tre modi diversi a seconda del tipo di comando:

1. **Comandi CLI Diretti**: Alcuni strumenti di uso frequente hanno un comando dedicato (es. `scene-create`, `game-eval`).
2. **Gateway Offline (`exec-headless`)**: Qualsiasi comando di tipo "Headless" o "Editor" che non richiede il gioco in esecuzione e agisce sui file sul disco (es. `load_sprite`, `export_mesh_library`) si esegue tramite:
   ```bash
   godot-dev-cli exec-headless --op "<nome_operazione>" --params '<json_parametri>'
   ```
3. **Gateway Runtime (`exec-game`)**: Qualsiasi comando "game_*" o "Runtime" (che interagisce con il gioco in esecuzione sulla porta TCP 9090) si esegue tramite:
   ```bash
   godot-dev-cli exec-game --command "<nome_comando>" --params '<json_parametri>'
   ```

---

## 📂 Mappatura Dettagliata per Categoria

### 1. Gestione Progetto (Project Management)

| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `launch_editor` | **`godot-dev-cli editor`** | Nessuno |
| `run_project` | **`godot-dev-cli run`** | `--scene "res://main.tscn"` |
| `stop_project` | *Interruzione di processo (SIGINT/Ctrl+C su CLI)* | Nessuno |
| `get_debug_output` | *Output diretto sul terminale lanciato da CLI* | Nessuno |
| `get_godot_version` | **`godot-dev-cli version`** | Nessuno |
| `list_projects` | **`godot-dev-cli list-projects`** | `--dir "." --recursive` |
| `get_project_info` | **`godot-dev-cli get-project-info`** | Nessuno |

---

### 2. Operazioni Headless su Scene (Scene Management & Headless)

| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `create_scene` | **`godot-dev-cli scene-create`** | `--scene-path "res://main.tscn" --root-node-type "Node2D"` |
| `add_node` | **`godot-dev-cli scene-add-node`** | `--scene-path "res://main.tscn" --node-name "Player" --node-type "CharacterBody2D"` |
| `load_sprite` | **`exec-headless --op "load_sprite"`** | `--params '{"scene_path":"res://main.tscn", "texture_path":"res://icon.svg", "node_path":"Sprite2D"}'` |
| `export_mesh_library` | **`exec-headless --op "export_mesh_library"`** | `--params '{"scene_path":"res://tiles.tscn", "output_path":"res://tiles.meshlib"}'` |
| `save_scene` | **`exec-headless --op "save_scene"`** | `--params '{"scene_path":"res://main.tscn"}'` |
| `get_uid` | **`exec-headless --op "get_uid"`** | `--params '{"file_path":"res://main.tscn"}'` |
| `update_project_uids` | **`exec-headless --op "resave_resources"`** | `--params '{}'` |
| `read_scene` | **`godot-dev-cli scene-read`** | `--scene-path "res://main.tscn"` |
| `modify_scene_node` | **`godot-dev-cli scene-modify-node`** | `--scene-path "res://main.tscn" --node-path "Player" --properties '{"speed":200}'` |
| `remove_scene_node` | **`godot-dev-cli scene-remove-node`** | `--scene-path "res://main.tscn" --node-path "SpriteToDelete"` |
| `attach_script` | **`exec-headless --op "attach_script"`** | `--params '{"scene_path":"res://main.tscn", "node_path":"Player", "script_path":"res://player.gd"}'` |
| `create_resource` | **`exec-headless --op "create_resource"`** | `--params '{"resource_path":"res://mat.tres", "resource_type":"StandardMaterial3D", "properties":{"albedo_color":{"r":1,"g":0,"b":0,"a":1}}}'` |
| `manage_resource` | **`exec-headless --op "manage_resource"`** | `--params '{"resource_path":"res://mat.tres", "properties":{"roughness":0.5}}'` |
| `create_script` | **`godot-dev-cli file-write`** | `--path "res://player.gd" --content "extends Node\nfunc _ready():\n\tpass"` |
| `manage_scene_signals` | **`exec-headless --op "manage_scene_signals"`** | `--params '{"scene_path":"res://main.tscn", "action":"connect", "from_node":"Button", "signal_name":"pressed", "to_node":"Player", "method_name":"_on_button_pressed"}'` |
| `manage_scene_structure` | **`exec-headless --op "manage_scene_structure"`** | `--params '{"scene_path":"res://main.tscn", "action":"rename", "node_path":"OldName", "new_name":"NewName"}'` |
| `manage_theme_resource` | **`exec-headless --op "manage_theme_resource"`** | `--params '{"theme_path":"res://theme.tres", "action":"set_color", "theme_item":"font_color", "theme_type":"Label", "value":{"r":1,"g":1,"b":1,"a":1}}'` |

---

### 3. File I/O e Configurazione Progetto

| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `read_file` | **`godot-dev-cli file-read`** | `--path "res://player.gd"` |
| `write_file` | **`godot-dev-cli file-write`** | `--path "res://config.json" --content "{}"` |
| `delete_file` | **`godot-dev-cli file-delete`** | `--path "res://temp.txt"` |
| `rename_file` | **`godot-dev-cli file-rename`** | `--path "res://old.gd" --new-path "res://new.gd"` |
| `create_directory` | **`godot-dev-cli dir-create`** | `--path "res://scenes"` |
| `read_project_settings` | **`godot-dev-cli project-settings-read`**| Nessuno |
| `modify_project_settings`| **`godot-dev-cli project-settings-modify`**| `--section "application" --key "config/name" --value '"MyGame"'` |
| `list_project_files` | **`godot-dev-cli list-project-files`** | `--ext "gd,tscn"` |
| `manage_autoloads` | **`godot-dev-cli manage-autoloads`** | `--action "add" --name "Global" --path "res://global.gd"` |
| `manage_input_map` | **`godot-dev-cli manage-input-map`** | `--action "add" --action-name "jump" --key "Space"` |
| `manage_export_presets` | **`godot-dev-cli manage-export-presets`**| `--action "list"` |
| `manage_layers` | **`godot-dev-cli project-settings-modify`**| Modifica le impostazioni sotto `layer_names/2d_physics/` |
| `manage_plugins` | **`godot-dev-cli project-settings-modify`**| Abilita/Disabilita sotto la sezione `[editor_plugins]` |
| `manage_translations` | **`godot-dev-cli project-settings-modify`**| Aggiunge file sotto `[internationalization]` |

---

### 4. Interazione Live Runtime (TCP - Gioco in Esecuzione)

Tutti questi comandi richiedono che il gioco sia stato avviato con il comando `godot-dev-cli run` (porta 9090 attiva).

#### 4.1 Ispezione & Manipolazione Nodi a Runtime
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_get_scene_tree` | **`godot-dev-cli game-scene-tree`** | Nessuno |
| `game_get_node_info` | **`exec-game --command "get_node_info"`** | `--params '{"node_path":"/root/Player"}'` |
| `game_get_property` | **`godot-dev-cli game-property-get`** | `--node-path "/root/Player" --property "position"` |
| `game_set_property` | **`godot-dev-cli game-property-set`** | `--node-path "/root/Player" --property "speed" --value 300` |
| `game_call_method` | **`godot-dev-cli game-method-call`** | `--node-path "/root/Player" --method "take_damage" --args "[25]"` |
| `game_instantiate_scene`| **`exec-game --command "instantiate_scene"`**| `--params '{"scene_path":"res://enemy.tscn", "parent_path":"/root/World"}'` |
| `game_spawn_node` | **`exec-game --command "spawn_node"`** | `--params '{"type":"Sprite2D", "name":"Spawnee", "parent":"/root/World"}'` |
| `game_remove_node` | **`exec-game --command "remove_node"`** | `--params '{"node_path":"/root/World/Spawnee"}'` |
| `game_reparent_node` | **`exec-game --command "reparent_node"`** | `--params '{"node_path":"/root/Player", "new_parent_path":"/root/NewParent"}'` |
| `game_change_scene` | **`exec-game --command "change_scene"`** | `--params '{"scene_path":"res://levels/level2.tscn"}'` |
| `game_serialize_state` | **`exec-game --command "serialize_state"`** | `--params '{}'` (restituisce lo stato serializzato) |

#### 4.2 Code Execution (Scripting Runtime)
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_eval` | **`godot-dev-cli game-eval`** | `--code "return get_node('/root/Player').position"` |

#### 4.3 Input & Simulazione
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_click` | **`exec-game --command "click"`** | `--params '{"x":100, "y":200, "button":1}'` |
| `game_key_press` | **`exec-game --command "key_press"`** | `--params '{"key":"SPACE", "pressed":true}'` |
| `game_key_hold` | **`exec-game --command "key_hold"`** | `--params '{"key":"W"}'` |
| `game_key_release` | **`exec-game --command "key_release"`** | `--params '{"key":"W"}'` |
| `game_mouse_move` | **`exec-game --command "mouse_move"`** | `--params '{"x":150, "y":250}'` |
| `game_mouse_drag` | **`exec-game --command "mouse_drag"`** | `--params '{"from_x":100, "from_y":100, "to_x":200, "to_y":200, "duration":1.0}'` |
| `game_scroll` | **`exec-game --command "scroll"`** | `--params '{"x":0, "y":10, "factor":1.0}'` |
| `game_gamepad` | **`exec-game --command "gamepad"`** | `--params '{"device":0, "button":11, "pressed":true}'` (es. D-Pad Down) |
| `game_touch` | **`exec-game --command "touch"`** | `--params '{"x":100, "y":100, "pressed":true, "index":0}'` |
| `game_input_state` | **`exec-game --command "input_state"`** | `--params '{}'` (restituisce coordinate del mouse e tasti premuti) |
| `game_input_action` | **`exec-game --command "input_action"`** | `--params '{"action_name":"jump", "strength":1.0}'` |

#### 4.4 Segnali & Timing
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_connect_signal` | **`exec-game --command "connect_signal"`**| `--params '{"node_path":"/root/Button", "signal_name":"pressed", "target_node_path":"/root/Player", "method_name":"jump"}'` |
| `game_disconnect_signal`| **`exec-game --command "disconnect_signal"`**| `--params '{"node_path":"/root/Button", "signal_name":"pressed", "target_node_path":"/root/Player", "method_name":"jump"}'` |
| `game_emit_signal` | **`exec-game --command "emit_signal"`** | `--params '{"node_path":"/root/Player", "signal_name":"health_changed", "args":[80]}'` |
| `game_list_signals` | **`exec-game --command "list_signals"`** | `--params '{"node_path":"/root/Player"}'` |
| `game_await_signal` | **`exec-game --command "await_signal"`** | `--params '{"node_path":"/root/Player", "signal_name":"died", "timeout":5.0}'` |
| `game_create_timer` | **`exec-game --command "create_timer"`** | `--params '{"parent_path":"/root", "wait_time":2.0}'` |
| `game_wait` | **`exec-game --command "wait"`** | `--params '{"frames":60}'` |

#### 4.5 Animazioni, Fisica & Audio
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_play_animation` | **`exec-game --command "play_animation"`**| `--params '{"node_path":"/root/Player/Anim", "animation_name":"walk"}'` |
| `game_tween_property` | **`exec-game --command "tween_property"`**| `--params '{"node_path":"/root/Player", "property":"modulate", "value":{"r":1,"g":0,"b":0,"a":1}, "duration":0.5}'` |
| `game_raycast` | **`exec-game --command "raycast"`** | `--params '{"from":{"x":0,"y":0,"z":0}, "to":{"x":0,"y":-10,"z":0}}'` |
| `game_add_collision` | **`exec-game --command "add_collision"`**| `--params '{"node_path":"/root/Player", "shape_type":"RectangleShape2D", "extents":{"x":10,"y":20}}'` |
| `game_physics_body` | **`exec-game --command "physics_body"`** | `--params '{"node_path":"/root/Player", "mass":2.0, "linear_velocity":{"x":0,"y":10}}'` |
| `game_create_joint` | **`exec-game --command "create_joint"`** | `--params '{"type":"PinJoint2D", "node_a":"/root/A", "node_b":"/root/B"}'` |
| `game_bone_pose` | **`exec-game --command "bone_pose"`** | `--params '{"node_path":"/root/Skeleton", "bone_idx":0, "pose":{"position":{"x":0,"y":1,"z":0}}}'` |
| `game_audio_play` | **`exec-game --command "audio_play"`** | `--params '{"node_path":"/root/MusicPlayer", "action":"play"}'` |
| `game_audio_bus` | **`exec-game --command "audio_bus"`** | `--params '{"bus_name":"Master", "volume":-10.0, "mute":false}'` |
| `game_audio_effect` | **`exec-game --command "audio_effect"`** | `--params '{"bus_name":"Master", "action":"add", "effect_type":"AudioEffectReverb"}'` |
| `game_audio_bus_layout` | **`exec-game --command "audio_bus_layout"`**| `--params '{"action":"add_bus", "bus_name":"SFX"}'` |
| `game_audio_spatial` | **`exec-game --command "audio_spatial"`** | `--params '{"node_path":"/root/AudioSpatial", "max_distance":20.0}'` |

#### 4.6 Interfaccia Utente (UI theme, Tree, ItemList, etc.)
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_get_ui` | **`exec-game --command "get_ui_elements"`**| Nessuno |
| `game_ui_control` | **`exec-game --command "ui_control"`** | `--params '{"node_path":"/root/UI/Button", "mouse_filter":1}'` |
| `game_ui_text` | **`exec-game --command "ui_text"`** | `--params '{"node_path":"/root/UI/Input", "action":"set_text", "text":"Ciao"}'` |
| `game_ui_popup` | **`exec-game --command "ui_popup"`** | `--params '{"node_path":"/root/UI/Dialog", "action":"popup"}'` |
| `game_ui_tree` | **`exec-game --command "ui_tree"`** | `--params '{"node_path":"/root/UI/Tree", "action":"select_item", "item_path":"/root/Item"}'` |
| `game_ui_item_list` | **`exec-game --command "ui_item_list"`** | `--params '{"node_path":"/root/UI/List", "action":"select", "index":1}'` |
| `game_ui_tabs` | **`exec-game --command "ui_tabs"`** | `--params '{"node_path":"/root/UI/Tabs", "current_tab":2}'` |
| `game_ui_menu` | **`exec-game --command "ui_menu"`** | `--params '{"node_path":"/root/UI/Menu", "action":"click_item", "index":0}'` |
| `game_ui_range` | **`exec-game --command "ui_range"`** | `--params '{"node_path":"/root/UI/Slider", "value":75.0}'` |
| `game_ui_theme` | **`exec-game --command "ui_theme"`** | `--params '{"node_path":"/root/UI/Control", "color_override":{"name":"font_color", "color":{"r":1,"g":0,"b":0,"a":1}}}'` |

#### 4.7 3D, Grafica & Rendering (CSG, Luci, Mesh, GridMap, Sky, Viewport, etc.)
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_csg` | **`exec-game --command "csg"`** | `--params '{"node_path":"/root/CSGBox", "operation":0}'` (es. Union) |
| `game_multimesh` | **`exec-game --command "multimesh"`** | `--params '{"node_path":"/root/MultiMesh", "instance_count":100}'` |
| `game_procedural_mesh` | **`exec-game --command "procedural_mesh"`**| `--params '{"node_path":"/root/Mesh", "vertices":[{"x":0,"y":0,"z":0}, {"x":1,"y":0,"z":0}, {"x":0,"y":1,"z":0}]}'` |
| `game_light_3d` | **`exec-game --command "light_3d"`** | `--params '{"node_path":"/root/DirectionalLight", "light_energy":2.0}'` |
| `game_mesh_instance` | **`exec-game --command "mesh_instance"`**| `--params '{"node_path":"/root/Mesh", "primitive":"BoxMesh"}'` |
| `game_gridmap` | **`exec-game --command "gridmap"`** | `--params '{"node_path":"/root/GridMap", "action":"set_cell", "coords":{"x":0,"y":0,"z":0}, "item":1}'` |
| `game_3d_effects` | **`exec-game --command "3d_effects"`** | `--params '{"type":"Decal", "texture_path":"res://decal.svg"}'` |
| `game_gi` | **`exec-game --command "gi"`** | `--params '{"node_path":"/root/VoxelGI", "subdiv":3}'` (64x64x64) |
| `game_path_3d` | **`exec-game --command "path_3d"`** | `--params '{"node_path":"/root/Path", "points":[{"x":0,"y":0,"z":0}, {"x":5,"y":0,"z":5}]}'` |
| `game_sky` | **`exec-game --command "sky"`** | `--params '{"node_path":"/root/WorldEnvironment", "sky_material":"PhysicalSkyMaterial"}'` |
| `game_camera_attributes`| **`exec-game --command "camera_attributes"`**| `--params '{"node_path":"/root/Camera", "dof_blur_far_enabled":true}'` |
| `game_navigation_3d` | **`exec-game --command "navigation_3d"`**| `--params '{"action":"bake"}'` |
| `game_physics_3d` | **`exec-game --command "physics_3d"`** | `--params '{"action":"intersect_ray", "from":{"x":0,"y":5,"z":0}, "to":{"x":0,"y":-5,"z":0}}'` |
| `game_get_camera` | **`exec-game --command "get_camera"`** | `--params '{}'` |
| `game_set_camera` | **`exec-game --command "set_camera"`** | `--params '{"node_path":"/root/Camera", "position":{"x":0,"y":10,"z":20}}'` |
| `game_set_particles` | **`exec-game --command "set_particles"`**| `--params '{"node_path":"/root/Particles", "amount":50, "emitting":true}'` |
| `game_viewport` | **`exec-game --command "viewport"`** | `--params '{"node_path":"/root/SubViewport", "size":{"x":512,"y":512}}'` |
| `game_debug_draw` | **`exec-game --command "debug_draw"`** | `--params '{"type":"line", "start":{"x":0,"y":0,"z":0}, "end":{"x":10,"y":0,"z":0}, "color":{"r":1,"g":0,"b":0,"a":1}}'` |
| `game_render_settings` | **`exec-game --command "render_settings"`**| `--params '{"msaa_3d":2}'` |

#### 4.8 2D Systems (Canvas, Light2D, Parallax, Shape2D, Path2D, etc.)
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_canvas` | **`exec-game --command "canvas"`** | `--params '{"node_path":"/root/CanvasLayer", "layer":2}'` |
| `game_canvas_draw` | **`exec-game --command "canvas_draw"`** | `--params '{"node_path":"/root/CustomDrawNode", "type":"rect", "rect":{"x":0,"y":0,"w":100,"h":100}, "color":{"r":0,"g":1,"b":0,"a":1}}'` |
| `game_light_2d` | **`exec-game --command "light_2d"`** | `--params '{"node_path":"/root/PointLight2D", "energy":1.5}'` |
| `game_parallax` | **`exec-game --command "parallax"`** | `--params '{"node_path":"/root/ParallaxLayer", "motion_mirroring":{"x":256,"y":0}}'` |
| `game_shape_2d` | **`exec-game --command "shape_2d"`** | `--params '{"node_path":"/root/Line2D", "points":[{"x":0,"y":0}, {"x":100,"y":100}]}'` |
| `game_path_2d` | **`exec-game --command "path_2d"`** | `--params '{"node_path":"/root/Path2D", "points":[{"x":0,"y":0}, {"x":50,"y":50}]}'` |
| `game_physics_2d` | **`exec-game --command "physics_2d"`** | `--params '{"action":"intersect_point", "point":{"x":100,"y":100}}'` |

#### 4.9 Reti, Connettività & RPC (http, websocket, multiplayer, rpc)
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_http_request` | **`exec-game --command "http_request"`**| `--params '{"url":"https://api.github.com", "method":"GET"}'` |
| `game_websocket` | **`exec-game --command "websocket"`** | `--params '{"url":"ws://127.0.0.1:8080", "action":"connect"}'` |
| `game_multiplayer` | **`exec-game --command "multiplayer"`**| `--params '{"action":"create_server", "port":9999}'` |
| `game_rpc` | **`exec-game --command "rpc"`** | `--params '{"node_path":"/root/NetworkNode", "method":"sync_player", "args":[12, {"x":0,"y":0}]}'` |

#### 4.10 Controllo Finestra, OS & Ambiente di Gioco
| Strumento MCP | Equivalente CLI / Invocazione | Parametri Esempio |
| :--- | :--- | :--- |
| `game_window` | **`exec-game --command "window"`** | `--params '{"size":{"x":1280,"y":720}, "title":"Titolo"}'` |
| `game_os_info` | **`exec-game --command "os_info"`** | `--params '{}'` |
| `game_time_scale` | **`exec-game --command "time_scale"`** | `--params '{"scale":0.5}'` |
| `game_process_mode` | **`exec-game --command "process_mode"`**| `--params '{"node_path":"/root/Enemy", "mode":4}'` (PROCESS_MODE_DISABLED) |
| `game_world_settings` | **`exec-game --command "world_settings"`**| `--params '{"gravity":9.8}'` |
| `game_locale` | **`exec-game --command "locale"`** | `--params '{"action":"set", "locale":"it"}'` |
| `game_environment` | **`exec-game --command "environment"`** | `--params '{"glow_enabled":true, "tonemap":2}'` |

---

## 🤖 Come Usare Questa Tabella da Agenti AI

Se sei un agente AI incaricato di sviluppare un gioco, segui queste indicazioni per non sprecare token:
1. **Controlla se esiste il comando CLI dedicato** nella colonna "Equivalente CLI". Se c'è, preferisci sempre quello per la semplicità e l'efficienza.
2. **Se non esiste**, identifica se il comando è offline o online.
3. Invoca la CLI usando `exec-headless` o `exec-game` passando l'operazione corretta e il relativo JSON nei flag.
