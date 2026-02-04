#!/bin/bash
# Install tcgplayer-tui: build and symlink to ~/.local/bin
set -e

echo "TCGplayer TUI Installer"
echo "======================="
echo

if ! command -v go &>/dev/null; then
    echo "✘ Go not found. Install Go 1.24+ from https://go.dev/dl/"
    exit 1
fi
echo "✔ $(go version)"
echo

echo "Building..."
mkdir -p build
go build -o build/tcgplayer-tui || { echo "✘ Build failed"; exit 1; }
echo "✔ Built: build/tcgplayer-tui"
echo

mkdir -p ~/.local/bin
ln -sf "$(pwd)/build/tcgplayer-tui" ~/.local/bin/tcgplayer-tui
echo "✔ Symlinked to ~/.local/bin/tcgplayer-tui"
echo

if [[ ":$PATH:" != *":$HOME/.local/bin:"* ]]; then
    echo "⚠ ~/.local/bin not in PATH. Add to shell rc:"
    echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
    echo
fi

mkdir -p ~/.config/tcgplayer-tui ~/.cache/tcgplayer-tui

echo "Done."
echo
echo "Get API keys: https://store.tcgplayer.com/admin/settings/apikeys"
echo
echo "Optional env vars:"
echo "  export TCGPLAYER_PUBLIC_KEY='...'"
echo "  export TCGPLAYER_PRIVATE_KEY='...'"
echo
echo "Run: tcgplayer-tui"
