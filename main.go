package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/araddon/dateparse"
	_ "github.com/joho/godotenv/autoload"
	"github.com/mshafiee/swephgo"
	"github.com/scylladb/termtables"
)

const usage = "Usage: horoscope -r|-e|-h|-m|-a [date]"

// Exit statuses of the program.
const (
	exitOK      = 0
	exitFailure = 1 // the computation failed, for example outside the ephemeris range
	exitUsage   = 2 // the command line or the settings are wrong
)

// usageError is a mistake in how the program was called or set up, as opposed
// to a computation that failed. showUsage adds the usage line to the message.
type usageError struct {
	msg       string
	showUsage bool
}

func (e *usageError) Error() string { return e.msg }

var (
	city        = os.Getenv("CITY")
	houseSystem = os.Getenv("HOUSE_SYSTEM")
	location    *time.Location
	errLocation error
	swisspath   = os.Getenv("SWISSPATH")
)

func init() {
	location, errLocation = time.LoadLocation(city)
	swephgo.SetEphePath([]byte(swisspath))
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command and returns the exit status. Results go to stdout;
// on a failure nothing but the reason is printed, to stderr.
func run(args []string, stdout, stderr io.Writer) int {
	defer swephgo.Close()
	err := dispatch(args, stdout)
	if err == nil {
		return exitOK
	}
	_, _ = fmt.Fprintf(stderr, "horoscope: %v\n", err)
	var mistake *usageError
	if !errors.As(err, &mistake) {
		return exitFailure
	}
	if mistake.showUsage {
		_, _ = fmt.Fprintln(stderr, usage)
	}
	return exitUsage
}

// dispatch picks the command named by the first argument and runs it for the
// date in the second, or for now.
func dispatch(args []string, w io.Writer) error {
	if len(args) == 0 {
		return &usageError{msg: "no command given", showUsage: true}
	}
	var command func(when time.Time) error
	switch args[0] {
	case "-r", "--retrograde":
		command = func(when time.Time) error { return PrintRetro(w, when, when.AddDate(1, 0, 1)) }
	case "-e", "--eclipse":
		command = func(when time.Time) error { return PrintEclipse(w, when, when.AddDate(1, 0, 1)) }
	case "-h", "--horoscope":
		command = func(when time.Time) error { return PrintHoroscope(w, when, houseSystem) }
	case "-m", "--moon":
		command = func(when time.Time) error { return PrintMoons(w, when, nextMoonExtreme) }
	case "-a", "--almanac":
		command = func(when time.Time) error { return PrintMoons(w, when, nextSyzygy) }
	default:
		return &usageError{msg: fmt.Sprintf("unknown command %q", args[0]), showUsage: true}
	}
	if len(args) > 2 {
		return &usageError{msg: fmt.Sprintf("unexpected argument %q; quote a date that has spaces", args[2]), showUsage: true}
	}
	if errLocation != nil {
		return &usageError{msg: fmt.Sprintf("CITY %q is not a time zone: %v", city, errLocation)}
	}
	// Dates are read and reckoned in CITY, the zone the output is printed in,
	// not in the zone of the machine the program happens to run on.
	when := time.Now().In(location)
	if len(args) == 2 {
		parsed, err := dateparse.ParseIn(args[1], location)
		if err != nil {
			return &usageError{msg: fmt.Sprintf("date %q: %v", args[1], err), showUsage: true}
		}
		when = parsed
	}
	return command(when)
}

// checkDegrees reports a LATITUDE or LONGITUDE setting that is missing, not a
// number, or outside the limit either side of zero.
func checkDegrees(name string, value float64, parseErr error, limit float64) error {
	if parseErr != nil || math.IsNaN(value) || math.Abs(value) > limit {
		return &usageError{msg: fmt.Sprintf("%s %q is not a number between -%.0f and %.0f; set it in the environment or in .env",
			name, os.Getenv(name), limit, limit)}
	}
	return nil
}

// PrintHoroscope prints the houses and the planets for a moment at the place
// given by LATITUDE and LONGITUDE. Everything is computed before anything is
// printed, so a failure leaves no half-printed chart.
func PrintHoroscope(w io.Writer, when time.Time, houseSystem string) error {
	if err := checkDegrees("LATITUDE", lat, errLat, 90); err != nil {
		return err
	}
	if err := checkDegrees("LONGITUDE", lon, errLon, 180); err != nil {
		return err
	}
	if houseSystem == "" {
		houseSystem = defaultHouseSystem
	}
	cusps, asmc, err := Cusps(when, lat, lon, houseSystem)
	if err != nil {
		return err
	}
	B, err := Bodies(when)
	if err != nil {
		return err
	}
	H := Houses(cusps)
	table1 := termtables.CreateTable()
	table1.AddHeaders("House", "Position", "Cusp", "Sign")
	for _, h := range *H {
		table1.AddRow(h.Number, fmt.Sprintf("%.2f", h.DegreeUt), fmt.Sprintf("%.2f", h.Degree), h.SignName)
	}
	table2 := termtables.CreateTable()
	table2.AddHeaders("Planet", "Position", "House", "Sign", "Aspects")
	for i, b1 := range B {
		table2.AddRow(getPlanetName(bodies[i]), fmt.Sprintf("%.2f", rad2deg(b1)), getHouse(b1, H), getSign(b1))
		for j, b2 := range B[i+1:] {
			if asp := Aspect(b1, b2); asp != "" {
				c := fmt.Sprintf("%s %s in %s", asp, getPlanetName(bodies[i+j+1]), getSign(b2))
				table2.AddRow("", "", "", "", c)
			}
		}
	}
	_, _ = fmt.Fprintf(w, "\n%s - lat: %.2f, lon: %.2f\n", when.In(location).Format(time.RFC822), lat, lon)
	_, _ = fmt.Fprintf(w, "Ascendant: %.2f MC: %.2f, House system: %s\n", asmc[0], asmc[1], houseSystem)
	_, _ = fmt.Fprintln(w)
	_, _ = fmt.Fprintln(w, table1.Render())
	_, _ = fmt.Fprintln(w, table2.Render())
	return nil
}

// PrintRetro prints the retrograde periods of each planet between start and
// end: from the station where it turns retrograde to the one where it turns
// direct. If the search fails for any planet, no table is printed: a table
// with planets missing would read like a complete one.
func PrintRetro(w io.Writer, start time.Time, end time.Time) error {
	iflag := swephgo.SeflgSwieph
	var tx float64
	var idir int
	serr := make([]byte, 256)

	table := termtables.CreateTable()
	table.AddHeaders("Planet", "Starts", "Ends")
	for _, ipl := range bodies {
		if ipl < 2 {
			continue
		}
		planetName := getPlanetName(ipl)
		d := start
		i := 0
		prevDate := start
		for !d.After(end) {
			// find nearest change of direction
			retval := RetroUt(d, ipl, iflag, &tx, &idir, &serr)
			if retval < 0 {
				return fmt.Errorf("stations of %s: %s", planetName, strings.TrimRight(string(serr), "\x00"))
			}
			if retval == noStation {
				// No station for two years: the planet stays direct past the
				// end of the table (Mars turns only every 26 months).
				break
			}
			wd := jdToUTC(&tx)
			if i == 0 { // skip first step
				if idir > 0 && wd.After(start) {
					d1 := start.In(location).Format(time.RFC822)
					d2 := wd.In(location).Format(time.RFC822)
					table.AddRow(planetName, d1, d2)
				}
				i++
				if wd.After(start) {
					prevDate = wd // first detection is in the future — adopt as boundary
				} // else keep prevDate = start (deliberate clamp)
				next := wd.AddDate(0, 0, 7)
				if next.Before(start) {
					next = start.AddDate(0, 0, 7) // never search earlier than start+7d
				}
				d = next
				continue
			}
			// what is the vector?
			if idir > 0 {
				d1 := prevDate.In(location).Format(time.RFC822)
				d2 := wd.In(location).Format(time.RFC822)
				table.AddRow(planetName, d1, d2)
			}
			prevDate = wd
			next := wd.AddDate(0, 0, 7)
			if !next.After(d) {
				next = d.AddDate(0, 0, 7) // never go backward from current cursor
			}
			d = next
		}
	}
	_, _ = fmt.Fprintln(w, table.Render())
	return nil
}

// PrintEclipse prints the maximum of every lunar and solar eclipse from start
// until the first one after end.
func PrintEclipse(w io.Writer, start time.Time, end time.Time) error {
	d := start
	table1 := termtables.CreateTable()
	table1.AddHeaders("Lunar Eclipse")
	for !d.After(end) {
		l, err := LunarEclipse(d, swephgo.SeEclAlltypesLunar)
		if err != nil {
			return fmt.Errorf("lunar eclipse after %s: %w", d.UTC().Format("2006-01-02"), err)
		}
		wd := jdToUTC(&l[0]) // eclipse maximum
		table1.AddRow(jdToLocal(&l[0]))
		d = wd.AddDate(0, 0, 7)
	}
	d = start
	table2 := termtables.CreateTable()
	table2.AddHeaders("Solar Eclipse")
	for !d.After(end) {
		s, err := SolarEclipse(d, swephgo.SeEclAlltypesSolar)
		if err != nil {
			return fmt.Errorf("solar eclipse after %s: %w", d.UTC().Format("2006-01-02"), err)
		}
		wd := jdToUTC(&s[0]) // eclipse maximum
		table2.AddRow(jdToLocal(&s[0]))
		d = wd.AddDate(0, 0, 7)
	}
	_, _ = fmt.Fprintln(w, table1.Render())
	_, _ = fmt.Fprintln(w, table2.Render())
	return nil
}

// lunation is one row of the moon table: a new moon and the full moon after it.
type lunation struct {
	newMoon, fullMoon *Moon
}

// moonRows lists the lunations that hold every new and full moon between
// 1 January of when's year and one year and one day after when. Rows are whole:
// the first is the one whose full moon is the first after 1 January, the last
// is the one whose new moon is the last before the end. find decides what
// counts as a new or full moon, so both definitions share these bounds.
func moonRows(when time.Time, find moonFinder) ([]lunation, error) {
	start := time.Date(when.Year(), time.January, 1, 0, 0, 0, 0, location)
	end := when.AddDate(1, 0, 1)
	var rows []lunation
	// A lunation that began 30 days or more before 1 January has its full
	// moon before then too, so nothing earlier can belong to the table.
	for d := start.AddDate(0, 0, -30); ; {
		newMoon, fullMoon, err := moonPhase(d, find)
		if err != nil {
			return nil, err
		}
		if newMoon.date.After(end) {
			return rows, nil
		}
		if fullMoon.date.After(start) {
			rows = append(rows, lunation{newMoon, fullMoon})
		}
		// The next new moon is the first one after this full moon.
		d = fullMoon.date
	}
}

// PrintMoons prints the table of new and full moons, timed by find.
func PrintMoons(w io.Writer, when time.Time, find moonFinder) error {
	rows, err := moonRows(when, find)
	if err != nil {
		return err
	}
	table := termtables.CreateTable()
	table.AddHeaders("New Moon", "", "Full Moon", "")
	for _, row := range rows {
		table.AddRow(row.newMoon.date.Format(time.RFC822), row.newMoon.emoji,
			row.fullMoon.date.Format(time.RFC822), row.fullMoon.emoji)
	}
	_, _ = fmt.Fprintln(w, table.Render())
	return nil
}
