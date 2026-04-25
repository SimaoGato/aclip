# aclip

CLI tools for preparing code context for AI assistants. Copy files, diffs, methods, and project structure to your clipboard with automatic formatting, redaction, and token estimation.

## Installation

```bash
make install
```

Binaries install to `~/.local/bin` (ensure it's in your PATH).

## Tools

### acopy
Copy files to clipboard with markdown formatting.

```bash
acopy file1.go file2.go
```

### adiff
Copy git diffs with markdown formatting.

```bash
adiff                    # Uncommitted changes
adiff --staged           # Staged changes
adiff main...HEAD        # PR review
adiff HEAD~1 HEAD        # Last commit
```

### amethod
Extract specific methods/functions from files.

```bash
amethod main.go handleRequest utils.go parseConfig
```

### atree
Copy project directory tree structure.

```bash
atree
```

### aprompt
Interactive prompt builder with template selection.

```bash
aprompt file1.go file2.go
amethod main.go handler | aprompt
```

## Configuration

### Redaction
Create `~/.acopy_redact` to replace sensitive strings:

```
my-company-name,COMPANY
john.doe@email.com,user@example.com
```

### Templates
Create prompt templates in `~/.ai-templates/`:

```bash
mkdir -p ~/.ai-templates
echo "You are a senior Go developer..." > ~/.ai-templates/go-review.txt
```

## Features

- **Git-aware paths**: Shows `repo/path/to/file` instead of absolute paths
- **Token estimation**: Warns when context exceeds typical AI limits
- **Pipe support**: Chain tools together (`amethod | aprompt`)
- **Auto-formatting**: Wraps output in markdown code blocks with language detection

## Development

```bash
make build    # Build locally to ./bin
make test     # Run tests
make clean    # Remove build artifacts
```

## Requirements

- Go 1.25+
- Git (for git-aware features)
