#!/bin/bash
ROOT="/Users/marattagian/Documents/Development/openfilmworks"

echo "→ Matando procesos anteriores..."
pkill -f "bin/server" 2>/dev/null
pkill -f "tauri dev" 2>/dev/null
sleep 1

echo "→ Compilando backend..."
cd "$ROOT/backend"
go build -o bin/server ./cmd/server/main.go || { echo "Error en build"; exit 1; }

echo "→ Levantando backend..."
./bin/server &
sleep 1

echo "→ Levantando frontend..."
cd "$ROOT"
bun run tauri dev
