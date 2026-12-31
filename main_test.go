package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/muesli/termenv"
)

func TestCommandCatalog(t *testing.T) {
	sections, err := parseCommands(commandsSrc)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, s := range sections {
		for _, n := range s.nouns {
			if seen[n.name] || len(n.verbs) == 0 || len(n.examples) == 0 || !strings.Contains(n.label, " / ") {
				t.Errorf("%s: duplicate, empty or untranslated", n.name)
			}
			seen[n.name] = true
			for _, v := range n.verbs {
				if seen[n.name+" "+v.name] || !strings.Contains(v.label, " / ") {
					t.Errorf("%s %s: duplicate or untranslated", n.name, v.name)
				}
				seen[n.name+" "+v.name] = true
			}
			for _, e := range n.examples {
				if _, v := find(sections, strings.Fields(e)[1:]...); v == nil {
					t.Errorf("example uses an unknown command: %s", e)
				}
			}
		}
	}
	n, v := find(sections, "skill", "publish")
	if v == nil || v.args != "[<directory>]" || len(v.flags) != 2 {
		t.Errorf("skill publish parsed as %+v", v)
	}
	if h := helpText(sections, n, v); !strings.Contains(h, "nais skill publish [<directory>] [flags]") || !strings.Contains(h, "--dry-run") {
		t.Error("verb help is incomplete:\n" + h)
	}
}

func cli(t *testing.T, args ...string) (string, *cliError) {
	t.Helper()
	sections, err := parseCommands(commandsSrc)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	g, err := parseGlobals(args)
	if err == nil {
		err = runCLI(sections, g, false, &out, func() string { return "" })
	}
	var ce *cliError
	if err != nil && !errors.As(err, &ce) {
		t.Fatalf("%v: untyped error %v", args, err)
	}
	return out.String(), ce
}

func TestCLIResults(t *testing.T) {
	testModel(t)
	for args, code := range map[string]string{
		"--help": "", "help": "", "help skill": "", "help agents": "", "skill": "", "skill list --help": "", "tree": "", "--version": "",
		"skill list --scope mine": "", "skill list --scope=all --json": "", "agent view 7 --log": "", "dataset upload a b c": "",
		"config set language en": "", "logos": "", "skill preview nais/report": "", "chat delete 3 --yes": "",
		"nope": "unknown_command", "skill nope": "unknown_command", "--nope": "unknown_flag", "skill list --nope": "unknown_flag",
		"skill list --scope us": "invalid_value", "skill list --scope": "invalid_value", "--lang fr": "invalid_value",
		"agent view": "missing_argument", "config set language": "missing_argument", "agent view 1 2": "too_many_arguments",
		"chat delete 3":        "confirmation_required",
		"agent list --limit 5": "", "agent list --limit abc": "invalid_value", "agent list --limit 0": "invalid_value",
		"key create k --expires 2027-01-31": "", "key create k --expires soon": "invalid_value", "agent list --limit=": "invalid_value",
		"auth login --web --with-token": "invalid_value", "skill preview report": "invalid_value", "skill preview a/b/c": "invalid_value",
		"skill list --json=false": "invalid_value", "skill --nope": "unknown_flag", "help agents extra": "too_many_arguments",
		"tree extra": "too_many_arguments", "logos --bogus": "unknown_flag", "tree --help": "",
		"dataset upload -- -x.csv --json": "", "dataset upload --": "missing_argument",
	} {
		got := ""
		if _, err := cli(t, strings.Fields(args)...); err != nil {
			got = err.Code
		}
		if got != code {
			t.Errorf("nais %s: got %q, want %q", args, got, code)
		}
	}
}

