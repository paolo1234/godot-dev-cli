# Indice di Mappatura Completo: 149 Strumenti e Integrazione CLI NATIVA

Questo documento descrive come mappare ed eseguire ciascuno dei **149 strumenti** ereditati dal vecchio sistema MCP utilizzando la nuova CLI autonoma `godot-dev-cli`. 

Grazie all'ultimo aggiornamento, la CLI espone ora **subcomandi Go nativi di prima classe** con flag dedicati per ciascuna operazione (senza la necessità di passare parametri JSON complessi).

---

## 💡 Regola d'Oro per la Mappatura

Tutti i 149 strumenti sono ora mappati direttamente in subcomandi nativi strutturati come segue:

1. **Operazioni su File e Scene Offline (Headless)**: Identificati dal prefisso `scene-*` o `file-*` (es. `scene-create`, `scene-load-sprite`).
2. **Interazioni Runtime col Gioco (TCP)**: Identificati dal prefisso `game-*` (es. `game-click`, `game-tween-property`, `game-play-animation`).
3. **Gateway di Fallback**: Qualora si preferisca passare parametri generici grezzi in formato JSON:
   - **Offline**: `godot-dev-cli exec-headless --op "<nome_op>" --params '<json>'`
   - **Runtime**: `godot-dev-cli exec-game --command "<nome_cmd>" --params '<json>'`

---

## 📂 Mappatura Dettagliata per Categoria

### 1. Gestione Progetto (Project Management)

| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `launch_editor` | `godot-dev-cli editor` | Nessuno |
| `run_project` | `godot-dev-cli run` | `--scene "res://main.tscn"` |
| `stop_project` | *Interruzione di processo* | `Ctrl+C` (invia SIGINT al processo di gioco) |
| `get_debug_output` | *Output Standard* | Stampato in tempo reale su stdout/stderr |
| `get_godot_version` | `godot-dev-cli version` | Nessuno |
| `list_projects` | `godot-dev-cli list-projects` | `--dir "." --recursive` |
| `get_project_info` | `godot-dev-cli get-project-info` | Nessuno |

---

### 2. Operazioni Headless su Scene (Scene Management - Offline)

| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `create_scene` | `godot-dev-cli scene-create` | `--scene-path "res://main.tscn" --root-node-type "Node2D"` |
| `add_node` | `godot-dev-cli scene-add-node` | `--scene-path "res://main.tscn" --node-name "Player" --node-type "CharacterBody2D"` |
| `load_sprite` | `godot-dev-cli scene-load-sprite` | `--scene-path "res://main.tscn" --texture-path "res://icon.svg" --node-path "Sprite"` |
| `export_mesh_library` | `godot-dev-cli scene-export-mesh-library` | `--scene-path "res://tiles.tscn" --output-path "res://tiles.meshlib"` |
| `save_scene` | `godot-dev-cli scene-save` | `--scene-path "res://main.tscn"` |
| `get_uid` | `godot-dev-cli scene-get-uid` | `--file-path "res://main.tscn"` |
| `update_project_uids` | `godot-dev-cli scene-resave-resources` | Nessuno |
| `read_scene` | `godot-dev-cli scene-read` | `--scene-path "res://main.tscn"` |
| `modify_scene_node` | `godot-dev-cli scene-modify-node` | `--scene-path "res://main.tscn" --node-path "Player" --properties '{"speed":200}'` |
| `remove_scene_node` | `godot-dev-cli scene-remove-node` | `--scene-path "res://main.tscn" --node-path "SpriteToDelete"` |
| `attach_script` | `godot-dev-cli scene-attach-script` | `--scene-path "res://main.tscn" --node-path "Player" --script-path "res://player.gd"` |
| `create_resource` | `godot-dev-cli scene-create-resource` | `--resource-path "res://mat.tres" --resource-type "StandardMaterial3D" --properties '{"albedo_color":{"r":1,"g":0,"b":0,"a":1}}'` |
| `manage_resource` | `godot-dev-cli scene-manage-resource` | `--resource-path "res://mat.tres" --properties '{"roughness":0.5}'` |
| `create_script` | `godot-dev-cli file-write` | `--path "res://player.gd" --content "extends Node\n..."` |
| `manage_scene_signals` | `godot-dev-cli scene-manage-signals` | `--scene-path "res://main.tscn" --action "connect" --from-node "Button" --signal-name "pressed" --to-node "Player" --method-name "_on_pressed"` |
| `manage_scene_structure` | `godot-dev-cli scene-manage-structure` | `--scene-path "res://main.tscn" --action "rename" --node-path "OldName" --new-name "NewName"` |
| `manage_theme_resource` | `godot-dev-cli scene-manage-theme-resource`| `--theme-path "res://t.tres" --action "set_color" --theme-item "font_color" --theme-type "Label" --value '{"r":1,"g":1,"b":1,"a":1}'` |

