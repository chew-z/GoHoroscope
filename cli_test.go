package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mshafiee/swephgo"
)

// runCLI runs the program as the command line would and returns its exit
// status and what it printed. run closes the ephemeris when it ends, so the
// ephemeris path is set again for the tests that follow.
func runCLI(t *testing.T, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	t.Cleanup(func() { swephgo.SetEphePath([]byte(swisspath)) })
	var out, errOut bytes.Buffer
	status = run(args, &out, &errOut)
	return status, out.String(), errOut.String()
}

// useSettings gives the program a valid place and zone for one test,
// whatever the environment of the test run holds.
func useSettings(t *testing.T) {
	t.Helper()
	oldLocation, oldErrLocation := location, errLocation
	oldLat, oldLon, oldErrLat, oldErrLon := lat, lon, errLat, errLon
	oldHouseSystem := houseSystem
	t.Cleanup(func() {
		location, errLocation = oldLocation, oldErrLocation
		lat, lon, errLat, errLon = oldLat, oldLon, oldErrLat, oldErrLon
		houseSystem = oldHouseSystem
	})
	location, errLocation = time.UTC, nil
	lat, lon, errLat, errLon = 52.23, 21.01, nil, nil
	houseSystem = ""
}

func TestRun_UsageErrors(t *testing.T) {
	useSettings(t)
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no command", nil, "no command given"},
		{"unknown command", []string{"-x"}, `unknown command "-x"`},
		{"bad date", []string{"-m", "notadate"}, `date "notadate"`},
		{"date split in two", []string{"-m", "2026-01-01", "12:00"}, `unexpected argument "12:00"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, stdout, stderr := runCLI(t, tt.args...)
			if status != exitUsage {
				t.Errorf("exit status = %d, want %d", status, exitUsage)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if !strings.Contains(stderr, tt.want) || !strings.Contains(stderr, usage) {
				t.Errorf("stderr = %q, want %q and the usage line", stderr, tt.want)
			}
		})
	}
}

func TestRun_BadSettings(t *testing.T) {
	_, errZone := time.LoadLocation("Invalid/Zone")
	_, errNumber := time.ParseDuration("abc") // any non-nil error
	tests := []struct {
		name  string
		spoil func()
		want  string
	}{
		{"city", func() { location, errLocation = nil, errZone }, "is not a time zone"},
		{"latitude not a number", func() { errLat = errNumber }, "LATITUDE"},
		{"latitude beyond the pole", func() { lat = 100 }, "LATITUDE"},
		{"latitude NaN", func() { lat = math.NaN() }, "LATITUDE"},
		{"longitude not a number", func() { errLon = errNumber }, "LONGITUDE"},
		{"longitude out of range", func() { lon = 200 }, "LONGITUDE"},
		{"house system", func() { houseSystem = "Bogus" }, `HOUSE_SYSTEM "Bogus" is not one of Equal, Koch,`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useSettings(t)
			tt.spoil()
			status, stdout, stderr := runCLI(t, "-h", "2026-06-21")
			if status != exitUsage {
				t.Errorf("exit status = %d, want %d", status, exitUsage)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if !strings.Contains(stderr, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.want)
			}
		})
	}
}

// Every command must fail outside the ephemeris range: status 1, the
// library's reason on stderr, and no table. The ephemeris path points at an
// empty folder, so the range is the one built into the library (to the year
// 2400 in Swiss Ephemeris 3) whatever data files this machine has.
func TestRun_EphemerisError(t *testing.T) {
	requireEphemeris(t)
	useSettings(t)
	for _, command := range []string{"-r", "-e", "-h", "-m", "-a"} {
		t.Run(command, func(t *testing.T) {
			swephgo.SetEphePath([]byte(t.TempDir()))
			status, stdout, stderr := runCLI(t, command, "3500-06-01")
			if status != exitFailure {
				t.Errorf("exit status = %d, want %d", status, exitFailure)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if !strings.HasPrefix(stderr, "horoscope: ") || strings.ContainsRune(stderr, 0) || strings.Contains(stderr, usage) {
				t.Errorf("stderr = %q, want one clean reason without the usage line", stderr)
			}
		})
	}
}

func TestRun_Success(t *testing.T) {
	requireEphemeris(t)
	useSettings(t)
	for _, command := range []string{"-r", "-e", "-h", "-m", "-a", "--retrograde", "--eclipse", "--horoscope", "--moon", "--almanac"} {
		t.Run(command, func(t *testing.T) {
			status, stdout, stderr := runCLI(t, command, "2026-06-21")
			if status != exitOK {
				t.Errorf("exit status = %d, want %d", status, exitOK)
			}
			if !strings.Contains(stdout, "+---") {
				t.Errorf("stdout has no table: %q", stdout)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want nothing", stderr)
			}
		})
	}
}

// The library cannot compute Placidus houses inside the polar circle and
// falls back to Porphyry. That must be an error, not a chart under the
// wrong name.
func TestCusps_PolarCircle(t *testing.T) {
	requireEphemeris(t)
	_, _, err := Cusps(time.Date(2026, 6, 21, 10, 0, 0, 0, time.UTC), 70, 21, "Placidus")
	if err == nil {
		t.Fatal("Cusps at latitude 70 returned no error")
	}
	if !strings.Contains(err.Error(), "polar circle") || strings.ContainsRune(err.Error(), 0) {
		t.Errorf("error = %q, want the library's reason", err.Error())
	}
}
