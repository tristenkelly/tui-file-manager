package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices  []string // now just file/dir names
	cursor   int
	selected map[int]struct{}
	cwd      string
}

func initialModel() model {
	return model{
		choices:  fileStructure("."),
		selected: make(map[int]struct{}),
		cwd:      ".",
		cursor:   0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit

		case tea.KeyEnter:
			name := m.choices[m.cursor]
			if name == ".." {
				m.cwd = filepath.Dir(m.cwd)
			} else {
				fullPath := filepath.Join(m.cwd, name)
				fi, err := os.Stat(fullPath)
				if err == nil && fi.IsDir() {
					m.cwd = fullPath
				}
			}
			m.choices = fileStructure(m.cwd)
			m.cursor = 0
			m.selected = make(map[int]struct{})

		case tea.KeySpace:
			name := m.choices[m.cursor]
			fullPath := filepath.Join(m.cwd, name)
			fi, err := os.Stat(fullPath)
			if err == nil && !fi.IsDir() {
				if _, ok := m.selected[m.cursor]; ok {
					delete(m.selected, m.cursor)
				} else {
					m.selected[m.cursor] = struct{}{}
				}
			}

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}

		case tea.KeyDown:
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case tea.KeyRunes: // printable characters only
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "j":
				if m.cursor < len(m.choices)-1 {
					m.cursor++
				}
			case "k":
				if m.cursor > 0 {
					m.cursor--
				}
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	s := fmt.Sprintf("Browsing: %s\n\n", m.cwd)

	for i, name := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		// add slash after dirs
		fullPath := filepath.Join(m.cwd, name)
		if fi, err := os.Stat(fullPath); err == nil && fi.IsDir() && name != ".." {
			name += "/"
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, name)
	}

	s += "\nPress q to quit.\n"
	return s
}

func fileStructure(currentDir string) []string {
	entries, err := os.ReadDir(currentDir)
	if err != nil {
		log.Fatalf("error reading directory: %v", err)
	}

	var names []string
	if currentDir != "/" {
		names = append(names, "..")
	}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
