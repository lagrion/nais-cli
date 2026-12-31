package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type screen int

const (
	home screen = iota
	gallery
	command
	login
	help
)

type model struct {
	logos             []logo
	sections          []section
	current, selected int // logo in use, logo highlighted in the gallery
	theme             int
	screen            screen
	expanded          map[string]bool
	rows              []menuRow
	cursor            int
	view              viewport.Model
	fields            [2]textinput.Model // login: e-mail, password
	focus             int
	loggedIn          bool // in memory only; nothing is stored or sent
	width, height     int
	helpAll           bool // full help instead of the selected command
	notice            string
}

func newModel(logos []logo, sections []section) model {
	m := model{logos: logos, sections: sections, current: savedLogo(logos), theme: savedTheme(),
		expanded: map[string]bool{}, view: viewport.New(80, 20), width: 80, height: 24}
	m.rows = buildMenu(sections, m.expanded)
	m.cursor = 1 // row 0 is a heading
	for i := range m.fields {
		m.fields[i] = textinput.New()
		m.fields[i].Prompt = ""
		m.fields[i].Width = 32
	}
	m.fields[1].EchoMode = textinput.EchoPassword
	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m *model) setLogo(i int) {
	m.current, m.selected = i, i
	l := m.logos[i]
	m.notice = tr("로고: ", "Logo: ") + localized(l.Name) + savedNote(savePref("logo", l.ID))
}

func (m *model) nextTheme() {
	m.theme = (m.theme + 1) % len(themes)
	t := themes[m.theme]
	setTheme(t)
	m.notice = tr("테마: ", "Theme: ") + localized(t.name) + savedNote(savePref("theme", t.id))
}

func (m *model) switchLang() {
	english = !english
	m.rows = buildMenu(m.sections, m.expanded)
	m.notice = tr("언어: 한국어", "Language: English") + savedNote(savePref("lang", tr("ko", "en")))
}

func savedNote(err error) string {
	if err != nil {
		return tr(" (저장하지 못해 이번 실행에만 적용됩니다)", " (could not be saved; applies to this session only)")
	}
	return ""
}

// refreshGallery redraws the gallery and keeps the selected card visible.
func (m *model) refreshGallery() {
	m.view.Width, m.view.Height = m.width, max(1, m.height-5)
	s, top, bottom := renderGallery(m.logos, m.selected, m.current, galleryCols(m.logos, m.width))
	m.view.SetContent(s)
	if top < m.view.YOffset {
		m.view.SetYOffset(top)
	} else if bottom > m.view.YOffset+m.view.Height {
		m.view.SetYOffset(min(top, bottom-m.view.Height))
	}
}

// handleKey applies one shortcut on any screen but login.
func (m model) handleKey(key string) (tea.Model, tea.Cmd) {
	m.notice = ""
	switch key {
	case "q":
		return m, tea.Quit
	case "o":
		m.setLogo((m.current + 1) % len(m.logos))
	case "t":
		m.nextTheme()
	case "e":
		m.switchLang()
	case "?", "h":
		if m.screen == home || m.screen == command {
			m.screen, m.helpAll = help, key == "h"
			m.view.SetYOffset(0)
		} else {
			m.screen = home
		}
	default:
		switch m.screen {
		case help:
			switch key {
			case "up":
				m.view.ScrollUp(1)
			case "down":
				m.view.ScrollDown(1)
			case "esc", "left", "enter":
				m.screen = home
			}
		case home:
			return m.updateHome(key)
		case gallery:
			m.updateGallery(key)
		case command:
			if key == "esc" || key == "left" || key == "enter" {
				m.screen = home
			}
		}
	}
	return m, nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.screen == login {
			return m.updateLogin(msg)
		}
		for _, key := range shortcutKeys(msg) {
			next, cmd := m.handleKey(key)
			if m = next.(model); cmd != nil {
				return m, cmd
			}
		}
	default:
		if m.screen == login {
			var cmd tea.Cmd
			m.fields[m.focus], cmd = m.fields[m.focus].Update(msg)
			return m, cmd
		}
	}
	switch m.screen {
	case gallery:
		m.refreshGallery()
	case help:
		m.view.Width, m.view.Height = m.width, max(1, m.height-5)
		text := helpText(m.sections, nil, nil)
		if !m.helpAll {
			n, v := find(m.sections, strings.Fields(m.rows[m.cursor].path)...)
			text = helpText(m.sections, n, v)
		}
		m.view.SetContent(lipgloss.NewStyle().Padding(0, 2).Render(text))
	}
	return m, nil
}

