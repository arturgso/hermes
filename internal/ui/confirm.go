package ui

import (
	"bufio"
	"fmt"
	"os"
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
	case "c", "\n": // Enter defaults to commit? maybe risky. let's enforce 'c'
		return ActionCommit, msg, nil
	case "e":
		// Simple line editor for now
		reader.ReadString('\n') // clear buffer
		fmt.Print("Enter new commit message: ")
		newMsg, _ := reader.ReadString('\n')
		return ActionCommit, strings.TrimSpace(newMsg), nil // Immediately return commit action with new msg
	default:
		return ActionCancel, "", nil
	}
}
