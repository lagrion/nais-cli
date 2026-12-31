package main

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type loginStep int

const (
	chooseMethod loginStep = iota
	showCode
	waitApproval
	enterToken
)

// demoCode stands in for the one-time code a server would issue.
const demoCode = "DEMO-7K4M"

const (
	loginFrame     = 150 * time.Millisecond
	approvalFrames = 20 // how long the demo waits before it counts as approved
)

// loginState is a mock of signing in through a browser or with a token. It
// opens the login page but never learns the outcome: approval comes from a timer.
// The token is dropped on leaving.
type loginState struct {
	step    loginStep
	choice  int // highlighted method
	frame   int // animation progress while waiting
	attempt int // tells messages of a cancelled attempt apart
	token   textinput.Model
	warning loginWarning
	copied  bool // the code is on the clipboard
}

type loginTick int // the attempt it belongs to

type browserFailed int

type codeCopied int

type loginWarning int

const (
	noWarning loginWarning = iota
	noBrowser
	noToken
)

func (w loginWarning) String() string {
	switch w {
	case noBrowser:
		return openFailed()
	case noToken:
		return tr("토큰을 입력해 주십시오.", "Enter a token.")
	}
	return ""
}

func copyCode(attempt int) tea.Cmd {
	return func() tea.Msg {
		if copyText(demoCode) != nil {
			return nil
		}
		return codeCopied(attempt)
	}
}

func openLoginPage(attempt int) tea.Cmd {
	return func() tea.Msg {
		if openBrowser(loginURL) != nil {
			return browserFailed(attempt)
		}
		return nil
	}
}

// inBrowserLogin reports whether attempt is the browser login on screen.
func (m model) inBrowserLogin(attempt int) bool {
	return m.screen == login && attempt == m.login.attempt && (m.login.step == showCode || m.login.step == waitApproval)
}

func newLogin() loginState {
	t := textinput.New()
	t.Prompt, t.Width, t.EchoMode = "", 42, textinput.EchoPassword
	return loginState{token: t}
}

func (m *model) openLogin() {
	m.screen = login
	m.login.step, m.login.choice, m.login.warning = chooseMethod, 0, noWarning
}

func (m *model) finishLogin(method string) {
	m.login.token.Reset()
	m.login.token.Blur()
	m.screen, m.method = home, method
	m.notice = tr("로그인되었습니다. (데모: 실제 로그인은 아닙니다)", "Logged in. (demo: not a real login)")
}

func (m model) nextFrame() tea.Cmd {
	attempt := m.login.attempt
	return tea.Tick(loginFrame, func(time.Time) tea.Msg { return loginTick(attempt) })
}

func (m model) updateLoginTick(t loginTick) (tea.Model, tea.Cmd) {
	if m.screen != login || m.login.step != waitApproval || int(t) != m.login.attempt {
		return m, nil
	}
	m.login.frame++
	if m.login.frame >= approvalFrames {
		m.finishLogin("web")
		return m, nil
	}
	return m, m.nextFrame()
}

// updateLogin handles shortcuts on every step but enterToken.
func (m model) updateLogin(key string) (tea.Model, tea.Cmd) {
	l := &m.login
	if key == "esc" || key == "left" {
		if l.step == chooseMethod {
			m.screen = home
		}
		l.step = chooseMethod
		l.attempt++
		return m, nil
	}
	switch l.step {
	case chooseMethod:
		switch key {
		case "up", "down", "tab":
			l.choice = 1 - l.choice
		case "enter", "right":
			if l.choice == 0 {
				l.step, l.warning, l.copied = showCode, noWarning, false
				l.attempt++
				return m, copyCode(l.attempt)
			}
			l.step, l.warning = enterToken, noWarning
			return m, l.token.Focus()
		}
	case showCode:
		if key == "enter" {
			l.step, l.frame = waitApproval, 0
			return m, tea.Batch(openLoginPage(l.attempt), m.nextFrame())
		}
	}
	return m, nil
}

func (m model) updateToken(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.tooSmall() && msg.String() != "esc" { // the warning is not visible
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.login.token.Reset()
		m.login.token.Blur()
		m.login.step = chooseMethod
	case "enter":
		if strings.TrimSpace(m.login.token.Value()) == "" {
			m.login.warning = noToken
			return m, nil
		}
		m.finishLogin("token")
	default:
		m.login.warning = noWarning
		m.login.token, cmd = m.login.token.Update(msg)
	}
	return m, cmd
}

