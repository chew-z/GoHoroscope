package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kyokomi/emoji/v2"
	"github.com/mshafiee/swephgo"
)

// House represents an astrological house
type House struct {
	SignName string
	Degree   float64
	Number   string
	DegreeUt float64
	Bodies   []int
}

// Moon is one turning point of the Moon's lit fraction: a new or a full moon.
type Moon struct {
	date  time.Time
	phase float64 // lit fraction of the disc, 0 to 1
	emoji string
}

var (
	lat, errLat = strconv.ParseFloat(os.Getenv("LATITUDE"), 64)
	lon, errLon = strconv.ParseFloat(os.Getenv("LONGITUDE"), 64)
	signNames   = []string{"Aries", "Taurus", "Gemini", "Cancer", "Leo",
		"Virgo", "Libra", "Scorpio", "Sagittarius", "Capricorn", "Aquarius",
		"Pisces"}
	houseNames = []string{"0", "I", "II", "III", "IV", "V", "VI", "VII", "VIII",
		"IX", "X", "XI", "XII"}
	bodies = []int{
		swephgo.SeSun,
		swephgo.SeMoon,
		swephgo.SeMercury,
		swephgo.SeVenus,
		swephgo.SeMars,
		swephgo.SeJupiter,
		swephgo.SeSaturn,
		swephgo.SeUranus,
		swephgo.SeNeptune,
		swephgo.SePluto,
	}
	system = map[string]int{
		"Placidus":      int('P'),
		"Koch":          int('K'),
		"Porphyrius":    int('O'),
		"Regiomontanus": int('R'),
		"Equal":         int('E'),
		"Whole":         int('W'),
	}
)

// defaultHouseSystem is used when HOUSE_SYSTEM is not set.
const defaultHouseSystem = "Placidus"

// noStation is what RetroUt returns when the planet has no station within
// the two years it scans.
const noStation = 1

// swissError turns the message buffer of a Swiss Ephemeris call into an error.
func swissError(serr []byte) error {
	return errors.New(string(bytes.TrimRight(serr, "\x00")))
}

// Bodies returns the longitude of every planet, in radians.
func Bodies(when time.Time) ([]float64, error) {
	var b []float64
	for _, ipl := range bodies {
		x2, err := Waldo(when, ipl, swephgo.SeflgSwieph+swephgo.SeflgRadians)
		if err != nil {
			return nil, fmt.Errorf("position of %s: %w", getPlanetName(ipl), err)
		}
		b = append(b, x2[0])
	}
	return b, nil
}

/* Houses() - fill in all houses (sign, position, cusp)
 */
func Houses(cusps []float64) *[]House {
	var houses []House
	for house := 1; house <= 12; house++ {
		degreeUt := deg2rad(float64(cusps[house]))
		for i := range signNames {
			degLow := float64(i) * math.Pi / 6.0
			degHigh := float64((i + 1)) * math.Pi / 6.0
			if degreeUt >= degLow && degreeUt < degHigh {
				houses = append(houses,
					House{
						SignName: signNames[i],
						Degree:   rad2deg(degreeUt - degLow),
						Number:   houseNames[house],
						DegreeUt: rad2deg(degreeUt),
					},
				)
			}
		}
	}
	return &houses
}

// Cusps returns the house cusps and the ascendant and midheaven for a moment
// and a place. An unknown house system is a mistake in the settings, not
// Placidus. A system the library cannot compute at this latitude is an error
// too: the library then falls back to Porphyry, and a table under the wrong
// name would mislead.
func Cusps(when time.Time, lat float64, lon float64, housesystem string) ([]float64, []float64, error) {
	hsys, ok := system[housesystem]
	if !ok {
		return nil, nil, &usageError{msg: fmt.Sprintf("HOUSE_SYSTEM %q is not one of %s",
			housesystem, strings.Join(slices.Sorted(maps.Keys(system)), ", "))}
	}
	cusps := make([]float64, 13)
	asmc := make([]float64, 10)
	cuspSpeed := make([]float64, 13)
	asmcSpeed := make([]float64, 10)
	serr := make([]byte, 256)
	julianDay := julian(when)
	swephgo.SetTopo(lat, lon, 0)
	if eclflag := swephgo.HousesEx2(*julianDay, 0, lat, lon, hsys, cusps, asmc, cuspSpeed, asmcSpeed, serr); eclflag == swephgo.Err {
		return nil, nil, fmt.Errorf("%s houses at latitude %.2f: %w", housesystem, lat, swissError(serr))
	}
	return cusps, asmc, nil
}

