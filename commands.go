package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const version = "0.1.0"

//go:embed commands.txt
var commandsSrc string

type verb struct {
	name, label, args string
	flags             []string
}

type noun struct {
	name, label string
	verbs       []verb
	examples    []string
}

type section struct {
	title string
	nouns []noun
}

// parseCommands reads the catalog described at the top of commands.txt.
func parseCommands(src string) ([]section, error) {
	var out []section
	for i, ln := range strings.Split(src, "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || t[0] == '#' {
			continue
		}
		bad := fmt.Errorf("commands.txt:%d: malformed line", i+1)
		if t[0] == '[' {
			out = append(out, section{title: strings.Trim(t, "[]")})
			continue
		}
		if len(out) == 0 {
			return nil, bad
		}
		s := &out[len(out)-1]
		nested := strings.HasPrefix(ln, " ")
		if nested && len(s.nouns) == 0 {
			return nil, bad
		}
		if ex, ok := strings.CutPrefix(t, "$ "); ok && nested {
			n := &s.nouns[len(s.nouns)-1]
			n.examples = append(n.examples, ex)
			continue
		}
		// " | " separates fields; a bare | separates the values of a flag.
		f := strings.Split(strings.ReplaceAll(t, "| |", "|  |"), " | ")
		for k := range f {
			f[k] = strings.TrimSpace(f[k])
		}
		if !nested {
			if len(f) != 2 {
				return nil, bad
			}
			s.nouns = append(s.nouns, noun{name: f[0], label: f[1]})
			continue
		}
		if len(f) < 2 || len(f) > 4 {
			return nil, bad
		}
		v := verb{name: f[0], label: f[1]}
		if len(f) > 2 {
			v.args = f[2]
		}
		if len(f) > 3 {
			v.flags = strings.Split(f[3], ", ")
		}
		n := &s.nouns[len(s.nouns)-1]
		n.verbs = append(n.verbs, v)
	}
	return out, nil
}

// find resolves "skill" or "skill list"; v is nil when only a noun is given.
func find(sections []section, path ...string) (n *noun, v *verb) {
	if len(path) == 0 {
		return nil, nil
	}
	for si := range sections {
		for ni := range sections[si].nouns {
			if n = &sections[si].nouns[ni]; n.name != path[0] {
				continue
			}
			if len(path) > 1 {
				for vi := range n.verbs {
					if n.verbs[vi].name == path[1] {
						return n, &n.verbs[vi]
					}
				}
			}
			return n, nil
		}
	}
	return nil, nil
}