func TestCLIForAgents(t *testing.T) {
	testModel(t)
	for _, args := range [][]string{{"tree", "--json"}, {"--json", "skill", "--help"}, {"skill", "list", "--json"}, {"--version", "--json"}, {"help", "agents", "--json"}, {"logos", "--json"}} {
		out, err := cli(t, args...)
		var v map[string]any
		if err != nil || json.Unmarshal([]byte(out), &v) != nil || v["ok"] != true || v["demo"] != true {
			t.Errorf("%v is not a JSON result: %s", args, out)
		}
	}
	if out, _ := cli(t, "agent", "create", "a b", "--type=code", "--json"); !strings.Contains(out, `"executed":false`) || !strings.Contains(out, `"args":["a b"]`) || !strings.Contains(out, `"type":"code"`) {
		t.Errorf("call was not echoed: %s", out)
	}
	if out, _ := cli(t, "dataset", "upload", "--json", "--", "-x.csv", "--lang"); !strings.Contains(out, `"args":["-x.csv","--lang"]`) {
		t.Errorf("arguments after -- were changed: %s", out)
	}
	for _, args := range [][]string{{"--lang", "fr", "--json"}, {"--lang", "--json"}, {"--json", "--lang", "fr"}} {
		if g, err := parseGlobals(args); err == nil || !g.json {
			t.Errorf("%v: the error would not be JSON", args)
		}
	}
	for _, args := range [][]string{{"auth", "login", "--with-token", "SECRET"}, {"auth", "login", "--with-token=SECRET"}, {"auth", "login", "--token=SECRET"}} {
		if _, err := cli(t, args...); err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("%v: the token came back: %v", args[:2], err)
		}
	}
	for _, args := range [][]string{{"dataset", "upload", "a", ""}, {"dataset", "upload", "a\xff.csv"}} {
		if _, err := cli(t, args...); err == nil || err.Code != "invalid_value" {
			t.Errorf("%q was accepted", args)
		}
	}
	if _, err := cli(t, "agent", "view", "1", "a\nb"); err == nil || strings.Contains(err.Message, "\n") {
		t.Error("a control character reached the output")
	}
	if _, err := cli(t, "agent", "view", " "); err == nil || err.Code != "missing_argument" {
		t.Error("a blank ID was accepted")
	}
	for word, want := range map[string]string{"lst": "list", "add": "install"} {
		if _, err := cli(t, "skill", word); err == nil || !slices.Contains(err.Suggestions, want) {
			t.Errorf("skill %s did not suggest %s: %+v", word, want, err)
		}
	}
	if _, err := cli(t, "agent", "get", "7"); err == nil || !slices.Contains(err.Suggestions, "view") {
		t.Error("agent get did not suggest view")
	}
}

// TestSkillCommands keeps the commands in skills/ in step with the CLI.
func TestSkillCommands(t *testing.T) {
	testModel(t)
	files, _ := filepath.Glob("skills/*/*.md")
	more, _ := filepath.Glob("skills/*/references/*.md")
	command := regexp.MustCompile("(?m)^ *(nais [^\\n|<]*)|`(nais [^`<]*)")
	word := regexp.MustCompile(`"[^"]*"|\S+`)
	n := 0
	for _, f := range append(files, more...) {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range command.FindAllStringSubmatch(string(raw), -1) {
			var args []string
			for _, w := range word.FindAllString(m[1]+m[2], -1)[1:] {
				args = append(args, strings.Trim(w, `"`))
			}
			if len(args) == 0 {
				continue
			}
			n++
			if _, err := cli(t, args...); err != nil {
				t.Errorf("%s: nais %s: %v", f, strings.Join(args, " "), err)
			}
		}
	}
	if n < 20 {
		t.Errorf("only %d commands found in skills/", n)
	}
}

func TestHelpScreen(t *testing.T) {
	m, _ := testModel(t)
	if m = press(m, "?"); !strings.Contains(m.View(), "nais research <command>") {
		t.Error("? did not show help for the selection")
	}
	if m = press(m, "esc", "h"); !strings.Contains(m.View(), "nais <command> <subcommand>") {
		t.Error("h did not show the full help")
	}
}

func testModel(t *testing.T) (tea.Model, []logo) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir()) // Windows
	english = false
	t.Cleanup(func() { setTheme(themes[0]); english = false })
	sections, err := parseCommands(commandsSrc)
	if err != nil {
		t.Fatal(err)
	}
	return newModel(logos, sections), logos
}

func press(m tea.Model, keys ...string) tea.Model {
	types := map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "up": tea.KeyUp,
		"down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "tab": tea.KeyTab}
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if typ, ok := types[k]; ok {
			msg = tea.KeyMsg{Type: typ}
		}
		m, _ = m.Update(msg)
	}
	return m
}

// pick moves the cursor down to the menu row with the given path.
func pick(t *testing.T, m tea.Model, path string) tea.Model {
	t.Helper()
	for range len(m.(model).rows) {
		if got := m.(model); got.rows[got.cursor].path == path {
			return m
		}
		m = press(m, "down")
	}
	t.Fatalf("no menu row %q", path)
	return nil
}