/*
	Aspect() returns an aspect of two celectial bodies if any

or empty string
*/
func Aspect(body1 float64, body2 float64) string {
	aspect := ""
	angle := smallestSignedAngleBetween(body1, body2)
	if math.Abs(angle) < deg2rad(10.0) {
		aspect = "Conjunction"
	}
	if math.Abs(angle-math.Pi) < deg2rad(10.0) {
		aspect = "Opposition"
	}
	if math.Abs(angle-2.0*math.Pi/3.0) < deg2rad(8.0) {
		aspect = "Trine"
	}
	if math.Abs(angle-math.Pi/2.0) < deg2rad(6.0) {
		aspect = "Square"
	}
	if math.Abs(angle-math.Pi/3.0) < deg2rad(4.0) {
		aspect = "Sextile"
	}
	if math.Abs(angle-5.0*math.Pi/6.0) < deg2rad(2.0) {
		aspect = "Quincunx"
	}
	if math.Abs(angle-math.Pi/6.0) < deg2rad(1.0) {
		aspect = "Semi-sextile"
	}
	return aspect
}

/*
What is the phase (illumination) of a planet?
https://groups.io/g/swisseph/message/7327

when is Universal Time, so this calls swe_pheno_ut. swe_pheno expects
Terrestrial Time and would answer for a moment about 69 seconds earlier.
*/
func Phase(when time.Time, planet int) (float64, error) {
	julianDay := julian(when)
	iflag := swephgo.SeflgSwieph // use SWISSEPH ephemeris, default
	attr := make([]float64, 20)
	serr := make([]byte, 256)
	if eclflag := swephgo.PhenoUt(*julianDay, planet, iflag, attr, serr); eclflag == swephgo.Err {
		return 0.0, swissError(serr)
	}
	/*
		attr[0] = phase angle (Earth-planet-sun)
		attr[1] = phase (illumined fraction of disc)
	*/
	return attr[1], nil
}

// Waldo returns where a planet is at the moment when: longitude, latitude,
// distance, and the speed of each. julian gives Universal Time, so the
// position comes from CalcUt; Calc would read the same number as Terrestrial
// Time and return the position about a minute early.
func Waldo(when time.Time, planet int, iflag int) ([]float64, error) {
	julianDay := julian(when)
	x2 := make([]float64, 6)
	serr := make([]byte, 256)
	if eclflag := swephgo.CalcUt(*julianDay, planet, iflag, x2, serr); eclflag == swephgo.Err {
		return x2, swissError(serr)
	}
	return x2, nil
}

