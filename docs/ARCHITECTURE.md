---
title: GoHoroscope architecture
date: 2026-12-31
status: active
tags: [architecture]
---

# GoHoroscope architecture

> How the system is built, as verified against the code.
> Current health lives in [STATUS.md](STATUS.md); unresolved work in [OPEN_ITEMS.md](OPEN_ITEMS.md).

## What the system does

A terminal astrology tool: one binary, `horoscope`, prints birth charts
(houses, planets, aspects), retrograde periods, solar and lunar eclipses,
and new/full moon times for a given date.
It is a personal CLI, not a service — no network, no database.
The HTTP/chart sibling lives in a separate repository,
[GoHoroscopeChart](https://github.com/chew-z/GoHoroscopeChart) (README.md:8).

## Components

A flat `package main` at the repository root: three source files and four test files.

- `main.go` — CLI entry and output.
  `main` only calls `run` (main.go:55-70), which returns the exit status;
  `dispatch` (main.go:74-110) reads `horoscope -r|-e|-h|-m|-a [date]`,
  dates via `dateparse.ParseIn` in the `CITY` zone,
  and calls `PrintHoroscope`, `PrintRetro`, `PrintEclipse` or `PrintMoons`,
  which render `termtables` tables to the writer they are given.
- `astro.go` — Swiss Ephemeris wrappers and domain logic:
  `Bodies`, `Houses`, `Cusps`, `Aspect`, `Phase`, `Waldo` (planet position),
  `RetroUt` (station finding by parabolic fit plus bisection
  and velocity probes, astro.go:210-386), `SolarEclipse`, `LunarEclipse`,
  the two moon searches (`nextMoonExtreme` and `nextSyzygy`, astro.go:506-682),
  and the sign/house/planet-name lookups.
- `utils.go` — Julian-day conversions (`jdToUTC`, `jdToLocal`, `julian`),
  `bod` (midnight in `CITY`), angle helpers, `moonEmoji`.
- `astro_test.go` — retrograde, planet position, Julian day and eclipse regression tests.
- `moon_test.go` — moon search and table tests: the time scale, any starting phase,
  an ephemeris failure, a 1990–2040 sweep, and the almanac search against published times.
- `cli_test.go` — exit statuses and messages of `run` for every command, bad input and bad settings.
- `utils_test.go` — `bod` returns midnight in `CITY`; needs no ephemeris.

Ephemeris tests skip when `SWISSPATH` is unset (astro_test.go:14-19).

All ephemeris math goes through `github.com/mshafiee/swephgo`,
a cgo wrapper around the Swiss Ephemeris C library (`libswe`).
The library is version 3.02.00, which has the ephemeris for the years 1200 to 2400 built in;
[STATUS.md](STATUS.md) says how it was built.

## Time scale

Every moment the program handles is Universal Time: `julian` (utils.go:29-38) returns a UT Julian day.
The ephemeris is therefore asked through its UT calls,
`swe_calc_ut` in `Waldo` (astro.go:196-204) and `swe_pheno_ut` in `Phase` (astro.go:177-190).
The plain calls read the same number as Terrestrial Time, which is about 69 seconds ahead in 2026,
and would return every position that much early.

## New and full moon: two definitions

`-m` and `-a` print the same table of new and full moons, timed by two definitions.
Both are offered because both are right for different uses.

`-m` prints the moment the Moon's lit fraction is least (new moon) and greatest (full moon).
A solar or lunar eclipse maximum is close to that moment, which is why `-m` and `-e` agree.

`-a` prints the moment the Moon's apparent geocentric ecliptic longitude equals the Sun's (new moon)
or lies opposite it (full moon).
That is the almanac definition, so `-a` agrees with a published moon calendar within a minute.

The two give different times, and the gap depends on the Moon's latitude:
up to about 35 minutes either way over 1990–2040.

A `moonFinder` (astro.go:506) is a function that finds the next new or full moon after a moment.
`PrintMoons` and `moonRows` take one, so both definitions share the table and its bounds.
`moonPhase` (astro.go:510-520) is the next new moon, then the next full moon after it.

`nextMoonExtreme` (astro.go:531-563), behind `-m`, finds a turning point of the lit fraction.
It walks forward a day at a time until a daily sample of `Phase` lies beyond both its neighbors:
lower for a new moon, higher for a full moon.
That brackets the turning point within a day either side, whatever phase the walk started in.
`refineMoonExtreme` (astro.go:569-596) then narrows the bracket to one minute
by comparing two samples inside it and dropping the outer third on the losing side.
The walk goes on if the refined moment is not after the start.

`nextSyzygy` (astro.go:609-636), behind `-a`, finds a zero crossing.
`moonLead` (astro.go:667-682) is how far the Moon is past the event in longitude, from -180° to 180°;
it rises by 11° to 15° a day and passes zero once per lunation.
The search samples it daily until it turns from negative to positive,
and `refineSyzygy` (astro.go:640-663) halves that day down to a tenth of a second and rounds to the minute.
Where the lead wraps from 180° to -180° the sign turns the other way,
so the opposite event is never taken for the wanted one.

`moonRows` (main.go:277-297) starts 30 days before 1 January
and resumes each search at the preceding full moon.
It keeps whole pairs from the first full moon after 1 January
through the last new moon no later than one year and one day after the requested date.

## Errors and exit status

`run` (main.go:55-70) returns 0 on success,
1 when a computation fails (a date outside the ephemeris range, a house system that cannot be computed
at the latitude),
and 2 when the command line or a setting is wrong (`usageError`, main.go:29-32):
no command, an unknown command, an unreadable date, an extra argument,
or a bad `CITY`, `LATITUDE`, `LONGITUDE` or `HOUSE_SYSTEM`.
The reason goes to standard error, with the usage line for a command-line mistake.

Each `Print*` function computes everything before it prints, and returns the first error.
So a failed command prints no table: a table with rows missing would read like a complete one.
Ephemeris errors carry the library's own message (`swissError`, astro.go:73-75).

`RetroUt` keeps the C convention of the routine it follows: a negative return and a message buffer.
It returns `noStation` (astro.go:70) when a planet has no station within the two years it scans;
`PrintRetro` then ends that planet's rows.

## Data flow

`init` reads the timezone and the ephemeris path from the environment (main.go:44-47).
`main` passes the arguments to `run`, and `dispatch` picks a `Print*` function by the flag.
That function converts the date to a Julian day (`julian`, utils.go:29-38),
calls swephgo, converts results back to `time.Time`
(`jdToUTC`, utils.go:12-22), and writes a table to the `io.Writer` it was given:
standard output in the program, a buffer in tests.

## Data model

None. No database, no persistence; every run computes from the ephemeris.
Input is the command line plus environment variables; output is stdout tables.

## Configuration

Environment variables, read once at startup; `.env` is autoloaded
via `godotenv/autoload` (main.go:13):

- `CITY` — IANA timezone name, e.g. `Europe/Warsaw` (main.go:37).
  Unset means UTC; a name that is not a timezone is an error.
- `LATITUDE`, `LONGITUDE` — decimal degrees (astro.go:36-37).
  Only `-h` needs them, and it refuses to run when either is missing, not a number,
  or outside ±90° and ±180°.
- `HOUSE_SYSTEM` — one of Placidus, Koch, Porphyrius, Regiomontanus,
  Equal, Whole (astro.go:55-62). Unset means Placidus; any other value is an error.
- `SWISSPATH` — directory of Swiss Ephemeris data files (main.go:41).
  Optional: only dates outside 1200–2400 need files.

Build-time configuration lives in `Taskfile.yml`:
`LIBSWE_LIBDIR` (where the linker finds `libswe.so`),
`LIBSWE_ABS_PATH` (the runtime path rewritten into the binary with
`install_name_tool`), and `INSTALL_DIR` for `task install`.
The library itself is not in the repository; see GOLANG.md for the setup.
