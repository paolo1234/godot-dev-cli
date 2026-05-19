# Godot Dev CLI: Guida di Configurazione e Utilizzo

Questa guida descrive come configurare, eseguire e integrare a livello programmatico **`godot-dev-cli`** con agenti AI e flussi di lavoro di sviluppo.

---

## 1. Concetto e Principi Agent-First

`godot-dev-cli` è un'interfaccia a riga di comando ad alte prestazioni, distribuita come singolo file binario scritto in Go. A differenza dei tradizionali server MCP (Model Context Protocol) che girano come daemon persistenti in background, questa CLI è costruita attorno alla **filosofia Unix**: è leggera, stateless, velocissima e progettata per essere concatenata in pipeline di comandi.

### Funzionalità Ottimizzate per Agenti AI (Principi `printingpress.dev`)
1. **Output JSON (`--json`)**: Qualsiasi comando può restituire un output in formato JSON strutturato e facilmente leggibile.
2. **Rilevamento automatico del formato JSON (Auto-JSON)**: Se la CLI rileva che lo standard output viene reindirizzato o inserito in pipe in un altro programma, passa automaticamente al formato JSON strutturato.
3. **Piping e Selettori (`--select <campo>`)**: Consente di estrarre campi specifici direttamente dagli output JSON (ad esempio, `godot-dev-cli doctor --select project.status` restituisce `"ok"`).
4. **Nessun Flash della Console (Windows)**: Tutti i sottoprocessi di Godot generati su Windows sono configurati con i flag `HideWindow: true` e `CREATE_NO_WINDOW` per evitare finestre pop-up del prompt dei comandi.
5. **Codici di Uscita Tipizzati**: 
   - `0`: Successo.
   - `1`: Errore generale a livello di runtime o sistema operativo.
   - `2`: Errore di validazione/utilizzo (flag o parametri non validi).
   - `3`: Risorsa non trovata (file, scena o nodo mancante).
   - `4`: Problema di connessione di rete/TCP (impossibile connettersi al gioco in esecuzione).
   - `5`: Eccezione durante la compilazione o l'esecuzione di script GDScript.

---

## 2. Configurazione e Installazione

### Posizionamento del Binario
Posiziona l'eseguibile compilato (`godot-dev-cli` o `godot-dev-cli.exe` su Windows) in qualsiasi punto del `PATH` di sistema o eseguilo direttamente dalla cartella in cui si trova:
```bash
./godot-dev-cli
```

### Rilevamento Automatico del Percorso di Godot
La CLI include un sistema di ricerca a più livelli per individuare l'eseguibile di Godot:
1. Controlla il flag `--godot-path` se fornito esplicitamente.
2. Ispeziona la variabile d'ambiente `GODOT_PATH`.
3. Esegue una scansione delle chiavi del Registro di Windows (su Windows):
   - `HKCU:\Software\Godot`
   - `HKLM:\Software\Godot`
4. Cerca in posizioni standard (ad esempio, cartelle come `/usr/bin`, `C:\Program Files`, librerie di Steam).

---

## 3. Riferimento dei Comandi

### Diagnostica dell'Ambiente
* **`doctor`**: Verifica lo stato dell'ambiente (versione di Godot, disponibilità della porta TCP 9090 e validità del progetto).
  ```bash
  godot-dev-cli doctor
  ```

### Amministrazione del Progetto
* **`create-project`**: Crea una nuova directory di progetto contenente un file `project.godot` inizializzato.
  ```bash
  godot-dev-cli create-project --name "MyGame" --path "./MyGame"
  ```
* **`list-projects`**: Esegue una ricerca ricorsiva elencando tutte le cartelle che contengono un file `project.godot`.
  ```bash
  godot-dev-cli list-projects --dir "."
  ```
* **`get-project-info`**: Estrae configurazioni e metadati del progetto corrente.
  ```bash
  godot-dev-cli get-project-info
  ```

### Accesso Sandbox al File System
Questi comandi eseguono operazioni standard sui file confinate rigorosamente all'interno della cartella di progetto:
* **`list-project-files`**: Elenca i file filtrandoli per estensione (ad esempio, `.gd`, `.tscn`).
  ```bash
  godot-dev-cli list-project-files --extensions "gd,tscn"
  ```
* **`file-read`**: Legge il contenuto di un file di testo.
  ```bash
  godot-dev-cli file-read --path "scripts/player.gd"
  ```
* **`file-write`**: Crea o sovrascrive un file.
  ```bash
  godot-dev-cli file-write --path "scripts/player.gd" --content "extends Node2D"
  ```
