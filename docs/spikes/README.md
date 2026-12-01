# Spikes

This fork hardens Guigui with tests, assertions and a simulator. Some of
that work rests on a question nobody can answer by reading code. A spike
answers such a question before the design depends on it.

## What a spike is

A spike is a small, time-boxed experiment that answers one question with
evidence. Its code is thrown away. Its answer is kept, as one page in
this directory.

A spike is not a prototype of the feature and not a first draft of it.
When the question is answered, the spike stops, even if the code that
answered it is ugly or incomplete.

## How a spike works

1. **One question.** It is written down first, with what counts as yes
   and what counts as no. "Can untouched Guigui be driven by scripted
   input in a test?" is a spike question. "Build the simulator" is not.
2. **Outside the repository.** The code lives in a scratch directory and
   reaches Guigui through a `replace` line in its own `go.mod`. Nothing
   in the fork changes while the spike runs.
3. **The smallest experiment.** Only enough is built to produce a
   measured answer. The numbers are taken from a real run, not estimated.
4. **A one-page record.** The page states the question, the answer, what
   was tried, what was measured, the limits found, and what the answer
   means for the roadmap. A failed attempt is recorded too, with the
   reason it failed.
5. **The maintainer decides.** The record ends with the decisions it
   opens. Code from a spike enters the fork only when the maintainer asks
   for it, and then it is written again to the fork's standard.

## Why spikes

- **Design depends on facts.** A simulator built on a wrong guess about
  the platform is rebuilt from scratch. An afternoon of experiment is
  cheaper than that.
- **Assumptions get checked.** The first spike here showed that a claim
  made from memory was out of date, and that the tool the plan was about
  to build already existed upstream.
- **The reasoning survives.** Six months later the page says why the
  design is what it is, and which alternatives were tried and dropped.
- **The fork stays clean.** Experiments never land in the code that must
  stay in step with upstream.

## Records

- [Scripted input](input_injection.md): can untouched Guigui be driven by
  scripted input, with the same result on every run? Yes.