func TestScreensFit(t *testing.T) {
	for _, size := range [][2]int{{20, 6}, {40, 12}, {64, 18}, {80, 24}, {100, 40}, {160, 50}} {
		m, logos := testModel(t)
		m, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		check := func(what string) {
			t.Helper()
			if w, h := lipgloss.Width(m.View()), lipgloss.Height(m.View()); w > size[0] || h > size[1] {
				t.Errorf("%v %s is %dx%d", size, what, w, h)
			}
		}
		for i := range 2 * len(logos) {
			if i == len(logos) {
				m = press(m, "e")
			}
			m = press(m, "o")
			check("home " + logos[m.(model).current].ID)
		}
		m = press(pick(t, m, "auth"), "enter", "down", "enter")
		check("login")
		m = press(m, "enter")
		check("login code")
		m = press(m, "enter")
		check("login waiting")
		m = press(m, "esc", "down", "enter", "enter")
		check("login token")
		m = press(m, "esc")
		m = press(m, "esc", "?")
		check("help")
		m = press(m, "esc", "h")
		check("full help")
		m = press(m, "esc", "g")
		for range logos {
			check("gallery")
			m = press(m, "right")
		}
	}
}

func TestLoginOpensPage(t *testing.T) {
	oldOpen, oldIn, oldCopy, oldAsk := openBrowser, stdin, copyText, ask
	t.Cleanup(func() { openBrowser, stdin, copyText, ask = oldOpen, oldIn, oldCopy, oldAsk })
	sleep = func(time.Duration) {}
	t.Cleanup(func() { sleep = time.Sleep })
	copied, asked, choice := "", 0, 0
	copyText = func(s string) error { copied = s; return nil }
	ask = func(string, ...string) (int, error) { asked++; return choice, nil }
	var opened []string
	openBrowser = func(url string) error { opened = append(opened, url); return errors.New("no browser") }
	sections, err := parseCommands(commandsSrc)
	if err != nil {
		t.Fatal(err)
	}
	run := func(tty bool, in string, args ...string) (string, error) {
		var out strings.Builder
		stdin = strings.NewReader(in)
		g, err := parseGlobals(args)
		if err != nil {
			t.Fatal(err)
		}
		err = runCLI(sections, g, tty, &out, nil)
		return out.String(), err
	}
	for _, args := range [][]string{{"auth", "login", "--json"}, {"auth", "login", "--with-token"}} {
		if _, err := run(true, "\n", args...); err != nil || len(opened) > 0 {
			t.Errorf("%v opened a browser: %v", args, err)
		}
	}
	if _, err := run(false, "\n", "auth", "login"); err != nil || len(opened) > 0 {
		t.Error("a browser opened without a terminal")
	}
	if _, err := run(true, "", "auth", "login"); err == nil || len(opened) > 0 {
		t.Error("closed input was not treated as cancelling")
	}
	out, err := run(true, "\n", "auth", "login")
	if err != nil || !slices.Equal(opened, []string{loginURL}) || !strings.Contains(out, openFailed()) || !strings.Contains(out, demoCode) || !strings.Contains(out, codeHint()) {
		t.Errorf("login opened %v: %v\n%s", opened, err, out)
	}
	if copied != demoCode || asked == 0 {
		t.Errorf("copied %q after %d questions", copied, asked)
	}
	opened, asked, choice = nil, 0, 1
	if _, err := run(true, "", "auth", "login"); err != nil || len(opened) > 0 || asked != 2 {
		t.Errorf("token login: %v, opened %v, %d questions", err, opened, asked)
	}
	asked = 0
	if _, err := run(true, "\n", "auth", "login", "--web"); err != nil || len(opened) != 1 || asked != 0 {
		t.Errorf("--web: %v, opened %v, %d questions", err, opened, asked)
	}
	if _, ok := openLoginPage(1)().(browserFailed); !ok {
		t.Error("the TUI does not report a browser that fails to open")
	}
}

func TestPrompt(t *testing.T) {
	english = false
	var m tea.Model = prompt{question: "Q", options: []string{"a", "b"}}
	if m = press(m, "ㅏ", "enter"); m.(prompt).choice != 1 || !m.(prompt).done || !strings.Contains(m.View(), "b") {
		t.Error("the second option was not chosen")
	}
	if m = press(prompt{question: "Q", options: []string{"a"}}, "esc"); !m.(prompt).cancelled {
		t.Error("esc did not cancel")
	}
	field := newLogin().token
	field.Focus()
	m = press(prompt{question: "Q", secret: field}, "enter")
	if m.(prompt).done {
		t.Error("an empty token was accepted")
	}
	if m = press(m, "secret"); strings.Contains(m.View(), "secret") {
		t.Error("the token is visible")
	}
}

func TestLauncherFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	for _, name := range []string{"open", "xdg-open"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 7\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	if systemBrowser("about:blank") == nil {
		t.Error("a failing launcher was reported as success")
	}
}

func TestFailedWrite(t *testing.T) {
	f, err := os.Open(os.DevNull) // read-only, so writes fail
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := &checkedWriter{w: f}
	if w.Write([]byte("x")); w.err == nil {
		t.Error("the failed write was not recorded")
	}
}

func TestMenuShowsArguments(t *testing.T) {
	m, _ := testModel(t)
	m = press(m, "enter", "down", "down", "down", "enter")
	if !strings.Contains(m.View(), "nais research view <id>") {
		t.Error("the command is shown without its arguments:\n" + m.View())
	}
	if m = press(m, "?", "esc"); m.(model).screen != command {
		t.Error("help did not return to the screen it was opened from")
	}
}

func TestLogin(t *testing.T) {
	m, _ := testModel(t)
	m = press(pick(t, m, "auth"), "enter", "down", "enter", "enter")
	if !strings.Contains(m.View(), demoCode) {
		t.Fatal("no one-time code")
	}
	m = press(m, "enter")
	stale := loginTick(m.(model).login.attempt)
	m = press(m, "esc", "enter", "enter") // cancel and start again
	if m, _ = m.Update(stale); m.(model).login.frame != 0 {
		t.Error("a cancelled attempt moved the new one")
	}
	m, _ = m.Update(browserFailed(stale))
	m, _ = m.Update(codeCopied(stale))
	if l := m.(model).login; l.warning != noWarning || l.copied {
		t.Error("a cancelled attempt changed the new one")
	}
	for range approvalFrames {
		m, _ = m.Update(loginTick(m.(model).login.attempt))
	}
	if got := m.(model); got.method != "web" || got.screen != home {
		t.Error("browser login did not finish")
	}
	if m = press(m, "down", "enter"); m.(model).method != "" {
		t.Error("logout did not work")
	}

	m = press(m, "up", "enter", "down", "enter", "enter")
	if m.(model).screen != login {
		t.Error("an empty token was accepted")
	}
	m = press(m, "q", "secret")
	if v := m.View(); strings.Contains(v, "secret") {
		t.Error("the token is visible")
	}
	m = press(m, "enter")
	if got := m.(model); got.method != "token" || got.screen != home || got.login.token.Value() != "" {
		t.Error("token login did not finish cleanly")
	}
}

func TestGalleryAppliesLogo(t *testing.T) {
	m, logos := testModel(t)
	m = press(m, "g", "3", "enter")
	if m.(model).current != 2 || savedLogo(logos) != 2 || m.(model).screen != home {
		t.Error("gallery choice was not applied and saved")
	}
}

func TestLogos(t *testing.T) {
	defer func() { english = false }()
	for i, l := range logos {
		if l.ID != strconv.Itoa(i+1) {
			t.Errorf("logo %d has ID %s", i+1, l.ID)
		}
		for _, english = range []bool{true, false} {
			if v := l.render(); !strings.Contains(v, officialName()) || lipgloss.Width(v) > 76 {
				t.Errorf("%s: official name missing or too wide (%d)", l.ID, lipgloss.Width(v))
			}
		}
		for _, ln := range l.letters {
			if got, want := lipgloss.Width(ln), lipgloss.Width(l.letters[0]); got != want {
				t.Errorf("%s: uneven letters, %d and %d", l.ID, got, want)
			}
		}
	}
}

func hexContrast(t *testing.T, x, y string) float64 {
	a, errA := colorful.Hex(x)
	b, errB := colorful.Hex(y)
	if errA != nil || errB != nil {
		t.Fatal(x, y)
	}
	return contrast(a, b)
}

