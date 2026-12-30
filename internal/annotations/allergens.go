//spellchecker:words annotations
package annotations

//spellchecker:words html template feedeveryone internal fmap sort
import (
	"html/template"

	"go.tkw01536.de/feedeveryone/internal/fmap"
	"go.tkw01536.de/feedeveryone/internal/sort"
)

// Allergen represents a declarable food allergen using the short codes from
// Studierendenwerk Erlangen-Nürnberg.
//
// The underlying list of mandatory allergens follows Annex II of Regulation (EU) No 1169/2011 (Food Information to Consumers):
// https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:32011R1169
type Allergen string

func Allergens() []Allergen {
	return sort.SortedKeysOf(allergenOrder, func(a, b Allergen) int { return a.Cmp(b) })
}

func (a Allergen) Cmp(other Allergen) int {
	return allergenOrder[a] - allergenOrder[other]
}

func (a Allergen) Known() bool {
	return allergenOrder.Has(a)
}

func (a Allergen) Normalize() (Allergen, bool) {
	key, _, ok := allergenOrder.Get(a)
	return key, ok
}

func (a Allergen) ENString() string {
	return allergensEN[a]
}
func (a Allergen) ENHTML() template.HTML {
	return template.HTML("<a class='annot' href='#all-" + template.HTMLEscapeString(string(a)) + "' title='" + template.HTMLEscapeString(a.ENString()) + "'>" + template.HTMLEscapeString(string(a)) + "</a>") //nolint:gosec // all interpolated values are HTML-escaped
}

func (a Allergen) DEString() string {
	return allergensDE[a]
}
func (a Allergen) DEHTML() template.HTML {
	return template.HTML("<a class='annot' href='#all-" + template.HTMLEscapeString(string(a)) + "' title='" + template.HTMLEscapeString(a.DEString()) + "'>" + template.HTMLEscapeString(string(a)) + "</a>") //nolint:gosec // all interpolated values are HTML-escaped
}

const (
	Wheat         Allergen = "Wz"
	Rye           Allergen = "Ro"
	Barley        Allergen = "Ge"
	Oats          Allergen = "Hf"
	Crustaceans   Allergen = "Kr"
	Eggs          Allergen = "Ei"
	Fish          Allergen = "Fi"
	Peanuts       Allergen = "Er"
	Soybeans      Allergen = "So"
	Milk          Allergen = "Mi"
	Almonds       Allergen = "Man"
	HazelNuts     Allergen = "Hs"
	WalNuts       Allergen = "Wa"
	CashewNuts    Allergen = "Ka"
	PecanNuts     Allergen = "Pe"
	BrazilNuts    Allergen = "Pa"
	Pistachios    Allergen = "Pi"
	MacadamiaNuts Allergen = "Mac"
	Celeriac      Allergen = "Sel"
	Mustard       Allergen = "Sen"
	Sesame        Allergen = "Ses"
	Sulphur       Allergen = "Su"
	Lupines       Allergen = "Lu"
	Mollusca      Allergen = "We"
)

var allergenOrder = fmap.Order(
	Wheat, Rye, Barley, Oats, Crustaceans, Eggs, Fish, Peanuts, Soybeans, Milk,
	Almonds, HazelNuts, WalNuts, CashewNuts, PecanNuts, BrazilNuts, Pistachios, MacadamiaNuts, Celeriac, Mustard,
	Sesame, Sulphur, Lupines, Mollusca,
)

var allergensEN = map[Allergen]string{
	Wheat:         "cereals containing gluten wheat (spelt, kamut)",
	Rye:           "cereals containing gluten rye",
	Barley:        "cereals containing gluten barley",
	Oats:          "cereals containing gluten oats",
	Crustaceans:   "contains crustaceans",
	Eggs:          "eggs",
	Fish:          "fish",
	Peanuts:       "peanuts",
	Soybeans:      "soybeans",
	Milk:          "milk/lactose",
	Almonds:       "almonds",
	HazelNuts:     "hazelnuts",
	WalNuts:       "walnuts",
	CashewNuts:    "cashew nuts",
	PecanNuts:     "pecan nuts",
	BrazilNuts:    "brazil nuts",
	Pistachios:    "pistachios",
	MacadamiaNuts: "macadamia nuts",
	Celeriac:      "celeriac",
	Mustard:       "mustard",
	Sesame:        "sesame",
	Sulphur:       "sulphur dioxide and sulphites",
	Lupines:       "lupines",
	Mollusca:      "mollusca",
}

var allergensDE = map[Allergen]string{
	Wheat:         "glutenhaltiges Getreide Weizen (Dinkel, Kamut)",
	Rye:           "glutenhaltiges Getreide Roggen",
	Barley:        "glutenhaltiges Getreide Gerste",
	Oats:          "glutenhaltiges Getreide Hafer",
	Crustaceans:   "Krebstiere",
	Eggs:          "Eier",
	Fish:          "Fisch",
	Peanuts:       "Erdnüsse",
	Soybeans:      "Sojabohnen",
	Milk:          "Milch/Laktose",
	Almonds:       "Schalenfrüchte Mandeln",
	HazelNuts:     "Schalenfrüchte Haselnüsse",
	WalNuts:       "Schalenfrüchte Walnüsse",
	CashewNuts:    "Schalenfrüchte Kaschu(Cashew)nüsse",
	PecanNuts:     "Schalenfrüchte Pekannüsse",
	BrazilNuts:    "Schalenfrüchte Paranüsse",
	Pistachios:    "Schalenfrüchte Pistazien",
	MacadamiaNuts: "Schalenfrüchte Macadamianüsse",
	Celeriac:      "Sellerie",
	Mustard:       "Senf",
	Sesame:        "Sesam",
	Sulphur:       "Schwefeldioxid und Sulfite",
	Lupines:       "Lupinen",
	Mollusca:      "Weichtiere",
}
