package main

import (
	"bytes"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mshafiee/swephgo"
)

func requireEphemeris(t *testing.T) {
	t.Helper()
	if os.Getenv("SWISSPATH") == "" {
		t.Skip("SWISSPATH not set; ephemeris data required for retrograde tests")
	}
}

// Test 1: Pluto on 2026-05-05 must classify the next station as a retrograde
// start (idir == -1) and resolve to ~2026-05-07. This directly exercises the
// numerical-noise bug that produced the spurious row in `horoscope -r`.
func TestRetro_PlutoStation_2026May(t *testing.T) {
	requireEphemeris(t)

	loc, _ := time.LoadLocation("UTC")
	start := time.Date(2026, time.May, 5, 12, 0, 0, 0, loc)

	var tx float64
	var idir int
	serr := make([]byte, 256)

	if rv := RetroUt(start, swephgo.SePluto, swephgo.SeflgSwieph, &tx, &idir, &serr); rv < 0 {
		t.Fatalf("RetroUt returned error: %s", strings.TrimRight(string(serr), "\x00"))
	}

	if idir != -1 {
		t.Errorf("Pluto next station from 2026-05-05: got idir=%d, want -1 (retrograde start)", idir)
	}

	got := jdToUTC(&tx)
	want := time.Date(2026, time.May, 7, 0, 0, 0, 0, time.UTC)
	if diff := got.Sub(want); diff < -2*24*time.Hour || diff > 2*24*time.Hour {
		t.Errorf("Pluto station time: got %s, want within ±2 days of %s", got, want)
	}
}

// Test 2: Mercury sanity — fast-planet behavior must remain unchanged.
func TestRetro_MercuryStation_Plausible(t *testing.T) {
	requireEphemeris(t)

	loc, _ := time.LoadLocation("UTC")
	start := time.Date(2026, time.May, 5, 12, 0, 0, 0, loc)

	var tx float64
	var idir int
	serr := make([]byte, 256)

	if rv := RetroUt(start, swephgo.SeMercury, swephgo.SeflgSwieph, &tx, &idir, &serr); rv < 0 {
		t.Fatalf("RetroUt returned error: %s", strings.TrimRight(string(serr), "\x00"))
	}

	got := jdToUTC(&tx)
	if got.Before(start) || got.After(start.AddDate(0, 4, 0)) {
		t.Errorf("Mercury station: got %s, want within 4 months after %s", got, start)
	}
	if idir != -1 && idir != 1 {
		t.Errorf("Mercury idir: got %d, want -1 or +1", idir)
	}
}

