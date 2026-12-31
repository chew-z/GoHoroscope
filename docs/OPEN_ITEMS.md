---
title: GoHoroscope open items
date: 2026-12-30
status: active
tags: [open-items]
---

# Open items

> Everything still unresolved: verified defects, debt, and decisions waiting on a human.
> Current state lives in [STATUS.md](STATUS.md).
> Resolved items move to docs/retired/ or are deleted; this file lists only what is open.

## Decisions waiting on a human

- 2026-12-30 — `SWISSPATH` points at `/usr/local/share/sweph/ephe`, which does
  not exist; the ephemeris files are in `~/Projekty/Astro/ephe`.
  Point the shell variable (or a `.env`) there, or copy the files to the
  expected location? Until then, runs use the Moshier fallback. User decides.
- 2026-12-30 — Freehand works from a GitHub clone in a container, and
  `libswe.so` is not in the repository, so `go build`/`go test` cannot link
  there. Limit Freehand tasks to changes it cannot test, or add a way to
  build libswe in the clone? (From the scaffold seeding notes.) User decides.
- 2026-12-30 — The project has no database, but the scaffold's
  `database-exploration` skill and the `postgres` MCP entry are deployed here.
  Prune them, or keep them for cross-project database work from this session?
  User decides.
- 2026-12-31 — `-m` reports the moments of least and greatest lit fraction of the Moon.
  That is a choice, not a defect (see "Which event `-m` reports" in [ARCHITECTURE.md](ARCHITECTURE.md)).
  Almanacs use the other definition, equal ecliptic longitude of Sun and Moon,
  which falls up to about 35 minutes earlier or later.
  Both may be offered: add the almanac definition as a second mode, or keep one? User decides.

## Defects

- 2026-12-30 — Invalid `CITY` crashes with a panic instead of a clean error.
  `init` ignores the `time.LoadLocation` error (main.go:25); an invalid zone
  leaves `location` nil, and `when.In(location)` panics (main.go:92).
  Reproduced: `CITY=Invalid/Zone bin/horoscope -h` →
  `panic: time: missing Location in call to Time.In`.
  (Empty `CITY` is fine — `LoadLocation("")` returns UTC.)
- 2026-12-31 — `-m` prints a full moon late when it falls less than 14 days after
  the new moon: the search window starts at new moon + 14 days (astro.go:510-511).
  The gap from least to greatest lit fraction runs from 13.9 to 15.6 days;
  when it is under 14 days the peak lies before the window and the search returns the window's start.
  69 of 738 lunations (1990–2040), up to about 2.5 hours late, median about an hour.
  The April 2027 full moon prints 21 Apr 01:27 CEST; the lit fraction peaks at 00:11 CEST.
  Decided 2026-12-31: start the search earlier.
  Tracked as [issue 5](https://github.com/chew-z/GoHoroscope/issues/5).
- 2026-12-31 — `-m` prints wrong first rows in some years.
  When the Moon is waxing on the start date, the new-moon search stops at once and
  returns the start date minus one day (astro.go:485-505).
  The next search then starts only 27 days later (main.go:229), so the error shrinks by
  about 2.5 days per row instead of clearing.
  `PrintMoons` always starts on 1 October of the previous year (main.go:224);
  the rows are wrong when the Moon is about 10 to 14 days old on that date.
  Years 1990–2040 with rows more than an hour wrong: 1991, 1999, 2002, 2010, 2018, 2021,
  2029, 2037, 2040. Reproduce: `bin/horoscope -m 2029-03-01` prints a new moon at
  16 Jan 00:06 CET; the lit fraction is least on 14 Jan at 18:12 CET.
  Tracked as [issue 6](https://github.com/chew-z/GoHoroscope/issues/6).
- 2026-12-31 — Unknown or unset `HOUSE_SYSTEM` silently computes Placidus
  (astro.go:101); unparsable `LATITUDE`/`LONGITUDE` silently become 0 (astro.go:34-35).
- 2026-12-31 — Every failure exits with status 0: bad date, unknown flag, ephemeris error.
- 2026-12-31 — `Cusps` returns an error buffer nothing fills (astro.go:104-109).
  `LATITUDE=70 bin/horoscope -h 2026-06-21` prints `Error -1` and 256 NUL bytes, twice.
- 2026-12-31 — `PrintEclipse` discards errors (main.go:197, 207):
  `bin/horoscope -e 3500-01-01` prints a row dated year 4294962583.

Evidence and measurements for the 2026-12-31 entries:
`docs/reports/2026-12-31-project-review.md` (gitignored).

## Debt

- 2026-12-30 — Ephemeris errors are discarded in scan loops:
  `Waldo` at astro.go:68, 220, 246-250 and `Phase` at astro.go:482, 491, 496,
  utils.go:63. A mid-scan failure silently yields zeros instead of an error.
- 2026-12-30 — Pointer-to-slice API: `Houses` returns `*[]House` (astro.go:76)
  and `getHouse` takes `*[]House` (astro.go:426). Non-idiomatic; changing it
  touches the exported API, so it needs an explicit OK.
- 2026-12-30 — Debug logging left in `getHouse`'s fallback path (astro.go:449).
- 2026-12-30 — Unknown CLI flags do nothing silently; there is no fallback
  usage message after the flag dispatch (main.go:30-86).
- 2026-12-31 — `Waldo` and `Phase` pass Universal Time to `swephgo.Calc` and
  `swephgo.Pheno`, which expect Terrestrial Time (astro.go:173, 155): positions are
  about 69 seconds early (Moon 37 arcseconds). `RetroUt` compensates afterwards
  (astro.go:183), so a switch to `CalcUt`/`PhenoUt` must change both together.
- 2026-12-31 — Line references into `astro.go` and `utils.go` in this file's
  2026-12-30 entries and in `ARCHITECTURE.md` are up to 5 lines behind the code;
  README samples for `-h` and `-m` predate the timezone fix.
- 2026-12-30 — Dependencies are old: dateparse (2021), goMoonPhase (2021),
  scylladb/termtables (which pulls the apcera fork as an indirect dep).
  `task deps:update` exists; run it deliberately, with the gate after.
