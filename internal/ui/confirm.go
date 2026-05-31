package ui

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Action int

const (
	ActionCommit Action = iota
	ActionEdit
	ActionCancel
)

func ConfirmCommit(msg string) (Action, string, error) {
	fmt.Printf("\n--------------------------------------------------\n")
	fmt.Printf("\x1b[34mGENERATED COMMIT MESSAGE:\x1b[0m\n")
	fmt.Printf("%s\n", msg)
	fmt.Printf("--------------------------------------------------\n")
	fmt.Print("\n[C]ommit / [E]dit / [Q]uit: ")

	reader := bufio.NewReader(os.Stdin)
	char, _, err := reader.ReadRune()
	if err != nil {
		return ActionCancel, "", err
	}

	switch strings.ToLower(string(char)) {
	case "c", "\n":
		return ActionCommit, msg, nil
	case "e":
		reader.ReadString('\n')
		editedMsg, err := editMessageInEditor(msg)
		if err != nil {
			return ActionCancel, "", err
		}
		return ActionCommit, editedMsg, nil
	default:
		return ActionCancel, "", nil
	}
}

func editMessageInEditor(initialMsg string) (string, error) {
	tmpFile, err := os.CreateTemp("", "hermes-commit-msg-*.txt")
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.WriteString(initialMsg + "\n"); err != nil {
		tmpFile.Close()
		return "", err
	}
	if err := tmpFile.Close(); err != nil {
		return "", err
	}

	editorCmd := os.Getenv("GIT_EDITOR")
	if editorCmd == "" {
		editorCmd = os.Getenv("VISUAL")
	}
	if editorCmd == "" {
		editorCmd = os.Getenv("EDITOR")
	}
	if editorCmd == "" {
		editorCmd = "vi"
	}

	parts := strings.Fields(editorCmd)
	if len(parts) == 0 {
		return "", fmt.Errorf("editor command is empty")
	}
	cmd := exec.Command(parts[0], append(parts[1:], tmpPath)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	content, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", err
	}
	editedMsg := strings.TrimSpace(string(content))
	if editedMsg == "" {
		return "", fmt.Errorf("edited commit message cannot be empty")
	}

	return editedMsg, nil
}
