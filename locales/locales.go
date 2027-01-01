// Package locales says the piano's words in the language the device shows.
package locales

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// legacy names the languages some devices still report by an old or
// umbrella code: Norwegian as no (or Nynorsk, nn) where the catalog has
// Bokmål, and Java's iw and in for Hebrew and Indonesian. Since NSGo 0.4.0
// the catalog's matcher no longer treats them as the same language.
var legacy = map[string]string{"no": "nb", "nn": "nb", "iw": "he", "in": "id"}

// Canonical returns locale with an old language code at its start
// replaced by the one the catalog knows, as no-NO becomes nb-NO.
func Canonical(locale string) string {
	lang, rest, _ := strings.Cut(strings.ReplaceAll(locale, "_", "-"), "-")
	if to, ok := legacy[strings.ToLower(lang)]; ok {
		if rest == "" {
			return to
		}
		return to + "-" + rest
	}
	return locale
}

// This runs after catalog_gen.go's init, which makes Catalog the app's.
func init() {
	core.SetLanguageMatch(func(locale string) string { return Catalog.Match(Canonical(locale)) })
}