// Test 3: PrintRetro must not emit a Pluto row whose start AND end both fall
// within 7 days of `start` — that's the artifact the old code produced.
func TestPrintRetro_NoSpuriousEarlyPlutoRow(t *testing.T) {
	requireEphemeris(t)

	if location == nil {
		var err error
		location, err = time.LoadLocation("UTC")
		if err != nil {
			t.Fatalf("failed to load UTC: %v", err)
		}
	}

	start := time.Date(2026, time.May, 5, 13, 2, 0, 0, location)
	end := start.AddDate(1, 0, 1)

	var buf bytes.Buffer
	if err := PrintRetro(&buf, start, end); err != nil {
		t.Fatalf("PrintRetro: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Pluto") {
		t.Fatalf("expected Pluto row in output, got:\n%s", out)
	}

	cutoff := start.AddDate(0, 0, 7)
	for line := range strings.SplitSeq(out, "\n") {
		if !strings.Contains(line, "Pluto") {
			continue
		}
		s, e, ok := parseRetroRow(line)
		if !ok {
			continue
		}
		if s.Before(cutoff) && e.Before(cutoff) {
			if s.Equal(start) {
				continue
			}
			t.Errorf("spurious Pluto row: both endpoints within 7 days of start: %s", line)
		}
	}
}

// Test 4: Strictly non-decreasing Starts and Starts <= Ends per row.
func TestPrintRetro_MonotonicProgress(t *testing.T) {
	requireEphemeris(t)

	if location == nil {
		var err error
		location, err = time.LoadLocation("UTC")
		if err != nil {
			t.Fatalf("failed to load UTC: %v", err)
		}
	}

	start := time.Date(2026, time.May, 5, 13, 2, 0, 0, location)
	end := start.AddDate(1, 0, 1)

	var buf bytes.Buffer
	if err := PrintRetro(&buf, start, end); err != nil {
		t.Fatalf("PrintRetro: %v", err)
	}

	perPlanetLast := map[string]time.Time{}
	for line := range strings.SplitSeq(buf.String(), "\n") {
		planet := planetFromRow(line)
		if planet == "" {
			continue
		}
		s, e, ok := parseRetroRow(line)
		if !ok {
			continue
		}
		if s.After(e) {
			t.Errorf("%s: Starts > Ends: %s", planet, line)
		}
		if last, seen := perPlanetLast[planet]; seen && s.Before(last) {
			t.Errorf("%s: Starts went backward (last=%s, this=%s) in row: %s", planet, last, s, line)
		}
		perPlanetLast[planet] = s
	}
}

// parseRetroRow extracts the two timestamps from a termtables-rendered row of
// the form "| Pluto | 06 May 26 17:35 CEST | 15 Oct 26 ... |".
func parseRetroRow(line string) (time.Time, time.Time, bool) {
	cells := strings.Split(line, "|")
	if len(cells) < 4 {
		return time.Time{}, time.Time{}, false
	}
	s := strings.TrimSpace(cells[2])
	e := strings.TrimSpace(cells[3])
	st, err1 := time.Parse(time.RFC822, s)
	et, err2 := time.Parse(time.RFC822, e)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, false
	}
	return st, et, true
}

func planetFromRow(line string) string {
	cells := strings.Split(line, "|")
	if len(cells) < 4 {
		return ""
	}
	planet := strings.TrimSpace(cells[1])
	switch planet {
	case "Mercury", "Venus", "Mars", "Jupiter", "Saturn", "Uranus", "Neptune", "Pluto":
		return planet
	}
	return ""
}

// TestJulian_ZoneIndependent guards the root cause of the -m timezone bug:
// julian() must convert to UT before handing calendar fields to swephgo.Julday.
// The same instant expressed in UTC and in Europe/Warsaw must give the same
// Julian day. Before the fix, local wall-clock was fed as UT, so the two differed
// by the zone offset (1h CET / 2h CEST) and -m lunations printed that much early.
// Pure calendar math — no ephemeris files needed.
func TestJulian_ZoneIndependent(t *testing.T) {
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Skipf("Europe/Warsaw unavailable: %v", err)
	}
	// 2027-04-20 23:27 UTC == 2027-04-21 01:27 CEST (the full moon the user cited).
	inst := time.Date(2027, time.April, 20, 23, 27, 0, 0, time.UTC)
	jdUTC := *julian(inst)
	jdLocal := *julian(inst.In(warsaw))
	if math.Abs(jdUTC-jdLocal) > 1e-9 {
		t.Errorf("julian is zone-dependent: UTC=%.9f Warsaw=%.9f (diff %.9f days)", jdUTC, jdLocal, jdUTC-jdLocal)
	}
}

