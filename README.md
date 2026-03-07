# YggFiesta

A TUI email client for the Yggdrasil network with embedded yggmail server.

## Features

- Embedded yggmail server (IMAP/SMTP)
- TUI email client with folder navigation
- Compose and send emails
- Reply to emails
- Mark emails as read/unread
- Delete emails

## Requirements

- Go 1.21+
- build-essential (for compiling yggmail)

## Building

```bash
# Build yggmail from source (first time)
make build-yggmail

# Build the application
make build

# Or run both
make all
```

## Configuration

Edit `config.yaml`:

```yaml
yggdrasil:
  peer: "tls://yggpeer.tilde.green:59454"

yggmail:
  imap_port: 1143
  smtp_port: 1025
  database: "./yggfiesta.db"
  password: "watermelon"
```

## Running

```bash
./yggfiesta
```

Or use `make run` after building.

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `c` | Compose new email |
| `q` | Quit |
| `Esc` | Back/Exit |

## Project Structure

```
yggfiesta/
├── cmd/main.go           # Entry point
├── internal/
│   ├── config/          # Configuration
│   ├── yggmail/        # yggmail process manager
│   ├── mail/           # IMAP/SMTP clients
│   └── ui/             # TUI views
├── assets/              # Embedded binaries
├── config.yaml         # Configuration
└── Makefile           # Build automation
```
