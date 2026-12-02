# Text.LineCount keeps a stale line count after ForceSetValue then ReplaceValueAtSelection

- **Shows as:** wrong result, `got 1 lines, want 3`
- **Where:** `basicwidget/internal/textwidget/contentcache.go:156`, in `(*textContentCache).applyReplaceToLineByteOffsets`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input

## What happens

A multiline `basicwidget.Text` whose line count has been read once is
given a new value with `ForceSetValue`, and then text is inserted with
`ReplaceValueAtSelection`, with nothing reading the lines in between.
From then on `LineCount` reports the line count of the old value, not
of the current one. In the program below the value is
`"!one\ntwo\nthree"` and `LineCount` returns 1.

The wrong count does not heal by itself. Every later
`ReplaceValueAtSelection` edits the same wrong line table: after two
more insertions, `"?"` and `"\n"`, the value had 4 lines and
`LineCount` returned 2. The table was rebuilt only by a change that is
not an incremental replacement, here another `ForceSetValue`, followed
by a read. These further steps were run against the same commit,
outside the program below.

## What should happen

`LineCount` should return 3, the number of logical lines in the value
that `Value` returns at the same moment. It does return 3 when
`LineCount` is also called between the two edits, see the control
below. Reading a value must not change what a later read returns.

## Reproduction

```sh
cd bugs/text_line_count_stale_after_set_then_replace/repro
go run .
```

```go
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/guigui-gui/guigui/basicwidget"
)

func main() {
	var text basicwidget.Text
	text.SetMultiline(true)
	fmt.Printf("empty: LineCount %d\n", text.LineCount())
	text.ForceSetValue("one\ntwo\nthree")
	text.ReplaceValueAtSelection("!")
	got := text.LineCount()
	value := text.Value()
	want := strings.Count(value, "\n") + 1
	fmt.Printf("after ReplaceValueAtSelection: value %q, LineCount %d\n", value, got)
	if got != want {
		fmt.Printf("got %d lines, want %d\n", got, want)
		os.Exit(1)
	}
}
```

Output:

```text
empty: LineCount 1
after ReplaceValueAtSelection: value "!one\ntwo\nthree", LineCount 1
got 1 lines, want 3
exit status 1
```

As a control, the same program was run with one more line between the
two edits, `fmt.Printf("after ForceSetValue: LineCount %d\n", text.LineCount())`.
It then reports the right count and exits with status 0:

```text
empty: LineCount 1
after ForceSetValue: LineCount 3
after ReplaceValueAtSelection: value "!one\ntwo\nthree", LineCount 3
```

The first `LineCount` call, on the empty widget, is needed: it builds
the line table. Without that line the last `LineCount` returns 3 and
the program exits with status 0. The call stands for what a running app
does by itself, since the draw and measure code of `Text` builds the
same table
(`textdraw.go:44` and `textmeasure.go:112`, both in
`basicwidget/internal/textwidget/`). So in an app the two edits should
only need to happen in one event handler, for a widget that has been
shown once. That last part is read from the code. I did not run it in a
window.

## Why it happens

All paths are under `basicwidget/internal/textwidget/`, except where a
longer path is given.

1. The line table is `textContentCache.lineByteOffsets`, with the
   store generation it was built for in `lineByteOffsetsGeneration`
   (`contentcache.go:55`, `contentcache.go:56`). `ensureLineByteOffsets`
   rebuilds it when it is empty or when the two generations differ
   (`contentcache.go:143`). `LineCount` calls it (`textposition.go:20`).
   After the first call on the empty widget the table is `[0]`, one
   line, for generation 0.
2. `ForceSetValue` (`text.go:507`) calls `setText`, which replaces the
   whole text in the store (`text.go:696` or `text.go:699`). The store
   advances its generation (`textstore.go:523`, `textstore.go:546`).
   Nothing touches the line table. It is now stale, which is fine so
   far, because the generations differ.
3. `ReplaceValueAtSelection` (`text.go:555`) reaches `replaceTextAt`,
   which calls `store.ReplaceText` and then
   `applyReplaceToLineByteOffsets` (`text.go:651`, `text.go:652`).
4. `applyReplaceToLineByteOffsets` only asks whether the table is
   empty (`contentcache.go:157`). It does not ask whether the table
   describes the text as it was just before this edit. It applies the
   splice to the stale table `[0]`, which stays `[0]`, and then
   writes the current generation into `lineByteOffsetsGeneration`
   (`contentcache.go:166`):

   ```go
   c.lineByteOffsets.Replace(text, start, end, startCtx, endCtx, atEOT)
   c.lineByteOffsetsGeneration = store.Generation()
   ```

5. The next `ensureLineByteOffsets` sees a table that is not empty and
   a generation that matches, and returns without rebuilding. The stale
   table is now trusted.

`LineByteOffsets.Replace` states what it needs: "The caller must invoke
Replace immediately after applying the same splice to the underlying
source" (`basicwidget/internal/textutil/linebyteoffsets.go:245`). That
holds only when the table was current before the splice, and step 4
does not check it.

`setText` is not the only way to advance the generation without
touching the table. `textStore.Undo` and `textStore.Redo` do the same
(`textstore.go:623`, `textstore.go:637`). I ran two more sequences
against the same commit, outside the program above, each on a new
multiline `basicwidget.Text`:

- `ForceSetValue("a")`, `LineCount()`,
  `ReplaceValueAtSelection("one\ntwo\nthree")`, `LineCount()`, `Undo()`,
  `ReplaceValueAtSelection("!")`: the value is `"!a"` and `LineCount`
  returns 3.
- `ForceSetValue("a\nb\nc\nd")`, `LineCount()`, `ForceSetValue("x")`,
  `ReplaceValueAtSelection("!")`: the value is `"!x"`, 2 bytes long,
  `LineCount` returns 3, and `LineStartInBytes(1)` and
  `LineStartInBytes(2)` return 5 and 7, both past the end of the value.

## Why it is a bug

The strongest objection is that this needs two programmatic edits with
no draw in between, and that an app normally draws between edits, which
refreshes the table. But nothing in the documentation of
`ForceSetValue`, `ReplaceValueAtSelection` or `Undo` asks the caller to
read the lines between two edits, and setting a value and then
inserting at the caret in one handler is ordinary use. The result also
depends on whether an unrelated getter was called in between, which no
caller can be expected to know. And the damage outlives the handler:
the stale table is stamped as current, so later draws and measures use
it too. `Text` draws and measures line by line from this table
(`textdraw.go:44`, `textmeasure.go:112`), and `TextInput` takes its
number of scroll items from `LineCount` (`basicwidget/textinput.go:1079`),
so a count that is too small, or line starts past the end of the value,
are also what layout and drawing read, not only what the getter
returns. What they then show on screen I did not test.
