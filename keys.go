package main

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// hangulKeys maps jamo to the Latin key in the same place on a Korean
// two-set keyboard, so shortcuts work without switching the input language.
var hangulKeys = map[rune]string{
	'ㅂ': "q", 'ㅃ': "q", 'ㄷ': "e", 'ㄸ': "e", 'ㅅ': "t", 'ㅆ': "t", 'ㅐ': "o", 'ㅒ': "o",
	'ㅎ': "g", 'ㅗ': "h", 'ㅓ': "j", 'ㅏ': "k", 'ㅣ': "l",
	// Final consonants and vowels the input method merges from two key presses.
	'ㄳ': "rt", 'ㄵ': "sw", 'ㄶ': "sg", 'ㄺ': "fr", 'ㄻ': "fa", 'ㄼ': "fq", 'ㄽ': "ft", 'ㄾ': "fx", 'ㄿ': "fv", 'ㅀ': "fg", 'ㅄ': "qt",
	'ㅘ': "hk", 'ㅙ': "ho", 'ㅚ': "hl", 'ㅝ': "nj", 'ㅟ': "nl", 'ㅢ': "ml",
}

// movement gives jkl; the arrow keys' meaning.
var movement = map[string]string{"j": "left", "k": "down", "l": "up", ";": "right"}

const (
	initials = "ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ"
	vowels   = "ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ"
	finals   = "ㄱㄲㄳㄴㄵㄶㄷㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅄㅅㅆㅇㅈㅊㅋㅌㅍㅎ"
)

// shortcutKeys turns one key message into shortcut names. A composed syllable
// such as 사 stands for the separate keys t and k.
func shortcutKeys(msg tea.KeyMsg) []string {
	if msg.Type != tea.KeyRunes || msg.Alt {
		return []string{msg.String()}
	}
	if msg.Paste {
		return nil
	}
	var out []string
	add := func(r rune) {
		keys, ok := hangulKeys[r]
		if !ok {
			keys = strings.ToLower(string(r))
		}
		for _, k := range strings.Split(keys, "") {
			if m, ok := movement[k]; ok {
				k = m
			}
			out = append(out, k)
		}
	}
	for _, r := range msg.Runes {
		if r < '가' || r > '힣' {
			add(r)
			continue
		}
		i := int(r - '가')
		add([]rune(initials)[i/588])
		add([]rune(vowels)[i%588/28])
		if f := i % 28; f > 0 {
			add([]rune(finals)[f-1])
		}
	}
	return out
}
