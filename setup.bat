@echo off
:: Setup e Auto-Configurazione per Godot Dev CLI
:: Progettato per configurare il percorso di Godot e impostare il PATH globale su Windows.
chcp 65001 >nul
title Setup Godot Dev CLI

echo =======================================================
echo         Configurazione di Godot Dev CLI
echo =======================================================
echo.

:: 1. Trova o compila il binario godot-dev-cli.exe
set BINARY_NAME=godot-dev-cli.exe
if exist "%BINARY_NAME%" (
    echo [OK] Trovato %BINARY_NAME% nella cartella corrente.
) else (
    echo [INFO] Eseguibile %BINARY_NAME% non trovato nella cartella corrente.
    echo Cerco di compilarlo tramite Go...
    where go >nul 2>&1
    if %ERRORLEVEL% equ 0 (
        echo Compilazione in corso...
        go build -o %BINARY_NAME%
        if %ERRORLEVEL% neq 0 (
            echo [ERRORE] Compilazione fallita! Assicurati di avere i sorgenti completi.
            pause
            exit /b 1
        )
        echo [OK] Compilazione completata con successo!
    ) else (
        echo [ERRORE] Go compiler non rilevato nel sistema.
        echo Per favore, copia l'eseguibile '%BINARY_NAME%' in questa cartella e riavvia lo script.
        pause
        exit /b 1
    )
)

echo.
:: 2. Aggiunta facoltativa al PATH dell'utente per esecuzione globale
echo Desideri aggiungere questa cartella al PATH dell'utente per eseguire 'godot-dev-cli' da qualsiasi directory?
set /p add_path="[S/N] (Default S): "
if /i "%add_path%" neq "n" (
    echo Aggiunta al PATH in corso...
    :: Usa PowerShell per aggiungere in modo permanente la directory corrente al PATH dell'utente
    powershell -Command "[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';' + (Get-Location).Path, 'User')"
    echo [OK] Cartella corrente aggiunta al PATH dell'utente. (Nota: sarà necessario riavviare il terminale per applicare le modifiche globalmente).
)

echo.
:: 3. Configurazione del percorso di Godot (GODOT_PATH)
echo Verifico la configurazione corrente dell'eseguibile di Godot...
.\%BINARY_NAME% doctor --json > doctor_temp.json 2>&1
if %ERRORLEVEL% equ 0 (
    echo [OK] Godot rilevato correttamente.
    del doctor_temp.json
) else (
    echo [INFO] Godot non rilevato o percorso non configurato.
    del doctor_temp.json >nul 2>&1
)

:prompt_godot
echo.
echo === CONFIGURAZIONE VERSIONE GODOT ===
if defined GODOT_PATH (
    echo Percorso Godot attuale: "%GODOT_PATH%"
    echo Desideri aggiornare o cambiare questo percorso?
) else (
    echo Nessun percorso Godot impostato.
)
set /p change_godot="Vuoi impostare/aggiornare il percorso di Godot? [S/N] (Default S): "
if /i "%change_godot%" neq "n" (
    set /p new_godot_path="Inserisci il percorso assoluto all'eseguibile di Godot (es. C:\Godot\godot.exe): "
    
    :: Rimuove virgolette inserite accidentalmente
    set new_godot_path=###%new_godot_path%###
    set new_godot_path=%new_godot_path:"=%
    set new_godot_path=%new_godot_path:###=%
    
    if not exist "%new_godot_path%" (
        echo [ERRORE] Il file specificato non esiste: "%new_godot_path%"
        echo Per favore inserisci un percorso valido.
        goto prompt_godot
    )
    
    echo Impostazione della variabile d'ambiente GODOT_PATH in corso...
    setx GODOT_PATH "%new_godot_path%"
    set GODOT_PATH=%new_godot_path%
    echo [OK] Variabile GODOT_PATH salvata permanentemente!
)

echo.
echo =======================================================
echo           Riepilogo Diagnostica Doctor
echo =======================================================
.\%BINARY_NAME% doctor
echo =======================================================
echo Configurazione completata!
echo Se hai aggiornato il PATH, riapri il prompt dei comandi per applicare le modifiche.
pause