// RetroUt finds the next station of planet ipl after start: the moment its
// longitude stops and turns. It stores the Julian day in Universal Time in
// jdx and the direction after the station in idir (1 direct, -1 retrograde).
// It follows swe_next_direction_change in the Swiss Ephemeris.
func RetroUt(start time.Time, ipl int, iflag int, jdx *float64, idir *int, serr *[]byte) int {
	// x2 := make([]float64, 6)
	if iflag&swephgo.SeflgRadians != 0 {
		copy(*serr, "Retro: SeflgRadians is unsupported; use degree-based flags")
		return -1
	}
	var tx float64
	jd_step := 1.0
	jd0 := *julian(start) // UT, like every sample Waldo takes below
	start = bod(start)

	// Default (fallback) seed — used if prior-day samples unavailable
	xCur, errCur := Waldo(start, ipl, iflag)
	if errCur != nil {
		copy(*serr, "Retro: ephemeris failure at start: "+errCur.Error())
		return -1
	}
	y0 := xCur[0]
	y1 := xCur[0]

	// Try to seed with two real prior days — eliminates the y0=y1 degeneracy
	if x0, err0 := Waldo(start.AddDate(0, 0, -2), ipl, iflag); err0 == nil {
		if x1, err1 := Waldo(start.AddDate(0, 0, -1), ipl, iflag); err1 == nil {
			y0 = x0[0]
			y1 = x1[0]
		}
	}
	end := start.AddDate(2, 0, 1) // look ahead up to 2 years and 1 day
	// position is the longitude at a moment of the scan. A failure is kept in
	// scanErr and ends the search; the samples after it are not used.
	var scanErr error
	position := func(when time.Time) float64 {
		x, err := Waldo(when, ipl, iflag)
		if err != nil && scanErr == nil {
			scanErr = err
		}
		return x[0]
	}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		// The scan axis must use the same conversion as Waldo, julian: both are
		// then Universal Time and the vertex of the parabola is the station's
		// UT. An inline local-as-UT Julday here would shift every -r row by
		// the zone offset.
		jd := *julian(d)
		y2 := position(d)
		if scanErr != nil {
			copy(*serr, "Retro: ephemeris failure in the scan: "+scanErr.Error())
			return -1
		}
		// get parabola y = ax^2  + bx + c  and derivative y' = 2ax + b
		d1 := swephgo.Difdeg2n(y1, y0)
		d2 := swephgo.Difdeg2n(y2, y1)
		y0 = y1 // for next step
		y1 = y2
		b := (d1 + d2) / 2
		a := (d2 - d1) / 2
		if a == 0 {
			continue // curve is flat
		}
		tx = -b / a / 2.0 // time when derivative is zer0
		if tx < -1 || tx > 1 {
			continue
		}
		*jdx = jd - jd_step + tx*jd_step
		if *jdx-jd0 < 30.0/1440 {
			continue // ignore if within 30 minutes of start moment
		}
		// This is where magic happens
		for jd_step > 2/1440.0 {
			jd_step /= 2
			t1 := *jdx
			t0 := t1 - jd_step
			t2 := t1 + jd_step
			y0 = position(jdToUTC(&t0))
			y1 = position(jdToUTC(&t1))
			y2 = position(jdToUTC(&t2))
			if scanErr != nil {
				copy(*serr, "Retro: ephemeris failure in the scan: "+scanErr.Error())
				return -1
			}
			d1 = swephgo.Difdeg2n(y1, y0)
			d2 = swephgo.Difdeg2n(y2, y1)
			b = (d1 + d2) / 2
			a = (d2 - d1) / 2
			if a == 0 {
				continue
			} // curve is flat
			tx = -b / a / 2.0 // time when derivative is zer0
			if tx < -1 || tx > 1 {
				continue
			}
			*jdx = t1 + tx*jd_step
			tdiff := math.Abs(*jdx - t1)
			if tdiff < 1/86400.0 { // precision up to 1 minute
				break
			}
		}
		// Probe planetary motion ±1 day around the converged candidate to
		// classify direction reliably and reject numerical artifacts.
		//
		// The bisection's micro-curvature `a` has random sign for slow-moving
		// bodies (e.g. Pluto), so its sign cannot be trusted. Instead, sample
		// longitude at jdx-1d, jdx, jdx+1d and compute signed velocities:
		//   vBefore = pos(jdx) - pos(jdx-1d)   (motion entering the candidate)
		//   vAfter  = pos(jdx+1d) - pos(jdx)   (motion leaving the candidate)
		//
		// A real station reverses direction → opposite signs. A "spurious
		// vertex" inside continuous motion (numerical artifact, common for
		// Pluto inside its retrograde) → same signs; skip past it and resume
		// scanning instead of misreporting it as a station.
		tStation := *jdx
		tProbeBefore := tStation - 1.0
		tProbeAfter := tStation + 1.0
		xStation, errS := Waldo(jdToUTC(&tStation), ipl, iflag)
		xBefore, errB := Waldo(jdToUTC(&tProbeBefore), ipl, iflag)
		xAfter, errA := Waldo(jdToUTC(&tProbeAfter), ipl, iflag)
		if errS != nil || errB != nil || errA != nil {
			msg := "Retro: direction probe out of ephemeris range"
			if errS != nil {
				msg += "; station: " + errS.Error()
			}
			if errB != nil {
				msg += "; before: " + errB.Error()
			}
			if errA != nil {
				msg += "; after: " + errA.Error()
			}
			copy(*serr, msg)
			return -1
		}
		vBefore := swephgo.Difdeg2n(xStation[0], xBefore[0])
		vAfter := swephgo.Difdeg2n(xAfter[0], xStation[0])

		sameSign := (vBefore > 0 && vAfter > 0) || (vBefore < 0 && vAfter < 0)
		if sameSign || vAfter == 0 {
			// Spurious vertex — no real direction change. Advance past it and
			// re-seed daily-scan state so the outer loop can find the next
			// real station. Use day-aligned arithmetic on `d` (preserving the
			// 00:00 alignment from `bod(start)`) so subsequent iterations keep
			// strict 1-day spacing required by the parabolic fit. The for-clause
			// adds another day after `continue`, so re-seed y0/y1 at d-1 and d:
			// the next iteration will observe y2=Waldo(d+1), giving uniform
			// 1-day gaps for d1 and d2.
			d = d.AddDate(0, 0, 2)
			jd_step = 1.0
			r0, e0 := Waldo(d.AddDate(0, 0, -1), ipl, iflag)
			r1, e1 := Waldo(d, ipl, iflag)
			if e0 != nil || e1 != nil {
				// Bisection clobbered y0/y1; without a successful reseed, leaving
				// them stale paired with the advanced `d` would corrupt the next
				// parabolic fit. Surface the ephemeris boundary as a hard error
				// matching the warmup pattern.
				msg := "Retro: reseed after spurious-vertex skip failed"
				if e0 != nil {
					msg += "; d-1: " + e0.Error()
				}
				if e1 != nil {
					msg += "; d: " + e1.Error()
				}
				copy(*serr, msg)
				return -1
			}
			y0 = r0[0]
			y1 = r1[0]
			continue
		}

		if vAfter > 0 {
			*idir = 1
		} else {
			*idir = -1
		}
		return 0
	}

	return noStation
}

