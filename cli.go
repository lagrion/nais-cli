package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed AGENTS.md
var agentsGuide string

// cliError is an error an agent can act on without parsing prose.
type cliError struct {
	Code        string   `json:"code"`
	Message     string   `json:"message"`
	Suggestions []string `json:"suggestions,omitempty"`
	Help        string   `json:"help"`
}

func (e *cliError) Error() string {
	s := e.Message
	if len(e.Suggestions) > 0 {
		s += "\n" + tr("혹시 이것입니까? ", "Did you mean: ") + strings.Join(e.Suggestions, ", ")
	}
	return s + "\n" + tr("도움말: ", "Help: ") + e.Help
}

// globals are the flags accepted anywhere on the command line.
type globals struct {
	json, help, version bool
	rest                []string
}

func parseGlobals(args []string) (globals, error) {
	var g globals
	// Settle the output format first, so every later error uses it.
	for _, a := range args {
		if a == "--" {
			break
		}
		g.json = g.json || a == "--json"
	}
	for _, a := range args {
		if !utf8.ValidString(a) {
			return g, &cliError{Code: "invalid_value", Message: tr("인수는 UTF-8이어야 합니다.", "Arguments must be UTF-8."), Help: "nais --help"}
		}
	}
	for i := 0; i < len(args); i++ {
		name, value, inline := strings.Cut(args[i], "=")
		if args[i] == "--" { // everything after it is an argument
			g.rest = append(g.rest, args[i:]...)
			break
		}
		if inline && slices.Contains([]string{"--json", "--help", "-h", "--version"}, name) {
			return g, &cliError{Code: "invalid_value", Message: fmt.Sprintf(tr("%s에는 값을 넣지 않습니다.", "%s does not take a value."), name), Help: "nais --help"}
		}
		switch name {
		case "--json":
		case "--help", "-h":
			g.help = true
		case "--version":
			g.version = true
		case "--lang":
			if !inline && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				value = args[i]
			}
			if !setLang(value) {
				return g, &cliError{Code: "invalid_value", Message: tr("--lang에는 ko 또는 en을 넣어 주십시오.", "--lang takes ko or en."),
					Suggestions: []string{"ko", "en"}, Help: "nais --help"}
			}
		default:
			g.rest = append(g.rest, args[i])
		}
	}
	return g, nil
}

type invocation struct {
	args  []string
	flags map[string]any
}

// parseVerb checks arguments and flags against the catalog.
func parseVerb(n *noun, v *verb, in []string) (invocation, error) {
	out := invocation{args: []string{}, flags: map[string]any{}}
	help := "nais " + n.name + " " + v.name + " --help"
	fail := func(code, message string, suggestions ...string) (invocation, error) {
		return out, &cliError{code, message, suggestions, help}
	}
	specs := map[string]string{}
	var names []string
	for _, f := range v.flags {
		name, kind, _ := strings.Cut(f, " ")
		specs[name] = kind
		names = append(names, name)
	}
	for i := 0; i < len(in); i++ {
		if in[i] == "--" {
			out.args = append(out.args, in[i+1:]...)
			break
		}
		if !strings.HasPrefix(in[i], "-") || in[i] == "-" {
			out.args = append(out.args, in[i])
			continue
		}
		name, value, inline := strings.Cut(in[i], "=")
		kind, ok := specs[name]
		if !ok {
			return fail("unknown_flag", unknownFlag(name), closest(name, names)...)
		}
		key := strings.TrimPrefix(name, "--")
		if kind == "" {
			if inline {
				return fail("invalid_value", fmt.Sprintf(tr("%s에는 값을 넣지 않습니다.", "%s does not take a value."), name))
			}
			out.flags[key] = true
			continue
		}
		if !inline {
			if i+1 >= len(in) || strings.HasPrefix(in[i+1], "--") {
				return fail("invalid_value", fmt.Sprintf(tr("%s에 값이 필요합니다: %s", "%s needs a value: %s"), name, kind))
			}
			i++
			value = in[i]
		}
		if choices := strings.Split(kind, "|"); len(choices) > 1 && !slices.Contains(choices, value) {
			return fail("invalid_value", fmt.Sprintf(tr("%s 값 %q을(를) 쓸 수 없습니다.", "%s does not accept %q."), name, value), choices...)
		}
		if want := badValue(kind, value); want != "" {
			return fail("invalid_value", fmt.Sprintf(tr("%s 값 %q이(가) 올바르지 않습니다. %s", "%s got %q. %s"), name, value, want))
		}
		out.flags[key] = value
	}
	required, limit := 0, 0
	for _, a := range strings.Fields(v.args) {
		if !strings.HasPrefix(a, "[") {
			required++
		}
		limit++
		if strings.HasSuffix(a, "...") {
			limit = len(out.args) + 1
		}
	}
	if strings.Contains(v.args, "/") { // <owner>/<skill> is one argument
		required, limit = 1, 1
	}
	if len(out.args) < required || slices.ContainsFunc(out.args[:required], func(a string) bool { return strings.TrimSpace(a) == "" }) {
		return fail("missing_argument", tr("인수가 필요합니다: ", "missing argument: ")+v.args)
	}
	if len(out.args) > limit {
		if n.name == "auth" { // it may be a password or token
			return fail("too_many_arguments", tr("이 명령은 인수를 받지 않습니다. 토큰은 표준 입력으로 넘겨 주십시오.", "This command takes no arguments. Pass a token on standard input."))
		}
		return fail("too_many_arguments", tooMany(out.args[limit:]))
	}
	if slices.ContainsFunc(out.args, func(a string) bool { return strings.TrimSpace(a) == "" }) {
		return fail("invalid_value", tr("빈 인수는 쓸 수 없습니다.", "An argument cannot be empty."))
	}
	if strings.Contains(v.args, "/") {
		if owner, name, ok := strings.Cut(out.args[0], "/"); !ok || owner == "" || name == "" || strings.Contains(name, "/") {
			return fail("invalid_value", fmt.Sprintf(tr("%q은(는) %s 형식이어야 합니다.", "%q must look like %s."), out.args[0], v.args))
		}
	}
	if out.flags["web"] != nil && out.flags["with-token"] != nil {
		return fail("invalid_value", tr("--web과 --with-token은 함께 쓸 수 없습니다.", "--web and --with-token cannot be used together."))
	}
	return out, nil
}

