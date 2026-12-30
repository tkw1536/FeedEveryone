//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words context html template math sync feedeveryone internal location stats
import (
	"context"
	"fmt"
	"html/template"
	"math"
	"sync"

	"go.tkw01536.de/feedeveryone/internal/location"
	"go.tkw01536.de/feedeveryone/internal/stats"
)

// MonthlyStats holds aggregated menu statistics for one location and month.
type MonthlyStats struct {
	Month      string  `json:"Month"`
	Days       int     `json:"Days"`
	Total      int     `json:"Total"`
	Vegan      int     `json:"Vegan"`
	Vegetarian int     `json:"Vegetarian"`
	Fish       int     `json:"Fish"`
	Meat       int     `json:"Meat"`
	GlutenFree int     `json:"GlutenFree"`
	AvgPreis1  float64 `json:"AvgPreis1"`
	AvgPreis2  float64 `json:"AvgPreis2"`
	AvgPreis3  float64 `json:"AvgPreis3"`
}

// TotalsStats holds overall aggregated counts for a single location.
type TotalsStats struct {
	Days       int `json:"Days"`
	Total      int `json:"Total"`
	Vegan      int `json:"Vegan"`
	Vegetarian int `json:"Vegetarian"`
	Fish       int `json:"Fish"`
	Meat       int `json:"Meat"`
	GlutenFree int `json:"GlutenFree"`
}

// WeekdayStats holds aggregated menu statistics for one weekday (1=Mon .. 7=Sun).
type WeekdayStats struct {
	Weekday    int `json:"Weekday"`
	Days       int `json:"Days"`
	Total      int `json:"Total"`
	Vegan      int `json:"Vegan"`
	Vegetarian int `json:"Vegetarian"`
	Fish       int `json:"Fish"`
	Meat       int `json:"Meat"`
	GlutenFree int `json:"GlutenFree"`
}

// LocationStats holds monthly, overall, and weekday statistics for a single location.
type LocationStats struct {
	Location location.Location `json:"Location"`
	Months   []MonthlyStats    `json:"Months"`
	Totals   TotalsStats       `json:"Totals"`
	Weekdays []WeekdayStats    `json:"Weekdays"`
}

var statsCache = struct {
	sync.Mutex
	lastSync int64
	byLoc    map[location.Location]LocationStats
}{
	byLoc: make(map[location.Location]LocationStats),
}

