package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/muesli/termenv"
)

// theme assigns a color to each role. Blue carries the brand, the accent is
// reserved for the selection and key hints.
type theme struct {
	id, name           string
	bg, selected       string // screen, selected row
	text, muted, leaf  string
	letter, ai         string // logo: N and S, then A and I
	border, accent     string
	lineA, lineB, line string // logo gradient: start, middle, end
}

// themes lists the choices in the order t cycles through; the first is the default.
var themes = []theme{
	{id: "pastel", name: "파스텔 다크 / Pastel dark", bg: "#0A0E17", selected: "#1C2740",
		text: "#DCE4F5", muted: "#8A93A6", leaf: "#84B7CA", letter: "#A0B2D8", ai: "#75BDA0",
		border: "#5F6D94", accent: "#75BDA0", lineA: "#A0B2D8", lineB: "#84B7CA", line: "#75BDA0"},
	{id: "dark", name: "다크 / Dark", bg: "#0B1020", selected: "#18233F",
		text: "#EDF2FC", muted: "#8E9BB8", leaf: "#7DB4FF", letter: "#3F86FF", ai: "#EDF2FC",
		border: "#3F6FD1", accent: "#9BE33A", lineA: "#1668FF", lineB: "#00A6E8", line: "#9BE33A"},
	{id: "light", name: "라이트 / Light", bg: "#FAFBFD", selected: "#E3ECFF",
		text: "#10204A", muted: "#5A6681", leaf: "#0A55C8", letter: "#0D318F", ai: "#045CFE",
		border: "#4F78D0", accent: "#045CFE", lineA: "#045CFE", lineB: "#008CC7", line: "#4B9400"},
	{id: "ink", name: "먹 / Ink", bg: "#131416", selected: "#26282B",
		text: "#F3F2EE", muted: "#96958F", leaf: "#CFCDC6", letter: "#C9C7C0", ai: "#A6E84A",
		border: "#73726D", accent: "#A6E84A", lineA: "#73726D", lineB: "#A3A29B", line: "#A6E84A"},
	{id: "pastel-light", name: "파스텔 라이트 / Pastel light", bg: "#F4F6F9", selected: "#DFE8F2",
		text: "#14213F", muted: "#5B6579", leaf: "#2A6F86", letter: "#3F5C99", ai: "#23775A",
		border: "#5F7FB5", accent: "#23775A", lineA: "#5470AC", lineB: "#2F7F99", line: "#2B8767"},
	{id: "navy", name: "네이비 / Navy", bg: "#0B2263", selected: "#17378A",
		text: "#EDF2FC", muted: "#A9B6D6", leaf: "#7CCBF2", letter: "#4DB8EE", ai: "#EDF2FC",
		border: "#2F9FE0", accent: "#84DA15", lineA: "#2F9FE0", lineB: "#4DB8EE", line: "#84DA15"},
}

var (
	active                                          theme
	brightStyle, mutedStyle, accentStyle, leafStyle lipgloss.Style
)

func init() { setTheme(themes[0]) }

func setTheme(t theme) {
	active = t
	brightStyle = fg(t.text).Bold(true)
	mutedStyle = fg(t.muted)
	accentStyle = fg(t.accent).Bold(true)
	leafStyle = fg(t.leaf)
}

func fg(hex string) lipgloss.Style { return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)) }

// adapt fits an art logo color, chosen for a dark screen, to the active
// background: it flips lightness on light themes, then adds contrast.
func adapt(hex string) string {
	c, err := colorful.Hex(hex)
	bg, bgErr := colorful.Hex(active.bg)
	if err != nil || bgErr != nil {
		return hex
	}
	h, s, l := c.Hsl()
	step := 0.02
	if _, _, bgL := bg.Hsl(); bgL > 0.5 {
		s, l, step = min(1, s*1.3), 1.05-l, -0.02
	}
	for c = colorful.Hsl(h, s, l); contrast(c, bg) < 3 && l > 0 && l < 1; {
		l = min(1, max(0, l+step))
		c = colorful.Hsl(h, s, l)
	}
	return c.Clamped().Hex()
}

func contrast(a, b colorful.Color) float64 {
	lum := func(c colorful.Color) float64 {
		r, g, b := c.LinearRgb()
		return 0.2126*r + 0.7152*g + 0.0722*b
	}
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// gradient colors s from lineA through lineB to line.
func gradient(s string) string {
	a, _ := colorful.Hex(active.lineA)
	b, _ := colorful.Hex(active.lineB)
	c, _ := colorful.Hex(active.line)
	runes := []rune(s)
	var out strings.Builder
	for i, r := range runes {
		u := 2 * float64(i) / float64(max(1, len(runes)-1))
		col := a.BlendLab(b, min(u, 1))
		if u > 1 {
			col = b.BlendLab(c, u-1)
		}
		out.WriteString(fg(col.Clamped().Hex()).Render(string(r)))
	}
	return out.String()
}

// paint fills the screen with the theme background and gives unstyled text the
// theme text color, so it stays readable on every theme.
func paint(s string, width, height int) string {
	profile := lipgloss.ColorProfile()
	if profile == termenv.Ascii {
		return s
	}
	const reset = "\x1b[0m"
	base := "\x1b[" + profile.Color(active.bg).Sequence(true) + ";" + profile.Color(active.text).Sequence(false) + "m"
	lines := strings.Split(s, "\n")
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, ln := range lines {
		lines[i] = base + strings.ReplaceAll(pad(ln, width), reset, reset+base) + reset
	}
	return strings.Join(lines, "\n")
}

func savedTheme() int {
	id := loadPref("theme")
	for i, t := range themes {
		if t.id == id {
			return i
		}
	}
	return 0
}
