# 🎮 godot-dev-cli

[![Language: Go](https://img.shields.io/badge/Language-Go-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Engine: Godot 4.x](https://img.shields.io/badge/Godot-4.x-478CBF?style=flat-square&logo=godot-engine&logoColor=white)](https://godotengine.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)

**`godot-dev-cli`** è uno strumento a riga di comando (CLI) ad alte prestazioni sviluppato in **Go**. Integra funzionalità avanzate di editing offline delle scene Godot 4, ispezione dei file di progetto e controllo live del gioco a runtime tramite una connessione TCP (porta 9090). 

Questo strumento sostituisce completamente i tradizionali server MCP (Model Context Protocol), rendendo lo sviluppo automatizzato **indipendente dalla piattaforma** e **estremamente risparmiatore di token** per gli agenti AI.

---

## 🚀 Come fa l'Agente AI a usarlo senza MCP?

Senza un server MCP, l'agente AI (come Claude, GPT o Gemini in Cursor/Windsurf) interagisce con il progetto usando i normali comandi di terminale del sistema operativo (Bash, PowerShell). 

1. **Lettura della Documentazione (Discovery)**: All'inizio del lavoro, l'agente legge i file della cartella (come questo `README.md` o la `guida_completa_godot_dev_cli.md`) scoprendo l'esistenza della CLI.
2. **Uso di `--help` (Auto-esplorazione)**: L'agente esegue `godot-dev-cli --help` e `godot-dev-cli <comando> --help` per scoprire al volo flag e sintassi senza sprecare token nel suo prompt di sistema.
3. **Esecuzione dei Comandi**: L'agente esegue le modifiche lanciando il binario e leggendo l'output strutturato tramite il flag `--json`.

---

## 🛠️ Architettura di Integrazione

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

Tutti gli script GDScript interni per l'integrazione con Godot (`mcp_interaction_server.gd` e `godot_operations.gd`) sono **incorporati nel binario Go** tramite `go:embed`. Non devi preoccuparti di copiarli o configurarli manualmente: la CLI si occupa di tutto.

---

## 📦 Installazione Rapida

### Windows (Consigliato)
Esegui lo script interattivo di configurazione ed aggiornamento per configurare l'intero ambiente in pochi secondi:
```powershell
.\setup.bat
```
Lo script si occuperà di compilare il sorgente, aggiungere la cartella al `PATH` utente in modo globale e associare l'eseguibile del motore Godot tramite la variabile d'ambiente `GODOT_PATH`.

### Compilazione Manuale (Tutte le Piattaforme)
Assicurati di avere installato Go 1.21+ e Godot 4.x.
```bash
# Windows
go build -o godot-dev-cli.exe

# macOS / Linux
go build -o godot-dev-cli
```
Aggiungi poi il binario al tuo `PATH` di sistema e configura la variabile `GODOT_PATH` indicando il percorso assoluto all'eseguibile di Godot.

---

## 📖 Comandi Principali in Breve

| Comando | Descrizione | Invocazione Esempio |
| :--- | :--- | :--- |
| **`doctor`** | Diagnostica dell'ambiente (Godot, porte TCP, cartelle). | `godot-dev-cli doctor --json` |
| **`run`** | Avvia il gioco iniettando il server TCP a runtime. | `godot-dev-cli run --scene "res://main.tscn"` |
| **`scene-create`** | Crea una scena `.tscn` offline con un nodo radice. | `godot-dev-cli scene-create --scene-path "res://player.tscn"` |
| **`scene-add-node`** | Aggiunge un nodo figlio a una scena su disco. | `godot-dev-cli scene-add-node --scene-path "res://player.tscn" --node-name "Sprite" --node-type "Sprite2D"` |
| **`game-eval`** | Esegue codice GDScript live nel gioco attivo. | `godot-dev-cli game-eval --code "return get_tree().paused"` |
| **`game-scene-tree`** | Mostra l'albero dei nodi attivo nel gioco in tempo reale. | `godot-dev-cli game-scene-tree --json` |

> [!TIP]
> Tutti i comandi supportano il flag `--json` per generare output strutturati facilmente leggibili da script o agenti AI.

---

## 🗺️ Parità Completa con 149 Strumenti MCP

Tutte le 149 funzionalità avanzate del vecchio server MCP (fisica, audio, animazioni, input, socket, UI) sono supportate tramite due comandi gateway dinamici:
* **`exec-headless --op <operazione>`**: per comandi offline su file.
* **`exec-game --command <comando>`**: per comandi TCP live.

Per maggiori dettagli su parametri ed esempi di utilizzo di ciascuno dei 149 strumenti, consulta:
* 📄 **[Guida Completa di Configurazione](guida_completa_godot_dev_cli.md)**
* 📊 **[Tabella di Mappatura dei 149 Strumenti](tabella_149_strumenti.md)**
* 👥 **[Guida Utente CLI](guida_utente.md)**

---

## 📄 Licenza

Questo progetto è rilasciato sotto licenza MIT. Consulta il file `LICENSE` per ulteriori dettagli.
