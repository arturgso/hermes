# WARP.md

This file provides guidance to WARP (warp.dev) when working with code in this repository.

## Project overview

This repository contains `commitgen`, a Go-based CLI that generates Conventional Commit messages using Google Gemini based on the staged git diff and recent commit history. It is designed to be run inside a git repository and can optionally help the user select which files to stage before generating a commit message.

Key technologies:
- Go (module name: `commitgen`)
- Cobra for CLI command definition
- Viper for configuration and environment loading
- Google Generative AI Go SDK for Gemini integration
- Charmbracelet Bubble Tea for terminal UI file selection

## Prerequisites & environment

From `README.md` and the Go modules:
- Go 1.21+ (module currently targets Go 1.25.1)
- `git` installed and available on `PATH`
- Google Gemini API key available as `GOOGLE_API_KEY` or in the `.commitgenrc` config file
- The tool must be run inside a git working tree

Configuration:
- Config is loaded via Viper from a YAML file named `.commitgenrc` searched in:
  - the current working directory, then
  - `$HOME`
- Structure of `.commitgenrc` (from `README.md` and `internal/config`):
  - `google_api_key`: Gemini API key (optional if `GOOGLE_API_KEY` env var is set)
  - `model`: Gemini model ID (default: `gemini-2.5-flash-lite`)
  - `prompt`: Text prompt prefix used to instruct Gemini how to form the commit message (default guides Gemini to output a single Conventional Commit message)
- Environment variables:
  - `GOOGLE_API_KEY`: used as a fallback if not set in `.commitgenrc`

## Commands: build, run, lint, test

All commands below assume the repository root (`/home/vexis/Git/mensager`) as the working directory.

### Build & run

- Build the CLI binary locally:
  - `go build ./cmd/commitgen`
  - Output binary will be named `commitgen` in the repo root by default.
- Run without installing (useful during development):
  - `go run ./cmd/commitgen`
- Install into `GOBIN` / `GOPATH/bin`:
  - `go install ./cmd/commitgen`
- Typical end-user invocation (after `go install`):
  - `commitgen`

Runtime expectations:
1. Ensure `GOOGLE_API_KEY` is exported or present in `.commitgenrc`.
2. Run `commitgen` from inside a git repo with pending changes.

### Linting & formatting

There is no dedicated lint configuration in this repo; use standard Go tooling:
- Format all Go files:
  - `gofmt -w ./cmd ./internal`
- Basic static analysis:
  - `go vet ./...`

If you add a third-party linter (e.g., `golangci-lint`), prefer wiring it via a Makefile or local script and update this section accordingly.

### Tests

There are currently no Go test files (`*_test.go`) in this repository. Once tests are added:
- Run all tests:
  - `go test ./...`
- Run tests for a specific package:
  - `go test ./internal/git`
- Run a single test by name within a package:
  - `go test ./internal/git -run TestName`

## High-level architecture

### Top-level layout

- `cmd/commitgen/main.go`: CLI entrypoint using Cobra. Defines a root command named `commitgen` and delegates to the `run` function.
- `internal/config`: Configuration loading and validation (`Config` struct and `Load` function).
- `internal/git`: Thin wrapper around the `git` CLI providing repo status, staging, diff, and commit-history utilities.
- `internal/ai`: Integration with Google Gemini for commit message generation.
- `internal/ui`: Terminal UI components for file selection (Bubble Tea) and commit confirmation prompts.

### Control flow of a typical run

The `run` function in `cmd/commitgen/main.go` orchestrates a single invocation:

1. **Load configuration**
   - Calls `config.Load()` to read `.commitgenrc` (if present) and environment variables.
   - Ensures a non-empty `GoogleAPIKey` is available; otherwise fails fast with a clear error.

2. **Validate git context**
   - Uses `git.IsRepo()` to confirm the current directory is inside a git work tree.
   - Exits with an error message if not.

3. **Inspect working tree & staging**
   - Retrieves a list of modified/untracked files via `git.GetModifiedFiles()` (parsing `git status --porcelain`).
   - Behavior based on state:
     - If there are **no modified/untracked files**:
       - Calls `git.GetStagedDiff()`; if empty, prints "Nothing to commit" and exits.
       - If there is already a staged diff, continues without interactive staging.
     - If there **are modified/untracked files**:
       - Prompts the user: "Stage ALL files? [Y/n]:".
       - If accepted, runs `git.StageAll()` to stage everything.
       - Otherwise, opens a Bubble Tea-based selector (`ui.SelectFiles`) to allow multi-selection and stages only the chosen paths via `git.StageFiles`.