---

### 3. File I/O e Configurazione Progetto

| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `read_file` | `godot-dev-cli file-read` | `--path "res://player.gd"` |
| `write_file` | `godot-dev-cli file-write` | `--path "res://cfg.json" --content "{}"` |
| `delete_file` | `godot-dev-cli file-delete` | `--path "res://temp.txt"` |
| `rename_file` | `godot-dev-cli file-rename` | `--from "res://old.gd" --to "res://new.gd"` |
| `create_directory` | `godot-dev-cli dir-create` | `--path "res://scenes"` |
| `read_project_settings` | `godot-dev-cli project-settings-read`| `--key "config/name"` |
| `modify_project_settings`| `godot-dev-cli project-settings-modify`| `--section "application" --key "config/name" --value '"MyGame"'` |
| `list_project_files` | `godot-dev-cli list-project-files` | `--extensions "gd,tscn"` |
| `manage_autoloads` | `godot-dev-cli manage-autoloads` | `--action "add" --name "Global" --path "res://global.gd"` |
| `manage_input_map` | `godot-dev-cli manage-input-map` | `--action "add" --action-name "jump" --key "Space"` |
| `manage_export_presets` | `godot-dev-cli manage-export-presets`| `--action "list"` |

---

### 4. Interazione Live Runtime (TCP - Gioco in Esecuzione)

Tutti questi comandi richiedono che il gioco sia in esecuzione (avviato con `godot-dev-cli run` sulla porta 9090).

#### 4.1 Ispezione & Manipolazione Nodi a Runtime
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_get_scene_tree` | `godot-dev-cli game-scene-tree` | Nessuno |
| `game_get_node_info` | `godot-dev-cli game-get-node-info` | `--node-path "/root/Player"` |
| `game_get_property` | `godot-dev-cli game-property-get` | `--node-path "/root/Player" --property "position"` |
| `game_set_property` | `godot-dev-cli game-property-set` | `--node-path "/root/Player" --property "speed" --value 300` |
| `game_call_method` | `godot-dev-cli game-method-call` | `--node-path "/root/Player" --method "take_damage" --args "[25]"` |
| `game_instantiate_scene`| `godot-dev-cli game-instantiate-scene`| `--scene-path "res://enemy.tscn" --parent-path "/root/World"` |
| `game_spawn_node` | `godot-dev-cli game-spawn-node` | `--type "Sprite2D" --name "Spawnee"` |
| `game_remove_node` | `godot-dev-cli game-remove-node` | `--node-path "/root/World/Spawnee"` |
| `game_reparent_node` | `godot-dev-cli game-reparent-node` | `--node-path "/root/Player" --new-parent-path "/root/NewParent"` |
| `game_change_scene` | `godot-dev-cli game-change-scene` | `--scene-path "res://levels/level2.tscn"` |
| `game_serialize_state` | `godot-dev-cli game-serialize-state` | Nessuno |

#### 4.2 Code Execution (Scripting Runtime)
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_eval` | `godot-dev-cli game-eval` | `--code "return get_node('/root/Player').position"` |