* **`file-delete`**: Rimuove un file.
  ```bash
  godot-dev-cli file-delete --path "temp.txt"
  ```
* **`dir-create`**: Crea una cartella o directory.
  ```bash
  godot-dev-cli dir-create --path "scenes/levels"
  ```
* **`file-rename`**: Sposta o rinomina un file.
  ```bash
  godot-dev-cli file-rename --from "old.gd" --to "new.gd"
  ```

### Wrapper dell'Editor e dell'Esecuzione
* **`editor`**: Avvia direttamente la finestra dell'Editor di Godot per il progetto.
  ```bash
  godot-dev-cli editor
  ```
* **`run`**: Avvia l'istanza del gioco. Questo comando esegue automaticamente le seguenti operazioni:
  1. Copia temporaneamente `mcp_interaction_server.gd` all'interno del progetto.
  2. Lo registra come script Autoload (`McpInteractionServer`) in `project.godot`.
  3. Avvia il gioco.
  4. Intercetta automaticamente i segnali SIGINT/SIGTERM per terminare il processo di gioco e rimuovere/pulire lo script e la registrazione Autoload da `project.godot`, mantenendo pulito l'indice di Git.
  ```bash
  godot-dev-cli run --scene "res://scenes/main.tscn"
  ```
* **`export`**: Compila il gioco esportandolo in un pacchetto/eseguibile finale.
  ```bash
  godot-dev-cli export --preset "Windows Desktop" --output "build/Game.exe"
  ```

### Operazioni Headless (Manipolazione Offline degli Asset)
Esegue modifiche strutturali senza aprire l'interfaccia grafica del motore, appoggiandosi allo script `godot_operations.gd` incorporato:
* **`scene-create`**: Crea un nuovo file di scena con una tipologia di nodo radice (root) definita.
  ```bash
  godot-dev-cli scene-create --scene-path "res://player.tscn" --root-node-type "CharacterBody2D"
  ```
* **`scene-read`**: Analizza un file `.tscn` e restituisce una struttura JSON ad albero con nodi, script e proprietà iniziali.
  ```bash
  godot-dev-cli scene-read --scene-path "res://player.tscn"
  ```
* **`scene-add-node`**: Istanzia e aggiunge un nodo figlio alla scena.
  ```bash
  godot-dev-cli scene-add-node --scene-path "res://player.tscn" --node-name "Sprite" --node-type "Sprite2D" --parent-node-path "root"
  ```
* **`scene-modify-node`**: Modifica le proprietà di un nodo esistente all'interno della scena.
  ```bash
  godot-dev-cli scene-modify-node --scene-path "res://player.tscn" --node-path "Sprite" --properties '{"texture":"res://icon.svg"}'
  ```
* **`scene-remove-node`**: Rimuove un nodo dalla scena.
  ```bash
  godot-dev-cli scene-remove-node --scene-path "res://player.tscn" --node-path "Sprite"
  ```

### Configurazioni di Progetto
* **`project-settings-read`**: Legge i valori INI registrati in `project.godot`.
  ```bash
  godot-dev-cli project-settings-read --key "application/config/name"
  ```
* **`project-settings-modify`**: Modifica o aggiunge un'impostazione nel file `project.godot`.
  ```bash
  godot-dev-cli project-settings-modify --section "application" --key "config/name" --value '"My Awesome Game"'
  ```
* **`manage-autoloads`**: Consente di elencare, aggiungere o rimuovere script Autoload singletons.
  ```bash
  godot-dev-cli manage-autoloads --action "add" --name "GameManager" --path "res://game_manager.gd"
  ```
* **`manage-input-map`**: Aggiunge o rimuove azioni di input e le relative associazioni di tasti.
  ```bash
  godot-dev-cli manage-input-map --action "add" --action-name "jump" --key "SPACE" --deadzone 0.5
  ```
* **`manage-export-presets`**: Gestisce (elenca, crea o rimuove) i preset in `export_presets.cfg`.
  ```bash
  godot-dev-cli manage-export-presets --action "add" --name "Linux Desktop" --platform "Linux/X11" --runnable true
  ```

### Operazioni Live Runtime via TCP (Il gioco deve essere in esecuzione)
Consente interazioni e query in tempo reale sul gioco avviato tramite la connessione TCP (porta 9090):
* **`game-eval`**: Esegue codice GDScript arbitrario al volo nel gioco e restituisce il valore elaborato.
  ```bash
  godot-dev-cli game-eval --code "return 10 * 5"
  ```
* **`game-property-get`**: Ottiene il valore in tempo reale di una proprietà di un nodo.
  ```bash
  godot-dev-cli game-property-get --node-path "/root/Player" --property "position"
  ```