4. **Prepare AI input & select detail level**
   - After staging, obtains the staged `git diff` via `git.GetStagedDiff()`.
   - If the diff is empty, prints "No staged changes to commit." and exits.
   - Fetches recent commit history (last 3 commits) using `git.GetLastCommits(3)` to give the model context about past messages.
   - Prompts the user to select a detail level via `ui.SelectDetailLevel()` (Short, Standard, or Detailed).

5. **Generate commit message with Gemini**
   - Logs a simple status message: "Generating commit message...".
   - Creates a `context.WithTimeout` (30 seconds) for the AI call.
   - Invokes `ai.GenerateCommitMessage(ctx, diff, history, cfg, detailLevel)`.

   Inside `internal/ai`:
   - Constructs a Gemini client via `genai.NewClient` using `cfg.GoogleAPIKey`.
   - Selects the model via `cfg.Model` (default `gemini-2.5-flash-lite`).
   - Builds a single prompt string:
     - Starts with `cfg.Prompt` (either default or from `.commitgenrc`).
     - Includes specific instructions based on the selected `detailLevel`.
     - Optionally appends recent commit history labeled as `### RECENT COMMIT HISTORY`.
     - Appends the staged diff labeled as `### GIT DIFF TO ANALYZE`.
     - Appends a critical instruction to avoid markdown bold markers (`**`).
   - Calls `GenerateContent`, strips any remaining bold markers, and returns the result.

6. **User confirmation & optional editing**
   - Uses `ui.ConfirmCommit(msg)` to display the generated message and ask:
     - `[C]ommit / [E]dit / [Q]uit`.
   - Behavior:
     - `C` (or enter) → commit as-is via `git.Commit(finalMsg)`.
     - `E` → simple line-input editor for a new commit message; result is committed immediately.
     - `Q` or any other key → aborts without committing.

7. **Commit execution**
   - On commit success, prints "Commit successful!".
   - On abort or errors (config, git, AI), prints an informative error and exits with non-zero status when appropriate.

### Configuration layer (`internal/config`)

- Central struct: `Config` with fields:
  - `GoogleAPIKey`
  - `Model`
  - `Prompt`
- Uses Viper to:
  - Set defaults for `model` and `prompt`.
  - Load `.commitgenrc` from current directory or `$HOME`.
  - Read environment variables automatically.
- Explicitly falls back to `os.Getenv("GOOGLE_API_KEY")` if `google_api_key` is missing from config.
- Fails fast with a descriptive error if no API key is available from either source.

### Git integration layer (`internal/git`)

- All operations are implemented via the `git` executable using `exec.Command`.
- Core helpers:
  - `IsRepo()` → checks if the current directory is inside a git work tree.
  - `GetStagedDiff()` → `git diff --cached`.
  - `StageAll()` → `git add .`.
  - `StageFiles([]string)` → `git add <files...>`.
  - `Commit(msg)` → `git commit -m <msg>`.
  - `GetLastCommits(n)` → `git log -n N --pretty=format:%h - %s%n%b`.
  - `GetModifiedFiles()` → parses `git status --porcelain` to build a list of modified and untracked file paths that can be staged.
- Errors from git include stderr content, which helps with debugging (e.g., if hooks fail or the repo is misconfigured).

### UI layer (`internal/ui`)

- `ConfirmCommit` (simple stdin-based UI):
  - Prints the generated commit message with basic ANSI coloring.
  - Reads a single key to choose between commit, edit, or quit.
  - For edit, reads a full line as the replacement commit message.

- `SelectFiles` (Bubble Tea-based TUI):
  - Presents a scrollable list of candidate files.
  - Controls:
    - `j` / `down`: move cursor down
    - `k` / `up`: move cursor up
    - `space`: toggle selection
    - `enter`: confirm selection
    - `q` or `ctrl+c`: abort selection
  - Returns the paths of all selected items, or an error if the selection is aborted.

## Guidance for future Warp agents

- Prefer running and testing changes via `go run ./cmd/commitgen` against a real git repository with meaningful diffs to validate the interactive flow end-to-end.
- When modifying the AI prompt behavior, centralize changes in `internal/config` defaults and/or `.commitgenrc` rather than scattering prompt text in multiple locations.
- If you introduce additional subcommands (e.g., configuration helpers or dry-run modes), add them as Cobra commands under `cmd/commitgen` and keep the `run` path focused on the primary "generate and apply commit" workflow.