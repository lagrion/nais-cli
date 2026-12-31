package main

import (
	"errors"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Prompts are printed between the user's own lines, so they use the terminal's
// palette instead of a theme.
var (
	promptBold   = lipgloss.NewStyle().Bold(true)
	promptMark   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	promptAnswer = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	promptDone   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2"))
)

var errCancelled = errors.New("cancelled")

// prompt asks one question inline: a choice when it has options, otherwise a
// hidden value.
type prompt struct {
	question        string
	options         []string
	choice          int
	secret          textinput.Model
	done, cancelled bool
}

func (p prompt) Init() tea.Cmd {
	if len(p.options) == 0 {
		return textinput.Blink
	}
	return nil
}

func (p prompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, isKey := msg.(tea.KeyMsg)
	if isKey {
		switch key.String() {
		case "ctrl+c", "esc":
			p.cancelled = true
			return p, tea.Quit
		case "enter":
			if len(p.options) == 0 && strings.TrimSpace(p.secret.Value()) == "" {
				return p, nil
			}
			p.done = true
			return p, tea.Quit
		}
	}
	if len(p.options) == 0 {
		var cmd tea.Cmd
		p.secret, cmd = p.secret.Update(msg)
		return p, cmd
	}
	if isKey {
		for _, k := range shortcutKeys(key) {
			switch k {
			case "up":
				p.choice = (p.choice + len(p.options) - 1) % len(p.options)
			case "down":
				p.choice = (p.choice + 1) % len(p.options)
			}
		}
	}
	return p, nil
}

func (p prompt) View() string {
	head := promptMark.Render("?") + " " + promptBold.Render(p.question) + " "
	switch {
	case p.cancelled:
		return head + "\n"
	case len(p.options) == 0:
		if p.done {
			return head + promptAnswer.Render("********") + "\n"
		}
		return head + p.secret.View()
	case p.done:
		return head + promptAnswer.Render(p.options[p.choice]) + "\n"
	}
	out := head + " " + promptAnswer.Render(tr("[↑↓ 이동, Enter 선택]", "[↑↓ to move, Enter to select]"))
	for i, o := range p.options {
		if i == p.choice {
			out += "\n" + promptAnswer.Bold(true).Render("> "+o)
		} else {
			out += "\n  " + o
		}
	}
	return out + "\n"
}

// runPrompt shows p and returns the chosen option. A hidden value is dropped.
func runPrompt(question string, options ...string) (int, error) {
	p := prompt{question: question, options: options}
	if len(options) == 0 {
		p.secret = textinput.New()
		p.secret.Prompt, p.secret.EchoMode = "", textinput.EchoPassword
		p.secret.Focus()
	}
	end, err := tea.NewProgram(p).Run()
	if err != nil {
		return 0, err
	}
	if end.(prompt).cancelled {
		return 0, errCancelled
	}
	return end.(prompt).choice, nil
}
