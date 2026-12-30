//spellchecker:words lang
package lang

//spellchecker:words strings unicode
import (
	"strings"
	"unicode"
)

var germanStopWords = map[string]struct{}{
	"mit": {}, "und": {}, "oder": {}, "aus": {}, "von": {}, "vom": {},
	"auf": {}, "bei": {}, "dazu": {}, "ohne": {}, "nach": {}, "für": {},
	"zum": {}, "zur": {}, "im": {}, "der": {}, "die": {}, "das": {},
	"ein": {}, "eine": {}, "einem": {}, "einen": {}, "einer": {},
	"hausgemacht": {}, "hausgemachte": {}, "hausgemachter": {}, "hausgemachtes": {},
	"gemischt": {}, "gemischte": {}, "gemischter": {}, "gemischtes": {},
	"geröstet": {}, "geröstete": {}, "gerösteten": {}, "gerösteter": {},
	"gebacken": {}, "gebackene": {}, "gebackener": {}, "gebackenes": {},
	"gebraten": {}, "gebratene": {}, "gebratener": {}, "gebratenes": {},
	"dunkle": {}, "dunkler": {}, "dunkles": {},
}

var englishStopWords = map[string]struct{}{
	"with": {}, "and": {}, "or": {}, "from": {}, "of": {}, "on": {},
	"the": {}, "a": {}, "an": {}, "without": {}, "served": {},
	"homemade": {}, "mixed": {}, "style": {}, "sauce": {}, "cream": {},
	"baked": {}, "fried": {}, "roasted": {}, "boiled": {}, "grilled": {},
	"mashed": {}, "salad": {}, "soup": {}, "rice": {}, "potatoes": {}, "potato": {},
}

const germanLetters = "äöüÄÖÜßẞ"

// EnglishTextMightBeGerman reports whether an English text field appears to be
// missing or untranslated relative to its German counterpart.
func EnglishTextMightBeGerman(de, en string) bool {
	de = strings.TrimSpace(de)
	en = strings.TrimSpace(en)
	if de == "" {
		return false
	}
	if en == "" || de == en {
		return true
	}

	var germanHits, englishHits int
	for _, word := range strings.FieldsFunc(strings.ToLower(en), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if _, ok := germanStopWords[word]; ok {
			germanHits++
		}
		if _, ok := englishStopWords[word]; ok {
			englishHits++
		}
	}

	if germanHits > englishHits {
		return true
	}
	if strings.ContainsAny(en, germanLetters) && (englishHits == 0 || germanHits == englishHits) {
		return true
	}
	return false
}