// LocationStats returns monthly aggregated statistics for the given location,
// cached in memory and invalidated whenever the latest sync_events.stop changes.
func (api *API) LocationStats(ctx context.Context, loc location.Location) (LocationStats, error) {
	var lastStop int64
	_ = api.DB.WithContext(ctx).Raw("SELECT COALESCE(MAX(stop), 0) FROM sync_events").Scan(&lastStop).Error

	statsCache.Lock()
	if statsCache.lastSync != lastStop {
		statsCache.byLoc = make(map[location.Location]LocationStats)
		statsCache.lastSync = lastStop
	}
	if cached, ok := statsCache.byLoc[loc]; ok {
		statsCache.Unlock()
		return cached, nil
	}
	statsCache.Unlock()

	var months []MonthlyStats
	err := api.DB.WithContext(ctx).Raw(`
		SELECT strftime('%Y-%m', day, 'unixepoch', '+12 hours') AS month,
		       COUNT(DISTINCT day) AS days,
		       COUNT(*) AS total,
		       SUM(CASE WHEN dietary_category = 'vegan' THEN 1 ELSE 0 END) AS vegan,
		       SUM(CASE WHEN dietary_category = 'vegetarian' THEN 1 ELSE 0 END) AS vegetarian,
		       SUM(CASE WHEN dietary_category = 'fish' THEN 1 ELSE 0 END) AS fish,
		       SUM(CASE WHEN dietary_category = 'meat' THEN 1 ELSE 0 END) AS meat,
		       SUM(CASE WHEN gluten_free = 1 THEN 1 ELSE 0 END) AS gluten_free,
		       ROUND(COALESCE(AVG(preis1), 0), 2) AS avg_preis1,
		       ROUND(COALESCE(AVG(preis2), 0), 2) AS avg_preis2,
		       ROUND(COALESCE(AVG(preis3), 0), 2) AS avg_preis3
		FROM menu_items
		WHERE location = ?
		GROUP BY month
		HAVING COUNT(DISTINCT day) >= 5
		ORDER BY month ASC`, string(loc)).Scan(&months).Error
	if err != nil {
		return LocationStats{}, err
	}
	if months == nil {
		months = []MonthlyStats{}
	}

	var totals TotalsStats
	if err := api.DB.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT day) AS days,
		       COUNT(*) AS total,
		       SUM(CASE WHEN dietary_category = 'vegan' THEN 1 ELSE 0 END) AS vegan,
		       SUM(CASE WHEN dietary_category = 'vegetarian' THEN 1 ELSE 0 END) AS vegetarian,
		       SUM(CASE WHEN dietary_category = 'fish' THEN 1 ELSE 0 END) AS fish,
		       SUM(CASE WHEN dietary_category = 'meat' THEN 1 ELSE 0 END) AS meat,
		       SUM(CASE WHEN gluten_free = 1 THEN 1 ELSE 0 END) AS gluten_free
		FROM menu_items
		WHERE location = ?`, string(loc)).Scan(&totals).Error; err != nil {
		return LocationStats{}, err
	}

	var weekdays []WeekdayStats
	if err := api.DB.WithContext(ctx).Raw(`
		SELECT CASE CAST(strftime('%w', day, 'unixepoch', '+12 hours') AS INTEGER)
		           WHEN 0 THEN 7
		           ELSE CAST(strftime('%w', day, 'unixepoch', '+12 hours') AS INTEGER)
		       END AS weekday,
		       COUNT(DISTINCT day) AS days,
		       COUNT(*) AS total,
		       SUM(CASE WHEN dietary_category = 'vegan' THEN 1 ELSE 0 END) AS vegan,
		       SUM(CASE WHEN dietary_category = 'vegetarian' THEN 1 ELSE 0 END) AS vegetarian,
		       SUM(CASE WHEN dietary_category = 'fish' THEN 1 ELSE 0 END) AS fish,
		       SUM(CASE WHEN dietary_category = 'meat' THEN 1 ELSE 0 END) AS meat,
		       SUM(CASE WHEN gluten_free = 1 THEN 1 ELSE 0 END) AS gluten_free
		FROM menu_items
		WHERE location = ?
		GROUP BY weekday
		ORDER BY weekday ASC`, string(loc)).Scan(&weekdays).Error; err != nil {
		return LocationStats{}, err
	}
	if weekdays == nil {
		weekdays = []WeekdayStats{}
	}

	result := LocationStats{
		Location: loc,
		Months:   months,
		Totals:   totals,
		Weekdays: weekdays,
	}

	statsCache.Lock()
	statsCache.byLoc[loc] = result
	statsCache.Unlock()

	return result, nil
}

func (ls LocationStats) labels() []string {
	out := make([]string, len(ls.Months))
	for i, m := range ls.Months {
		out[i] = m.Month
	}
	return out
}

func ceilNice(v, step float64) float64 {
	if v <= 0 {
		return step
	}
	return math.Ceil(v/step) * step
}

func floorNice(v, step float64) float64 {
	return math.Floor(v/step) * step
}

// DietaryShareSVG renders the monthly dietary share (%) line chart.
func (ls LocationStats) DietaryShareSVG(english bool) template.HTML {
	if len(ls.Months) == 0 {
		return ""
	}
	n := len(ls.Months)
	vegan := make([]float64, n)
	vegetarian := make([]float64, n)
	fish := make([]float64, n)
	meat := make([]float64, n)
	gf := make([]float64, n)

	maxVal := 0.0
	for i, m := range ls.Months {
		if m.Total == 0 {
			continue
		}
		t := float64(m.Total)
		vegan[i] = 100 * float64(m.Vegan) / t
		vegetarian[i] = 100 * float64(m.Vegetarian) / t
		fish[i] = 100 * float64(m.Fish) / t
		meat[i] = 100 * float64(m.Meat) / t
		gf[i] = 100 * float64(m.GlutenFree) / t
		for _, v := range []float64{vegan[i], vegetarian[i], fish[i], meat[i], gf[i]} {
			if v > maxVal {
				maxVal = v
			}
		}
	}

	title, yLabel := "Share of dishes by dietary category (monthly)", "Share of dishes (%)"
	lVegan, lVeg, lFish, lMeat, lGF := "Vegan", "Vegetarian", "Fish", "Meat", "Gluten-free"
	if !english {
		title, yLabel = "Anteil der Gerichte nach Ernährungsform (monatlich)", "Anteil (%)"
		lVegan, lVeg, lFish, lMeat, lGF = "Vegan", "Vegetarisch", "Fisch", "Fleisch", "Glutenfrei"
	}

	return stats.LineChart{
		Title:  title,
		YLabel: yLabel,
		Labels: ls.labels(),
		Series: []stats.Series{
			{Name: lVegan, Color: "#2e7d32", Values: vegan},
			{Name: lVeg, Color: "#0969da", Values: vegetarian},
			{Name: lFish, Color: "#8250df", Values: fish},
			{Name: lMeat, Color: "#cf222e", Values: meat},
			{Name: lGF, Color: "#9a6700", Values: gf},
		},
		YMin:    0,
		YMax:    ceilNice(maxVal, 10),
		YFormat: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
	}.RenderSVG()
}

// DishesPerDaySVG renders the monthly average dishes per open day line chart.
func (ls LocationStats) DishesPerDaySVG(english bool) template.HTML {
	if len(ls.Months) == 0 {
		return ""
	}
	n := len(ls.Months)
	total := make([]float64, n)
	vegan := make([]float64, n)
	vegetarian := make([]float64, n)
	meat := make([]float64, n)
	fish := make([]float64, n)

	maxVal := 0.0
	for i, m := range ls.Months {
		if m.Days == 0 {
			continue
		}
		d := float64(m.Days)
		total[i] = float64(m.Total) / d
		vegan[i] = float64(m.Vegan) / d
		vegetarian[i] = float64(m.Vegetarian) / d
		meat[i] = float64(m.Meat) / d
		fish[i] = float64(m.Fish) / d
		if total[i] > maxVal {
			maxVal = total[i]
		}
	}

	title, yLabel := "Average dishes per open day (monthly)", "Dishes / day"
	lTotal, lVegan, lVeg, lMeat, lFish := "Total", "Vegan", "Vegetarian", "Meat", "Fish"
	if !english {
		title, yLabel = "Durchschnittliche Gerichte pro Öffnungstag (monatlich)", "Gerichte / Tag"
		lTotal, lVegan, lVeg, lMeat, lFish = "Gesamt", "Vegan", "Vegetarisch", "Fleisch", "Fisch"
	}

	return stats.LineChart{
		Title:  title,
		YLabel: yLabel,
		Labels: ls.labels(),
		Series: []stats.Series{
			{Name: lTotal, Color: "var(--text)", Values: total},
			{Name: lVegan, Color: "#2e7d32", Values: vegan},
			{Name: lVeg, Color: "#0969da", Values: vegetarian},
			{Name: lMeat, Color: "#cf222e", Values: meat},
			{Name: lFish, Color: "#8250df", Values: fish},
		},
		YMin:    0,
		YMax:    ceilNice(maxVal, 1),
		YFormat: func(v float64) string { return fmt.Sprintf("%.1f", v) },
	}.RenderSVG()
}

// PricesSVG renders the monthly average meal prices (€) line chart.
func (ls LocationStats) PricesSVG(english bool) template.HTML {
	if len(ls.Months) == 0 {
		return ""
	}
	n := len(ls.Months)
	p1 := make([]float64, n)
	p2 := make([]float64, n)
	p3 := make([]float64, n)

	minVal := math.MaxFloat64
	maxVal := 0.0
	for i, m := range ls.Months {
		p1[i] = m.AvgPreis1
		p2[i] = m.AvgPreis2
		p3[i] = m.AvgPreis3
		for _, v := range []float64{p1[i], p2[i], p3[i]} {
			if v > 0 && v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
		}
	}
	if minVal == math.MaxFloat64 {
		minVal = 0
	}

	title, yLabel := "Average meal prices (monthly)", "Price (€)"
	lS, lE, lG := "Student", "Employee", "Guest"
	if !english {
		title, yLabel = "Durchschnittliche Preise (monatlich)", "Preis (€)"
		lS, lE, lG = "Student", "Mitarbeiter", "Gast"
	}

	return stats.LineChart{
		Title:  title,
		YLabel: yLabel,
		Labels: ls.labels(),
		Series: []stats.Series{
			{Name: lS, Color: "#2e7d32", Values: p1},
			{Name: lE, Color: "#0969da", Values: p2},
			{Name: lG, Color: "#cf222e", Values: p3},
		},
		YMin:    math.Max(0, floorNice(minVal, 0.5)),
		YMax:    ceilNice(maxVal, 0.5),
		YFormat: func(v float64) string { return fmt.Sprintf("%.2f €", v) },
	}.RenderSVG()
}

// DietaryMixSVG renders the overall dietary mix horizontal bar chart.
func (ls LocationStats) DietaryMixSVG(english bool) template.HTML {
	if ls.Totals.Total == 0 {
		return ""
	}
	t := float64(ls.Totals.Total)
	title := "Overall dietary mix"
	lVegan, lVeg, lFish, lMeat := "Vegan", "Vegetarian", "Fish", "Meat"
	if !english {
		title = "Gesamte Verteilung nach Ernährungsform"
		lVegan, lVeg, lFish, lMeat = "Vegan", "Vegetarisch", "Fisch", "Fleisch"
	}

	bars := []stats.Bar{
		{Label: lVegan, Value: 100 * float64(ls.Totals.Vegan) / t, Color: "#2e7d32"},
		{Label: lVeg, Value: 100 * float64(ls.Totals.Vegetarian) / t, Color: "#0969da"},
		{Label: lFish, Value: 100 * float64(ls.Totals.Fish) / t, Color: "#8250df"},
		{Label: lMeat, Value: 100 * float64(ls.Totals.Meat) / t, Color: "#cf222e"},
	}

	maxVal := 0.0
	for _, b := range bars {
		if b.Value > maxVal {
			maxVal = b.Value
		}
	}

	return stats.HorizontalBarChart{
		Title:  title,
		Bars:   bars,
		Max:    ceilNice(maxVal, 10),
		Format: func(v float64) string { return fmt.Sprintf("%.1f%%", v) },
	}.RenderSVG()
}

// GlutenFreePercent returns the formatted overall share of gluten-free dishes.
func (ls LocationStats) GlutenFreePercent() string {
	if ls.Totals.Total == 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(ls.Totals.GlutenFree)/float64(ls.Totals.Total))
}

// WeekdaysSVG renders the dietary distribution by weekday (Mon–Fri) stacked bar chart.
func (ls LocationStats) WeekdaysSVG(english bool) template.HTML {
	if len(ls.Weekdays) == 0 {
		return ""
	}
	enNames := [...]string{"", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	deNames := [...]string{"", "Mo", "Di", "Mi", "Do", "Fr", "Sa", "So"}
	title := "Dietary mix by weekday"
	lVegan, lVeg, lFish, lMeat := "Vegan", "Vegetarian", "Fish", "Meat"
	if !english {
		title = "Ernährungsform nach Wochentag"
		lVegan, lVeg, lFish, lMeat = "Vegan", "Vegetarisch", "Fisch", "Fleisch"
	}

	bars := make([]stats.StackedBar, 0, 5)
	for _, w := range ls.Weekdays {
		if w.Total == 0 || w.Weekday < 1 || w.Weekday > 5 {
			continue
		}
		name := enNames[w.Weekday]
		if !english {
			name = deNames[w.Weekday]
		}
		bars = append(bars, stats.StackedBar{
			Label: name,
			Segments: []stats.StackedSegment{
				{Label: lVegan, Value: float64(w.Vegan), Color: "#2e7d32"},
				{Label: lVeg, Value: float64(w.Vegetarian), Color: "#0969da"},
				{Label: lFish, Value: float64(w.Fish), Color: "#8250df"},
				{Label: lMeat, Value: float64(w.Meat), Color: "#cf222e"},
			},
		})
	}

	return stats.StackedBarChart{
		Title: title,
		Bars:  bars,
		Legend: []stats.Series{
			{Name: lVegan, Color: "#2e7d32"},
			{Name: lVeg, Color: "#0969da"},
			{Name: lFish, Color: "#8250df"},
			{Name: lMeat, Color: "#cf222e"},
		},
	}.RenderSVG()
}
