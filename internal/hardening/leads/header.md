# Leads

<!-- leads -->

A lead is a place in Guigui that looks wrong or fragile. It is not a
bug: nobody has yet shown it to fail. A lead becomes a bug only with a
reproduction that fails on plain upstream, and one that turns out not
to be a bug is struck, with the reason
(hardening/bugs-and-reproductions).

This page is written by a program from [`leads.json`](leads.json), which
holds every lead and its state. To change a lead, change that file and
run `go run ./internal/hardening/leadspage` from the root of the
repository. A test fails when the two disagree.

The leads come from a read-only survey of upstream `00a8a2c` on
2026-12-01: nine readers, one per subsystem, each reading its files in
full ([the survey](../docs/survey.md)). The confidence is the reader's
own. Every file and line was written down by a reader, so the first
step with any lead is to read the code it names.

A lead is in one of five states:

- **open**: not tried yet.
- **reproduced**: it is a bug, with a directory in `bugs/`.
- **note**: true, but not a defect of the library at run time.
- **blocked**: believed real, but no reproduction could be built yet.
- **struck**: tried and found not to be a bug.

Each lead is one line: its title, where it is, its id and kind, and the
scenario that would show it.
