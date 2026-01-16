package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// --- File Selector Helper ---

type item struct {
	path string
	selected bool
}

type model struct {
	items    []item
	cursor   int
	quitting bool
	done     bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case " ", "space":
			m.items[m.cursor].selected = !m.items[m.cursor].selected
		case "enter":
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return "Aborted.\n"
	}
	if m.done {
		return ""
	}

	s := "Select files to stage:\n\n"

	for i, it := range m.items {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		checked := " "
		if it.selected {
			checked = "x"
		}
		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, it.path)
	}

	s += "\nPress [Space] to toggle, [Enter] to confirm.\n"
	return s
}

func SelectFiles(files []string) ([]string, error) {
	if len(files) == 0 {
		return nil, fmt.Errorf("no files to select")
	}
	items := make([]item, len(files))
	for i, f := range files {
		items[i] = item{path: f}
	}

	p := tea.NewProgram(model{items: items})
	m, err := p.Run()
	if err != nil {
		return nil, err
	}

	if m.(model).quitting {
		return nil, fmt.Errorf("selection aborted")
	}

	var selected []string
	for _, it := range m.(model).items {
		if it.selected {
			selected = append(selected, it.path)
		}
	}
	return selected, nil
}
