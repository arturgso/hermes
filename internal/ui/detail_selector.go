package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type detailModel struct {
	choices []string
	cursor  int
	picked  string
	quitting bool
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

	s := "Select commit message detail level:\n\n"

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		s += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	s += "\nUse arrow keys or j/k to move, Enter to select.\n"
	return s
}

func SelectDetailLevel() (string, error) {
	choices := []string{"Short (just header)", "Standard (header + concise body)", "Detailed (header + detailed body)"}
	m := detailModel{choices: choices}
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
