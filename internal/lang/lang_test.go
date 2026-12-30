//spellchecker:words lang
package lang_test

//spellchecker:words testing feedeveryone internal lang
import (
	"testing"

	"go.tkw01536.de/feedeveryone/internal/lang"
)

func TestEnglishTextMightBeGerman(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		de   string
		en   string
		want bool
	}{
		{name: "both empty", de: "", en: "", want: false},
		{name: "both whitespace", de: "   ", en: "\t\n", want: false},
		{name: "de empty en set", de: "", en: "Potato soup", want: false},
		{name: "en empty de set", de: "Kartoffelsuppe", en: "", want: true},
		{name: "en whitespace de set", de: "Kartoffelsuppe", en: "   ", want: true},
		{name: "identical text", de: "Kartoffelsuppe", en: "Kartoffelsuppe", want: true},
		{name: "identical ignoring whitespace", de: " Kartoffelsuppe ", en: "Kartoffelsuppe\n", want: true},
		{name: "different text", de: "Kartoffelsuppe", en: "Potato soup", want: false},
		{name: "german stop words", de: "Pasta mit Tomatensoße", en: "Pasta mit Tomatensosse", want: true},
		{name: "german umlaut without english words", de: "Käsespätzle", en: "Käse-Spätzle", want: true},
		{name: "german sharp s without english words", de: "Soße", en: "Bratensoße", want: true},
		{name: "english text keeping german loanword", de: "Schweinebraten mit Spätzle", en: "Roasted pork with Spätzle", want: false},
		{name: "english text with shared word in", de: "Suppe in Schale", en: "Soup in bowl", want: false},
		{name: "mixed english and german stopwords favoring german", de: "Gemischter Salat mit Essig und Öl", en: "Mixed salad mit Essig und Öl", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := lang.EnglishTextMightBeGerman(tt.de, tt.en); got != tt.want {
				t.Errorf("EnglishTextMightBeGerman(%q, %q) = %v, want %v", tt.de, tt.en, got, tt.want)
			}
		})
	}
}
