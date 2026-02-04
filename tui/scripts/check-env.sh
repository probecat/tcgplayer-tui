#!/bin/bash
# Verify tcgplayer-tui environment and installation status.
set -e

echo "TCGplayer TUI Environment Check"
echo "================================"
echo

if [[ -z "$TCGPLAYER_PUBLIC_KEY" ]]; then
    echo "✘ TCGPLAYER_PUBLIC_KEY not set"
else
    echo "✔ TCGPLAYER_PUBLIC_KEY set (${#TCGPLAYER_PUBLIC_KEY} chars)"
fi

if [[ -z "$TCGPLAYER_PRIVATE_KEY" ]]; then
    echo "✘ TCGPLAYER_PRIVATE_KEY not set"
else
    echo "✔ TCGPLAYER_PRIVATE_KEY set (${#TCGPLAYER_PRIVATE_KEY} chars)"
fi

echo
echo "Auth cache:"
if [[ -f ~/.cache/tcgplayer-tui/auth.json ]]; then
    echo "✔ Token cached at ~/.cache/tcgplayer-tui/auth.json"
    stat -c "  Modified: %y" ~/.cache/tcgplayer-tui/auth.json 2>/dev/null || \
        stat -f "  Modified: %Sm" ~/.cache/tcgplayer-tui/auth.json 2>/dev/null
else
    echo "  No cached token"
fi

echo
echo "Config:"
[[ -d ~/.config/tcgplayer-tui ]] && echo "✔ ~/.config/tcgplayer-tui exists" || echo "  No config dir"

echo
if command -v tcgplayer-tui &>/dev/null; then
    echo "Binary: $(command -v tcgplayer-tui)"
else
    echo "Binary: not in PATH"
fi
