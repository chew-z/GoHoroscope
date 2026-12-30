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

## Defects

- 2026-12-30 — Invalid `CITY` crashes with a panic instead of a clean error.
  `init` ignores the `time.LoadLocation` error (main.go:25); an invalid zone
  leaves `location` nil, and `when.In(location)` panics (main.go:90).
  Reproduced: `CITY=Invalid/Zone bin/horoscope -h` →
  `panic: time: missing Location in call to Time.In`.
  (Empty `CITY` is fine — `LoadLocation("")` returns UTC.)
- 2026-12-30 — `Retro` builds its reference Julian day from the hour only,
  dropping minutes and seconds (astro.go:197), while the guard at astro.go:237
  claims to skip stations "within 30 minutes of start moment". The comparison
  is against a truncated start, so the guard window is wrong for non-hour starts.

## Debt

- 2026-12-30 — Ephemeris errors are discarded in scan loops:
  `Waldo` at astro.go:68, 220, 246-250 and `Phase` at astro.go:482, 491, 496,
  utils.go:63. A mid-scan failure silently yields zeros instead of an error.
- 2026-12-30 — Pointer-to-slice API: `Houses` returns `*[]House` (astro.go:76)
  and `getHouse` takes `*[]House` (astro.go:426). Non-idiomatic; changing it
  touches the exported API, so it needs an explicit OK.
- 2026-12-30 — Debug logging left in `getHouse`'s fallback path (astro.go:449).
- 2026-12-30 — Unknown CLI flags do nothing silently; there is no fallback
  usage message after the flag dispatch (main.go:31-84).
- 2026-12-30 — Dependencies are old: dateparse (2021), goMoonPhase (2021),
  scylladb/termtables (which pulls the apcera fork as an indirect dep).
  `task deps:update` exists; run it deliberately, with the gate after.
