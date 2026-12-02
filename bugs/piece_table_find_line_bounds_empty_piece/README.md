# PieceTable.FindLineBounds panics in a focused TextInput once text follows a ReadValueFrom that read nothing

- **Shows as:** panic, `runtime error: index out of range [-1]`
- **Where:** `basicwidget/internal/piecetable/piecetable.go:267`, in `(*PieceTable).FindLineBounds`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display

## What happens

An app calls `TextInput.ReadValueFrom` with a reader that holds no
bytes, for example an empty file. Text is then inserted, and the caret
sits after it on the first line. As soon as the text input is focused,
the app panics with `index out of range [-1]`.

A user reaches the same panic by hand: the app loads the empty value,
the user clicks the field and types one character.

## What should happen

No panic. `FindLineBounds(1, 1)` on the text `a` should return `(0, 1)`,
as it does when `ReadValueFrom` was never called. An empty value that
came from `ReadValueFrom` should behave like the empty value a new
`TextInput` starts with.

## Reproduction

```sh
cd bugs/piece_table_find_line_bounds_empty_piece/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

```go
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	tickLoad  = 5
	tickJudge = 30
)

type root struct {
	guigui.DefaultWidget

	textInput basicwidget.TextInput
	tickCount int
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.textInput)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.textInput, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	if root.tickCount == tickLoad {
		if _, err := root.textInput.ReadValueFrom(strings.NewReader("")); err != nil {
			return err
		}
		root.textInput.ReplaceValueAtSelection("a")
		context.SetFocused(&root.textInput, true)
	}
	if root.tickCount == tickJudge {
		os.Exit(verdictReport(context, &root.textInput))
	}
	return nil
}

func verdictReport(context *guigui.Context, textInput *basicwidget.TextInput) int {
	if !context.IsFocusedOrHasFocusedDescendant(textInput) {
		fmt.Println("harness: the text input did not take the focus")
		return 2
	}
	if value := textInput.Value(); value != "a" {
		fmt.Printf("harness: the text input holds %q, want %q\n", value, "a")
		return 2
	}
	fmt.Printf("no panic: the focused text input holds %q after %d ticks\n", textInput.Value(), tickJudge)
	return 0
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&root{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
```

Output. The paths of the module cache are shortened, the `libEGL
warning` lines are removed, and the Ebitengine frames below
`(*app).Update` are left out:

```text
panic: runtime error: index out of range [-1]

goroutine 36 [running]:
github.com/guigui-gui/guigui/basicwidget/internal/piecetable.(*PieceTable).FindLineBounds(0x0?, 0x0?, 0x0?)
	basicwidget/internal/piecetable/piecetable.go:267 +0x5af
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*textStore).lineAroundSelection(0x66af3df0378)
	basicwidget/internal/textwidget/textstore.go:256 +0x45
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*textStore).onNewIMESession(0x66af3df0378)
	basicwidget/internal/textwidget/textstore.go:111 +0x1c
github.com/hajimehoshi/ebiten/v2/exp/textinput.(*Composer).newSessionOptions.func1()
	exp/textinput/composer.go:327 +0x25
github.com/hajimehoshi/ebiten/v2/exp/textinput.(*Composer).runCallback(0x0?, 0x0?)
	exp/textinput/composer.go:313 +0x4e
github.com/hajimehoshi/ebiten/v2/exp/textinput.(*Composer).newSessionOptions(...)
	exp/textinput/composer.go:327
github.com/hajimehoshi/ebiten/v2/exp/textinput.(*Composer).Update(0x66af3df03f8)
	exp/textinput/composer.go:189 +0xaa
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*textStore).Update(0x66af3df0378)
	basicwidget/internal/textwidget/textstore.go:379 +0x1b9
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*Text).updateIMEComposer(0x66af3df01c0, 0x121d0f0, 0x66af3df01c0?)
	basicwidget/internal/textwidget/textinput.go:424 +0x1bc
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*Text).Tick(0x66af3df01c0, 0x121d0f0, 0x66af3df0350)
	basicwidget/internal/textwidget/text.go:929 +0x129
github.com/guigui-gui/guigui.(*app).tickWidgets(0x121d0e0)
	app.go:903 +0x124
github.com/guigui-gui/guigui.(*app).Update(0x121d0e0)
	app.go:470 +0x6d2
