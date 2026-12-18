#!/usr/bin/env bash
set -euo pipefail

SCRIPT_URL="https://raw.githubusercontent.com/veraison/ci/main/scripts/sync-config.py"
DIR="${XDG_DATA_HOME:-$HOME/.local/share}/veraison-sync-config"
VENV="$DIR/venv"
SCRIPT="$DIR/sync-config.py"

mkdir -p "$DIR"
curl -fsSL "$SCRIPT_URL" -o "$SCRIPT"

if [ ! -x "$VENV/bin/python" ]; then
    python3 -m venv "$VENV"
    "$VENV/bin/pip" install --quiet --upgrade pip
fi
"$VENV/bin/pip" install --quiet requests tomlkit pyyaml deepmerge

exec "$VENV/bin/python" "$SCRIPT" "$@"
