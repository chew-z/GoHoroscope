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
- `libswe.so` is Swiss Ephemeris **3.02.00** since 2026-12-31,
  built from `github.com/aloistr/swisseph3`, tag `v3.02.00`.
  On macOS the makefile's `libswe` target fails at the link step (a Linux-only option):
  run `make libswe.a`, then link the same object files with
  `cc -shared -install_name libswe.so -o libswe.so <objects> -lm`,
  where the objects are the `SWEOBJ` list in the makefile.
  The source tree is not kept on this machine; clone the tag to rebuild.
  The 2.10.03 library is kept beside it as `libswe-2.10.03.so`.
  swephgo v1.1.0 was written for 2.10.03 and builds against 3.02.00 unchanged.

## Health

- `task check` passes: gofmt clean, `go vet` clean, golangci-lint 0 issues,
  all 24 tests pass (the 20 that need the ephemeris run because `SWISSPATH` is set in the shell;
  they skip without it, though the library no longer needs it — see OPEN_ITEMS.md).
- Test binaries load `libswe.so` through a gitignored symlink at the repo root,
  created by the `libswe:link` task that `test`, `test:short` and `cover` depend on.
- `task build` produces `bin/horoscope` with the libswe load path rewritten to
  `/usr/local/lib/libswe.so`; `task install` copies it to `~/.local/bin`.
- The ephemeris for the years 1200 to 2400 is built into the library, so no data files are needed.
  A date outside that range fails with the library's message and exit status 1.
  `SWISSPATH` is `~/Projekty/Astro/ephe` (set in `~/.zprofile`);
  the `.se1` files there are from 2.10.03, and version 3 asks for `.se3` files instead.
- Nothing is deployed; this is a personal CLI installed via `task install`.

## Recent changes

- 2026-12-31 — Swiss Ephemeris library upgraded from 2.10.03 to 3.02.00; no code change was needed.
  All 24 tests pass on it.
  Against 2.10.03 with its data files, over the 1971–2068 tables:
  `-m` 20 of 2,920 times one minute earlier, `-a` 12 of 2,920 one minute earlier,
  `-r` 123 of 2,106 one minute either way, `-e` 32 of 1,609 rows, `-h` 12 of 5,031 lines.
  `-a` still prints 46 of the 50 published new and full moons to the minute.
  `-r` was measured again against the true stations:
  Pluto's times, up to 16 minutes off before, are within a minute;
  the one-minute misses remain (OPEN_ITEMS.md).
  The figures in the entries below were measured on 2.10.03 with its built-in fallback ephemeris,
  which version 3 no longer has.
- 2026-12-31 — Three open items closed in one change.
  **Time scale:** `Waldo` asks the ephemeris in Universal Time (`swe_calc_ut`), like `Phase`.
  `-h` positions were about 69 seconds early.
  In 294 charts compared, the Moon's position changed by 0.01° in 274;
  the Sun, Mercury, Venus and Mars changed by 0.01° in 12 to 26 each, Jupiter and Saturn in 2 each,
  and one chart gained an aspect.
  `RetroUt` no longer needs its correction afterwards.
  `-r` times stay within three minutes of the old ones
  (1,515 of 1,942 unchanged over 1971–2068, not counting the seven years that lost a Mars row),
  and as close to the true stations as before.
  **Exit status:** `main` calls `run`, which returns 0, 1 for a failed computation
  and 2 for a wrong command line or setting.
  Every `Print*` function returns its error, and a failed command prints the reason and no table.
  Before, every failure exited 0, and `-e` and `-r` printed tables with garbage or missing rows.
  Invalid `CITY`, `LATITUDE`, `LONGITUDE` and `HOUSE_SYSTEM` are now reported, not silently replaced.
  **Almanac moons:** new command `-a` / `--almanac` prints new and full moons by longitude,
  as moon calendars do; `-m` is unchanged.
  Checked against the 25 phases of 2026 from the US Naval Observatory and the 25 of 2000 from AstroPixels:
  46 print the published minute and 4 the minute after.
  Of the 2,526 events in the 1971–2068 tables, 2,525 are the minute nearest the crossing
  as recomputed on the Terrestrial Time path;
  the other crossing falls within a tenth of a second of the half-minute.
  Also fixed: in 7 of those 98 years `-r` printed a Mars row ending on a nonsense date,
  because the search reported success when Mars had no station within two years.
- 2026-12-31 — The moon search behind `-m` was rewritten as one routine for both events
  (issues [5](https://github.com/chew-z/GoHoroscope/issues/5)
  and [6](https://github.com/chew-z/GoHoroscope/issues/6)).
  It brackets the turning point of the lit fraction from any starting phase,
  then narrows it to the minute from samples inside the bracket.
  `Phase` now asks the ephemeris in Universal Time, which moves the moment about a minute earlier
  (69 seconds in 2026; 42 in 1971).
  An ephemeris failure prints a message, not a table of garbage rows.
  The `goMoonPhase` dependency is gone.
  Before: about one full moon in ten was up to 2.5 hours late, some tables opened with rows wrong by days,
  and some new moons were up to 17 minutes off.
  Checked against a minute-by-minute sampling of the lit fraction:
  all 1,460 rows of the 1971–2068 tables match to the minute.
- 2026-12-31 — The date argument, the default date and the start of day are now reckoned in `CITY`,
  not in the machine's timezone
  ([issue 7](https://github.com/chew-z/GoHoroscope/issues/7)).
  `main` parses with `dateparse.ParseIn(…, location)` and takes `time.Now()` in `location`;
  `bod` returns midnight in `location`. Output is unchanged when the machine's zone equals `CITY`.
  One test added (`utils_test.go`); `task check` green.
- 2026-12-31 — Project review. `-m` reports least and greatest lit fraction by choice
  (recorded in ARCHITECTURE.md); the `-m` defects found then are fixed above.
- 2026-12-30 — Fixed the `-m` timezone bug: `julian()` (utils.go) fed local
  wall-clock fields to `swephgo.Julday`, which expects UT, so lunations printed
  1 h (CET) / 2 h (CEST) early. Now converts to UTC first.
  `Retro`'s two inline `Julday` calls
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
