package main

import (
	"testing"
	"time"
)

// bod must return midnight in CITY of the day the given moment falls on there,
// whatever zone the machine is in and whatever zone the argument carries.
// Two zones are checked so that at least one differs from the machine running
// the test: the earlier version used time.Local and passed only on a match.
func TestBod_MidnightInCity(t *testing.T) {
	saved := location
	t.Cleanup(func() { location = saved })

	for _, name := range []string{"Asia/Tokyo", "America/New_York"} {
		t.Run(name, func(t *testing.T) {
			loc, err := time.LoadLocation(name)
			if err != nil {
				t.Fatalf("loading %s: %v", name, err)
			}
			location = loc
			// The same moment, handed over in UTC: it is another calendar day
			// there for Tokyo, and bod must still answer for the day in CITY.
			got := bod(time.Date(2026, time.March, 1, 3, 30, 0, 0, loc).UTC())
			want := time.Date(2026, time.March, 1, 0, 0, 0, 0, loc)
			if !got.Equal(want) {
				t.Errorf("bod = %s, want %s", got, want)
			}
		})
	}
}
