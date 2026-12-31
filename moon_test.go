package main

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mshafiee/swephgo"
)

// The reference times in this file are the minutes at which the Moon's lit
// fraction is least or greatest, found by sampling Phase every minute.
func utc(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// The search works on whole minutes, so it may land one minute from the sample.
func checkMoonTime(t *testing.T, got, want time.Time) {
	t.Helper()
	if got.Sub(want).Abs() > time.Minute {
		t.Errorf("got %s, want within a minute of %s", got.UTC(), want)
	}
}

func mustMoonPhase(t *testing.T, start time.Time) (*Moon, *Moon) {
	t.Helper()
	newMoon, fullMoon, err := moonPhase(start, nextMoonExtreme)
	if err != nil {
		t.Fatalf("moonPhase(%s): %v", start, err)
	}
	return newMoon, fullMoon
}

func useUTCMoonTable(t *testing.T) {
	t.Helper()
	requireEphemeris(t)
	saved := location
	t.Cleanup(func() { location = saved })
	location = time.UTC
}

// Phase takes Universal Time. Fed to swe_pheno, which expects Terrestrial
// Time, the same Julian day answers for a moment about 69 seconds earlier;
// at a quarter moon that changes the lit fraction in the fourth decimal.
func TestPhase_UsesUniversalTime(t *testing.T) {
	requireEphemeris(t)
	quarter := utc(2026, time.January, 26, 4, 47)
	got, err := Phase(quarter, swephgo.SeMoon)
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	jd := *julian(quarter)
	lit := func(tjd float64) float64 {
		attr := make([]float64, 20)
		serr := make([]byte, 256)
		if rv := swephgo.Pheno(tjd, swephgo.SeMoon, swephgo.SeflgSwieph, attr, serr); rv == swephgo.Err {
			t.Fatalf("Pheno: %s", strings.TrimRight(string(serr), "\x00"))
		}
		return attr[1]
	}
	asTT, asUT := lit(jd), lit(jd+swephgo.Deltat(jd))
	if math.Abs(asUT-asTT) < 5e-5 {
		t.Fatalf("the two time scales give %.9f and %.9f: too close to tell apart", asTT, asUT)
	}
	if math.Abs(got-asUT) > 1e-9 {
		t.Errorf("Phase = %.9f, want %.9f (Universal Time), not %.9f (Terrestrial Time)", got, asUT, asTT)
	}
}

// In both lunations the lit fraction peaks less than 14 days after its minimum.
func TestMoonPhase_EarlyFullMoon(t *testing.T) {
	requireEphemeris(t)
	for _, tc := range []struct {
		start, newMoon, fullMoon time.Time
	}{
		{utc(2027, time.April, 1, 0, 0), utc(2027, time.April, 6, 23, 26), utc(2027, time.April, 20, 22, 12)},
		{utc(2026, time.February, 12, 0, 0), utc(2026, time.February, 17, 12, 12), utc(2026, time.March, 3, 11, 34)},
	} {
		t.Run(tc.start.Format(time.DateOnly), func(t *testing.T) {
			newMoon, fullMoon := mustMoonPhase(t, tc.start)
			checkMoonTime(t, newMoon.date, tc.newMoon)
			checkMoonTime(t, fullMoon.date, tc.fullMoon)
		})
	}
}

func TestMoonPhase_FromAnyPhase(t *testing.T) {
	requireEphemeris(t)
	wantNew := utc(2029, time.January, 14, 17, 13)
	wantFull := utc(2029, time.January, 30, 5, 42)
	for _, tc := range []struct {
		name  string
		start time.Time
	}{
		{"at the previous new moon", utc(2028, time.December, 16, 2, 25)},
		{"just after new", utc(2028, time.December, 16, 2, 31)},
		{"waxing", utc(2028, time.December, 28, 0, 0)},
		{"full", utc(2028, time.December, 31, 16, 52)},
		{"waning", utc(2029, time.January, 10, 0, 0)},
		{"just before new", wantNew.Add(-5 * time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newMoon, fullMoon := mustMoonPhase(t, tc.start)
			checkMoonTime(t, newMoon.date, wantNew)
			checkMoonTime(t, fullMoon.date, wantFull)
		})
	}
}

// One routine finds both events; the full moon needs no guessed window.
func TestNextMoonExtreme_FullMoonFromAnyPhase(t *testing.T) {
	requireEphemeris(t)
	want := utc(2029, time.January, 30, 5, 42)
	for _, tc := range []struct {
		name  string
		after time.Time
	}{
		{"at the previous full moon", utc(2028, time.December, 31, 16, 52)},
		{"waning", utc(2029, time.January, 8, 0, 0)},
		{"new", utc(2029, time.January, 14, 17, 13)},
		{"waxing", utc(2029, time.January, 22, 0, 0)},
		{"just before full", want.Add(-5 * time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			moon, err := nextMoonExtreme(tc.after, true)
			if err != nil {
				t.Fatalf("nextMoonExtreme: %v", err)
			}
			checkMoonTime(t, moon.date, want)
			if moon.phase < 0.99 {
				t.Errorf("lit fraction at full moon = %.4f", moon.phase)
			}
		})
	}
}

// Outside the range of the ephemeris the search must report the failure,
// not build a table from zeros.
func TestMoonRows_EphemerisError(t *testing.T) {
	useUTCMoonTable(t)
	rows, err := moonRows(utc(20000, time.March, 1, 0, 0), nextMoonExtreme)
	if err == nil {
		t.Fatalf("got %d rows and no error for the year 20000", len(rows))
	}
	// The message must come from the ephemeris, not from a search that ran on zeros.
	if !strings.Contains(err.Error(), "moon phase at") {
		t.Errorf("error does not name the failed ephemeris call: %q", err.Error())
	}
	if strings.ContainsRune(err.Error(), 0) {
		t.Errorf("error text carries NUL padding: %q", err.Error())
	}
}

// The 2029 table starts its search on 2 December 2028, two hours before a full
// moon: the Moon is still waxing, the case the old search got wrong.
// The December lunation ends before 1 January and belongs to the 2028 table only.
func TestMoonRows_WaxingStart(t *testing.T) {
	useUTCMoonTable(t)
	dec, err := moonRows(utc(2028, time.January, 1, 0, 0), nextMoonExtreme)
	if err != nil {
		t.Fatal(err)
	}
	jan, err := moonRows(utc(2029, time.March, 1, 0, 0), nextMoonExtreme)
	if err != nil {
		t.Fatal(err)
	}
	if len(dec) == 0 || len(jan) < 2 {
		t.Fatal("missing rows around the start of 2029")
	}
	for _, tc := range []struct {
		row               lunation
		newMoon, fullMoon time.Time
	}{
		{dec[len(dec)-1], utc(2028, time.December, 16, 2, 25), utc(2028, time.December, 31, 16, 52)},
		{jan[0], utc(2029, time.January, 14, 17, 13), utc(2029, time.January, 30, 5, 42)},
		{jan[1], utc(2029, time.February, 13, 9, 59), utc(2029, time.February, 28, 16, 48)},
	} {
		t.Run(tc.newMoon.Format(time.DateOnly), func(t *testing.T) {
			checkMoonTime(t, tc.row.newMoon.date, tc.newMoon)
			checkMoonTime(t, tc.row.fullMoon.date, tc.fullMoon)
		})
	}
}

// checkMoonExtreme verifies a printed time against the lit fraction itself.
// Near a turning point the curve is close to a parabola, so if the time were
// more than a minute and a half off, the sample three minutes toward the true
// event would be better than the one at the printed time.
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
	center := lit(when)
	before, after := lit(when.Add(-3*time.Minute)), lit(when.Add(3*time.Minute))
	if !beyond(center, before, full) || !beyond(center, after, full) {
		t.Errorf("%s is not the %s: lit fractions %.10f, %.10f, %.10f", when, moonName(full), before, center, after)
	}
}

