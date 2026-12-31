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
[GoHoroscopeChart](https://github.com/chew-z/GoHoroscopeChart) (README.md:7).

## Components

A flat `package main` at the repository root, three source files:

- `main.go` — CLI entry and output.
  Parses `horoscope -r|-e|-h|-m [date]` (main.go:30-86),
  dates via `dateparse.ParseIn` in the `CITY` zone, and renders `termtables` tables
  in `PrintHoroscope`, `printRetroTo`, `PrintEclipse`, `PrintMoons`.
- `astro.go` — Swiss Ephemeris wrappers and domain logic:
  `Bodies`, `Houses`, `Cusps`, `Aspect`, `Phase`, `Waldo` (planet position),
  `Retro`/`RetroUt` (station finding by parabolic fit plus bisection
  and velocity probes, astro.go:179-352), `SolarEclipse`, `LunarEclipse`,
  `moonPhase` and `moonExtreme` (astro.go:470-519), and the sign/house/planet-name lookups.
- `utils.go` — Julian-day conversions (`jdToUTC`, `jdToLocal`, `julian`),
  angle helpers, `moonEmoji`.
- `astro_test.go` — retrograde, Julian day and eclipse regression tests.
- `moon_test.go` — moon search and table tests, including a 1990–2040 sweep.
  Ephemeris tests skip when `SWISSPATH` is unset (astro_test.go:14-19).
- `utils_test.go` — `bod` returns midnight in `CITY`; needs no ephemeris.

All ephemeris math goes through `github.com/mshafiee/swephgo`,
a cgo wrapper around the Swiss Ephemeris C library (`libswe`).

## Which event `-m` reports

`-m` prints the moment the Moon's lit fraction is least (new moon) and greatest (full moon).
This is a choice, not an approximation of something else.

`moonPhase` looks for a daily sample of `Phase` lower than its neighbors,
then keeps the first refined minimum after the search start. The next maximum
falls 13–16 days after that minimum. For both events `moonExtreme` compares
samples at the inner thirds of the window to narrow it to a single minute.

`moonRows` (main.go:221-237) starts on 1 October of the previous year and
resumes each search at the preceding full moon. It keeps whole pairs from the
first full moon after 1 January through the last new moon no later than one
year and one day after the requested date.

Almanacs define the same two events differently:
as the moment the Moon's ecliptic longitude equals the Sun's, or differs from it by 180°.
The two definitions give different times, and the gap depends on the Moon's latitude:
up to about 35 minutes either way over 1990–2040.
So `-m` times are not expected to match a published moon calendar to the minute.
A solar or lunar eclipse maximum is close to the lit-fraction moment, which is why `-m` and `-e` agree.

Only the lit-fraction definition is implemented.
Offering the almanac definition as a second mode is open; see [OPEN_ITEMS.md](OPEN_ITEMS.md).

## Data flow

`main` reads configuration from the environment at startup
(`init`, main.go:24-27: timezone and ephemeris path),
dispatches on the flag to a `Print*` function,
which converts the date to a Julian day (`julian`, utils.go:29-38),
calls swephgo, converts results back to `time.Time`
(`jdToUTC`, utils.go:12-22), and prints a table to stdout.
`printRetroTo` takes an `io.Writer` so tests can capture its output
(main.go:135).

## Data model

None. No database, no persistence; every run computes from the ephemeris.
Input is the command line plus environment variables; output is stdout tables.

## Configuration

Environment variables, read once at startup; `.env` is autoloaded
via `godotenv/autoload` (main.go:12):

- `CITY` — IANA timezone name, e.g. `Europe/Warsaw` (main.go:18).
- `LATITUDE`, `LONGITUDE` — decimal degrees (astro.go:34-35).
- `HOUSE_SYSTEM` — one of Placidus, Koch, Porphyrius, Regiomontanus,
  Equal, Whole (astro.go:53-60).
- `SWISSPATH` — directory of Swiss Ephemeris data files (main.go:21).

Build-time configuration lives in `Taskfile.yml`:
`LIBSWE_LIBDIR` (where the linker finds `libswe.so`),
`LIBSWE_ABS_PATH` (the runtime path rewritten into the binary with
`install_name_tool`), and `INSTALL_DIR` for `task install`.
The library itself is not in the repository; see GOLANG.md for the setup.