// unknownFlag and tooMany quote what was typed, so control characters cannot
// break up the output.
func unknownFlag(word string) string {
	name, _, _ := strings.Cut(word, "=") // the value may be a secret
	return fmt.Sprintf(tr("알 수 없는 옵션 %q", "unknown flag %q"), name)
}

func tooMany(args []string) string {
	return fmt.Sprintf(tr("인수가 너무 많습니다: %q", "too many arguments: %q"), args)
}

// checkedWriter remembers the first failed write, so a full disk or a closed
// pipe is not reported as success.
type checkedWriter struct {
	w   io.Writer
	err error
}

func (c *checkedWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	if c.err == nil {
		c.err = err
	}
	return n, err
}

// badValue says what a flag of this kind expects when value does not fit.
func badValue(kind, value string) string {
	switch kind {
	case "int":
		if n, err := strconv.Atoi(value); err != nil || n < 1 {
			return tr("1 이상의 정수를 넣어 주십시오.", "Use a whole number of 1 or more.")
		}
	case "date":
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			return tr("YYYY-MM-DD 형식으로 넣어 주십시오.", "Use YYYY-MM-DD.")
		}
	default:
		if strings.TrimSpace(value) == "" {
			return tr("빈 값은 쓸 수 없습니다.", "It cannot be empty.")
		}
	}
	return ""
}

// closest returns the candidates within a small edit distance of word.
func closest(word string, candidates []string) []string {
	var out []string
	for _, c := range candidates {
		if d := distance(word, c); d <= 2 && d < len(c) || len(word) > 2 && strings.HasPrefix(c, word) {
			out = append(out, c)
		}
	}
	return out
}

func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			prev, row[j] = row[j], min(row[j]+1, row[j-1]+1, prev+cost)
		}
	}
	return row[len(b)]
}

// synonyms point words agents tend to try at the verb nais uses.
var synonyms = map[string][]string{
	"get": {"view"}, "show": {"view"}, "read": {"view"}, "info": {"view"}, "ls": {"list"},
	"new": {"create"}, "add": {"create", "install"}, "start": {"create", "run"}, "stop": {"cancel"},
	"rm": {"delete"}, "remove": {"delete"}, "upload": {"publish"}, "validate": {"publish"}, "logs": {"view"}, "status": {"view"},
}

func unknownCommand(word, parent string, candidates []string) error {
	hits := closest(word, candidates)
	for _, s := range synonyms[word] {
		if slices.Contains(candidates, s) && !slices.Contains(hits, s) {
			hits = append(hits, s)
		}
	}
	return &cliError{"unknown_command", fmt.Sprintf(tr("알 수 없는 명령 %q", "unknown command %q"), word), hits, parent + " --help"}
}

type verbJSON struct {
	Command     string   `json:"command"`
	Description string   `json:"description"`
	Args        string   `json:"args"`
	Flags       []string `json:"flags"`
}

type nounJSON struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Commands    []verbJSON `json:"commands"`
	Examples    []string   `json:"examples"`
}

