package main

import (
	"testing"
	"time"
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
