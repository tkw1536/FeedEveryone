//spellchecker:words ltime
package ltime_test

//spellchecker:words testing time feedeveryone internal ltime
import (
	"testing"
	"time"

	"go.tkw01536.de/feedeveryone/internal/ltime"
)

func berlinDay(year int, month time.Month, day int) ltime.Day {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	return ltime.Day(time.Date(year, month, day, 0, 0, 0, 0, loc).Unix())
}

func TestMonthBounds(t *testing.T) {
	t.Parallel()

	d := berlinDay(2026, time.December, 23)
	start, end := ltime.MonthBounds(d)

	if want := berlinDay(2026, time.December, 1); start != want {
		t.Errorf("start = %v, want %v", start.Time(), want.Time())
	}
	if want := berlinDay(2027, time.January, 1); end != want {
		t.Errorf("end = %v, want %v", end.Time(), want.Time())
	}
}

func TestMonthWeeks(t *testing.T) {
	t.Parallel()

	d1 := berlinDay(2026, time.December, 1) // Tuesday -> 1 leading empty cell (Mon)
	d23 := berlinDay(2026, time.December, 23)
	d31 := berlinDay(2026, time.December, 31)

	weeks := ltime.MonthWeeks(d23, []ltime.Day{d1, d23, d31})

	if len(weeks) != 5 {
		t.Fatalf("len(weeks) = %d, want 5", len(weeks))
	}
	if weeks[0][0].InMonth {
		t.Errorf("expected Monday before Dec 1 2026 to be empty")
	}
	if !weeks[0][1].InMonth || weeks[0][1].Number != 1 || !weeks[0][1].Available {
		t.Errorf("unexpected Dec 1 cell: %+v", weeks[0][1])
	}
	if !weeks[3][2].Current || weeks[3][2].Number != 23 || !weeks[3][2].Available {
		t.Errorf("unexpected Dec 23 cell: %+v", weeks[3][2])
	}
	if weeks[3][3].Available || weeks[3][3].Number != 24 {
		t.Errorf("expected Dec 24 cell unavailable: %+v", weeks[3][3])
	}
}
