
# Backup TUI

An interactive terminal utility for creating compressed
backups and transferring them to remote servers over SFTP.

Written in Go using Bubble Tea and Lip Gloss. Originally
developed as a terminal interface for
[backup-cli](https://github.com/Chanadu/backup-cli).

## Features

- Interactive file and directory selection with search
  and duplicate detection.
- SSH connection and remote destination validation.
- 7-Zip archive creation with real-time compression progress.
- SFTP transfers with upload speed and progress tracking.
- Concurrent processing of compression subprocess output.
- Session statistics and operation timing.
- Persistent configuration and session logging.

## Installation

### Prerequisites

- Go 1.25.5 or later
- 7-Zip (`7z` available in PATH)
- A remote server with SSH and SFTP access

### Build from source

```sh
git clone https://github.com/Chanadu/backup-tui.git
cd backup-tui
go build -o bin/backup-tui .
```

### Usage

```sh
./bin/backup-tui
```

The application guides the user through five stages:

1. Configure server connection and backup parameters.
2. Validate the SSH connection and remote destination.
3. Select files and directories to back up.
4. Create compressed archives in a temporary directory.
5. Transfer the archives to the remote server via SFTP.

## Architecture

The application follows Bubble Tea's Model-Update-View
architecture. Each workflow stage has an independent model
responsible for its state, input handling, and rendering.

```mermaid
flowchart TD
    A[Configuration] --> B[Server Validation]
    B --> C[File Selection]
    C --> D[Archive Creation]
    D --> E[SFTP Transfer]
    E --> F[Session Summary]
```

Compression runs in a separate subprocess, with stdout
and stderr consumed concurrently to report progress without
blocking the terminal interface.

File transfers use an SFTP client with a progress-tracking
reader that records transferred bytes, elapsed time, and
transfer speed.

### Project structure

```text
backup-tui/
├── main.go
├── build.sh
└── cmd/
    ├── backup-tui.go
    ├── checkserver/
    ├── config/
    ├── createbackups/
    ├── getfiles/
    │   └── filepicker/
    ├── parameters/
    ├── stage/
    ├── styles/
    ├── uploadbackups/
    └── utils/
```

## Configuration

Connection parameters and interface preferences are saved
locally between sessions. SSH passwords are not persisted.

On Linux and macOS, configuration is stored at:

```text
~/.config/backup-tui/config.json
```

Session logs are stored in the adjacent `log/` directory.

To enable debug logging:

```sh
DEBUG=1 ./bin/backup-tui
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
  — Terminal application framework
- [Bubbles](https://github.com/charmbracelet/bubbles)
  — Terminal UI components
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)
  — Terminal styling
- [pkg/sftp](https://github.com/pkg/sftp)
  — SFTP client
- [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto/ssh)
  — SSH client

## Current Limitations

- SSH host-key verification is not yet implemented.
- Backup archives are compressed but not encrypted at rest.
- Compression failure handling requires improvement.
- The current subprocess management implementation is
  Unix-specific.

This project is intended for personal use and is not
currently recommended for production backup infrastructure.
