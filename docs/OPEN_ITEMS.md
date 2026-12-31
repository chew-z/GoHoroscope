---
title: GoHoroscope open items
date: 2026-12-31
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
  `libswe.so` is not in the repository.
  On 2026-12-31 it built and tested there all the same (pull request 8):
  the task description told it to build the library from the public source
  (`github.com/aloistr/swisseph`, tag `v2.10.03`, `make libswe.so`), run `go mod tidy`,
  and set `LIBRARY_PATH`, `LD_LIBRARY_PATH` and any non-empty `SWISSPATH`.
  Keep writing that recipe into each task description, or put it in the repository
  (a Taskfile task or a section of `AGENTS.md`)? User decides.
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

- 2026-12-30 — Ephemeris errors are discarded in the house lookup and the retrograde scan:
  `Waldo` at astro.go:68, 226, 252-256.
  A mid-scan failure silently yields zeros instead of an error.
  Fix as in the moon search: return the error up to the `Print…` function.
- 2026-12-30 — Pointer-to-slice API: `Houses` returns `*[]House` (astro.go:76)
  and `getHouse` takes `*[]House` (astro.go:432). Non-idiomatic; changing it
  touches the exported API, so it needs an explicit OK.
- 2026-12-30 — Debug logging left in `getHouse`'s fallback path (astro.go:455).
- 2026-12-30 — Unknown CLI flags do nothing silently; there is no fallback
  usage message after the flag dispatch (main.go:30-86).
- 2026-12-31 — `Waldo` passes Universal Time to `swephgo.Calc`, which expects
  Terrestrial Time (astro.go:175): `-h` positions are about 69 seconds early
  (Moon 37 arcseconds). `RetroUt` compensates afterwards (astro.go:185).
  Fix: switch `Waldo` to `CalcUt` and drop the `Deltat` correction in `RetroUt`
  in the same change; `-r` output must not move. `Phase` already uses `PhenoUt`.
- 2026-12-30 — Dependencies are old: dateparse (2021),
  scylladb/termtables (which pulls the apcera fork as an indirect dep).
  `github.com/mshafiee/swephgo` now redirects to `github.com/astrology-labs/swephgo`;
  check whether the module path changed before updating it.
  `task deps:update` exists; run it deliberately, with the gate after.
