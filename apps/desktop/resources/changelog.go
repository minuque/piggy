package resources

import (
	_ "embed"
	"strings"
)

//go:embed CHANGELOG.md
var changelogZH string

//go:embed CHANGELOG.en.md
var changelogEN string

func Changelog(locale string) string {
	if strings.HasPrefix(locale, "zh") {
		return changelogZH
	}
	return changelogEN
}
