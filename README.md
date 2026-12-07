# GoVert

Interactive CLI file converter written in Go with automatic multi-step conversion routing (BFS graph solver) and optional native OS file dialogs.

## Installation

### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/elqxxz/GoVert/master/install.ps1 | iex
```

### Linux / macOS
```bash
curl -fsSL https://raw.githubusercontent.com/elqxxz/GoVert/master/install.sh | bash
```

### Build from source (requires Go)
```bash
go install github.com/elqxxz/GoVert@latest
```

## Usage

Run in any directory with files:
```bash
govert
```

Use native OS file picker and save dialogs (`-g` flag):
```bash
govert -g
```

## Supported Formats & Routes

GoVert automatically chains intermediate steps if a direct converter is unavailable (e.g., `md -> html -> pdf`):

* **Images:** `png`, `jpg`, `webp`
* **Video / Audio:** `mp4`, `avi`, `gif`, `mp3`, `wav`
* **Documents:** `md`, `html`, `docx`, `pdf`

## Dependencies

* [FFmpeg](https://ffmpeg.org) (media conversions)
* [Pandoc](https://pandoc.org) (document conversions)