// move steps the cursor, skipping section headings.
func (m *model) move(delta int) {
	for i := m.cursor + delta; i >= 0 && i < len(m.rows); i += delta {
		if m.rows[i].path != "" {
			m.cursor = i
			return
		}
	}
}

func (m *model) toggle(open bool) {
	m.expanded[m.rows[m.cursor].path] = open
	m.rows = buildMenu(m.sections, m.expanded)
}

func (m model) updateHome(key string) (tea.Model, tea.Cmd) {
	row := m.rows[m.cursor]
	switch key {
	case "up":
		m.move(-1)
	case "down":
		m.move(1)
	case "right":
		if row.children > 0 {
			m.toggle(true)
		}
	case "left", "esc":
		if row.children > 0 && m.expanded[row.path] {
			m.toggle(false)
		} else if row.depth > 0 { // jump to the parent
			for m.rows[m.cursor].depth >= row.depth {
				m.cursor--
			}
		}
	case "g":
		m.screen, m.selected = gallery, m.current
		m.view.SetYOffset(0)
		m.refreshGallery()
	case "enter":
		switch {
		case row.children > 0:
			m.toggle(!m.expanded[row.path])
		case row.path == "auth login":
			m.screen, m.focus = login, 0
			m.fields[0].Reset()
			m.fields[1].Reset()
			m.fields[1].Blur()
			return m, m.fields[0].Focus()
		case row.path == "auth logout":
			m.loggedIn = false
			m.notice = tr("로그아웃되었습니다. (데모)", "Logged out. (demo)")
		default:
			m.screen = command
		}
	}
	return m, nil
}

func (m model) updateLogin(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "esc":
		m.screen = home
	case "tab", "shift+tab", "up", "down":
		m.fields[m.focus].Blur()
		m.focus = 1 - m.focus
		cmd = m.fields[m.focus].Focus()
	case "enter":
		if m.focus == 0 {
			m.fields[0].Blur()
			m.focus = 1
			return m, m.fields[1].Focus()
		}
		m.screen, m.loggedIn = home, true
		m.notice = tr("로그인되었습니다. (데모)", "Logged in. (demo)")
	default:
		m.fields[m.focus], cmd = m.fields[m.focus].Update(msg)
		return m, cmd
	}
	if m.screen == home { // never keep what was typed
		m.fields[0].Reset()
		m.fields[1].Reset()
	}
	return m, cmd
}

func (m *model) updateGallery(key string) {
	cols, next := galleryCols(m.logos, m.width), m.selected
	switch key {
	case "left":
		next--
	case "right", "tab":
		next++
	case "up":
		next -= cols
	case "down":
		next += cols
	case "enter":
		m.setLogo(m.selected)
		m.screen = home
		return
	case "esc", "g":
		m.screen = home
		return
	default:
		if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
			next = int(key[0] - '1')
		}
	}
	if next >= 0 && next < len(m.logos) {
		m.selected = next
	}
	m.refreshGallery()
}

func (m model) View() string { return paint(m.content(), m.width, m.height) }

func keyHints(pairs ...string) string {
	var out []string
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, accentStyle.Render(pairs[i])+" "+mutedStyle.Render(pairs[i+1]))
	}
	return " " + strings.Join(out, mutedStyle.Render(" · "))
}

// header is the breadcrumb and status line with a rule beneath it.
func (m model) header(path string) string {
	parts := append([]string{"NAIS"}, strings.Fields(path)...)
	crumb := " " + mutedStyle.Render(strings.Join(parts[:len(parts)-1], " ▸ "))
	if len(parts) > 1 {
		crumb += mutedStyle.Render(" ▸ ")
	}
	crumb += brightStyle.Render(parts[len(parts)-1])
	state := tr("로그아웃", "logged out")
	if m.loggedIn {
		state = tr("로그인됨", "logged in")
	}
	chip := accentStyle.Render("demo") + mutedStyle.Render(" · "+state+" ")
	return pad(crumb, m.width-lipgloss.Width(chip)) + chip + "\n" +
		fg(active.border).Render(strings.Repeat("─", max(1, m.width)))
}