#### 4.3 Input & Simulazione
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_click` | `godot-dev-cli game-click` | `--x 100 --y 200 --button 1` |
| `game_key_press` | `godot-dev-cli game-key-press` | `--key "SPACE" --pressed true` |
| `game_key_hold` | `godot-dev-cli game-key-hold` | `--key "W"` |
| `game_key_release` | `godot-dev-cli game-key-release` | `--key "W"` |
| `game_mouse_move` | `godot-dev-cli game-mouse-move` | `--x 150 --y 250` |
| `game_mouse_drag` | `godot-dev-cli game-mouse-drag` | `--from-x 100 --from-y 100 --to-x 200 --to-y 200` |
| `game_scroll` | `godot-dev-cli game-scroll` | `--x 0 --y 10` |
| `game_gamepad` | `godot-dev-cli game-gamepad` | `--device 0 --button 11 --pressed true` |
| `game_touch` | `godot-dev-cli game-touch` | `--x 100 --y 100 --pressed true` |
| `game_input_state` | `godot-dev-cli game-input-state` | Nessuno |
| `game_input_action` | `godot-dev-cli game-input-action` | `--action-name "jump" --strength 1.0` |

#### 4.4 Segnali & Timing
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_connect_signal` | `godot-dev-cli game-connect-signal` | `--node-path "/root/Button" --signal-name "pressed" --target-node-path "/root/Player" --method-name "jump"` |
| `game_disconnect_signal`| `godot-dev-cli game-disconnect-signal`| `--node-path "/root/Button" --signal-name "pressed" --target-node-path "/root/Player" --method-name "jump"` |
| `game_emit_signal` | `godot-dev-cli game-emit-signal` | `--node-path "/root/Player" --signal-name "health_changed" --args "[80]"` |
| `game_list_signals` | `godot-dev-cli game-list-signals` | `--node-path "/root/Player"` |
| `game_await_signal` | `godot-dev-cli game-await-signal` | `--node-path "/root/Player" --signal-name "died" --timeout 5.0` |
| `game_create_timer` | `godot-dev-cli game-create-timer` | `--wait-time 2.0` |
| `game_wait` | `godot-dev-cli game-wait` | `--frames 60` |

#### 4.5 Animazioni, Fisica & Audio
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_play_animation` | `godot-dev-cli game-play-animation` | `--node-path "/root/Player/Anim" --animation-name "walk"` |
| `game_tween_property` | `godot-dev-cli game-tween-property` | `--node-path "/root/Player" --property "modulate" --value '{"r":1,"g":0,"b":0,"a":1}' --duration 0.5` |
| `game_raycast` | `godot-dev-cli game-raycast` | `--from '{"x":0,"y":0,"z":0}' --to '{"x":0,"y":-10,"z":0}'` |
| `game_add_collision` | `godot-dev-cli game-add-collision` | `--node-path "/root/Player" --shape-type "RectangleShape2D" --extents '{"x":10,"y":20}'` |
| `game_physics_body` | `godot-dev-cli game-physics-body` | `--node-path "/root/Player" --mass 2.0 --linear-velocity '{"x":0,"y":10}'` |
| `game_create_joint` | `godot-dev-cli game-create-joint` | `--type "PinJoint2D" --node-a "/root/A" --node-b "/root/B"` |
| `game_bone_pose` | `godot-dev-cli game-bone-pose` | `--node-path "/root/Skeleton" --bone-idx 0 --pose '{"position":{"x":0,"y":1,"z":0}}'` |
| `game_audio_play` | `godot-dev-cli game-audio-play` | `--node-path "/root/MusicPlayer" --action "play"` |
| `game_audio_bus` | `godot-dev-cli game-audio-bus` | `--bus-name "Master" --volume -10.0` |
| `game_audio_effect` | `godot-dev-cli game-audio-effect` | `--bus-name "Master" --action "add" --effect-type "AudioEffectReverb"` |
| `game_audio_bus_layout` | `godot-dev-cli game-audio-bus-layout`| `--action "add_bus" --bus-name "SFX"` |
| `game_audio_spatial` | `godot-dev-cli game-audio-spatial` | `--node-path "/root/AudioSpatial" --max-distance 20.0` |

#### 4.6 Interfaccia Utente (UI Tree, ItemList, Tabs, Popups, etc.)
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_get_ui` | `godot-dev-cli game-get-ui` | Nessuno |
| `game_ui_control` | `godot-dev-cli game-ui-control` | `--node-path "/root/UI/Button" --mouse-filter 1` |
| `game_ui_text` | `godot-dev-cli game-ui-text` | `--node-path "/root/UI/Input" --action "set_text" --text "Ciao"` |
| `game_ui_popup` | `godot-dev-cli game-ui-popup` | `--node-path "/root/UI/Dialog" --action "popup"` |
| `game_ui_tree` | `godot-dev-cli game-ui-tree` | `--node-path "/root/UI/Tree" --action "select_item" --item-path "/root/Item"` |
| `game_ui_item_list` | `godot-dev-cli game-ui-item-list` | `--node-path "/root/UI/List" --action "select" --index 1` |
| `game_ui_tabs` | `godot-dev-cli game-ui-tabs` | `--node-path "/root/UI/Tabs" --current-tab 2` |
| `game_ui_menu` | `godot-dev-cli game-ui-menu` | `--node-path "/root/UI/Menu" --action "click_item" --index 0` |
| `game_ui_range` | `godot-dev-cli game-ui-range` | `--node-path "/root/UI/Slider" --value 75.0` |