/* SolarEclipse() find nearest solar eclipse
 */
func SolarEclipse(when time.Time, ifltype int) ([]float64, error) {
	julianDay := julian(when)
	x2 := make([]float64, 10)
	attr := make([]float64, 20)
	geopos := make([]float64, 10)
	serr := make([]byte, 256)
	method := swephgo.SeflgSwieph
	var eclflag int32
	tjdStart := *julianDay
	/* find next eclipse anywhere on Earth */
	if eclflag = swephgo.SolEclipseWhenGlob(tjdStart, method, ifltype, x2, 0, serr); eclflag == swephgo.Err {
		return x2, swissError(serr)
	}
	/* the time of the greatest eclipse has been returned in tret[0];
	 * now we can find geographical position of the eclipse maximum */
	tjdStart = x2[0]
	if eclflag = swephgo.SolEclipseWhere(tjdStart, method, geopos, attr, serr); eclflag == swephgo.Err {
		return x2, swissError(serr)
	}
	/* the geographical position of the eclipse maximum is in geopos[0] and geopos[1];
	 * now we can calculate the four contacts for this place. The start time is chosen
	 * a day before the maximum eclipse: */
	tjdStart = x2[0] - 1
	if eclflag = swephgo.SolEclipseWhenLoc(tjdStart, method, geopos, x2, attr, 0, serr); eclflag == swephgo.Err {
		return x2, swissError(serr)
	}
	/* now x2[] contains the following values:
	 * x2[0] = time of greatest eclipse (Julian day number)
	 * x2[1] = first contact
	 * x2[2] = second contact
	 * x2[3] = third contact
	 * x2[4] = fourth contact */
	// Convert ecclipse back to Gregorian date
	return x2, nil
}

/*
search for any lunar eclipse, no matter which type
ifltype = 0;
search a total lunar eclipse
ifltype = SE_ECL_TOTAL;
search a partial lunar eclipse
ifltype = SE_ECL_PARTIAL;
search a penumbral lunar eclipse
ifltype = SE_ECL_PENUMBRAL;
*/
func LunarEclipse(when time.Time, eclType int) ([]float64, error) {
	julianDay := julian(when)
	// Fixed length array with results for eclipse calculation - so this is output
	x2 := make([]float64, 10)
	serr := make([]byte, 256)
	// Look for total eclipe for given julian date
	// method - 0 simple, 2 Swiss etc. look backward - No
	method := swephgo.SeflgSwieph
	backward := bool2int(false)
	if eclflag := swephgo.LunEclipseWhen(*julianDay, method, eclType, x2, backward, serr); eclflag == swephgo.Err {
		return x2, swissError(serr)
	}
	return x2, nil
}

