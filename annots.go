//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words html template regexp strings unicode github zerolog feedeveryone internal annotations sort
import (
	"html/template"
	"regexp"
	"strings"
	"unicode"

	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone/internal"
	"go.tkw01536.de/feedeveryone/internal/annotations"
	"go.tkw01536.de/feedeveryone/internal/sort"
)

var annotationPattern = regexp.MustCompile(`\([^)\s]+\)`)

func (item *MenuItem) extractAnnotations(logger *zerolog.Logger) {
	additives := make(map[annotations.Additive]struct{})
	allergens := make(map[annotations.Allergen]struct{})
	ingredients := make(map[annotations.Ingredient]struct{}, len(item.Piktogramme.Data()))

	for _, ing := range item.Piktogramme.Data() {
		ingredients[ing] = struct{}{}
	}

	item.HTMLTitleDE = item.renderAnnotations(logger, item.TitleDE, false, additives, allergens, ingredients)
	item.HTMLTitleEN = item.renderAnnotations(logger, item.TitleEN, true, additives, allergens, ingredients)

	item.HTMLDescriptionDE = item.renderAnnotations(logger, item.DescriptionDE, false, additives, allergens, ingredients)
	item.HTMLDescriptionEN = item.renderAnnotations(logger, item.DescriptionEN, true, additives, allergens, ingredients)

	item.HTMLBeilagenDE = item.renderAnnotations(logger, item.BeilagenDE, false, additives, allergens, ingredients)
	item.HTMLBeilagenEN = item.renderAnnotations(logger, item.BeilagenEN, true, additives, allergens, ingredients)

	// store all the additive and ingredient data
	// then sort it for convenience

	if err := internal.SetJSONData(&item.AdditiveAnnotations, sort.SortedKeysOf(additives, func(a, b annotations.Additive) int { return a.Cmp(b) })); err != nil {
		logger.Err(err).Msg("failed to encode additive annotations")
	}
	if err := internal.SetJSONData(&item.AllergenAnnotations, sort.SortedKeysOf(allergens, func(a, b annotations.Allergen) int { return a.Cmp(b) })); err != nil {
		logger.Err(err).Msg("failed to encode allergen annotations")
	}
	if err := internal.SetJSONData(&item.IngredientAnnotations, sort.SortedKeysOf(ingredients, func(a, b annotations.Ingredient) int { return a.Cmp(b) })); err != nil {
		logger.Err(err).Msg("failed to encode ingredient annotations")
	}
}

