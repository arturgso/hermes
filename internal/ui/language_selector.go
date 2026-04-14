package ui

import "fmt"

func SelectLanguage(defaultLanguage string) (string, error) {
	choices := []string{"English (en-US)", "Português (pt-BR)"}
	defaultChoice := "English (en-US)"
	if defaultLanguage == "pt-BR" {
		defaultChoice = "Português (pt-BR)"
	}

	selected, err := selectOption(
		"Select commit message language:",
		choices,
		"Use arrow keys or j/k to move, Enter to select.",
		defaultChoice,
	)
	if err != nil {
		return "", err
	}

	switch selected {
	case "English (en-US)":
		return "en-US", nil
	case "Português (pt-BR)":
		return "pt-BR", nil
	default:
		return "", fmt.Errorf("unsupported language selection: %s", selected)
	}
}
