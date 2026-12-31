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

- 2026-12-30 — Freehand works from a GitHub clone in a container, and
  `libswe.so` is not in the repository.
  On 2026-12-31 it built and tested there all the same (pull request 8):
  the task description told it to build the library from the public source
  (`github.com/aloistr/swisseph`, tag `v2.10.03`, `make libswe.so`), run `go mod tidy`,
  and set `LIBRARY_PATH`, `LD_LIBRARY_PATH` and any non-empty `SWISSPATH`.
  This machine now runs 3.02.00, so the recipe must name `github.com/aloistr/swisseph3`, tag `v3.02.00`.
  [UNCERTAIN: the Linux build of 3.02.00 is not tried; its makefile target is `make libswe`,
  which writes `libswe.so.3.02.00`.]
  Keep writing that recipe into each task description, or put it in the repository
  (a Taskfile task or a section of `AGENTS.md`)? User decides.
- 2026-12-30 — The project has no database, but the scaffold's
  `database-exploration` skill and the `postgres` MCP entry are deployed here.
  Prune them, or keep them for cross-project database work from this session?
  User decides.
- 2026-12-31 — The almanac definition of new and full moon is a command of its own, `-a` / `--almanac`,
  and `-m` is unchanged (see "New and full moon: two definitions" in [ARCHITECTURE.md](ARCHITECTURE.md)).
  The alternative is one command with a setting that picks the definition.
  Keep `-a`, or change the switch? User decides.
- 2026-12-31 — `-h` prints no chart when the library cannot compute the chosen house system
  at the latitude (Placidus and Koch inside the polar circles).
  It never did; it now says why ("within polar circle, switched to Porphyry") and exits with status 1.
  The library itself falls back to Porphyry houses there.
  Keep it so, or print the Porphyry chart under its own name with a note? User decides.

## Defects

- 2026-12-31 — `-r` prints the wrong minute for about half of its times, by one minute.
  Measured on Swiss Ephemeris 3.02.00 over the 1971–2068 tables,
  against the moment the longitude speed changes sign:
  the printed minute holds the station in 964 of 1,930 times.
  The others are within about a minute of it, except one Mercury time that is 4.3 minutes off.
  Cause, measured: `RetroUt` (astro.go:210-386) takes its refinement samples through `jdToUTC` (utils.go:12-22),
  which drops the seconds, so the three samples of a fit are not evenly spaced.
  In a trial build that keeps the seconds, 1,859 of 1,930 printed minutes hold the station.
  Keeping them in `jdToUTC` itself also adds seconds to the rows `-e` prints,
  so the fix is to sample at the Julian day directly.
  The 71 misses left after that need a different search:
  the zero of the longitude speed (`SeflgSpeed`, element 3 of `Waldo`'s result),
  found by bracketing a sign change and halving, as `nextSyzygy` does for the Moon.
  That would also replace the spurious-vertex probes.
  Pluto's times were up to 16 minutes off on 2.10.03 with its fallback ephemeris;
  on 3.02.00 they are within a minute.

## Debt

- 2026-12-30 — Pointer-to-slice API: `Houses` returns `*[]House` (astro.go:92)
  and `getHouse` takes `*[]House` (astro.go:464). Non-idiomatic; changing it
  touches the exported API, so it needs an explicit OK.
- 2026-12-31 — `RetroUt` reports failure the C way: a negative return and a message buffer
  (astro.go:210). `PrintRetro` turns that into an error.
  Returning `(time.Time, int, error)` would be idiomatic; it changes the exported signature,
  so it needs an explicit OK. It fits the rewrite proposed under Defects.
- 2026-12-31 — `requireEphemeris` (astro_test.go:14-19) skips 20 of the 24 tests when `SWISSPATH` is unset.
  Swiss Ephemeris 3 needs no data files for 1200–2400, so the guard no longer matches the need:
  on a machine without the variable, `task check` passes on 4 tests.
  Fix: skip only when a probe call to the library fails.
- 2026-12-30 — Dependencies are old: dateparse (2021),
  scylladb/termtables (which pulls the apcera fork as an indirect dep).
  `github.com/mshafiee/swephgo` now redirects to `github.com/astrology-labs/swephgo`;
  check whether the module path changed before updating it.
  swephgo v1.1.0 compiles against its own copy of the 2.10.03 headers, while the library is 3.02.00.
  That works because version 3 keeps the interface, but functions new in version 3 are out of reach.
  `task deps:update` exists; run it deliberately, with the gate after.
