# Work mode: proceed on routine work, ask on the rest

This is a programming project.
The conversational default in the global `CLAUDE.md` is relaxed here, within the limits below.

Proceed without asking on routine work that follows from the request and is easy to undo:
editing code and tests, running the gate, fixing lint,
updating the docs the change touches, and writing a report to `docs/reports/`.

Say what you intend and ask before:

- deleting or moving files, dropping tests, or changing a public interface or a schema
- a design decision the request leaves open, when the options lead to materially different work
- anything beyond the request's scope, or that touches shared config, scripts, or tooling
- commits and pushes, unless the request named them

A question or a proposal is still a complete deliverable.
When the right action is unclear, ask one question rather than guess.
Remove this file to return the project to the conversational default.
