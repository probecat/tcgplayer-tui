TCGPLAYER-TUI(1)

NAME
    tcgplayer-tui - terminal interface for TCGplayer API

SYNOPSIS
    tcgplayer-tui

DESCRIPTION
    Interactive TUI for querying TCGplayer catalog and pricing data.
    Built with Go and Bubble Tea.

REQUIREMENTS
    Go 1.24+
    xclip (Linux clipboard support)

INSTALLATION
    ./scripts/install.sh

    Or manually:
        go build -o tcgplayer-tui
        ln -s "$(pwd)/tcgplayer-tui" ~/.local/bin/

CONFIGURATION
    Set env vars before launch or enter when prompted:

        TCGPLAYER_PUBLIC_KEY    your client id
        TCGPLAYER_PRIVATE_KEY   your client secret

    Get keys from: https://store.tcgplayer.com/admin/settings/apikeys

    Token cached in ~/.cache/tcgplayer-tui/auth.json (valid 2 weeks).

KEYS
    j/k, Up/Down    navigate menu
    Enter, l, Right select/enter
    Esc, h, Left    back
    q               quit (main menu)
    Tab/Shift+Tab   navigate form fields
    w               write response to file
    c               copy to clipboard
    r               re-run request
    PgUp/PgDn       scroll response

FILES
    ~/.config/tcgplayer-tui/   config
    ~/.cache/tcgplayer-tui/    token cache
    ~/.local/bin/tcgplayer-tui binary symlink

SEE ALSO
    https://docs.tcgplayer.com/