// catalog describes the whole CLI, one noun, or one verb.
func catalog(sections []section, only *noun, onlyVerb *verb) any {
	nouns := []nounJSON{}
	for _, s := range sections {
		for _, n := range s.nouns {
			if only != nil && n.name != only.name {
				continue
			}
			j := nounJSON{n.name, localized(n.label), nil, examplesFor(&n, onlyVerb)}
			for _, v := range n.verbs {
				if onlyVerb == nil || v.name == onlyVerb.name {
					j.Commands = append(j.Commands, verbJSON{"nais " + n.name + " " + v.name, localized(v.label), v.args, append([]string{}, v.flags...)})
				}
			}
			nouns = append(nouns, j)
		}
	}
	out := map[string]any{"ok": true, "demo": true, "version": version, "global_flags": []string{"--json", "--help", "--version", "--lang ko|en"}, "commands": nouns}
	if only == nil {
		out["other_commands"] = []string{"nais tree", "nais logos", "nais help", "nais help agents"}
	}
	return out
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// runCLI handles everything except starting the TUI.
func runCLI(sections []section, g globals, tty bool, w io.Writer, showLogos func() string) error {
	words := g.rest
	if len(words) > 0 && words[0] == "help" {
		g.help, words = true, words[1:]
		if len(words) > 0 && words[0] == "agents" {
			if len(words) > 1 {
				return &cliError{"too_many_arguments", tooMany(words[1:]), nil, "nais --help"}
			}
			if g.json {
				return writeJSON(w, map[string]any{"ok": true, "demo": true, "topic": "agents", "content": agentsGuide})
			}
			fmt.Fprint(w, agentsGuide)
			return nil
		}
	}
	show := func(n *noun, v *verb) error {
		if g.json {
			return writeJSON(w, catalog(sections, n, v))
		}
		_, err := fmt.Fprint(w, helpText(sections, n, v))
		return err
	}
	if g.version {
		if g.json {
			return writeJSON(w, map[string]any{"ok": true, "demo": true, "version": version})
		}
		fmt.Fprintln(w, "nais version "+version+" (demo)")
		return nil
	}
	if len(words) == 0 {
		return show(nil, nil)
	}
	if (words[0] == "tree" || words[0] == "logos") && len(words) > 1 {
		help := "nais --help"
		if strings.HasPrefix(words[1], "-") {
			return &cliError{"unknown_flag", unknownFlag(words[1]), nil, help}
		}
		return &cliError{"too_many_arguments", tooMany(words[1:]), nil, help}
	}
	switch words[0] {
	case "tree":
		if g.json || g.help {
			return show(nil, nil)
		}
		fmt.Fprintln(w, treeText(sections))
		return nil
	case "logos":
		if g.help {
			return show(nil, nil)
		}
		if g.json {
			list := []map[string]string{}
			for _, l := range logos {
				list = append(list, map[string]string{"id": l.ID, "name": localized(l.Name)})
			}
			return writeJSON(w, map[string]any{"ok": true, "demo": true, "logos": list})
		}
		fmt.Fprintln(w, showLogos())
		return nil
	}
	n, v := find(sections, words...)
	if n == nil {
		names := []string{"tree", "logos", "help"}
		for _, s := range sections {
			for _, n := range s.nouns {
				names = append(names, n.name)
			}
		}
		if strings.HasPrefix(words[0], "-") {
			return &cliError{"unknown_flag", unknownFlag(words[0]), nil, "nais --help"}
		}
		return unknownCommand(words[0], "nais", names)
	}
	if v == nil && len(words) > 1 && strings.HasPrefix(words[1], "-") {
		return &cliError{"unknown_flag", unknownFlag(words[1]), nil, "nais " + n.name + " --help"}
	}
	if v == nil && len(words) > 1 {
		var names []string
		for _, v := range n.verbs {
			names = append(names, v.name)
		}
		return unknownCommand(words[1], "nais "+n.name, names)
	}
	if v == nil || g.help {
		return show(n, v)
	}
	call, err := parseVerb(n, v, words[2:])
	if err != nil {
		return err
	}
	if slices.Contains(v.flags, "--yes") && call.flags["yes"] == nil && (g.json || !tty) {
		return &cliError{"confirmation_required", tr("삭제하려면 --yes가 필요합니다. 먼저 사용자에게 확인하십시오.", "Deleting needs --yes. Confirm with the user first."),
			nil, "nais " + n.name + " " + v.name + " --help"}
	}
	if g.json {
		return writeJSON(w, map[string]any{"ok": true, "demo": true, "executed": false,
			"command": n.name + " " + v.name, "args": call.args, "flags": call.flags})
	}
	if tty && n.name == "auth" && v.name == "login" && call.flags["with-token"] == nil {
		return loginCLI(w, call.flags["web"] != nil)
	}
	fmt.Fprintf(w, "nais %s %s · %s\n%s\n", n.name, v.name, localized(v.label), demoNotice())
	return nil
}

// reportError prints err for people, or as JSON for agents.
func reportError(w io.Writer, err error, asJSON bool) {
	if !asJSON {
		fmt.Fprintln(w, err)
		return
	}
	var ce *cliError
	if !errors.As(err, &ce) {
		ce = &cliError{Code: "internal", Message: err.Error(), Help: "nais --help"}
	}
	writeJSON(w, map[string]any{"ok": false, "error": ce})
}
