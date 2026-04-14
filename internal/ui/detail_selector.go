package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type detailModel struct {
	title    string
	choices  []string
	cursor   int
	picked   string
	quitting bool
	footer   string
}

func (m detailModel) Init() tea.Cmd {
	return nil
}

func (m detailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter":
			m.picked = m.choices[m.cursor]
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m detailModel) View() string {
	if m.quitting {
		return "Selection canceled.\n"
	}
	if m.picked != "" {
		return ""
	}

	s := m.title + "\n\n"

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		s += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	s += "\n" + m.footer + "\n"
	return s
}

func selectOption(title string, choices []string, footer string, defaultChoice string) (string, error) {
	cursor := 0
	if defaultChoice != "" {
		for i, choice := range choices {
			if choice == defaultChoice {
				cursor = i
				break
			}
		}
	}

	m := detailModel{
		title:   title,
		choices: choices,
		cursor:  cursor,
		footer:  footer,
	}
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return "", err
	}

	res := finalModel.(detailModel)
	if res.quitting {
		return "", fmt.Errorf("selection canceled")
	}

	return res.picked, nil
}

func SelectDetailLevel(defaultChoice string) (string, error) {
	choices := []string{
		"Short (just header)",
		"Standard (header + concise body)",
		"Detailed (header + detailed body)",
	}
	return selectOption(
		"Select commit message detail level:",
		choices,
		"Use arrow keys or j/k to move, Enter to select.",
		defaultChoice,
	)
}