#### 4.7 3D, Grafica & Rendering (CSG, Luci, Mesh, GridMap, Sky, Viewport, etc.)
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_csg` | `godot-dev-cli game-csg` | `--node-path "/root/CSGBox" --operation 0` |
| `game_multimesh` | `godot-dev-cli game-multimesh` | `--node-path "/root/MultiMesh" --instance-count 100` |
| `game_procedural_mesh` | `godot-dev-cli game-procedural-mesh`| `--node-path "/root/Mesh" --vertices '[{"x":0,"y":0,"z":0}, {"x":1,"y":0,"z":0}]'` |
| `game_light_3d` | `godot-dev-cli game-light-3d` | `--node-path "/root/DirectionalLight" --light-energy 2.0` |
| `game_mesh_instance` | `godot-dev-cli game-mesh-instance`| `--node-path "/root/Mesh" --primitive "BoxMesh"` |
| `game_gridmap` | `godot-dev-cli game-gridmap` | `--node-path "/root/GridMap" --action "set_cell" --coords '{"x":0,"y":0,"z":0}' --item 1` |
| `game_3d_effects` | `godot-dev-cli game-3d-effects` | `--type "Decal" --texture-path "res://decal.svg"` |
| `game_gi` | `godot-dev-cli game-gi` | `--node-path "/root/VoxelGI" --subdiv 3` |
| `game_path_3d` | `godot-dev-cli game-path-3d` | `--node-path "/root/Path" --points '[{"x":0,"y":0,"z":0}, {"x":5,"y":0,"z":5}]'` |
| `game_sky` | `godot-dev-cli game-sky` | `--node-path "/root/WorldEnvironment" --sky-material "PhysicalSkyMaterial"` |
| `game_camera_attributes`| `godot-dev-cli game-camera-attributes`| `--node-path "/root/Camera" --dof-blur-far-enabled true` |
| `game_navigation_3d` | `godot-dev-cli game-navigation-3d`| `--action "bake"` |
| `game_physics_3d` | `godot-dev-cli game-physics-3d` | `--action "intersect_ray"` |
| `game_get_camera` | `godot-dev-cli game-get-camera` | Nessuno |
| `game_set_camera` | `godot-dev-cli game-set-camera` | `--node-path "/root/Camera" --position '{"x":0,"y":10,"z":20}'` |
| `game_set_particles` | `godot-dev-cli game-set-particles` | `--node-path "/root/Particles" --emitting true` |
| `game_viewport` | `godot-dev-cli game-viewport` | `--node-path "/root/SubViewport" --size '{"x":512,"y":512}'` |
| `game_debug_draw` | `godot-dev-cli game-debug-draw` | `--type "line" --start '{"x":0,"y":0,"z":0}' --end '{"x":10,"y":0,"z":0}'` |
| `game_render_settings` | `godot-dev-cli game-render-settings`| `--msaa-3d 2` |

#### 4.8 2D Systems (Canvas, Light2D, Parallax, Shape2D, Path2D, etc.)
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_canvas` | `godot-dev-cli game-canvas` | `--node-path "/root/CanvasLayer" --layer 2` |
| `game_canvas_draw` | `godot-dev-cli game-canvas-draw` | `--node-path "/root/DrawNode" --type "rect" --rect '{"x":0,"y":0,"w":100,"h":100}'` |
| `game_light_2d` | `godot-dev-cli game-light-2d` | `--node-path "/root/PointLight2D" --energy 1.5` |
| `game_parallax` | `godot-dev-cli game-parallax` | `--node-path "/root/ParallaxLayer" --motion-mirroring '{"x":256,"y":0}'` |
| `game_shape_2d` | `godot-dev-cli game-shape-2d` | `--node-path "/root/Line2D" --points '[{"x":0,"y":0}, {"x":100,"y":100}]'` |
| `game_path_2d` | `godot-dev-cli game-path-2d` | `--node-path "/root/Path2D" --points '[{"x":0,"y":0}, {"x":50,"y":50}]'` |
| `game_physics_2d` | `godot-dev-cli game-physics-2d` | `--action "intersect_point"` |

