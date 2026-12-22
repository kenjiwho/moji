package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"example.com/moji/internal/emoji"
)

type model struct {
}

func initialModel() model {
	return model{}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder

	b.WriteString("Hello, World!\n")

	return tea.NewView(b.String())
}

func Main() int {
	c, err := emoji.NewCatalog()
	if err != nil {
		panic(err)
	}

	_ = c

	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		return 1
	}
	return 0
}
