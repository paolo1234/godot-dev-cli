# Guida di Configurazione e Integrazione Universale: godot-dev-cli

Questa guida fornisce istruzioni dettagliate per compilare, configurare ed utilizzare **`godot-dev-cli`** all'interno di un team di sviluppo e per integrarlo con agenti di programmazione AI (LLM). La guida è completamente **agnostica** rispetto al percorso d'installazione locale e al sistema operativo (funziona allo stesso modo su Windows, macOS e Linux).

---

## 1. Architettura dello Strumento

`godot-dev-cli` è progettato per essere uno strumento zero-dipendenze lato client. Tutti gli script GDScript necessari per l'interazione con Godot sono incorporati direttamente nel codice Go tramite la direttiva `//go:embed` e vengono scritti ed eseguiti in modo dinamico all'interno della cartella temporanea del progetto (`.godot/dev_cli/`) durante l'esecuzione dei comandi.

```
                  ┌─────────────────────────────────────────┐
                  │            godot-dev-cli                │
                  │   (Go Binary - Embeds GDScripts)        │
                  └────────────────────┬────────────────────┘
                                        │
                ┌──────────────────────┴──────────────────────┐
                ▼                                             ▼
     [Operazioni Headless]                          [Interazione Runtime]
  Esegue modifiche offline a                      Inietta McpInteractionServer
  scene/nodi invocando Godot in                   e comunica live con il gioco
  modalità headless (es. scene-create)            via TCP socket (porta 9090)
```

---

## 2. Installazione e Configurazione Rapida per il Team

Per semplificare la configurazione su Windows ed evitare di impostare manualmente le variabili d'ambiente e il PATH, è presente uno script interattivo **`setup.bat`** all'interno della cartella principale del progetto.

### Configurazione Guidata su Windows (`setup.bat`)
Eseguendo lo script `setup.bat`, verrai guidato nei seguenti passaggi:
1. **Compilazione Automatica**: Se il binario `godot-dev-cli.exe` non è presente, lo script lo compila al volo (se il compilatore Go è installato).
2. **Configurazione del PATH**: Ti chiede se desideri aggiungere permanentemente la cartella corrente al `PATH` dell'utente per poter richiamare `godot-dev-cli` da qualsiasi cartella o terminale.
3. **Impostazione/Aggiornamento di Godot**: Verifica se Godot è rilevato nel sistema. Se non lo è o se desideri aggiornare la versione del motore, ti permette di inserire il percorso dell'eseguibile e lo salva permanentemente nella variabile d'ambiente di sistema `GODOT_PATH`.

Per eseguire l'aggiornamento del percorso del motore in qualsiasi momento, ti basterà riavviare `setup.bat`.

### Compilazione Manuale e Prerequisiti
Se preferisci configurare manualmente o ti trovi su altri sistemi operativi (macOS o Linux), procedi come segue:

* **Prerequisiti**: Go Compiler (1.21+) e Godot Engine (4.x).
* **Compilazione Manuale**:
  - **Windows**: `go build -o godot-dev-cli.exe`
  - **macOS / Linux**: `go build -o godot-dev-cli`

### Configurazione Manuale delle Variabili d'Ambiente
* **Aggiungere al PATH**:
  - **Windows**: Aggiungi la cartella del binario a `Path` nelle *Variabili di Ambiente*.
  - **Linux/macOS**: Aggiungi al tuo `.bashrc` o `.zshrc`:
    ```bash
    export PATH="$PATH:/percorso/della/cartella/del/binario"
    ```
* **Associare Godot**: Definisci la variabile d'ambiente globale `GODOT_PATH` con il percorso assoluto all'eseguibile di Godot (es. `C:\percorso\a\godot.exe` o `/usr/bin/godot`).

---

## 3. Comandi Disponibili e Sintassi

Il CLI supporta globalmente i seguenti flag per l'interazione automatizzata:
* `--json`: Restituisce l'output in formato JSON.
* `--select <campo>`: Estrae un singolo campo dall'oggetto JSON (es. `--select status`).
* `--compact`: Minimizza l'output JSON rimuovendo spazi e ritorni a capo.
* `--project-path <path>`: Specifica il percorso del progetto (default: cartella corrente `.`).

