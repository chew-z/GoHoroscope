---
title: GoHoroscope status
date: 2026-12-31
status: active
tags: [status]
---

# Status

> Where the project stands today.
> Design lives in [ARCHITECTURE.md](ARCHITECTURE.md); unresolved work in [OPEN_ITEMS.md](OPEN_ITEMS.md).

## Toolchain

- `go` directive: **1.27** (bumped from 1.26 on 2026-12-30; stale `toolchain go1.26.2` line removed).
- Installed: go1.27.5 darwin/arm64 — agrees with the directive.
- golangci-lint 2.16.0, go-task 3.55.0.
- cgo is required: swephgo links `libswe.so` (Swiss Ephemeris).
  The library lives outside the repo; `Taskfile.yml` carries the paths
  (`LIBSWE_LIBDIR` for linking, `LIBSWE_ABS_PATH` for runtime).

## Health

- `task check` passes: gofmt clean, `go vet` clean, golangci-lint 0 issues,
  all 14 tests pass (the 12 that need the ephemeris run because `SWISSPATH` is set in the shell;
  they skip without it).
- Test binaries load `libswe.so` through a gitignored symlink at the repo root,
  created by the `libswe:link` task that `test`, `test:short` and `cover` depend on.
- `task build` produces `bin/horoscope` with the libswe load path rewritten to
  `/usr/local/lib/libswe.so`; `task install` copies it to `~/.local/bin`.
- `SWISSPATH` points at `/usr/local/share/sweph/ephe`, which does not exist on
  this machine; the ephemeris files are in `~/Projekty/Astro/ephe`.
  Computations still run (Swiss Ephemeris falls back to the built-in Moshier
  ephemeris when files are missing) — see OPEN_ITEMS.md.
- Nothing is deployed; this is a personal CLI installed via `task install`.

## Recent changes

- 2026-12-31 — The moon search behind `-m` was rewritten as one routine for both events
  ([issue 6](https://github.com/chew-z/GoHoroscope/issues/6)).
  It brackets the turning point of the lit fraction from any starting phase,
  then narrows it to the minute from samples inside the bracket.
  `Phase` now asks the ephemeris in Universal Time, which moves the moment about a minute earlier
  (69 seconds in 2026; 42 in 1971): most printed times drop by one minute, some by none or two.
  The new moons that were up to 17 minutes off are right.
  An ephemeris failure prints a message, not a table of garbage rows.
  The `goMoonPhase` dependency is gone.
  Checked against a minute-by-minute sampling of the lit fraction:
  all 759 rows of the 1990–2040 tables match to the minute.
- 2026-12-31 — `-m` now looks for the full moon 13–16 days after the new moon
  ([issue 5](https://github.com/chew-z/GoHoroscope/issues/5)). The old 14-day
  lower bound missed early peaks, including 20 April 2027 at 22:12 UTC.
  Superseded by the entry above.
- 2026-12-31 — The date argument, the default date and the start of day are now reckoned in `CITY`,
  not in the machine's timezone
  ([issue 7](https://github.com/chew-z/GoHoroscope/issues/7)).
  `main` parses with `dateparse.ParseIn(…, location)` and takes `time.Now()` in `location`;
  `bod` returns midnight in `location`. Output is unchanged when the machine's zone equals `CITY`.
  One test added (`utils_test.go`); `task check` green.
- 2026-12-31 — Project review. `-m` reports least and greatest lit fraction by choice
  (recorded in ARCHITECTURE.md); the two `-m` defects found then are fixed above.
- 2026-12-30 — Fixed the `-m` timezone bug: `julian()` (utils.go) fed local
  wall-clock fields to `swephgo.Julday`, which expects UT, so lunations printed
  1 h (CET) / 2 h (CEST) early. Now converts to UTC first. `-m`'s 12 Aug 2026
  new moon moved 17:47 → 19:47 CEST, matching `-e`'s 19:46 eclipse; the Apr 2027
  full moon is now 21 Apr 01:27 CEST. `Retro`'s two inline `Julday` calls
  (astro.go) moved to `julian()` in lockstep so `-r` stays correct — fixing
  `julian()` alone would have shifted every `-r` row by the offset. `-e` and `-r`
  outputs unchanged; `-h` charts now cast at the true instant. Two regression
  tests added; `task check` green.
- 2026-12-30 — Scaffold init finished and repo modernized: go 1.27 bump,
  `go fix` (SplitSeq in tests), lint cleanup (13 findings to 0),
  Taskfile merged with the scaffold gate (cgo on, libswe handling kept),
  `.gitignore` aligned with the scaffold template, role docs filled,
  `.env.example` corrected to dotenv format, README typos fixed.
- 2026-05-05 — Retrograde station fixes: velocity probes filter spurious
  stations, day-aligned reseed after skips, radians rejected, in-progress
  retrogrades surfaced (commits c6bbf22, 5d0daea, 48dc192).
- 2023-07-13 and earlier — original tool, last touched before the 2026 revival.