func (m model) homeContent() string {
	const minRows, chrome = 6, 7 // header 2, blanks 3, notice, key hints
	top := "\n" + lipgloss.NewStyle().PaddingLeft(1).Render(m.logos[m.current].render())
	fits := func() bool { return lipgloss.Height(top)+chrome+minRows <= m.height && lipgloss.Width(top) <= m.width }
	if !fits() { // fall back to a shorter version, then to a single line
		top = "\n" + lipgloss.NewStyle().PaddingLeft(1).Render(m.logos[m.current].renderSmall())
	}
	if !fits() {
		top = " " + accentStyle.Render("NAIS") + " " + brightStyle.Render(officialName())
	}
	room := max(1, m.height-lipgloss.Height(top)-chrome)
	first := max(0, min(m.cursor-room/2, len(m.rows)-room))
	var b strings.Builder
	for i := first; i < min(first+room, len(m.rows)); i++ {
		r := m.rows[i]
		if r.path == "" {
			b.WriteString(" " + mutedStyle.Render(r.label) + "\n")
			continue
		}
		mark := "  "
		if r.children > 0 {
			mark = "▸ "
			if m.expanded[r.path] {
				mark = "▾ "
			}
		}
		name := pad(strings.Repeat("  ", r.depth)+mark+r.name(), 20)
		label := r.label
		if r.children > 0 {
			label += fmt.Sprintf(" (%d)", r.children)
		}
		switch {
		case i == m.cursor:
			on := lipgloss.NewStyle().Background(lipgloss.Color(active.selected)).Bold(true)
			row := pad(name+label, m.width-3)
			b.WriteString(" " + on.Foreground(lipgloss.Color(active.accent)).Render("▎") + on.Foreground(lipgloss.Color(active.text)).Render(row))
		case r.children > 0:
			b.WriteString("  " + brightStyle.Render(name) + mutedStyle.Render(label))
		default:
			b.WriteString("  " + leafStyle.Render(name) + mutedStyle.Render(label))
		}
		b.WriteString("\n")
	}
	return top + "\n\n" + m.header(m.rows[m.cursor].path) + "\n\n" + b.String() + "\n " + mutedStyle.Render(m.notice) + "\n" +
		keyHints("↑↓←→ jkl;", tr("이동", "move"), "Enter", tr("선택", "select"), "?", tr("도움말", "help"), "o·g", tr("로고", "logo"), "t", tr("테마", "theme"), "e", "KO/EN", "q", tr("종료", "quit"))
}

func (m model) content() string {
	switch m.screen {
	case gallery:
		return m.header(tr("로고", "logo")) + "\n " + mutedStyle.Render(ansi.Truncate(localized(m.logos[m.selected].Concept), max(1, m.width-2), "…")) + "\n" + m.view.View() + "\n" +
			keyHints("↑↓←→ jkl; 1-4", tr("이동", "move"), "Enter", tr("적용", "apply"), "t", tr("테마", "theme"), "e", "KO/EN", "Esc", tr("뒤로", "back"))
	case help:
		path := m.rows[m.cursor].path
		if m.helpAll {
			path = ""
		}
		return m.header(strings.TrimSpace("help "+path)) + "\n\n" + m.view.View() + "\n\n" +
			keyHints("↑↓", tr("스크롤", "scroll"), "Esc", tr("뒤로", "back"), "q", tr("종료", "quit"))
	case command:
		r := m.rows[m.cursor]
		return m.header(r.path) + "\n\n  " + brightStyle.Render(r.label) + "\n\n  " + accentStyle.Render("$ nais "+r.path) +
			"\n\n  " + mutedStyle.Render(demoNotice()) + "\n\n" + keyHints("Esc", tr("뒤로", "back"), "?", tr("도움말", "help"), "t", tr("테마", "theme"), "e", "KO/EN", "q·Ctrl+C", tr("종료", "quit"))
	case login:
		s := m.header("auth login") + "\n\n  " + brightStyle.Render(tr("로그인", "Log in")) + "\n"
		for i, label := range []string{tr("이메일", "Email"), tr("비밀번호", "Password")} {
			border := active.border
			if i == m.focus {
				border = active.accent
			}
			f := m.fields[i]
			f.TextStyle, f.Cursor.TextStyle = brightStyle, mutedStyle
			s += "\n  " + mutedStyle.Render(label) + "\n" + lipgloss.NewStyle().MarginLeft(2).Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(border)).Padding(0, 1).Width(38).Render(f.View())
		}
		return s + "\n\n  " + mutedStyle.Render(tr("데모입니다. 입력한 값은 저장하거나 전송하지 않습니다.", "This is a demo. What you type is never stored or sent.")) + "\n  " +
			mutedStyle.Render(tr("실제 비밀번호를 입력하지 마십시오.", "Do not enter a real password.")) + "\n\n" + keyHints("Tab", tr("다음 칸", "next field"), "Enter", tr("로그인", "log in"), "Esc", tr("취소", "cancel"), "Ctrl+C", tr("종료", "quit"))
	}
	return m.homeContent()
}
