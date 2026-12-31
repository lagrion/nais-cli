package main

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// logo is either a boxed wordmark drawn in theme colors (letters, a gradient
// line, the official name) or a piece of art with colors of its own.
type logo struct {
	ID, Name, Concept string
	letters           []string
	aiFrom, aiTo      int // columns of the letters A and I
	line              string
	art               *art
}

type segment struct {
	Text  string `json:"t"`
	Color string `json:"c"`
	Bold  bool   `json:"b"`
}

type art struct {
	ID, Name, Concept string
	Lines             [][]segment
	NameRow           int       // row holding the official name
	NameEN            []segment // its English replacement
}

//go:embed logo-art/*.json
var artFS embed.FS

func init() {
	for _, id := range []string{"2", "3", "4"} {
		raw, err := artFS.ReadFile("logo-art/" + id + ".json")
		if err != nil {
			panic(err)
		}
		a := new(art)
		if err := json.Unmarshal(raw, a); err != nil {
			panic(err)
		}
		logos = append(logos, logo{ID: a.ID, Name: a.Name, Concept: a.Concept, art: a})
	}
}

func (a *art) render() string {
	rows := make([]string, len(a.Lines))
	for i, line := range a.Lines {
		if english && i == a.NameRow {
			line = a.NameEN
		}
		for _, s := range line {
			rows[i] += fg(adapt(s.Color)).Bold(s.Bold).Render(s.Text)
		}
	}
	return strings.Join(rows, "\n")
}

var logos = []logo{
	{ID: "1", Name: "블록 / Block", Concept: "입체 블록 글자 아래로 연구가 가속되는 곡선이 올라갑니다. / Shadowed block letters over a curve of accelerating research.",
		letters: []string{
			"███╗     ██╗   ███████╗   ██╗  █████████╗",
			"██╔██╗   ██║  ██╔════██╗  ██║  ██╔══════╝",
			"██║╚██╗  ██║  █████████║  ██║  █████████╗",
			"██║ ╚██╗ ██║  ██╔════██║  ██║  ╚══════██║",
			"██║  ╚█████║  ██║    ██║  ██║  █████████║",
			"╚═╝   ╚════╝  ╚═╝    ╚═╝  ╚═╝  ╚════════╝",
		}, aiFrom: 14, aiTo: 28,
		line: "▁▁▁▁▁▁▂▂▂▂▂▃▃▃▃▃▄▄▄▄▄▅▅▅▅▅▆▆▆▆▆▇▇▇▇▇█████"},
}

func (l logo) render() string {
	if l.art != nil {
		return l.art.render()
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(active.border)).
		Padding(1, 3).Render(l.wordmark() + "\n\n" + brightStyle.Render(officialName()) + "\n" +
		mutedStyle.Render("NAIS CLI · ") + accentStyle.Render("AI Research"))
}

// renderSmall is a shorter version for low windows.
func (l logo) renderSmall() string {
	if l.art != nil { // drop the blank rows
		rows := slices.DeleteFunc(strings.Split(l.art.render(), "\n"), func(r string) bool {
			return strings.TrimSpace(ansi.Strip(r)) == ""
		})
		return strings.Join(rows, "\n")
	}
	return l.wordmark() + "\n" + brightStyle.Render(officialName())
}

func (l logo) wordmark() string {
	letter, ai := fg(active.letter).Bold(true), fg(active.ai).Bold(true)
	rows := make([]string, len(l.letters))
	for i, ln := range l.letters {
		r := []rune(ln)
		rows[i] = letter.Render(string(r[:l.aiFrom])) + ai.Render(string(r[l.aiFrom:l.aiTo+1])) + letter.Render(string(r[l.aiTo+1:]))
	}
	return strings.Join(rows, "\n") + "\n" + gradient(l.line)
}

func prefPath(name string) (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "nais-cli", name), err
}

func loadPref(name string) string {
	p, err := prefPath(name)
	if err != nil {
		return ""
	}
	raw, _ := os.ReadFile(p) // a missing preference means the default
	return strings.TrimSpace(string(raw))
}

func savePref(name, value string) error {
	p, err := prefPath(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(value+"\n"), 0o644)
}

const defaultLogo = "2"

// savedLogo returns the index of the remembered logo, or of the default.
func savedLogo(logos []logo) int {
	id := loadPref("logo")
	fallback := 0
	for i, l := range logos {
		if l.ID == id {
			return i
		}
		if l.ID == defaultLogo {
			fallback = i
		}
	}
	return fallback
}

// renderGallery lays every logo out in cols columns. It also returns the
// first and one-past-last line of the selected logo, for scrolling.
func renderGallery(logos []logo, selected, current, cols int) (string, int, int) {
	var rows []string
	top, bottom, y := 0, 0, 0
	cardW := galleryCardWidth(logos)
	for i := 0; i < len(logos); i += cols {
		end := min(i+cols, len(logos))
		var cards []string
		for k := i; k < end; k++ {
			label := logos[k].ID + " " + localized(logos[k].Name)
			title := mutedStyle.Render("  " + label)
			if k == selected {
				title = accentStyle.Render("▶ " + label)
			}
			if k == current {
				title += mutedStyle.Render("  " + tr("사용 중", "in use"))
			}
			cards = append(cards, lipgloss.NewStyle().Width(cardW).Render(title+"\n"+logos[k].render()))
		}
		row := lipgloss.JoinHorizontal(lipgloss.Top, cards...)
		if selected >= i && selected < end {
			top, bottom = y, y+lipgloss.Height(row)
		}
		y += lipgloss.Height(row) + 1
		rows = append(rows, row)
	}
	return strings.Join(rows, "\n\n"), top, bottom
}

func galleryCardWidth(logos []logo) int {
	w := 0
	for _, l := range logos {
		w = max(w, lipgloss.Width(l.render())+1)
	}
	return w
}

func galleryCols(logos []logo, width int) int {
	return min(len(logos), max(1, width/galleryCardWidth(logos)))
}
