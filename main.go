package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/araddon/dateparse"
	_ "github.com/joho/godotenv/autoload"
	"github.com/mshafiee/swephgo"
	"github.com/scylladb/termtables"
)

var (
	city        = os.Getenv("CITY")
	houseSystem = os.Getenv("HOUSE_SYSTEM")
	location    *time.Location
	swisspath   = os.Getenv("SWISSPATH")
)

func init() {
	location, _ = time.LoadLocation(city)
	swephgo.SetEphePath([]byte(swisspath))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage horoscope -r|-e|-h|-m [date]")
		return
	}
	// Dates are read and reckoned in CITY, the zone the output is printed in,
	// not in the zone of the machine the program happens to run on.
	now := time.Now().In(location)
	if os.Args[1] == "-r" || os.Args[1] == "--retrograde" {
		if len(os.Args) < 3 {
			PrintRetro(now, now.AddDate(1, 0, 1))
		} else {
			when, err := dateparse.ParseIn(os.Args[2], location)
			if err != nil {
				log.Println(err.Error())
				return
			}
			PrintRetro(when, when.AddDate(1, 0, 1))
		}
	}

	if os.Args[1] == "-e" || os.Args[1] == "--eclipse" {
		if len(os.Args) < 3 {
			PrintEclipse(now, now.AddDate(1, 0, 1))
		} else {
			when, err := dateparse.ParseIn(os.Args[2], location)
			if err != nil {
				log.Println(err.Error())
				return
			}
			PrintEclipse(when, when.AddDate(1, 0, 1))
		}
	}

	if os.Args[1] == "-h" || os.Args[1] == "--horoscope" {
		if len(os.Args) < 3 {
			PrintHoroscope(now, houseSystem) // lat, lon is given implicite in .env
		} else {
			when, err := dateparse.ParseIn(os.Args[2], location)
			if err != nil {
				log.Println(err.Error())
				return
			}
			PrintHoroscope(when, houseSystem) // lat, lon is given implicite in .env
		}
	}
	if os.Args[1] == "-m" || os.Args[1] == "--moon" {
		if len(os.Args) < 3 {
			PrintMoons(now) // lat, lon is given implicite in .env
		} else {
			when, err := dateparse.ParseIn(os.Args[2], location)
			if err != nil {
				log.Println(err.Error())
				return
			}
			PrintMoons(when) // lat, lon is given implicite in .env
		}
	}

	defer swephgo.Close()
}

func PrintHoroscope(when time.Time, houseSystem string) {
	fmt.Printf("\n%s - lat: %.2f, lon: %.2f\n", when.In(location).Format(time.RFC822), lat, lon)
	if Cusps, Asmc, err := Cusps(when, lat, lon, houseSystem); err != nil {
		log.Println(err.Error())
		return
	} else {
		fmt.Printf("Ascendant: %.2f MC: %.2f, House system: %s\n", Asmc[0], Asmc[1], houseSystem)
		fmt.Println()
		// TODO - function
		H := Houses(Cusps)
		table1 := termtables.CreateTable()
		table1.AddHeaders("House", "Position", "Cusp", "Sign")
		for _, h := range *H {
			// fmt.Printf("%s\t%.2f\t%.2f\t%s\n", h.Number, h.DegreeUt, h.Degree, h.SignName)
			table1.AddRow(h.Number, fmt.Sprintf("%.2f", h.DegreeUt), fmt.Sprintf("%.2f", h.Degree), h.SignName)
		}
		fmt.Println(table1.Render())
		// TODO - function
		B := Bodies(when)
		table2 := termtables.CreateTable()
		table2.AddHeaders("Planet", "Position", "House", "Sign", "Aspects")
		for i, b1 := range B {
			// fmt.Printf("House %s: %s - %.2f in %s\n", getHouse(b1, H), getPlanetName(bodies[i]), rad2deg(b1), getSign(b1))
			table2.AddRow(getPlanetName(bodies[i]), fmt.Sprintf("%.2f", rad2deg(b1)), getHouse(b1, H), getSign(b1))
			for j, b2 := range B[i+1:] {
				if asp := Aspect(b1, b2); asp != "" {
					c := fmt.Sprintf("%s %s in %s", asp, getPlanetName(bodies[i+j+1]), getSign(b2))
					table2.AddRow("", "", "", "", c)
				}
			}
		}
		fmt.Println(table2.Render())
	}
}

/*
	PrintRetro - find retrograde movements

(when the movement is changing direction)
*/
func PrintRetro(start time.Time, end time.Time) {
	printRetroTo(os.Stdout, start, end)
}

func printRetroTo(w io.Writer, start time.Time, end time.Time) {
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
			if retval := RetroUt(d, ipl, iflag, &tx, &idir, &serr); retval < 0 {
				log.Printf("Retro %s: %s", planetName, strings.TrimRight(string(serr), "\x00"))
				break // skip this planet, continue with the next one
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
}

func PrintEclipse(start time.Time, end time.Time) {
	d := start
	table1 := termtables.CreateTable()
	table1.AddHeaders("Lunar Eclipse")
	for !d.After(end) {
		l, _ := LunarEclipse(d, swephgo.SeEclAlltypesLunar)
		wd := jdToUTC(&l[0])
		// fmt.Printf("Lunar eclipse: %s\t \n", jdToLocal(&l[0])) // eclipse maximum [0]
		table1.AddRow(jdToLocal(&l[0]))
		d = wd.AddDate(0, 0, 7)
	}
	d = start
	table2 := termtables.CreateTable()
	table2.AddHeaders("Solar Eclipse")
	for !d.After(end) {
		s, _ := SolarEclipse(d, swephgo.SeEclAlltypesSolar)
		wd := jdToUTC(&s[0])
		// fmt.Printf("Solar eclipse: %s\n", jdToLocal(&s[0])) // eclipse maximum [0]
		table2.AddRow(jdToLocal(&s[0]))
		d = wd.AddDate(0, 0, 7)
	}
	fmt.Println(table1.Render())
	fmt.Println(table2.Render())
}

// lunation is one row of the moon table: a new moon and the full moon after it.
type lunation struct {
	newMoon, fullMoon *Moon
}

// moonRows lists the lunations that hold every new and full moon between
// 1 January of when's year and one year and one day after when. Rows are whole:
// the first is the one whose full moon is the first after 1 January, the last
// is the one whose new moon is the last before the end.
func moonRows(when time.Time) ([]lunation, error) {
	start := time.Date(when.Year(), time.January, 1, 0, 0, 0, 0, location)
	end := when.AddDate(1, 0, 1)
	var rows []lunation
	// A lunation that began 30 days or more before 1 January has its full
	// moon before then too, so nothing earlier can belong to the table.
	for d := start.AddDate(0, 0, -30); ; {
		newMoon, fullMoon, err := moonPhase(d)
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

func PrintMoons(when time.Time) {
	rows, err := moonRows(when)
	if err != nil {
		log.Println(err.Error())
		return
	}
	table := termtables.CreateTable()
	table.AddHeaders("New Moon", "", "Full Moon", "")
	for _, row := range rows {
		table.AddRow(row.newMoon.date.Format(time.RFC822), row.newMoon.emoji,
			row.fullMoon.date.Format(time.RFC822), row.fullMoon.emoji)
	}
	fmt.Println(table.Render())
}