func getPlanetName(ipl int) string {
	pN := make([]byte, 15)
	swephgo.GetPlanetName(ipl, pN)
	pN = bytes.Trim(pN, "\x00") // to get rid of trailing NUL characters
	planetName := string(pN)
	return planetName
}

/*
	getHouse() get house for longitude in radians

given houses cusps
*/
func getHouse(rad float64, houses *[]House) string {
	for i := range *houses {
		degLow := deg2rad((*houses)[i].DegreeUt)
		var degHigh float64
		if i == len(*houses)-1 {
			degHigh = deg2rad((*houses)[0].DegreeUt)
		} else {
			degHigh = deg2rad((*houses)[i+1].DegreeUt)
		}
		// log.Printf("i: %d rad: %.2f degLow: %.2f degHigh: %.2f", i, rad, degLow, degHigh)
		if degHigh < degLow {
			// degHigh += 2.0 * math.Pi
			// log.Printf("degLow: %.2f degHigh: %.2f", degLow, degHigh)
			if (rad >= degLow && rad <= 2.0*math.Pi) || (rad >= 0.0 && rad <= degHigh) {
				// log.Println((*houses)[i].Number)
				return (*houses)[i].Number
			}
		}
		if rad >= degLow && rad <= degHigh {
			// log.Println((*houses)[i].Number)
			return (*houses)[i].Number
		}
	}
	return (*houses)[0].Number
}

/* getSign() - cast longitude in radians to zodiac sign name
 */
func getSign(rad float64) string {
	for i, sign := range signNames {
		degLow := float64(i) * math.Pi / 6.0
		degHigh := float64((i + 1)) * math.Pi / 6.0
		if rad >= degLow && rad <= degHigh {
			return sign
		}
	}
	return ""
}

// moonFinder finds the next new moon (full false) or full moon (full true)
// after a moment. The event has two definitions: nextMoonExtreme times it by
// the lit fraction of the disc, nextSyzygy by longitude as almanacs do.
type moonFinder func(after time.Time, full bool) (*Moon, error)

// moonPhase finds the next new moon after start and the full moon that
// follows it, from any starting phase.
func moonPhase(start time.Time, find moonFinder) (*Moon, *Moon, error) {
	newMoon, err := find(start, false)
	if err != nil {
		return nil, nil, err
	}
	fullMoon, err := find(newMoon.date, true)
	if err != nil {
		return nil, nil, err
	}
	return newMoon, fullMoon, nil
}

// nextMoonExtreme finds the first turning point of the Moon's lit fraction
// after the given moment: the greatest (full moon) or the least (new moon).
//
// It walks daily samples until one lies beyond both its neighbors, which
// brackets a turning point within a day either side, and refines that to the
// minute. Seeing the light turn is what makes the starting phase irrelevant:
// a rise alone says nothing when the Moon is already waxing. A turning point
// at or before the given moment is passed over, so the answer is always the
// next one.
func nextMoonExtreme(after time.Time, full bool) (*Moon, error) {
	const day = 24 * time.Hour
	// Same-kind turning points are at most 29.9 days apart, and the sample
	// that brackets one is less than a day from it.
	const maxDays = 32
	mid := after.Truncate(time.Minute)
	prev, err := moonLight(mid.Add(-day))
	if err != nil {
		return nil, err
	}
	current, err := moonLight(mid)
	if err != nil {
		return nil, err
	}
	for range maxDays {
		next, err := moonLight(mid.Add(day))
		if err != nil {
			return nil, err
		}
		if beyond(current, prev, full) && !beyond(next, current, full) {
			moon, err := refineMoonExtreme(mid.Add(-day), mid.Add(day), full)
			if err != nil {
				return nil, err
			}
			if moon.date.After(after) {
				return moon, nil
			}
		}
		prev, current = current, next
		mid = mid.Add(day)
	}
	return nil, fmt.Errorf("no %s within %d days of %s", moonName(full), maxDays, after.UTC().Format("2006-01-02 15:04 MST"))
}

