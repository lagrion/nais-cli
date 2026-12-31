package main

import "strings"

// english selects the interface language; Korean is the default.
var english bool

func tr(ko, en string) string {
	if english {
		return en
	}
	return ko
}

// localized picks one side of a "한국어 / English" label.
func localized(label string) string {
	ko, en, ok := strings.Cut(label, " / ")
	if !ok {
		return label
	}
	return tr(ko, en)
}

func setLang(id string) bool {
	if id != "ko" && id != "en" {
		return false
	}
	english = id == "en"
	return true
}

func officialName() string {
	return tr("국가과학AI연구센터(NAIS)", "National AI Institute for Science(NAIS)")
}

func demoNotice() string {
	return tr("데모 화면입니다. 실제로 실행하지 않습니다.", "This is a demo. Nothing is actually executed.")
}
