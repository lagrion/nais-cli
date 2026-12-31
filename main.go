// Command nais is a demo CLI and terminal UI. It never contacts a
// server itself; `auth login` only opens the login page in a browser.
package main

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

func main() {
	setLang(loadPref("lang"))
	g, err := parseGlobals(os.Args[1:])
	if err == nil {
		err = start(g, len(os.Args) == 1)
	}
	if err != nil {
		reportError(os.Stderr, err, g.json)
		os.Exit(1)
	}
}

func start(g globals, bare bool) error {
	sections, err := parseCommands(commandsSrc)
	if err != nil {
		return err
	}
	tty := term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
	if tty && (bare || len(g.rest) == 0 && !g.json && !g.help && !g.version) {
		setTheme(themes[savedTheme()])
		_, err := tea.NewProgram(newModel(logos, sections), tea.WithAltScreen()).Run()
		return err
	}
	if tty && !lipgloss.HasDarkBackground() { // the default colors are for dark screens
		for _, t := range themes {
			if t.id == "light" {
				setTheme(t)
			}
		}
	}
	out := &checkedWriter{w: os.Stdout}
	err = runCLI(sections, g, tty, out, func() string {
		w, _, err := term.GetSize(os.Stdout.Fd())
		if err != nil {
			w = 80
		}
		s, _, _ := renderGallery(logos, -1, savedLogo(logos), galleryCols(logos, w))
		return s
	})
	if err == nil {
		err = out.err
	}
	return err
}