func TestShortcutsAndContrast(t *testing.T) {
	m, logos := testModel(t)
	want := (m.(model).current + 1) % len(logos)
	m = press(m, "ㅐ")
	if m.(model).current != want || savedLogo(logos) != want {
		t.Error("o did not switch and save the logo")
	}
	for i := 1; i <= len(themes); i++ {
		m = press(m, "t")
		if want := i % len(themes); m.(model).theme != want || savedTheme() != want {
			t.Error("t did not switch and save the theme")
		}
		for _, c := range []string{active.text, active.muted, active.leaf, active.accent, active.letter, active.ai} {
			if got := hexContrast(t, c, active.bg); got < 4.5 {
				t.Errorf("%s: text %s has contrast %.1f", active.id, c, got)
			}
		}
		for _, c := range []string{active.border, active.lineA, active.lineB, active.line} {
			if got := hexContrast(t, c, active.bg); got < 3 {
				t.Errorf("%s: line %s has contrast %.1f", active.id, c, got)
			}
		}
	}
}

func TestLanguage(t *testing.T) {
	m, _ := testModel(t)
	if !strings.Contains(m.View(), "연구 관리") {
		t.Error("Korean is not the default")
	}
	hangul := regexp.MustCompile(`\p{Hangul}`)
	m = pick(t, m, "auth")
	for _, keys := range [][]string{{"e"}, {"g"}, {"esc", "enter", "down", "enter"}, {"esc", "down", "down", "enter"}, {"?"}} {
		m = press(m, keys...)
		if v := m.View(); hangul.MatchString(v) {
			t.Errorf("Korean text left on the English screen %d:\n%s", m.(model).screen, v)
		}
	}
	if loadPref("lang") != "en" {
		t.Error("language was not saved")
	}
}

func TestPaintColorsPlainText(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old); setTheme(themes[0]) })
	for _, th := range themes {
		setTheme(th)
		want := termenv.TrueColor.Color(th.text).Sequence(false)
		got := paint("a"+accentStyle.Render("b")+"c", 5, 1)
		if strings.Count(got, want) < 2 {
			t.Errorf("%s: plain text has no theme color: %q", th.id, got)
		}
	}
}

func TestShortcutKeys(t *testing.T) {
	for in, want := range map[string]string{
		"q": "q", "Q": "q", "ㅂ": "q", "ㅃ": "q", "e": "e", "ㄷ": "e", "ㄸ": "e", "t": "t", "ㅅ": "t", "ㅆ": "t",
		"o": "o", "ㅐ": "o", "g": "g", "ㅎ": "g", "h": "h", "ㅗ": "h", "?": "?", "3": "3",
		"j": "left", "ㅓ": "left", "k": "down", "ㅏ": "down", "l": "up", "ㅣ": "up", ";": "right",
		"사": "t down", "새": "t o", "핫": "g down t", "ㅘ": "h down",
	} {
		got := strings.Join(shortcutKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(in)}), " ")
		if got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
	m, _ := testModel(t)
	for _, k := range []string{"q", "Q", "ㅂ", "ㅃ"} {
		if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}); cmd == nil {
			t.Errorf("%s did not quit", k)
		}
	}
}

func TestDefaultLogo(t *testing.T) {
	m, logos := testModel(t)
	if got := logos[m.(model).current].ID; got != defaultLogo {
		t.Errorf("default logo is %s", got)
	}
	if got := themes[m.(model).theme].id; got != "pastel" {
		t.Errorf("default theme is %s", got)
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if !strings.Contains(m.View(), "███╗") {
		t.Error("default logo does not fit an 80x24 window")
	}
}

// TestDumpScreens writes the README screens as ANSI text when NAIS_DUMP names a
// directory.
func TestDumpScreens(t *testing.T) {
	dir := os.Getenv("NAIS_DUMP")
	if dir == "" {
		t.Skip()
	}
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for name, keys := range map[string][]string{
		"home":  {"enter", "down"},
		"help":  {"?"},
		"login": {"enter", "down", "enter", "enter", "enter"},
		"logos": {"g"},
		"light": {"t", "t", "enter", "down"},
	} {
		m, _ := testModel(t)
		setTheme(themes[0])
		size := tea.WindowSizeMsg{Width: 90, Height: 32}
		if name == "login" {
			size = tea.WindowSizeMsg{Width: 90, Height: 18}
		}
		if name == "logos" {
			size = tea.WindowSizeMsg{Width: 150, Height: 36}
		}
		m, _ = m.Update(size)
		if name == "help" {
			m = pick(t, m, "skill")
		}
		if name == "login" {
			m = pick(t, m, "auth")
		}
		m = press(m, keys...)
		m, _ = m.Update(codeCopied(m.(model).login.attempt))
		for range 3 {
			m, _ = m.Update(loginTick(m.(model).login.attempt))
		}
		if err := os.WriteFile(filepath.Join(dir, name+".ansi"), []byte(m.View()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