// Every table from 1990 to 2040: each time is a true turning point, the rows
// are consecutive lunations, and the table starts and ends where it should.
func TestMoonRows_1990To2040(t *testing.T) {
	useUTCMoonTable(t)
	const day = 24 * time.Hour
	for year := 1990; year <= 2040; year++ {
		t.Run(strconv.Itoa(year), func(t *testing.T) {
			when := utc(year, time.March, 1, 0, 0)
			start := utc(year, time.January, 1, 0, 0)
			end := when.AddDate(1, 0, 1)
			rows, err := moonRows(when, nextMoonExtreme)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) == 0 {
				t.Fatal("empty moon table")
			}
			// The lunations just outside the table must fall outside its range.
			first, last := rows[0], rows[len(rows)-1]
			_, prevFull := mustMoonPhase(t, first.newMoon.date.Add(-32*day))
			nextNew, _ := mustMoonPhase(t, last.fullMoon.date)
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

// The almanac search must reproduce published new and full moons: the US
// Naval Observatory's phases for 2026 and Fred Espenak's AstroPixels table
// for 2000, all in Universal Time.
func TestNextSyzygy_PublishedTimes(t *testing.T) {
	requireEphemeris(t)
	published := []struct {
		full bool
		when time.Time
	}{
		{false, utc(2026, time.January, 18, 19, 52)}, {false, utc(2026, time.February, 17, 12, 1)},
		{false, utc(2026, time.March, 19, 1, 23)}, {false, utc(2026, time.April, 17, 11, 52)},
		{false, utc(2026, time.May, 16, 20, 1)}, {false, utc(2026, time.June, 15, 2, 54)},
		{false, utc(2026, time.July, 14, 9, 43)}, {false, utc(2026, time.August, 12, 17, 37)},
		{false, utc(2026, time.September, 11, 3, 27)}, {false, utc(2026, time.October, 10, 15, 50)},
		{false, utc(2026, time.November, 9, 7, 2)}, {false, utc(2026, time.December, 9, 0, 52)},
		{true, utc(2026, time.January, 3, 10, 3)}, {true, utc(2026, time.February, 1, 22, 9)},
		{true, utc(2026, time.March, 3, 11, 38)}, {true, utc(2026, time.April, 2, 2, 12)},
		{true, utc(2026, time.May, 1, 17, 23)}, {true, utc(2026, time.May, 31, 8, 45)},
		{true, utc(2026, time.June, 29, 23, 56)}, {true, utc(2026, time.July, 29, 14, 36)},
		{true, utc(2026, time.August, 28, 4, 18)}, {true, utc(2026, time.September, 26, 16, 49)},
		{true, utc(2026, time.October, 26, 4, 12)}, {true, utc(2026, time.November, 24, 14, 53)},
		{true, utc(2026, time.December, 24, 1, 28)},
		{false, utc(2000, time.January, 6, 18, 14)}, {true, utc(2000, time.January, 21, 4, 40)},
		{false, utc(2000, time.February, 5, 13, 3)}, {true, utc(2000, time.February, 19, 16, 27)},
		{false, utc(2000, time.March, 6, 5, 17)}, {true, utc(2000, time.March, 20, 4, 44)},
		{false, utc(2000, time.April, 4, 18, 12)}, {true, utc(2000, time.April, 18, 17, 42)},
		{false, utc(2000, time.May, 4, 4, 12)}, {true, utc(2000, time.May, 18, 7, 34)},
		{false, utc(2000, time.June, 2, 12, 14)}, {true, utc(2000, time.June, 16, 22, 27)},
		{false, utc(2000, time.July, 1, 19, 20)}, {true, utc(2000, time.July, 16, 13, 55)},
		{false, utc(2000, time.July, 31, 2, 25)}, {true, utc(2000, time.August, 15, 5, 13)},
		{false, utc(2000, time.August, 29, 10, 19)}, {true, utc(2000, time.September, 13, 19, 37)},
		{false, utc(2000, time.September, 27, 19, 53)}, {true, utc(2000, time.October, 13, 8, 53)},
		{false, utc(2000, time.October, 27, 7, 58)}, {true, utc(2000, time.November, 11, 21, 15)},
		{false, utc(2000, time.November, 25, 23, 11)}, {true, utc(2000, time.December, 11, 9, 3)},
		{false, utc(2000, time.December, 25, 17, 22)},
	}
	for _, p := range published {
		// Start at several phases before the event; the answer must not depend on it.
		for _, daysBefore := range []int{1, 9, 20, 28} {
			got, err := nextSyzygy(p.when.AddDate(0, 0, -daysBefore), p.full)
			if err != nil {
				t.Fatalf("nextSyzygy %d days before %s: %v", daysBefore, p.when, err)
			}
			checkMoonTime(t, got.date, p.when)
		}
	}
}

// Both definitions name the same lunations: the almanac table has one row for
// every row of the lit-fraction table, never more than 40 minutes away.
func TestMoonRows_AlmanacMatchesLitFraction(t *testing.T) {
	requireEphemeris(t)
	useUTCMoonTable(t)
	const apart = 40 * time.Minute
	for year := 1990; year <= 2040; year++ {
		when := utc(year, time.January, 1, 0, 0)
		lit, err := moonRows(when, nextMoonExtreme)
		if err != nil {
			t.Fatalf("%d: %v", year, err)
		}
		almanac, err := moonRows(when, nextSyzygy)
		if err != nil {
			t.Fatalf("%d: %v", year, err)
		}
		if len(almanac) != len(lit) {
			t.Errorf("%d: almanac table has %d rows, lit-fraction table %d", year, len(almanac), len(lit))
			continue
		}
		for i := range lit {
			if d := almanac[i].newMoon.date.Sub(lit[i].newMoon.date).Abs(); d > apart {
				t.Errorf("%d row %d: new moons %s apart", year, i, d)
			}
			if d := almanac[i].fullMoon.date.Sub(lit[i].fullMoon.date).Abs(); d > apart {
				t.Errorf("%d row %d: full moons %s apart", year, i, d)
			}
		}
	}
}
