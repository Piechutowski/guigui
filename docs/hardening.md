# Hardening Guigui

This repository is a fork of
[guigui-gui/guigui](https://github.com/guigui-gui/guigui). It exists to
find Guigui's bugs, from the trivial to the unlikely, and to keep them
found: with assertions, static checks, fuzz and property tests, and a
deterministic simulator, in the manner of TigerBeetle and of NASA's
Power of Ten. This page is the fork's contract. It says what the fork
may do, how it stays level with upstream, and how each kind of check
works. What is built and what comes next is in
[`hardening_plan.md`](hardening_plan.md). Both are kept true: a change
that makes a line wrong fixes the line in the same commit.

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

To keep conflicts rare, the fork prefers new files to edited ones
(hardening/where-things-live):

- an edit inside an upstream file is one inserted line where it can be:
  an assertion at a function's entry or exit, or a cost note;
- upstream's comments, names and formatting are left exactly as they
  are.

## Where things live

Everything the fork adds has a place that says what it is.

| Place | Holds |
|---|---|
| `docs/` | this contract, the plan, the survey, the spike records |
| `bugs/` | one directory per bug that upstream has not solved, the list of them in `README.md`, the ledger, and the leads |
| `internal/hardening/regression/` | one test per bug upstream has solved |
| `internal/hardening/simulation/` | the simulator: the host, the guest apps, the seeds |
| `internal/hardening/property/` | property tests through the public API |
| `internal/hardening/fuzz/` | fuzz targets through the public API |
| `internal/hardening/benchmark/` | benchmarks and allocation budgets |
| `internal/hardening/vet/` | the fork's analyzers |
| `internal/hardening/leads/`, `internal/hardening/leadspage/` | the leads as data and the program that writes their page |
| `internal/hardening/ledger/`, `internal/hardening/bugspage/` | the ledger's reader and the program that writes the list of bugs |
| `internal/hardening/knownbugs/` | one constant per unsolved bug that a test has to step around |

Go lets only a test in a package's own directory reach its unexported
code, and lets only code under `basicwidget/` import
`basicwidget/internal/`. A test that needs either sits beside the code
it tests, and its file name says its kind: `_fuzz_test.go`,
`_property_test.go`, `_regression_test.go` or `_benchmark_test.go`.
Upstream's own tests keep their names, so a test file without one of
these endings is upstream's.

## Not checked

Every assertion, invariant and check the agent writes carries the words
`not checked` until the maintainer has read it:

```go
assert.That(index < len(items), "index must be in range") // not checked
```

On a line that asserts, the words are a comment at its end. On a
function that exists to check, such as an `invariants` method, a test,
a fuzz target or an analyzer's rule, they are a comment on the line
above it. The maintainer removes the words from a line after reading
it, improved or left as it was. So what still carries them is the
agent's alone and unreviewed, and what does not is the maintainer's.
The agent never removes them, and a count of them is part of the
baseline.

## Style

Code the fork writes follows Volt style
(`docs/VOLT_STYLE.md` and `docs/assert.md` of
[Piechutowski/volt](https://github.com/Piechutowski/volt)), with
`volt/assert` for assertions and `volt/checked` for arithmetic that
could wrap. `volt/assert` imports `net/http` from the standard library,
which every app built from the fork then links; the maintainer accepts
that. Upstream's code keeps upstream's style. Everything the fork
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
estimate. The notes and the words `not checked` are the only comments
the fork adds to code.

## Bugs and reproductions

A finding moves through these states, and `bugs/ledger.md` records
where each one is:

| State | What exists |
|---|---|
| lead | an entry in `bugs/leads.json`, shown in `bugs/leads.md`: a place that looks wrong, not yet shown to be |
| reproduced | a directory `bugs/<name>/` with the issue text and a minimal program that fails on plain upstream |
| filed | the same, with the link to the upstream issue the maintainer opened |
| accepted | the same, once upstream agrees it is a bug |
| solved | the fix arrived with a sync: the directory leaves `bugs/` and its check becomes a test in `internal/hardening/regression/` |
| rejected | the directory is removed, and the ledger keeps the reason |

A bug's directory holds:

- `README.md`, the issue text ready to file: what happens, what should
  happen, the upstream commit, and how to run the reproduction;
- `repro/`, the smallest thing that shows the bug against plain
  upstream, with no dependency on this fork or on Volt. It has one of
  two forms. A **program** is a Go module of its own, pinned to the
  upstream commit the bug was found at, and run with `go run .`; a bug
  that needs a window opens one, and a bug that needs input is a small
  app and a host that drives it. A **test** is for code that Go lets
  nothing outside its package reach: one test file, whose tests start
  with `TestRepro`, to be placed in that package and run with
  `go test`. Its directory holds a `go.mod` too, with nothing in it but
  a name, so that the fork's own build does not take the file for one
  of its packages.

A reproduction exits with a failure status and prints its signature
when the bug shows, and exits with success when it does not. A panic is
left to panic, a wrong result prints what it got and what is right, and
a hang is caught by the reproduction's own timer.

Because the fork does not fix bugs, a bug that upstream has not solved
still reproduces here. `bugs/ledger_test.go` runs every reproduction
against the tree as it stands, not against the pinned commit: a program
through a Go workspace, a test through Go's overlay, and neither writes
to the tree. The suite passes only when exactly the bugs the ledger
holds as unsolved reproduce. One that stops reproducing after a sync
fails the test until it is moved to solved, and from then on its
regression test must pass forever. The same test holds each page to the
code beside it, byte for byte.

`bugs/README.md` is the list to read: every unsolved bug, the worst
first, with a link to its page. It is written from the ledger by
`go run ./internal/hardening/bugspage`, and a test fails when the two
disagree.

A fuzz or property test that meets an unsolved bug cannot keep failing,
since the bar must pass and the fork does not fix bugs. It steps around
the bug, and names it through a constant in
`internal/hardening/knownbugs`. A test holds every such constant to an
unsolved bug of the ledger. When the bug is solved the constant is
deleted, the code that stepped around it no longer compiles, and the
full check comes back.

A lead becomes a bug only with a reproduction that fails on upstream.
The leads live in `bugs/leads.json`, each with its state: `open`,
`reproduced` with the bug it became, `note` for what is true but not a
defect at run time, `blocked` when no reproduction could be built yet,
and `struck` with the reason when it was tried and is not a bug.
`bugs/leads.md` is written from that file by
`go run ./internal/hardening/leadspage`, and a test fails when the two
disagree.

In the ledger, each bug also carries a class and a reach. The class is
`bug` when a reasonable app can hit it, and `robustness` when only
misuse or an unusual argument does, though the library should then fail
clearly or tolerate it. The reach says how likely an app is to meet it:
`every app`, `some apps` or `contrived`.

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
| Assertions and checks marked `not checked` | 0 in Guigui's own code; `bugs/ledger_test.go` carries the first ones |

The bar above passes on this commit: build, vet, errcheck, gofmt and
the tests of 13 packages.

## What is done and what is next

The sections above are the rules, and most of what they describe is not
built yet. [`hardening_plan.md`](hardening_plan.md) says what exists
today and which steps come next, in order. It changes in the commit
that lands a step.

## Open decisions

These are the maintainer's.

- **Where VeGo comes from.** The paper names no download location for
  `vegop`.
- **How cost notes survive a sync.** A note sits next to a line upstream
  may change. A tool can keep the notes in a ledger, strip them before a
  merge and write them back after it.
- **The fork's `main`.** The work is on a branch. `main` of the fork is
  still at the commit of April 2026.