func pad(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

func helpBlock(title string, lines ...string) string {
	return "\n" + brightStyle.Render(title) + "\n  " + strings.Join(lines, "\n  ") + "\n"
}

func helpItem(name, label string) string {
	return leafStyle.Render(pad(name+":", 14)) + localized(label)
}

// examplesFor returns the examples of a noun, or only those of one verb.
func examplesFor(n *noun, v *verb) []string {
	out := []string{}
	for _, e := range n.examples {
		if v == nil || strings.HasPrefix(e+" ", "nais "+n.name+" "+v.name+" ") {
			out = append(out, localized(e))
		}
	}
	return out
}

// helpText renders help for the root, a noun, or a verb.
func helpText(sections []section, n *noun, v *verb) string {
	usage, flags := tr("사용법", "USAGE"), tr("옵션", "FLAGS")
	helpFlag := pad("--help", 12) + tr("명령 도움말 보기", "Show help for command") + "\n  " +
		pad("--json", 12) + tr("결과를 JSON으로 출력", "Print the result as JSON")
	switch {
	case v != nil:
		line := strings.TrimSpace("nais "+n.name+" "+v.name+" "+v.args) + " [flags]"
		out := localized(v.label) + "\n" + helpBlock(usage, line)
		out += helpBlock(flags, append(append([]string{}, v.flags...), helpFlag)...)
		if ex := examplesFor(n, v); len(ex) > 0 {
			out += helpBlock(tr("예시", "EXAMPLES"), "$ "+strings.Join(ex, "\n  $ "))
		}
		return out
	case n != nil:
		var items []string
		for _, v := range n.verbs {
			items = append(items, helpItem(v.name, v.label))
		}
		return localized(n.label) + "\n" + helpBlock(usage, "nais "+n.name+" <command> [flags]") +
			helpBlock(tr("사용할 수 있는 명령", "AVAILABLE COMMANDS"), items...) +
			helpBlock(flags, helpFlag) + helpBlock(tr("예시", "EXAMPLES"), "$ "+strings.Join(examplesFor(n, nil), "\n  $ ")) +
			helpBlock(tr("더 알아보기", "LEARN MORE"), tr("`nais "+n.name+" <command> --help`로 명령별 도움말을 볼 수 있습니다.",
				"Use `nais "+n.name+" <command> --help` for more information about a command."))
	}
	out := tr("터미널에서 과학AI통합플랫폼을 관리합니다. (데모: 실제로 실행하지 않습니다)", "Manage the Science AI Platform from the command line. (demo: nothing is executed)") + "\n" +
		helpBlock(usage, "nais <command> <subcommand> [flags]", pad("nais", 38)+tr("TUI 시작", "start the TUI"))
	for _, s := range sections {
		var items []string
		for _, n := range s.nouns {
			items = append(items, helpItem(n.name, n.label))
		}
		out += helpBlock(localized(s.title), items...)
	}
	return out + helpBlock(tr("둘러보기", "EXPLORE"),
		helpItem("tree", "전체 명령을 트리로 보기 / Print every command as a tree"),
		helpItem("logos", "로고 전체 보기 / Print every logo"),
		helpItem("help", "도움말 보기 / Show help")) +
		helpBlock(tr("도움말 주제", "HELP TOPICS"), helpItem("agents", "AI 에이전트에서 쓰는 방법 / Using nais from an AI agent")) +
		helpBlock(flags, helpFlag, pad("--version", 12)+tr("버전 보기", "Show version"),
			pad("--lang", 12)+tr("언어 선택 (ko|en)", "Choose the language (ko|en)")) +
		helpBlock(tr("예시", "EXAMPLES"), "$ nais auth login", "$ nais skill list --scope mine", "$ nais agent watch 7", "$ nais tree --json") +
		helpBlock(tr("더 알아보기", "LEARN MORE"), tr("`nais <command> --help`로 명령별 도움말을 볼 수 있습니다.", "Use `nais <command> --help` for more information about a command."))
}

func treeText(sections []section) string {
	var b strings.Builder
	b.WriteString(brightStyle.Render("nais") + "\n")
	nouns, verbs := 0, 0
	for si, s := range sections {
		b.WriteString(mutedStyle.Render("│") + "\n" + mutedStyle.Render("│  "+localized(s.title)) + "\n")
		for ni, n := range s.nouns {
			twig := "├─ "
			if si == len(sections)-1 && ni == len(s.nouns)-1 {
				twig = "└─ "
			}
			var names []string
			for _, v := range n.verbs {
				names = append(names, v.name)
			}
			b.WriteString(mutedStyle.Render(twig) + leafStyle.Bold(true).Render(pad(n.name, 12)) + strings.Join(names, " ") + "\n")
			nouns++
			verbs += len(n.verbs)
		}
	}
	b.WriteString(mutedStyle.Render(fmt.Sprintf("\n"+tr("명령 %d · 하위 명령 %d", "%d commands · %d subcommands"), nouns, verbs)))
	return b.String()
}

// menuRow is one visible line of the TUI menu.
type menuRow struct {
	path     string // "skill" or "skill list"; empty for a section heading
	label    string
	depth    int
	children int // 0 for a verb
}

func (r menuRow) name() string { return r.path[strings.LastIndex(r.path, " ")+1:] }

func buildMenu(sections []section, expanded map[string]bool) []menuRow {
	var rows []menuRow
	for _, s := range sections {
		rows = append(rows, menuRow{label: localized(s.title)})
		for _, n := range s.nouns {
			rows = append(rows, menuRow{n.name, localized(n.label), 0, len(n.verbs)})
			if expanded[n.name] {
				for _, v := range n.verbs {
					rows = append(rows, menuRow{n.name + " " + v.name, localized(v.label), 1, 0})
				}
			}
		}
	}
	return rows
}
