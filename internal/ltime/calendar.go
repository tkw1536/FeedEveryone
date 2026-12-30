//spellchecker:words ltime
package ltime

//spellchecker:words time
import "time"

// CalendarCell represents a single cell in a Mon–Sun month calendar grid.
type CalendarCell struct {
	Date      Day
	Number    int
	InMonth   bool
	Available bool
	Current   bool
}

// MonthBounds returns the inclusive start and exclusive end Day for the month
// containing d in the Europe/Berlin timezone.
func MonthBounds(d Day) (start, end Day) {
	t := d.Time()
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, europeBerlin)
	nextFirst := first.AddDate(0, 1, 0)
	return Day(first.Unix()), Day(nextFirst.Unix())
}

// MonthWeeks builds a Mon–Sun grid for the month containing day, marking days
// present in availableDays and flagging day as Current.
func MonthWeeks(day Day, availableDays []Day) [][]CalendarCell {
	t := day.Time()
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, europeBerlin)
	nextFirst := first.AddDate(0, 1, 0)

	available := make(map[int]Day, len(availableDays))
	for _, d := range availableDays {
		available[d.Time().Day()] = d
	}

	currentNum := t.Day()
	daysCount := nextFirst.AddDate(0, 0, -1).Day()
	// Convert Go weekday (Sun=0..Sat=6) to Monday-first offset (Mon=0..Sun=6).
	leadingEmpty := (int(first.Weekday()) + 6) % 7

	var weeks [][]CalendarCell
	week := make([]CalendarCell, 0, 7)
	for range leadingEmpty {
		week = append(week, CalendarCell{})
	}
	for d := 1; d <= daysCount; d++ {
		date, ok := available[d]
		week = append(week, CalendarCell{
			Date:      date,
			Number:    d,
			InMonth:   true,
			Available: ok,
			Current:   d == currentNum,
		})
		if len(week) == 7 {
			weeks = append(weeks, week)
			week = make([]CalendarCell, 0, 7)
		}
	}
	if len(week) > 0 {
		for len(week) < 7 {
			week = append(week, CalendarCell{})
		}
		weeks = append(weeks, week)
	}

	return weeks
}
