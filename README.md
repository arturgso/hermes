# CommitGen - AI Commit Message Generator

A CLI tool that uses Google Gemini AI to generate Conventional Commit messages based on your staged changes.

## Features

- 🤖 **AI-Powered**: Uses Gemini Pro to analyze diffs.
- 📂 **Interactive Staging**: Select specific files to stage via an interactive menu.
- ⚡ **Fast**: Built in Go for native performance.
- 🔧 **Configurable**: Custom prompts and models via `.commitgenrc`.

## Prerequisites

- Go 1.21+
- `GOOGLE_API_KEY` environment variable set.
- `git` installed.

## Installation

```bash
go install ./cmd/commitgen
```

## Usage

1. **Set your API Key**:
   ```bash
   export GOOGLE_API_KEY="your-gemini-api-key"
   ```

2. **Run the tool**:
   ```bash
   ./commitgen
   ```
   Or if installed:
   ```bash
   commitgen
   ```

3. **In-repo Flow**:
   - The tool will ask if you want to stage all files.
   - If "No", you can select files interactively.
   - It will generate a commit message.
   - You can [C]ommit, [E]dit, or [Q]uit.

## Configuration

Create a `.commitgenrc` file in your project root or home directory:

```yaml
model: "gemini-pro"
prompt: "Analyze the diff and write a conventional commit message. No markdown."
```