### Tabella riassuntiva dei comandi

| Comando | Descrizione | Principali Parametri / Flag |
| :--- | :--- | :--- |
| **`doctor`** | Diagnostica di sistema e porte TCP. | Nessuno |
| **`create-project`** | Inizializza un nuovo progetto Godot. | `--name`, `--path` |
| **`list-projects`** | Cerca ricorsivamente progetti Godot. | `--dir`, `--recursive` |
| **`get-project-info`**| Estrae i metadati del progetto corrente. | Nessuno |
| **`editor`** | Avvia il progetto nell'Editor grafico di Godot.| Nessuno |
| **`run`** | Avvia il gioco iniettando il server TCP. | `--scene`, `--persist` |
| **`export`** | Esporta il progetto in un binario finale. | `--preset`, `--output`, `--debug` |
| **`scene-create`** | Crea una scena `.tscn` con nodo radice. | `--scene-path`, `--root-node-type` |
| **`scene-read`** | Legge e analizza l'albero di una scena offline. | `--scene-path` |
| **`scene-add-node`** | Aggiunge un nodo a una scena su disco. | `--scene-path`, `--node-name`, `--node-type` |
| **`scene-modify-node`**| Cambia proprietà di un nodo in una scena. | `--scene-path`, `--node-path`, `--properties` |
| **`scene-remove-node`**| Elimina un nodo da una scena offline. | `--scene-path`, `--node-path` |
| **`manage-autoloads`** | Gestisce gli script in Autoload (project.godot).| `--action` (add/remove/list), `--name`, `--path` |
| **`manage-input-map`** | Associa tasti/azioni di input. | `--action`, `--action-name`, `--key`, `--deadzone` |
| **`file-read`** | Legge un file (all'interno del progetto). | `--path` |
| **`file-write`** | Crea o modifica un file. | `--path`, `--content` |

> [!NOTE]
> Per l'elenco completo dei 149 strumenti ereditati e come eseguirli direttamente con i comandi nativi, consulta la [Tabella di Mappatura dei 149 Strumenti](tabella_149_strumenti.md).

---

## 4. Prompt di Sistema per Agenti AI (Ultra-Veloce & Zero-Waste)

Questo prompt è configurato per spiegare all'agente gli strumenti a disposizione ed ottimizzare le esecuzioni, definendo quando ricorrere a diagnostica (`doctor`) e documentazione (`help`):

```markdown
# SYSTEM INSTRUCTIONS: SVILUPPO CON GODOT DEV CLI
Sei un agente AI incaricato di sviluppare, debuggare o testare un videogioco in Godot 4. Per interagire con l'ambiente, hai a disposizione la CLI `godot-dev-cli` (o `godot-dev-cli.exe` su Windows) installata globalmente o presente nel workspace.

## 🛠️ Strumenti e Capacità a Disposizione:
1. **Comandi Offline / Headless (`scene-*`, `file-*`, `project-settings-*`, `manage-*`)**: Permettono di leggere, scrivere e manipolare scene, nodi, file, script Autoload e mappature di input offline senza interfaccia grafica.
2. **Comandi Runtime / Live (`game-*`)**: Permettono di ispezionare nodi a runtime, leggere/scrivere proprietà, chiamare metodi, simulare input fisici (mouse, tastiera, gamepad), riprodurre audio/animazioni ed eseguire codice GDScript tramite una connessione TCP sulla porta 9090.
3. **Gateway di Fallback (`exec-headless`, `exec-game`)**: Per inviare parametri JSON liberi se preferisci non utilizzare i flag tipizzati.

## ⚙️ Regole di Esecuzione Ottimizzata (Zero-Waste):
1. **Flusso Principale Diretto**: Esegui direttamente i comandi operativi necessari basandoti sull'indice `tabella_149_strumenti.md` del workspace per evitare di sprecare passaggi e token.
2. **Utilizzo di `doctor`**: Esegui `godot-dev-cli doctor --json` solo nei seguenti casi:
   - All'inizio del tuo lavoro (la prima volta), per verificare che il percorso di Godot e lo stato del progetto siano configurati correttamente.
   - In presenza di errori di rete o se riscontri problemi di connessione con il runtime del gioco (porta TCP 9090 bloccata).
3. **Utilizzo di `help`**: Esegui `godot-dev-cli <comando> --help` per scoprire o verificare la sintassi dei flag se:
   - Non sei sicuro della tipologia di dato attesa da un flag (es. array, vettori o dizionari passati come JSON).
   - Un comando fallisce restituendo un errore di validazione dei parametri (Exit Code 2).
4. **Percorsi Agnostici**: Non utilizzare mai percorsi assoluti locali del tuo host. Riferiti sempre alla radice del progetto o alle cartelle interne tramite percorsi relativi (es. `res://...` o `./`).
5. **Output Macchina**: Aggiungi sempre il flag `--json` a tutti i comandi per ottenere risposte in formato JSON e gestisci gli errori in modo tipizzato (Exit Code 0=successo, 1=errore OS/generico, 2=validazione, 3=risorsa mancante, 4=errore TCP/connessione, 5=errore script/GDScript).
```

---

## 5. Esempi di Automazione Agnostica per il Team

Gli sviluppatori o gli agenti possono scrivere script di automazione. Di seguito è riportato un esempio di script in PowerShell e Bash che configura l'ambiente ed esegue un test automatico su qualsiasi macchina del team.

### Script PowerShell (`run_test.ps1`)
```powershell
# Verifica la disponibilità del comando
$cli = Get-Command "godot-dev-cli" -ErrorAction SilentlyContinue
if (!$cli) {
    if (Test-Path ".\godot-dev-cli.exe") {
        $cli = ".\godot-dev-cli.exe"
    } else {
        Write-Error "godot-dev-cli non trovato. Compilalo con 'go build' o aggiungilo al PATH."
        exit 1
    }
}

# Controllo diagnostico
$doctor = & $cli doctor --json | ConvertFrom-Json
if ($doctor.status -ne "success") {
    Write-Warning "Diagnostica fallita: controllare l'installazione di Godot o impostare la variabile GODOT_PATH."
    exit 1
}

Write-Host "Ambiente pronto. Avvio del test in background..."
# Avvio del gioco in background
$gameProcess = Start-Process -FilePath $cli -ArgumentList "run" -PassThru -NoNewWindow

# Attesa per l'avvio del server TCP
Start-Sleep -Seconds 3

# Esecuzione di una chiamata di test a runtime
$sceneTree = & $cli game-scene-tree --json
Write-Host "Albero dei nodi runtime ottenuto:"
Write-Output $sceneTree

# Chiude il gioco in sicurezza
Stop-Process -Id $gameProcess.Id -Force
```

### Script Bash (`run_test.sh`)
```bash
#!/bin/bash

# Verifica disponibilità del comando
if command -v godot-dev-cli &> /dev/null; then
    CLI="godot-dev-cli"
elif [ -f "./godot-dev-cli" ]; then
    CLI="./godot-dev-cli"
else
    echo "Errore: godot-dev-cli non trovato. Compila il sorgente con 'go build'."
    exit 1
fi

# Diagnostica
DOCTOR_STATUS=$($CLI doctor --json | grep -o '"status":"[^"]*' | grep -o '[^"]*$')
if [ "$DOCTOR_STATUS" != "success" ]; then
    echo "Attenzione: Diagnostica fallita. Verifica le impostazioni di Godot."
    exit 1
fi

echo "Avvio del gioco..."
# Avvio del gioco in background
$CLI run &
GAME_PID=$!

# Attesa di connessione della porta 9090
sleep 3

# Query del runtime
$CLI game-scene-tree --json

# Uccide il processo in sicurezza per ripristinare lo stato di project.godot
kill -SIGINT $GAME_PID
wait $GAME_PID 2>/dev/null
echo "Test completato."
```
