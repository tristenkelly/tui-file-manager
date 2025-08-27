package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices      []string         // received from fileStructure()
	cursor       int              // num derived from hovered choice
	selected     map[int]struct{} //map created my choices and selection
	cwd          string           //current working dir
	state        state            //state
	itemToDelete string           //used by confirm state
}

type state int

const (
	browsing state = iota
	confirming
)

func initialModel() model {
	return model{
		choices:  fileStructure("."),
		selected: make(map[int]struct{}),
		cwd:      ".",
		cursor:   0, //cursor 0 allows ".." to always be 0
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch m.state {
		case browsing:
			switch msg.Type {
			case tea.KeyCtrlC:
				return m, tea.Quit

			case tea.KeyEnter: //on enter if ".." we want to go up a level in tree
				name := m.choices[m.cursor]
				if name == ".." {
					m.cwd = filepath.Dir(m.cwd)
				} else {
					fullPath := filepath.Join(m.cwd, name) //else explore new dir
					fi, err := os.Stat(fullPath)
					if err == nil && fi.IsDir() {
						m.cwd = fullPath
					}
				}
				m.choices = fileStructure(m.cwd)
				m.cursor = 0
				m.selected = make(map[int]struct{})

			case tea.KeySpace: //space selects a file to be modified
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

			case tea.KeyRunes: //"runes" aka characters
				switch msg.String() {
				case "q":
					return m, tea.Quit
				case "e": // vi selected file
					name := m.choices[m.cursor]
					if name != ".." {
						fullPath := filepath.Join(m.cwd, name)

						cmd := exec.Command("vi", fullPath)
						cmd.Stdin = os.Stdin
						cmd.Stdout = os.Stdout
						cmd.Stderr = os.Stderr

						if err := cmd.Run(); err != nil {
							log.Printf("failed to vi file: %v", err)
						}
					}
				case "r": //remove file
					name := m.choices[m.cursor]
					if name != ".." {
						m.state = confirming
						m.itemToDelete = name
					} else {
						return m, nil
					}
				case "k":
					if m.cursor > 0 {
						m.cursor--
					}
				}
			}
		case confirming:
			switch msg.String() {
			case "y", "Y":
				fullPath := filepath.Join(m.itemToDelete, m.cwd)
				cmd := exec.Command("rm", "-rf", fullPath)

				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr

				if err := cmd.Run(); err != nil {
					log.Printf("error deleting file: %v", err)
				}
				m.state = browsing
				return m, nil
			case "n", "N", "esc":
				m.state = browsing
				return m, nil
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

		s += fmt.Sprintf("%s -%s %s\n", cursor, checked, name)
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
	if currentDir != "/" { //if current dir isn't root, add ".." to entries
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
		fmt.Printf("Error running project: %v", err)
		os.Exit(1)
	}
}