// refineMoonExtreme narrows a window holding one turning point to a whole
// minute. It compares two samples inside the window and drops the outer third
// beside the worse one; the turning point cannot be there. Comparing the
// window's ends instead can drop the half that holds it.
func refineMoonExtreme(lo, hi time.Time, full bool) (*Moon, error) {
	for lo.Before(hi) {
		third := (hi.Sub(lo) / 3).Truncate(time.Minute)
		left, right := lo.Add(third), hi.Add(-third)
		a, err := moonLight(left)
		if err != nil {
			return nil, err
		}
		b, err := moonLight(right)
		if err != nil {
			return nil, err
		}
		if beyond(b, a, full) {
			lo = left.Add(time.Minute)
		} else {
			hi = right.Add(-time.Minute)
		}
	}
	phase, err := moonLight(lo)
	if err != nil {
		return nil, err
	}
	return &Moon{
		date:  lo,
		phase: phase,
		emoji: emoji.Sprintf("%s", moonEmoji(moonName(full))),
	}, nil
}

// nextSyzygy finds the next new or full moon after the given moment as
// almanacs define it: the Moon's apparent geocentric ecliptic longitude equals
// the Sun's (new moon) or lies opposite it (full moon). The time is rounded
// to the nearest minute, as published times are.
//
// The Moon gains 11 to 15 degrees a day on the Sun, so its lead over the
// event, read between -180 and 180 degrees, rises steadily and passes zero
// once per lunation. Daily samples find the day on which the lead turns from
// negative to positive; halving that day finds the second. Where the lead
// wraps from 180 to -180 the sign turns the other way, so the opposite event
// is never taken for the wanted one.
func nextSyzygy(after time.Time, full bool) (*Moon, error) {
	const day = 24 * time.Hour
	const maxDays = 32 // same-kind events are at most 29.9 days apart
	lo := after
	behind, err := moonLead(lo, full)
	if err != nil {
		return nil, err
	}
	for range maxDays {
		hi := lo.Add(day)
		ahead, err := moonLead(hi, full)
		if err != nil {
			return nil, err
		}
		if behind < 0 && ahead >= 0 {
			moon, err := refineSyzygy(lo, hi, full)
			if err != nil {
				return nil, err
			}
			// Rounding to the minute can land on the given moment itself.
			if moon.date.After(after) {
				return moon, nil
			}
		}
		lo, behind = hi, ahead
	}
	return nil, fmt.Errorf("no %s within %d days of %s", moonName(full), maxDays, after.UTC().Format("2006-01-02 15:04 MST"))
}

// refineSyzygy narrows a window in which the Moon's lead turns positive to
// a tenth of a second and rounds that to the minute.
func refineSyzygy(lo, hi time.Time, full bool) (*Moon, error) {
	for hi.Sub(lo) > 100*time.Millisecond {
		mid := lo.Add(hi.Sub(lo) / 2)
		lead, err := moonLead(mid, full)
		if err != nil {
			return nil, err
		}
		if lead < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	date := hi.Round(time.Minute)
	phase, err := moonLight(date)
	if err != nil {
		return nil, err
	}
	return &Moon{
		date:  date,
		phase: phase,
		emoji: emoji.Sprintf("%s", moonEmoji(moonName(full))),
	}, nil
}

// moonLead is how far the Moon is past the new moon (or, with full, past the
// full moon) in degrees of ecliptic longitude, from -180 to 180.
func moonLead(when time.Time, full bool) (float64, error) {
	at := when.UTC().Format("2006-01-02 15:04 MST")
	sun, err := Waldo(when, swephgo.SeSun, swephgo.SeflgSwieph)
	if err != nil {
		return 0, fmt.Errorf("sun position at %s: %w", at, err)
	}
	moon, err := Waldo(when, swephgo.SeMoon, swephgo.SeflgSwieph)
	if err != nil {
		return 0, fmt.Errorf("moon position at %s: %w", at, err)
	}
	event := 0.0
	if full {
		event = 180
	}
	return swephgo.Difdeg2n(moon[0]-sun[0], event), nil
}

// moonLight is the lit fraction of the Moon's disc.
func moonLight(when time.Time) (float64, error) {
	phase, err := Phase(when, swephgo.SeMoon)
	if err != nil {
		return 0, fmt.Errorf("moon phase at %s: %w", when.UTC().Format("2006-01-02 15:04 MST"), err)
	}
	return phase, nil
}

// beyond reports whether lit fraction a is further toward the wanted turning
// point than b: brighter for a full moon, darker for a new one.
func beyond(a, b float64, full bool) bool {
	if full {
		return a > b
	}
	return a < b
}

func moonName(full bool) string {
	if full {
		return "Full Moon"
	}
	return "New Moon"
}
