//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words html template strings github zerolog feedeveryone internal annotations lang location ltime types gorm datatypes
import (
	"html/template"
	"strings"

	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone/internal/annotations"
	"go.tkw01536.de/feedeveryone/internal/lang"
	"go.tkw01536.de/feedeveryone/internal/location"
	"go.tkw01536.de/feedeveryone/internal/ltime"
	"go.tkw01536.de/feedeveryone/internal/types"
	"gorm.io/datatypes"
)

// MenuItem represents a single item on a menu.
type MenuItem struct {
	ID uint `gorm:"primaryKey" json:"-"`

	Day      ltime.Day         `gorm:"index;index:idx_menu_items_location_day,priority:2" json:"-"` // the day this item is for
	Location location.Location `gorm:"index;index:idx_menu_items_location_day,priority:1" json:"-"` // the location this item is for

	Category   string `gorm:"index"` // line this item is in
	CategoryEN string // english translation of category

	TitleDE string // title of this item in english
	TitleEN string // title of this item in german

	DescriptionDE string // description of this item (german)
	DescriptionEN string // description of this item (english)

	BeilagenDE string // sides (de)
	BeilagenEN string // sides (en)

	Preis1 types.LPrice // price (student)
	Preis2 types.LPrice // price (employee)
	Preis3 types.LPrice // price (guest)

	Piktogramme   datatypes.JSONType[[]annotations.Ingredient]
	Kj            types.LFloat
	Kcal          types.LFloat
	Fett          types.LFloat
	Gesfett       types.LFloat
	Kh            types.LFloat
	Zucker        types.LFloat
	Ballaststoffe types.LFloat
	Eiweiss       types.LFloat
	Salz          types.LFloat

	GlutenFree      bool            // is this gluten free?
	DietaryCategory DietaryCategory // the dietary category of this item

	TitleENMightBeGerman       bool // whether TitleEN may actually be in German or untranslated
	DescriptionENMightBeGerman bool // whether DescriptionEN may actually be in German or untranslated
	BeilagenENMightBeGerman    bool // whether BeilagenEN may actually be in German or untranslated

	// Annotations properly replaced with <span class='#type'> and inside <sup>s
	HTMLTitleDE       template.HTML
	HTMLTitleEN       template.HTML
	HTMLDescriptionDE template.HTML
	HTMLDescriptionEN template.HTML
	HTMLBeilagenDE    template.HTML
	HTMLBeilagenEN    template.HTML

	AllergenAnnotations   datatypes.JSONType[[]annotations.Allergen]
	AdditiveAnnotations   datatypes.JSONType[[]annotations.Additive]
	IngredientAnnotations datatypes.JSONType[[]annotations.Ingredient]
}

var categoryTranslations = map[string]string{
	"Essen":             "Meal",
	"Aktionsessen":      "Special Meal",
	"Aktion":            "Special",
	"Aktionstheke":      "Special Counter",
	"Suppe":             "Soup",
	"Suppen":            "Soups",
	"Su3":               "Soup 3",
	"Su4":               "Soup 4",
	"SB-Theke":          "Self-Service Counter",
	"Tagesangebot":      "Daily Special",
	"Tipp des Tages":    "Tip Of The Day",
	"Pizza":             "Pizza",
	"vegetarisch/vegan": "Vegetarian/Vegan",
	"Fleisch/Fisch":     "Meat/Fish",
	"Pastagericht":      "Pasta",
	"LMP":               "LMP",
}

func (m *MenuItem) UpdateComputedFields(logger *zerolog.Logger) {
	m.translateCategoryNames(logger)
	m.extractAnnotations(logger)
	m.extractGlutenFree()
	m.extractDietaryCategory()
	m.extractEnglishTranslationFlags()
}

func (m *MenuItem) extractEnglishTranslationFlags() {
	m.TitleENMightBeGerman = lang.EnglishTextMightBeGerman(m.TitleDE, m.TitleEN)
	m.DescriptionENMightBeGerman = lang.EnglishTextMightBeGerman(m.DescriptionDE, m.DescriptionEN)
	m.BeilagenENMightBeGerman = lang.EnglishTextMightBeGerman(m.BeilagenDE, m.BeilagenEN)
}

func (m *MenuItem) translateCategoryNames(logger *zerolog.Logger) {
	if complete, ok := categoryTranslations[m.Category]; ok {
		m.CategoryEN = complete
		return
	}

	fields := strings.Fields(m.Category)
	for i, field := range fields {
		trans, ok := categoryTranslations[field]
		if ok {
			fields[i] = trans
		} else if !isOnlyDigits(field) {
			logger.Debug().Str("part", field).Msg("untranslatable category part")
		}
	}

	m.CategoryEN = strings.Join(fields, " ")
}

func (m *MenuItem) extractGlutenFree() {
	m.GlutenFree = m.isGlutenFree()
}

func (m *MenuItem) extractDietaryCategory() {
	m.DietaryCategory = m.getDietaryCategory()
}

func (m MenuItem) isGlutenFree() bool {
	for _, allergen := range m.AllergenAnnotations.Data() {
		if allergen == annotations.Wheat || allergen == annotations.Rye || allergen == annotations.Barley || allergen == annotations.Oats {
			return false
		}
	}
	return true
}

func isOnlyDigits(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (m MenuItem) Ingredients() []annotations.Ingredient {
	return m.Piktogramme.Data()
}

func (m MenuItem) catScore() int {
	switch {
	case strings.HasPrefix(m.Category, "Essen "):
		return -3
	case strings.HasPrefix(m.Category, "Aktionsessen "):
		return -2
	case strings.HasPrefix(m.Category, "Suppe "):
		return -1
	default:
		return 0
	}
}

// Cmp compares two menu items by their "category".
func (m MenuItem) Cmp(other MenuItem) int {
	ours, theirs := m.catScore(), other.catScore()
	if ours < theirs {
		return -1
	} else if ours > theirs {
		return 1
	}
	return strings.Compare(m.Category, other.Category)
}
