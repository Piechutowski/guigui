# Ledger

Every bug found in Guigui by this fork, and its state. The states and
what each one means are in hardening/bugs-and-reproductions. A test,
`ledger_test.go`, reads the table below and holds the directories and
the reproductions to it.

- **State** is `reproduced`, `filed`, `accepted`, `solved` or
  `rejected`.
- **Shows as** says in a word or two what a user would see.
- **Class** is `bug` when a reasonable app can hit it. It is
  `robustness` when only misuse or an unusual argument triggers it, but
  the library should fail clearly or tolerate it, and today does
  neither.
- **Reach** is `every app`, `some apps` or `contrived`: how likely an
  app is to meet it.
- **Signature** is text that the failing run of the reproduction
  prints. A run that exits with a failure status and prints it means
  the bug is still there. A run that exits with success means it is
  gone.
- **Form** is `program` when the reproduction is a program with a
  `main.go`, run from its own directory. It is `test` and a package
  directory when the code cannot be reached from outside its package:
  the reproduction is then a test file that the ledger test lays over
  that package without writing to it, and whose tests start with
  `TestRepro`.
- **Needs** is `display` when the reproduction opens a window, and `-`
  when it does not.
- **Upstream issue** is the link, once the maintainer has filed it.
- **Note** holds the reason for a rejection, or the commit that solved
  the bug.

| Name | State | Shows as | Class | Reach | Signature | Form | Needs | Upstream issue | Note |
|---|---|---|---|---|---|---|---|---|---|
| linear_layout_measure_flexible_zero | reproduced | panic | robustness | some apps | integer divide by zero | program | - | - | - |