#### 4.9 Reti, Connettività & RPC (http, websocket, multiplayer, rpc)
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_http_request` | `godot-dev-cli game-http-request` | `--url "https://api.github.com"` |
| `game_websocket` | `godot-dev-cli game-websocket` | `--url "ws://127.0.0.1:8080" --action "connect"` |
| `game_multiplayer` | `godot-dev-cli game-multiplayer` | `--action "create_server" --port 9999` |
| `game_rpc` | `godot-dev-cli game-rpc` | `--node-path "/root/NetNode" --method "sync" --args '[12]'` |

#### 4.10 Controllo Finestra, OS & Log
| Strumento MCP | Comando CLI Nativo | Flag ed Esempio |
| :--- | :--- | :--- |
| `game_window` | `godot-dev-cli game-window` | `--size '{"x":1280,"y":720}' --title "My Game"` |
| `game_os_info` | `godot-dev-cli game-os-info` | Nessuno |
| `game_time_scale` | `godot-dev-cli game-time-scale` | `--scale 0.5` |
| `game_process_mode` | `godot-dev-cli game-process-mode` | `--node-path "/root/Enemy" --mode 4` |
| `game_world_settings` | `godot-dev-cli game-world-settings`| `--gravity 9.8` |
| `game_locale` | `godot-dev-cli game-locale` | `--action "set" --locale "it"` |
| `game_environment` | `godot-dev-cli game-environment` | `--glow-enabled true` |
| `game_get_errors` | `godot-dev-cli game-get-errors` | Nessuno |
| `game_get_logs` | `godot-dev-cli game-get-logs` | Nessuno |

---

## 🤖 Come Usare Questa Tabella da Agenti AI

Se sei un agente AI incaricato di sviluppare un gioco utilizzando questa CLI:
1. **Scansiona questo indice** per trovare l'esatto subcomando nativo associato alla feature che ti serve.
2. Esegui il comando corrispondente passando i valori richiesti tramite i flag dedicati (es. `--node-path`, `--scene-path`, `--properties`).
3. Se un flag richiede strutture complesse (es. Vector2, Color, Array), passa un dizionario o array in formato **stringa JSON** (es. `--properties '{"roughness":0.5}'`).
4. Utilizza `godot-dev-cli <comando> --help` per ricevere all'istante l'elenco completo di tutti i flag supportati.
