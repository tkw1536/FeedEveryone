//spellchecker:words annotations
package annotations

//spellchecker:words html template feedeveryone internal fmap sort
import (
	"html/template"

	"go.tkw01536.de/feedeveryone/internal/fmap"
	"go.tkw01536.de/feedeveryone/internal/sort"
)

type Ingredient string

const (
	Vegetarian Ingredient = "V"

	Beef    Ingredient = "R"
	Poultry Ingredient = "G"
	Lamb    Ingredient = "L"
	FishI   Ingredient = "F"
	Pork    Ingredient = "S"
	Game    Ingredient = "W"

	Vegan      Ingredient = "veg"
	MensaVital Ingredient = "MV"
	Organic    Ingredient = "Bio"
	organicAlt Ingredient = "B" // alternate (newer) variant for Organic
	FishMSC    Ingredient = "MSC"

	Alcohol    Ingredient = "A"
	Glutenfree Ingredient = "Gf"
	CO2Neutral Ingredient = "CO2"
)

func (i *Ingredient) DoNormalize() {
	if *i == organicAlt {
		*i = Organic
	}
}

var ingredientOrder = fmap.Order(
	Vegetarian,
	Beef, Poultry, Lamb, FishI, Pork, Game,
	Vegan, MensaVital, Organic, FishMSC,
	Alcohol, Glutenfree, CO2Neutral,
)

var ingredientEN = map[Ingredient]string{
	Vegetarian: "vegetarian",

	Beef:    "beef",
	Poultry: "poultry",
	Lamb:    "lamb",
	FishI:   "fish",
	Pork:    "pork",
	Game:    "game",

	Vegan:      "vegan",
	MensaVital: "Cafeteria Vital",
	Organic:    "organic (certified by DE-ÖKO-006)",
	FishMSC:    "sustainable fish (certified by MSC - C - 51840)",

	Alcohol:    "with alcohol",
	Glutenfree: "gluten free",
	CO2Neutral: "CO2 Neutral",
}

var ingredientDE = map[Ingredient]string{
	Vegetarian: "Vegetarisch",

	Beef:    "Rind",
	Poultry: "Geflügel",
	Lamb:    "Lamm",
	FishI:   "Fisch",
	Pork:    "Schwein",
	Game:    "Wild",

	Vegan:      "Vegan",
	MensaVital: "Mensa Vital",
	Organic:    "aus biologischem Anbau DE-ÖKO-006",
	FishMSC:    "zertifizierte nachhaltige Fischerei - MSC - C - 51840",

	Alcohol:    "mit Alkohol",
	Glutenfree: "Glutenfrei",
	CO2Neutral: "CO2 Neutral",
}

func Ingredients() []Ingredient {
	return sort.SortedKeysOf(ingredientOrder, func(a, b Ingredient) int { return a.Cmp(b) })
}

func (i Ingredient) Cmp(other Ingredient) int {
	return ingredientOrder[i] - ingredientOrder[other]
}

func (i Ingredient) Known() bool {
	return ingredientOrder.Has(i)
}

func (i Ingredient) Normalize() (Ingredient, bool) {
	key, _, ok := ingredientOrder.Get(i)
	return key, ok
}

var ingredientIcon = map[Ingredient]string{
	Vegetarian: "🥕",

	Beef:    "🐄",
	Poultry: "🍗",
	Lamb:    "🐑",
	FishI:   "🐟",
	Pork:    "🐖",
	Game:    "🦌",

	Vegan:      "🌱",
	MensaVital: "💚",
	Organic:    "🌿",
	FishMSC:    "🎣",

	Alcohol:    "🍷",
	Glutenfree: "🚫🌾",
	CO2Neutral: "🌍",
}

func (i Ingredient) Icon() string {
	return ingredientIcon[i]
}

func (i Ingredient) defLabel(text string) string {
	if icon := i.Icon(); icon != "" {
		return "<span aria-hidden='true'>" + icon + "</span> " + text
	}
	return text
}

func (i Ingredient) ENString() string {
	return ingredientEN[i]
}
func (i Ingredient) ENHTML() template.HTML {
	return template.HTML("<a class='annot' href='#ing-" + template.HTMLEscapeString(string(i)) + "' title='" + template.HTMLEscapeString(i.ENString()) + "'>" + template.HTMLEscapeString(string(i)) + "</a>") //nolint:gosec // all interpolated values are HTML-escaped
}
func (i Ingredient) ENDef() template.HTML {
	return template.HTML("<a class='annot' href='#ing-" + template.HTMLEscapeString(string(i)) + "' title='" + template.HTMLEscapeString(i.ENString()) + "'>" + i.defLabel(template.HTMLEscapeString(i.ENString())) + "</a>") //nolint:gosec // label and attributes are HTML-escaped; defLabel wraps icon in static span
}

func (i Ingredient) DEString() string {
	return ingredientDE[i]
}
func (i Ingredient) DEHTML() template.HTML {
	return template.HTML("<a class='annot' href='#ing-" + template.HTMLEscapeString(string(i)) + "' title='" + template.HTMLEscapeString(i.DEString()) + "'>" + template.HTMLEscapeString(string(i)) + "</a>") //nolint:gosec // all interpolated values are HTML-escaped
}
func (i Ingredient) DEDef() template.HTML {
	return template.HTML("<a class='annot' href='#ing-" + template.HTMLEscapeString(string(i)) + "' title='" + template.HTMLEscapeString(i.DEString()) + "'>" + i.defLabel(template.HTMLEscapeString(i.DEString())) + "</a>") //nolint:gosec // label and attributes are HTML-escaped; defLabel wraps icon in static span
}
