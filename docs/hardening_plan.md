# Hardening plan

What has been done to harden Guigui in this fork, and the steps that
come next, in order. The rules the work follows are in
[`hardening.md`](hardening.md). A step that lands moves from Next to
Done in the commit that lands it.

## Done

| Date | Step | What it left behind |
|---|---|---|
| 2026-12-01 | Spike: scripted input | [`spikes/input_injection.md`](spikes/input_injection.md). Untouched Guigui can be driven by scripted input through Ebitengine's `exp/vmhost`, with the same frames on every run. |
| 2026-12-01 | Level with upstream | A merge of upstream main at `00a8a2c`, 491 commits. The fork differs from upstream only by what this page lists. |
| 2026-12-01 | The contract | [`hardening.md`](hardening.md), and one line in `AGENTS.md` that points to it. |
| 2026-12-01 | Baseline | The counts in hardening/baseline, and the verification bar passing on the merged tree. |
| 2026-12-01 | Survey of the code | [`survey.md`](survey.md), the map of state, invariants, hot paths and pure functions by subsystem, and [`../bugs/leads.md`](../bugs/leads.md), 169 places that look wrong: 24 of high confidence, 71 medium, 74 low. Ten readers, none of whom ran anything. |
| 2026-12-01 | The bug ledger and its test | [`../bugs/ledger.md`](../bugs/ledger.md) and `bugs/ledger_test.go`, which runs every reproduction against the tree as it stands. It was made to fail in each direction before it was trusted: a wrong signature, a bug that is gone, a directory the ledger does not know, a page that differs from its code, and a test that does not run. It added the fork's first dependency, `github.com/Piechutowski/volt`. |

The fork still holds no assertion, analyzer or simulator, and Guigui's
own code is unchanged. The Go the fork has added is the ledger and
leads tooling under `internal/hardening/`, the ledger test, the
reproductions in `bugs/`, and one fuzz test beside the piece table.

## Next

In this order. Each step says what done means.

### Leads into reproductions

In progress. The high-confidence leads are done: of the 24, 16 are bugs
with a page and a reproduction in `bugs/`, and 8 are notes, true but
not a defect at run time, such as a test that cannot fail.
[`../bugs/README.md`](../bugs/README.md) lists the bugs, the worst
first. The medium ones are being worked through now, and the low ones
have not been started.

The survey left a list of places that look wrong. This step finds out
which of them are bugs. It comes first because it gives the maintainer
the first issues to file, and because it builds the `bugs/` layout on
real cases instead of imagined ones. The first one,
`linear_layout_measure_flexible_zero`, was done by hand to settle the
layout.

For each lead, starting with the high-confidence ones: read the code it
names, write the smallest program that shows the failure against plain
upstream, and run it. A lead that reproduces is then attacked twice. A
second reader runs it again and checks that it fails every time and for
the reason its page gives. A third argues as upstream's maintainer that
it is not a bug: the behaviour is intended, a documented precondition
was broken, or the public API cannot reach it. Only then does it enter
`bugs/`, where the ledger test runs it once more.

Done means every high-confidence lead is either a bug in `bugs/<name>/`
with its issue text and a reproduction that fails on upstream, or
struck from the list with the reason. The medium ones follow, ordered
by how easily an ordinary app reaches them.

### Fuzz and property tests on the pure code

The repository has no fuzz target today. The survey lists the pure
functions, the ones that take values and return values without touching
Ebitengine. They are the cheapest place to find bugs. The first
targets:

- the piece table, against a plain string that receives the same edits;
- text positions: from a byte offset to a pixel and back;
- the line offset table, against one computed again from scratch;
- grapheme and word boundaries: for any bytes, valid UTF-8 or not, they
  terminate, move forward and land on a rune boundary;
- style runs and the HTML parser: written out and read back;
- `LinearLayout`: for any item sizes, no panic, no negative size, every
  child inside its parent, and `Measure` agreeing with what
  `LayoutWidgets` hands out;
- number input: parsing, clamping and stepping at the limits of the
  types.

Done means each target exists, carries `not checked`, has run for a
fixed time, and keeps its crashers as seeds. Every failure is a lead or
a bug.

Started. The first target is in:
`basicwidget/internal/piecetable/piecetable_fuzz_test.go` drives the
piece table with random edits, undo, redo and resets, and compares it
after every step with a plain string that received the same edits. In
its first minute it found two failures: the panic in `FindLineBounds`
that the survey had already listed, and a new one, a redo that returns
a selection past the end of the text after an IME composition gets
shorter. With both set aside it ran clean for 150 seconds.

A failure that is a bug upstream has not solved cannot stay as a
failing seed, since the fork does not fix bugs and the bar must pass.
So the target steps around it, and says so by naming the bug through a
constant in `internal/hardening/knownbugs`. When the bug is solved the
constant is deleted, the code that stepped around it no longer
compiles, and the full check comes back. Both failures are in `bugs/`
now. The redo one, `piece_table_redo_selection_past_end`, is shown only
inside the piece table so far: no run has yet driven a text input
through an input method to that state.

### The simulator, first version

A host library on `exp/vmhost` in `internal/hardening/simulation/`. The
first guest is the `gallery` example, unmodified, since it holds most
widgets. A seed chooses a stream of moves, clicks, drags, wheel turns,
key presses, typed text and window resizes. A run fails when the guest
panics or stops answering.

Done means `go test` runs a fixed number of seeds in under a minute as
part of the bar, a failing seed prints itself and replays the same
failure, and one seed can be run against upstream and against the fork
and their frames compared.

### First assertions

The widget tree and the app loop come first, because every widget rests
on them: the invariants the survey marks `implicit` for the root
package. Each assertion carries `not checked`. They run under
upstream's tests, the examples and the simulator.

Done means those assertions are in, the bar passes, and each one that
fired is either a bug with a reproduction or an invariant that was
stated wrongly and has been corrected.

## Later

One line each, in rough order. A step gets its own section here when it
moves up to Next.

- Analyzers and the debt ledger: unbounded loops, recursion, narrowing
  conversions, function length, a missing cost note, and the count of
  `not checked` marks.
- Assertions for the rest, package by package: layout, text, lists and
  scrolling, popups, controls.
- Reference models for the widgets with real logic: a text input
  against a plain string editor, a list against a slice and an index.
- Cost notes on every function, and the tool that carries them through
  a sync.
- Performance: allocation budgets per tick and per frame, an idle app
  that does nothing, and each cost note checked by timing at growing
  sizes.
- Simulator oracles: a partial redraw equal to a full one, an idle app
  that draws nothing, events left out at random per seed, a failing
  seed shrunk to a short one, and a check that interesting states were
  reached.
- The race detector, for the six `go` statements in `clipboard` and
  `ebitenginewidget`.
- Mutation testing: break the code on purpose and see that a test
  notices.
- Continuous runs: a short simulation on every push, a long one on a
  schedule, and frame times compared with upstream at every sync.
- VeGo on the integer kernels, once the tool is at hand.