// TestMoonPhase_NewMoonMatchesSolarEclipse is the end-to-end check the bug report
// pointed at: the 2026-08-12 total solar eclipse maximum is essentially the new
// moon, so -m (moonPhase) and -e (SolarEclipse) must agree within minutes. The
// zone bug made -m print 17:47 CEST against -e's correct 19:46 CEST — a 2h gap.
func TestMoonPhase_NewMoonMatchesSolarEclipse(t *testing.T) {
	requireEphemeris(t)

	start := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	s, err := SolarEclipse(start, swephgo.SeEclAlltypesSolar)
	if err != nil {
		t.Fatalf("SolarEclipse: %v", err)
	}
	eclMax := jdToUTC(&s[0])

	nm, _, err := moonPhase(start, nextMoonExtreme)
	if err != nil {
		t.Fatalf("moonPhase: %v", err)
	}
	diff := nm.date.Sub(eclMax)
	if diff < -30*time.Minute || diff > 30*time.Minute {
		t.Errorf("new moon %s vs eclipse max %s: diff %s, want within ±30m",
			nm.date.UTC().Format(time.RFC3339), eclMax.Format(time.RFC3339), diff)
	}
}

// Waldo takes a civil moment, so it must read the ephemeris in Universal
// Time. The Moon moves about half an arcsecond a second, so a position read
// on Terrestrial Time (about 69 seconds apart in 2026) is visibly different.
func TestWaldo_UsesUniversalTime(t *testing.T) {
	requireEphemeris(t)
	when := time.Date(2026, 1, 26, 4, 47, 0, 0, time.UTC)
	jd := *julian(when)
	got, err := Waldo(when, swephgo.SeMoon, swephgo.SeflgSwieph)
	if err != nil {
		t.Fatalf("Waldo: %v", err)
	}
	position := func(tjdEt float64) float64 {
		t.Helper()
		x := make([]float64, 6)
		serr := make([]byte, 256)
		if rv := swephgo.Calc(tjdEt, swephgo.SeMoon, swephgo.SeflgSwieph, x, serr); rv == swephgo.Err {
			t.Fatalf("Calc: %s", serr)
		}
		return x[0]
	}
	const arcsecond = 1.0 / 3600
	if want := position(jd + swephgo.Deltat(jd)); math.Abs(swephgo.Difdeg2n(got[0], want)) > 0.01*arcsecond {
		t.Errorf("Moon longitude = %.6f, want %.6f (the position at this Universal Time)", got[0], want)
	}
	if early := position(jd); math.Abs(swephgo.Difdeg2n(got[0], early)) < 10*arcsecond {
		t.Errorf("Moon longitude = %.6f, the position at %.6f read as Terrestrial Time", got[0], jd)
	}
}

func TestWaldo_EphemerisError(t *testing.T) {
	requireEphemeris(t)
	_, err := Waldo(time.Date(20000, 1, 1, 0, 0, 0, 0, time.UTC), swephgo.SeSun, swephgo.SeflgSwieph)
	if err == nil {
		t.Fatal("Waldo for the year 20000 returned no error")
	}
	if strings.ContainsRune(err.Error(), 0) || err.Error() == "" {
		t.Errorf("error text is empty or NUL-padded: %q", err.Error())
	}
}

// Mars turns only every 26 months. When it has no station within the two
// years the search covers, the table must end, not gain a row built from
// the previous station. These start dates used to print such a row.
func TestPrintRetro_NoRowWithoutStation(t *testing.T) {
	requireEphemeris(t)
	useSettings(t)
	for _, year := range []int{1971, 1986, 2001, 2018, 2033, 2050, 2065} {
		start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		var buf bytes.Buffer
		if err := PrintRetro(&buf, start, start.AddDate(1, 0, 1)); err != nil {
			t.Fatalf("%d: %v", year, err)
		}
		for line := range strings.Lines(buf.String()) {
			cells := strings.Split(line, "|")
			if len(cells) != 5 || strings.TrimSpace(cells[1]) == "Planet" {
				continue
			}
			from, err1 := time.Parse(time.RFC822, strings.TrimSpace(cells[2]))
			to, err2 := time.Parse(time.RFC822, strings.TrimSpace(cells[3]))
			if err1 != nil || err2 != nil {
				t.Fatalf("%d: cannot read row %q", year, line)
			}
			if !to.After(from) {
				t.Errorf("%d: row ends at or before its start: %s", year, strings.TrimSpace(line))
			}
		}
	}
}