func codeHint() string {
	return tr("브라우저에서 로그인한 뒤 이 코드를 입력해 주십시오.", "After logging in to the browser, enter this code there.")
}

func waitingText() string {
	return tr("브라우저에서 승인하기를 기다리는 중…", "Waiting for approval in the browser…")
}

func methodName(method string) string {
	switch method {
	case "web":
		return tr("브라우저", "browser")
	case "token":
		return tr("토큰", "token")
	}
	return tr("없음", "none")
}

func (m model) loginView() string {
	l := m.login
	title, note := tr("로그인", "Log in"), ""
	var body, hints string
	back := []string{"Esc", tr("뒤로", "back"), "q", tr("종료", "quit")}
	switch l.step {
	case chooseMethod:
		for i, o := range [][2]string{
			{tr("브라우저로 로그인", "Log in with a web browser"), tr("일회용 코드로 이 터미널을 승인합니다.", "Approve this terminal with a one-time code.")},
			{tr("토큰 붙여넣기", "Paste an authentication token"), tr("브라우저를 쓸 수 없는 서버와 자동화에 씁니다.", "For servers and automation without a browser.")},
		} {
			mark, style := "  ", leafStyle
			if i == l.choice {
				mark, style = accentStyle.Render("▸ "), brightStyle
			}
			body += "  " + mark + style.Render(o[0]) + "\n    " + mutedStyle.Render(o[1]) + "\n\n"
		}
		note = tr("비밀번호는 터미널에 입력하지 않습니다.", "You never type your password in the terminal.")
		hints = m.keyHints(append([]string{"↑↓", tr("이동", "move"), "Enter", tr("선택", "select")}, back...)...)
	case showCode, waitApproval:
		label := tr("일회용 코드", "One-time code")
		if l.copied {
			label += tr(" · 클립보드에 복사했습니다", " · copied to clipboard")
		}
		body = "  " + mutedStyle.Render(label) + "\n" +
			lipgloss.NewStyle().MarginLeft(2).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(active.accent)).
				Padding(0, 3).Render(brightStyle.Render(demoCode)) + "\n  " + brightStyle.Render(codeHint()) + "\n  " + leafStyle.Render(loginURL) + "\n\n"
		if l.step == waitApproval {
			body += "  " + accentStyle.Render(string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[l.frame%10])) + " " + brightStyle.Render(waitingText()) + "\n"
		}
		body += "  " + accentStyle.Render(l.warning.String()) + "\n"
		note = tr("데모: 예시 코드라 실제로 입력할 필요는 없습니다. 페이지만 열고 잠시 뒤 승인된 것으로 처리합니다.", "Demo: this is a sample code, so there is nowhere to enter it. The page opens and the demo counts as approved shortly after.")
		if l.step == showCode {
			hints = m.keyHints(append([]string{"Enter", tr("브라우저 열기", "open browser")}, back...)...)
		} else {
			hints = m.keyHints(back...)
		}
	case enterToken:
		title = tr("토큰으로 로그인", "Log in with a token")
		f := l.token
		f.TextStyle, f.Cursor.TextStyle = brightStyle, mutedStyle
		body = "  " + mutedStyle.Render(tr("토큰", "Token")) + "\n" +
			lipgloss.NewStyle().MarginLeft(2).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(active.accent)).
				Padding(0, 1).Width(48).Render(f.View()) + "\n  " + accentStyle.Render(l.warning.String()) + "\n\n"
		note = tr("데모: 입력한 값은 저장하거나 전송하지 않습니다. 실제 토큰은 넣지 마십시오.", "Demo: nothing is stored or sent. Do not enter a real token.")
		hints = m.keyHints("Enter", tr("로그인", "log in"), "Esc", tr("뒤로", "back"), "Ctrl+C", tr("종료", "quit"))
	}
	return m.header("auth login") + "\n\n  " + brightStyle.Render(title) + "\n\n" + body + mutedStyle.Width(max(1, m.width)).Padding(0, 2).Render(note) + "\n\n" + hints
}