// RenderAnnotations renders annotations in the provided text.
func (menu *MenuItem) renderAnnotations(logger *zerolog.Logger, text string, english bool, additives map[annotations.Additive]struct{}, allergens map[annotations.Allergen]struct{}, ingredients map[annotations.Ingredient]struct{}) template.HTML {
	values := annotationPattern.Split(text, -1)
	for i, v := range values {
		values[i] = template.HTMLEscapeString(v)
	}

	matches := annotationPattern.FindAllString(text, -1)

	var builder strings.Builder
	var buffer []string
	for i, value := range values {
		// write the current non-match
		// and check if there is a following value
		builder.WriteString(value)
		if len(matches) <= i {
			continue
		}

		// trim off the leading and trailing bracket
		matches[i] = matches[i][1 : len(matches[i])-1]

		// find all the individual annotations
		// and check if there is at least one valid one
		annots := strings.FieldsFunc(matches[i], func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		annots = fixAnnotTypos(annots)
		if !anyValidAnnot(annots...) {
			// no valid annotation => skip
			builder.WriteRune('(')
			builder.WriteString(matches[i])
			builder.WriteRune(')')
			continue
		}

		// replace all the valid annotations

		builder.WriteString("<span class='annot'>")

		buffer = buffer[:0]
		for _, annot := range annots {
			buffer = append(buffer, string(menu.renderAnnot(logger, annot, english, additives, allergens, ingredients)))
		}

		builder.WriteString(strings.Join(buffer, ", "))
		builder.WriteString("</span>")
	}

	return template.HTML(builder.String()) //nolint:gosec // builder only contains HTML-escaped text and trusted annotation HTML
}

// fixes typos in the annotations.
func fixAnnotTypos(annots []string) []string {
	fix := make([]string, 0, len(annots))
	for _, a := range annots {
		switch a {
		case "Vegan", "vegan":
			fix = append(fix, "veg")
		case "EiEi", "Egg":
			fix = append(fix, "Ei")
		case "Mi7":
			fix = append(fix, "Mi", "7")
		case "Sel1":
			fix = append(fix, "Sel", "1")
		case "RWz":
			fix = append(fix, "R", "Wz")
		case "VWz":
			fix = append(fix, "V", "Wz")
		case "SelGe":
			fix = append(fix, "Sel", "Ge")
		case "SuGe":
			fix = append(fix, "Su", "Ge")
		case "SoMi":
			fix = append(fix, "So", "Mi")
		case "BWz":
			fix = append(fix, "B", "Wz")
		case "SoWz":
			fix = append(fix, "So", "Wz")
		case "RoGe":
			fix = append(fix, "Ro", "Ge")
		case "WzEi":
			fix = append(fix, "Wz", "Ei")
		case "VMi":
			fix = append(fix, "V", "Mi")
		case "MiV":
			fix = append(fix, "Mi", "V")
		case "lMi":
			fix = append(fix, "Sel", "Mi")
		case "Wzel":
			fix = append(fix, "Wz")
		case "Sun", "Son", "Soja":
			fix = append(fix, "So")
		case "Ma":
			fix = append(fix, "Man")
		case "Wed", "Wi":
			fix = append(fix, "Mi")
		case "Se":
			fix = append(fix, "Wa")
		case "Alk":
			fix = append(fix, "A")
		case "Sesam", "Sessam":
			fix = append(fix, "Ses")
		case "Seli", "Sl":
			fix = append(fix, "Sel")
		case "Gen":
			fix = append(fix, "Ge")
		case "Sul": // Not sure about this one
			fix = append(fix, "Su")
		case "3", "cond", "Pin":
			// these are mismatches and no longer used
		default:
			fix = append(fix, a)
		}
	}
	return fix
}

// validMatches checks if at least one annotation inside the match is valid.
func anyValidAnnot(matches ...string) bool {
	for _, c := range matches {
		if annotations.Additive(c).Known() || annotations.Allergen(c).Known() || annotations.Ingredient(c).Known() {
			return true
		}
	}
	return false
}

// renders and extracts a single annotation.
func (menu *MenuItem) renderAnnot(logger *zerolog.Logger, annot string, english bool, additives map[annotations.Additive]struct{}, allergens map[annotations.Allergen]struct{}, ingredients map[annotations.Ingredient]struct{}) template.HTML {
	{
		add := annotations.Additive(annot)
		if add, ok := add.Normalize(); ok {
			additives[add] = struct{}{}
			if english {
				return add.ENHTML()
			} else {
				return add.DEHTML()
			}
		}
	}

	{
		all := annotations.Allergen(annot)
		if all, ok := all.Normalize(); ok {
			allergens[all] = struct{}{}
			if english {
				return all.ENHTML()
			} else {
				return all.DEHTML()
			}
		}
	}

	{
		ing := annotations.Ingredient(annot)
		ing.DoNormalize()
		if ing, ok := ing.Normalize(); ok {
			ingredients[ing] = struct{}{}
			if english {
				return ing.ENHTML()
			} else {
				return ing.DEHTML()
			}
		}
	}

	logger.Error().Str("annot", annot).Int("day", int(menu.Day)).Str("location", string(menu.Location)).Bool("english", english).Msg("Unknown annotation")

	return template.HTML(template.HTMLEscapeString(annot)) //nolint:gosec // annot is HTML-escaped
}

var pictogramRegexp = regexp.MustCompile(regexp.QuoteMeta("https://www.max-manager.de/daten-extern/sw-erlangen-nuernberg/icons/") + `([^\.]+)` + regexp.QuoteMeta(".png"))

// ParseIngredients parses ingredients from a list of pictograms.
func (menu *MenuItem) parseIngredients(s string, logger *zerolog.Logger) []annotations.Ingredient {
	ingredients := make(map[annotations.Ingredient]struct{})
	for _, match := range pictogramRegexp.FindAllStringSubmatch(s, -1) {
		ing := annotations.Ingredient(match[1])
		ing.DoNormalize()
		if !ing.Known() {
			logger.Error().Str("ingredient", match[1]).Time("day", menu.Day.Time()).Str("location", string(menu.Location)).Msg("Unknown Ingredient")
			continue
		}
		ingredients[ing] = struct{}{}
	}

	ings := sort.SortedKeysOf(ingredients, func(a, b annotations.Ingredient) int { return a.Cmp(b) })
	return ings
}
