# Hermes

Hermes is a CLI tool that uses Google Gemini to generate Conventional Commit messages from your staged Git changes.

## Features

- AI-powered commit message generation with `gemini-2.5-flash-lite`
- Conventional Commit output by default
- English standard commit messages by default
- Non-interactive mode by default
- Optional interactive mode with `-i` or `--interactive`
- Interactive file staging, detail level selection, language selection, and message editing
- Last-message recovery when a commit hook blocks the commit

## Requirements

- Go 1.25+
- Git
- A Google Gemini API key in `GOOGLE_API_KEY`

## Installation

```bash
git clone https://codeberg.org/vexis/commitgen.git
cd commitgen
go install ./cmd/hermes
```

## Usage

Set your API key:

```bash
export GOOGLE_API_KEY="your-gemini-api-key"
```

Run Hermes in a Git repository:

```bash
hermes
```

By default, Hermes:

- stages all modified and untracked files with `git add .`
- generates a standard English Conventional Commit message
- shows the generated message and asks you to commit, edit, or cancel

To use the interactive flow:

```bash
hermes -i
```

Interactive mode lets you:

- choose whether to stage all files or select specific files
- choose detail level: short, standard, or detailed
- choose language: English or Brazilian Portuguese

Hermes always shows the generated message before committing. Press `C` to commit, `E` to edit the message, or `Q` to cancel.

## Last Message Recovery

Before running `git commit`, Hermes saves the commit message and a fingerprint of the staged diff to a temporary file:

```text
$TMPDIR/hermes-last-commit-message.json
```

If the commit fails, for example because a Git hook blocks it, the cache is kept. On the next run, Hermes checks whether the currently staged files and diff match that cache. If they match, Hermes asks whether to reuse the saved message instead of calling Gemini again.

After a successful commit, the cache file is removed.

## Defaults

Hermes intentionally has no config file support. The current defaults are fixed:

| Setting | Value |
| --- | --- |
| Model | `gemini-2.5-flash-lite` |
| Language | `en-US` |
| Detail level | `standard` |
| Interactive mode | `false` |
| API key | `$GOOGLE_API_KEY` |

## Development

```bash
go test ./...
go build -o hermes ./cmd/hermes
```

## License

MIT License

Copyright (c) 2026 Hermes Contributors
