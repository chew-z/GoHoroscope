package main

import (
	"strconv"
	"testing"
	"time"

	"github.com/mshafiee/swephgo"
)

func checkMoonTime(t *testing.T, got, want time.Time) {
	t.Helper()
	if got.Sub(want).Abs() > 5*time.Minute {
		t.Errorf("got %s, want within 5 minutes of %s", got, want)
	}
}

// Both maxima of the lit fraction occur less than 14 days after the minimum.
func TestMoonPhase_EarlyFullMoon(t *testing.T) {
	requireEphemeris(t)
	for _, tc := range []struct {
		start, newMoon, fullMoon time.Time
	}{
		{
			time.Date(2027, time.April, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2027, time.April, 6, 23, 27, 0, 0, time.UTC),
			time.Date(2027, time.April, 20, 22, 13, 0, 0, time.UTC),
		},
		{
			time.Date(2026, time.February, 12, 0, 0, 0, 0, time.UTC),
			time.Date(2026, time.February, 17, 12, 13, 0, 0, time.UTC),
			time.Date(2026, time.March, 3, 11, 35, 0, 0, time.UTC),
		},
	} {
		t.Run(tc.start.Format(time.DateOnly), func(t *testing.T) {
			newMoon, fullMoon := moonPhase(tc.start)
			checkMoonTime(t, newMoon.date, tc.newMoon)
			checkMoonTime(t, fullMoon.date, tc.fullMoon)
		})
	}
}

func TestMoonPhase_FromAnyPhase(t *testing.T) {
	requireEphemeris(t)
	wantNew := time.Date(2029, time.January, 14, 17, 14, 0, 0, time.UTC)
	wantFull := time.Date(2029, time.January, 30, 5, 43, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		start time.Time
	}{
		{"just after new", time.Date(2028, time.December, 16, 2, 31, 0, 0, time.UTC)},
		{"waxing", time.Date(2028, time.December, 28, 0, 0, 0, 0, time.UTC)},
		{"full", time.Date(2028, time.December, 31, 16, 53, 0, 0, time.UTC)},
		{"waning", time.Date(2029, time.January, 10, 0, 0, 0, 0, time.UTC)},
		{"just before new", wantNew.Add(-5 * time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newMoon, fullMoon := moonPhase(tc.start)
			checkMoonTime(t, newMoon.date, wantNew)
			checkMoonTime(t, fullMoon.date, wantFull)
		})
	}
}

func useUTCMoonTable(t *testing.T) {
	t.Helper()
	requireEphemeris(t)
	saved := location
	t.Cleanup(func() { location = saved })
	location = time.UTC
}

// The 2029 table starts its search on a waxing Moon on 1 October 2028.
// The December full moon belongs only to the preceding year's table.
func TestMoonRows_WaxingStart(t *testing.T) {
	useUTCMoonTable(t)
	dec := moonRows(time.Date(2028, time.January, 1, 0, 0, 0, 0, time.UTC))
	jan := moonRows(time.Date(2029, time.March, 1, 0, 0, 0, 0, time.UTC))
	if len(dec) == 0 || len(jan) < 2 {
		t.Fatal("missing rows around the start of 2029")
	}
	for _, tc := range []struct {
		row               lunation
		newMoon, fullMoon time.Time
	}{
		{
			dec[len(dec)-1],
			time.Date(2028, time.December, 16, 2, 26, 0, 0, time.UTC),
			time.Date(2028, time.December, 31, 16, 53, 0, 0, time.UTC),
		},
		{
			jan[0],
			time.Date(2029, time.January, 14, 17, 14, 0, 0, time.UTC),
			time.Date(2029, time.January, 30, 5, 43, 0, 0, time.UTC),
		},
		{
			jan[1],
			time.Date(2029, time.February, 13, 10, 1, 0, 0, time.UTC),
			time.Date(2029, time.February, 28, 16, 49, 0, 0, time.UTC),
		},
	} {
		t.Run(tc.newMoon.Format(time.DateOnly), func(t *testing.T) {
			checkMoonTime(t, tc.row.newMoon.date, tc.newMoon)
			checkMoonTime(t, tc.row.fullMoon.date, tc.fullMoon)
		})
	}
}

func checkMoonExtreme(t *testing.T, when time.Time, full bool) {
	t.Helper()
	lit := func(at time.Time) float64 {
		t.Helper()
		phase, err := Phase(at, swephgo.SeMoon)
		if err != nil {
			t.Fatalf("Phase(%s): %v", at, err)
		}
		return phase
	}
	// Near the turning point the curve is almost quadratic. If the event is
	// over five minutes off, stepping eight minutes toward it improves the
	// sample. This avoids comparing nearly identical adjacent minutes.
	center := lit(when)
	before, after := lit(when.Add(-8*time.Minute)), lit(when.Add(8*time.Minute))
	if full {
		if center <= before || center <= after {
			t.Errorf("%s is not a full moon: lit fractions %.10f, %.10f, %.10f", when, before, center, after)
		}
	} else if center >= before || center >= after {
		t.Errorf("%s is not a new moon: lit fractions %.10f, %.10f, %.10f", when, before, center, after)
	}
}

func TestMoonRows_1990To2040(t *testing.T) {
	useUTCMoonTable(t)
	const day = 24 * time.Hour
	for year := 1990; year <= 2040; year++ {
		t.Run(strconv.Itoa(year), func(t *testing.T) {
			when := time.Date(year, time.March, 1, 0, 0, 0, 0, time.UTC)
			start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
			end := when.AddDate(1, 0, 1)
			rows := moonRows(when)
			if len(rows) == 0 {
				t.Fatal("empty moon table")
			}
			// Check the adjacent lunations just outside the table too.
			first, last := rows[0], rows[len(rows)-1]
			_, prevFull := moonPhase(first.newMoon.date.Add(-32 * day))
			nextNew, _ := moonPhase(last.fullMoon.date)
			if prevFull.date.After(start) || !first.fullMoon.date.After(start) {
				t.Errorf("expected %s between full moons %s and %s", start, prevFull.date, first.fullMoon.date)
			}
			if last.newMoon.date.After(end) || !nextNew.date.After(end) {
				t.Errorf("expected %s between new moons %s and %s", end, last.newMoon.date, nextNew.date)
			}
			for _, row := range rows {
				newDate, fullDate := row.newMoon.date, row.fullMoon.date
				checkMoonExtreme(t, newDate, false)
				checkMoonExtreme(t, fullDate, true)
				// New and full must alternate about half a lunation apart.
				if gap := newDate.Sub(prevFull.date); gap < 13*day || gap > 17*day {
					t.Errorf("nonconsecutive full and new moons: %s to %s", prevFull.date, newDate)
				}
				if gap := fullDate.Sub(newDate); gap < 13*day || gap > 17*day {
					t.Errorf("nonconsecutive new and full moons: %s to %s", newDate, fullDate)
				}
				prevFull = row.fullMoon
			}
		})
	}
}
