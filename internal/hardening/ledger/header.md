# Bugs

<!-- bugs -->

The bugs this fork has found in Guigui and that upstream has not
solved. Each one has a directory here, with a page that is the issue
text ready to file, and the smallest program that shows the bug against
plain upstream. None of them is fixed in the fork: a fix comes from
upstream with a sync (hardening/bugs-and-reproductions).

This page is written by a program from [`ledger.md`](ledger.md) and the
title of each bug's page. To change it, change those and run
`go run ./internal/hardening/bugspage` from the root of the repository.
A test fails when they disagree.

## Reading one

Open the bug's page. It says what happens, what should happen, why it
happens with file and line, and the strongest reason someone could give
that it is not a bug, with the answer. The program on the page is the
same, byte for byte, as the one in the bug's `repro/` directory.

## Running one

A reproduction depends only on upstream Guigui, at the commit the bug
was found at. It exits with a failure status and prints its signature
when the bug shows, and exits with success when the bug is gone.

In Fish, from the bug's directory:

```fish
cd repro; and go run .
```

One that needs a display opens a window when run on a desktop. On a
machine without a desktop it runs under a virtual display:

```fish
cd repro; and env GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

A reproduction that is a test names its package on its page, with the
command that lays the test over that package.

To run all of them against the fork's tree as it stands, from the root
of the repository:

```fish
env GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go test ./bugs/
```

That test passes only when every bug below still reproduces.

## Order

Within each class the bugs are ordered by what a user would see, the
worst first: a panic, a hang, a wrong result, a cost. Each line gives
that, the title of the bug's page, how likely an app is to meet the
bug, its state in the ledger, and whether its reproduction needs a
display.

[The leads](leads.md) are the places that look wrong and have not been
shown to be. [The ledger](ledger.md) holds every bug with its state and
signature.