exit status 2
```

`go run` itself exits with status 1.

Two changes to the program were also run, to check that the empty read
is the cause:

- Without the `ReadValueFrom` call, the program prints
  `no panic: the focused text input holds "a" after 30 ticks` and exits
  with status 0.
- With `strings.NewReader("b")` in place of the empty reader, there is
  no panic. The value is then `ab`, so the program stops at its own
  check of the value.

The path a user takes was run too, on the same commit, with Ebitengine's
headless host (`exp/vmhost`). The app calls `ReadValueFrom` on an empty
reader, the host clicks the text input and types `a`. The app panics at
the same line while it handles that key. The same app without the
`ReadValueFrom` call accepts `a`, `b`, `c` and holds `abc`.

## Why it happens

All line numbers are in
`basicwidget/internal/piecetable/piecetable.go` unless a file is named.

1. `TextInput.ReadValueFrom` (`basicwidget/textinput.go:121`) reaches
   `(*textStore).ReadTextFrom`
   (`basicwidget/internal/textwidget/textstore.go:528`), which calls
   `(*PieceTable).ReadFrom` (line 350).
2. `ReadFrom` ends with `resetHistory` (line 368, and line 364 when the
   reader fails). `resetHistory` always makes one piece that spans the
   table, `{start: 0, end: len(p.table)}` (lines 375 to 379). When
   nothing was read, that is the piece `{0, 0}`, a piece with no bytes.
   A table that was never reset has no piece at all, because
   `maybeAppendHistory` starts it with an empty history item (line 572).
3. The insert of `a` at offset 0 goes through `doReplace`. Its first
   loop looks for the first piece with `offset+itemLen > start`
   (line 413). For the empty piece that is `0 > 0`, which is false, so
   the loop walks past it and off the end of the pieces. The new piece
   is then added after it (lines 476 and 496). The pieces are now
   `{0, 0}, {0, 1}`. The same test is false for every `start`, so the
   empty piece stays first through every later edit.
4. A focused, editable text pumps the IME composer on every tick
   (`basicwidget/internal/textwidget/text.go:928`). The composer has no
   session yet, so it calls `onNewIMESession` (`textstore.go:110`),
   which calls `lineAroundSelection` (`textstore.go:251`), which calls
   `FindLineBounds(1, 1)` (`textstore.go:256`). The composer also asks
   for a new session after every commit, which is why typing one
   character is enough.
5. `FindLineBounds` scans backward from byte 0. `findPiece` skips the
   empty piece and returns piece 1, byte 0 (lines 248 to 258). That
   byte is `a`, not a line break, so the scan steps backward (lines 288
   to 296): `bi` is 0, so `pi` becomes 0 and `bi` becomes
   `items[pi].end - items[pi].start - 1`, which is -1 for the empty
   piece (line 295). `pi >= 0` still holds, so the loop reads
   `p.table[items[pi].start+bi]`, which is `p.table[-1]` (line 267).

The scan stops early at a line break, and it does not run when the
selection starts at 0 (line 263). So the panic needs the caret on the
first line, after at least one byte.

`Reset("")` (line 338) ends in the same `resetHistory`. A test placed
inside the package showed the same panic after `Reset("")`, and after
`ReadFrom` on a reader that fails. No public call was found that
reaches `Reset` with an empty text, so the reproduction uses
`ReadValueFrom`.

`peekByteBack` in the same function (lines 234 to 244) walks backward
over pieces in a loop that tolerates an empty piece. The main backward
scan does not.

## Why it is a bug

The strongest objection is that reading an empty reader is an odd thing
to do, so the state is the caller's fault. It is not odd: an app that
loads a file into a text input meets an empty file sooner or later, and
the documentation of `ReadValueFrom` says that on a read error "the
value is reset to empty", so the empty result is a documented outcome.
A failing reader leaves the same empty piece as an empty one.

Nothing the caller can see tells the two empty values apart. `Value()`
is `""` in both cases, and the selection is `(0, 0)` in both. One of
them makes the next focused edit on the first line crash the whole
app, since nothing recovers a panic on desktop. `FindLineBounds` clamps
its arguments to the text, so it is written to accept any selection,
and the comment on `PieceTable` says: "The zero value is empty and
ready for use." An empty table made by `ReadFrom` or `Reset("")` should
be as ready as that one.

The package's own test of `FindLineBounds`,
`TestPieceTableFindLineBounds`, does not see it: it builds every table
from the zero value with `Replace` alone, and such a table has no empty
piece.