* **`game-property-set`**: Modifica a caldo una proprietà di un nodo nel gioco.
  ```bash
  godot-dev-cli game-property-set --node-path "/root/Player" --property "position" --value '{"x":250,"y":120}'
  ```
* **`game-method-call`**: Chiama un metodo/funzione di un nodo passando argomenti strutturati.
  ```bash
  godot-dev-cli game-method-call --node-path "/root/Player" --method "take_damage" --args '[15]'
  ```
* **`game-screenshot`**: Cattura una schermata della finestra di gioco in tempo reale e restituisce la stringa in formato base64 PNG.
  ```bash
  godot-dev-cli game-screenshot
  ```
* **`game-scene-tree`**: Restituisce la gerarchia completa dell'albero dei nodi attivi a runtime.
  ```bash
  godot-dev-cli game-scene-tree
  ```

### Gateway Esecutivi Generici (Parità con tutti i 149 comandi)
* **`exec-headless`**: Gateway diretto per richiamare *qualsiasi* funzione offline supportata dallo script `godot_operations.gd`.
  ```bash
  godot-dev-cli exec-headless --op "attach_script" --params '{"scene_path":"res://player.tscn","node_path":"root","script_path":"res://player.gd"}'
  ```
* **`exec-game`**: Gateway diretto per inviare *qualsiasi* comando TCP a runtime supportato da `mcp_interaction_server.gd`.
  ```bash
  godot-dev-cli exec-game --command "game_play_animation" --params '{"node_path":"/root/Player/AnimationPlayer","action":"play","animation_name":"idle"}'
  ```

---

## 4. Come gli Agenti AI si Integrano con `godot-dev-cli`

### Flusso di Interazione degli Agenti

```mermaid
sequenceDiagram
    participant Agent as Agente AI
    participant CLI as godot-dev-cli
    participant Godot as Godot Headless Engine
    participant Game as Gioco in Esecuzione (TCP 9090)

    rect rgb(30, 30, 40)
        note right of Agent: Fase 1: Verifica dello Stato dell'Ambiente
        Agent->>CLI: doctor --json
        CLI-->>Agent: {"status":"success", "godot":{"status":"ok"}, "project":{"status":"ok"}}
    end

    rect rgb(40, 30, 30)
        note right of Agent: Fase 2: Creazione/Modifica Headless delle Scene
        Agent->>CLI: scene-create --scene-path "res://main.tscn" --root-node-type "Node2D" --json
        CLI->>Godot: Avvia Godot Headless con lo script integrato
        Godot-->>CLI: La scena viene salvata su disco
        CLI-->>Agent: {"status":"success", "operation":"create_scene"}
    end

    rect rgb(30, 40, 30)
        note right of Agent: Fase 3: Esecuzione del Gioco e Avvio Connessione
        Agent->>CLI: run --scene "res://main.tscn" --json
        note over CLI, Game: Inietta Autoload, lancia il gioco e resta in ascolto
        CLI-->>Agent: {"status":"running", "pid": 12456}
    end

    rect rgb(30, 30, 50)
        note right of Agent: Fase 4: Collaudo a Runtime e Verifica
        Agent->>CLI: game-eval --code "return get_node('/root/MainNode').name" --json
        CLI->>Game: Scrittura sul socket TCP (porta 9090)
        Game-->>CLI: Risposta del socket
        CLI-->>Agent: {"status":"success", "response":"MainNode"}
    end
```

### Esempio di Codice Python per l'Integrazione degli Agenti
Un agente può eseguire diagnostiche e gestire a livello programmatico gli errori utilizzando questo approccio:
```python
import subprocess
import json
import sys

def esegui_cli(args):
    # Forza il parametro --json per decodificare le strutture dati
    cmd = ["godot-dev-cli"] + args + ["--json"]
    result = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    
    # Elabora i codici di uscita (Exit Codes)
    if result.returncode == 0:
        return json.loads(result.stdout)
    else:
        try:
            err_data = json.loads(result.stdout)
        except json.JSONDecodeError:
            err_data = {"error": result.stderr.strip() or "Errore CLI sconosciuto"}
        
        print(f"Errore {result.returncode}: {err_data.get('error')}", file=sys.stderr)
        return None

# Esempio: Esecuzione del controllo diagnostico
diagnostica = esegui_cli(["doctor"])
if diagnostica and diagnostica.get("status") == "success":
    print("L'ambiente di sviluppo è configurato e funzionante.")
```
Questo modello operativo rende `godot-dev-cli` lo strumento ideale per sistemi autonomi di sviluppo di videogiochi basati su intelligenza artificiale.
