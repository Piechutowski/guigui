# Hardening Guigui

This repository is a fork of
[guigui-gui/guigui](https://github.com/guigui-gui/guigui). It exists to
find Guigui's bugs, from the trivial to the unlikely, and to keep them
found: with assertions, static checks, fuzz and property tests, and a
deterministic simulator, in the manner of TigerBeetle and of NASA's
Power of Ten. This page is the fork's contract. It says what the fork
may do, how it stays level with upstream, and what is built and what is
next. It is kept true: a change that makes a line here wrong fixes the
line in the same commit.

## Checks, never behaviour

The fork adds checks and tests. It never changes what Guigui does. An
app that runs correctly on upstream runs the same on the fork, frame
for frame, and the simulator holds the two to that by driving both with
one script. The only difference a program may see is that a state
upstream would have tolerated silently now stops the program at the
line that broke.

So a bug is not fixed here. It gets a reproduction, the maintainer
files it upstream, and the fix arrives with the next sync.

## Level with upstream

Upstream is the remote `upstream`, branch `main`. The fork takes it by
merge, never by rebase, so the fork's own history is never rewritten.
A sync is one merge commit followed by the whole verification bar. A
conflict is resolved in favour of upstream's code, and the fork's check
is then put back around it.

To keep conflicts rare, the fork prefers new files to edited ones:

- its documents live in `docs/`, its tools in `internal/hardening/`,
  and its tests in new `_test.go` files beside the code they test;
- an edit inside an upstream file is one inserted line where it can be:
  an assertion at a function's entry or exit, or a cost note;
- upstream's comments, names and formatting are left exactly as they
  are.

## Style

Code the fork writes follows Volt style
(`docs/VOLT_STYLE.md` and `docs/assert.md` of
[Piechutowski/volt](https://github.com/Piechutowski/volt)), with
`volt/assert` for assertions and `volt/checked` for arithmetic that
could wrap. Upstream's code keeps upstream's style. Everything the fork
writes is Go: tests, tools, the simulator and the programs that
reproduce bugs.

## Assertions

An assertion states something Guigui's own code must keep true: an
index in range, a parent that knows its child, a cache that matches its
source, an offset on a rune boundary. It uses `assert.That` with a
constant message, since many of these run every tick or every frame.
It never has a side effect, and removing every assertion leaves the
program meaning the same.

An assertion that fires on upstream's own tests, examples or simulator
runs is a finding, not a nuisance: either the code has a bug, which
gets a reproduction, or the stated invariant was wrong, which gets
corrected here.

## Cost notes

Every function carries one note of what it costs, as a directive on the
line above it:

```go
//volt:cost time=O(n) space=O(1) cache=sequential measured=no validated=no
```

- `time` and `space` are in terms of quantities the note names.
- `cache` says how the function walks memory: `sequential`, `strided`,
  `pointer-chasing`, `random` or `none`.
- `measured` is `yes` once a benchmark or a scaling run backs the note.
- `validated` is `yes` only when the maintainer has read the function
  and agrees. Nobody else sets it.

A note is a claim, and an unmeasured, unvalidated one is only an
estimate. The notes are the only comments the fork adds to code.

## Bugs and reproductions

Each bug lives in `bugs/`, in a directory of its own, with:

- a page that is the issue text, ready to file: what happens, what
  should happen, the upstream commit, and how to run the reproduction;
- a minimal program that shows the bug against plain upstream, with no
  dependency on this fork or on Volt. A bug that needs input is a small
  app and a host script that drives it.

Because the fork does not fix bugs, an open bug still reproduces here.
A ledger lists the open ones, and a test runs every reproduction: the
suite passes only when exactly the ledger's bugs reproduce. A bug that
stops reproducing after a sync fails the test until it is moved to
closed, and it stays as a regression test from then on.

A finding becomes a bug only with a reproduction that fails on
upstream. Until then it is a lead.

## The simulator

The simulator runs a Guigui app as a headless guest of Ebitengine's
`exp/vmhost` and drives it from a host: it steps ticks, injects mouse,
keyboard and text input, and reads frames back
([the spike](spikes/input_injection.md)). The app is not modified.

A run is a seed. The seed chooses the app, the widget tree and the
stream of events and faults, and the same seed gives the same run, so a
failure is its seed. The run checks, as it goes:

- no panic and no failed assertion in the guest;
- properties visible from outside, such as a partial redraw matching a
  full redraw, and an idle app drawing nothing;
- agreement between upstream and the fork on every frame.

## Static analysis

Checks that need no run happen before the tests. `go vet` and upstream's
`errcheck` tool stay as they are. The fork adds analyzers of its own,
in Go, for what Volt style makes mechanical: unbounded loops,
recursion, narrowing conversions, function length, and a missing cost
note. Debt older than the fork is counted in a ledger that only
shrinks.

VeGo proves contracts on small pure functions over integers, and is
used where it fits: layout arithmetic and index arithmetic. It reasons
over mathematical integers, so `volt/checked` still guards overflow.

## Performance

Better design should also be faster, and each claim is measured:

- allocations per tick and per frame are budgeted, and an idle app
  allocates nothing;
- an idle app rebuilds, lays out and draws nothing;
- each cost note is checked by timing its function at growing sizes;
- frame times are compared with upstream at every sync, by their tails
  and not their averages.

## The verification bar

All of it passes before a change is done. Tests that open a window need
a display, so on Linux they run under a virtual one.

```sh
go build ./...
go list ./... | grep -v -x -F -f .github/workflows/govetblock_linux.txt | xargs go vet
go build -o vettool ./internal/vettool && go vet -vettool=./vettool ./...
go test ./...
gofmt -l .        # must be empty
```

The bar grows with the roadmap: the race detector, the fork's
analyzers, a short simulator run and the bug ledger join it as they
land.

## Baseline

Measured on 2026-12-01 at upstream `00a8a2c`, over the Go code outside
`example/` and outside tests, by a Go program over the syntax trees.

| Measure | Count |
|---|---|
| Lines of code | 37,148 |
| Functions | 2,293 |
| Functions over 70 lines | 44 |
| Directly recursive functions | 7, all tree walks in the root package |
| `panic` calls | 28 |
| `for` loops with no condition | 17 |
| `for` loops with a condition and no step | 55 |
| `go` statements | 6, in `clipboard` and `ebitenginewidget` |
| Test functions | 275, in 52 files |
| Fuzz targets | 0 |
| Benchmarks | 1, in an example |

The bar above passes on this commit: build, vet, errcheck, gofmt and
the tests of 13 packages.

## Roadmap

The sections above are the rules. This one says what exists. A step's
status changes in the commit that lands it.

| Step | Status |
|---|---|
| The contract, this page | done |
| Level with upstream | done, 2026-12-01 at `00a8a2c` |
| Spike: scripted input | done |
| Baseline | done |
| Survey of the current code: state, invariants, leads, hot paths | in progress |
| Bug pipeline: the `bugs/` layout, the ledger and its test | next |
| Fuzz and property tests on the pure code | next |
| Simulator: host library, first guest, seeded input, crash detection | next |
| Analyzers and the debt ledger | later |
| Assertions, package by package | later |
| Cost notes, and the tool that carries them through a sync | later |
| Performance budgets and measured complexity | later |
| Simulator: oracles, comparison with upstream, shrinking a failing seed | later |
| Continuous runs: short on every push, long on a schedule | later |
| VeGo on the integer kernels | later, waits for the tool |

## Open decisions

These are the maintainer's.

- **Where VeGo comes from.** The paper names no download location for
  `vegop`.
- **What `volt/assert` costs an app.** The package imports `net/http`
  for `assert.Crash`, so every Guigui app built from the fork would link
  it. The size is measured before the first assertion lands.
- **How cost notes survive a sync.** A note sits next to a line upstream
  may change. A tool can keep the notes in a ledger, strip them before a
  merge and write them back after it.
- **The fork's `main`.** The work is on a branch. `main` of the fork is
  still at the commit of April 2026.
