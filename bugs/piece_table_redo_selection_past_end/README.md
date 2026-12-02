# PieceTable.Redo returns a selection past the end of the text after merged IME edits made the text shorter

- **Shows as:** wrong result, `got selection [0, 6] for a text of 3 bytes, want it inside the text`
- **Where:** `basicwidget/internal/piecetable/piecetable.go:619`, in `(*PieceTable).maybeAppendHistory`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input. It is a test inside the package.

## What happens

When two edits made through `UpdateByIME` are merged into one undo
entry and the second one makes the text shorter, the entry keeps the
selection end of the longer text. `Undo` followed by `Redo` then
returns a selection that ends after the last byte of the text.

In the reproduction the text is `abc`, 3 bytes, and `Redo` returns the
selection `[0, 6]`.

## What should happen

`Redo` should return a selection inside the text it has just restored,
here `[0, 3]`. Its caller stores what it returns as the selection of the
widget without checking it (`basicwidget/internal/textwidget/textstore.go:635`
and `textstore.go:636`).

## Reproduction

The piece table is in an internal package, so the reproduction is a
test file that belongs in that package. Copy it there and run it:

```sh
cp bugs/piece_table_redo_selection_past_end/repro/piece_table_redo_selection_past_end_repro_test.go basicwidget/internal/piecetable/
go test -run '^TestRepro' -count=1 ./basicwidget/internal/piecetable/
```

```go
package piecetable_test

import (
	"testing"

	"github.com/guigui-gui/guigui/basicwidget/internal/piecetable"
)

func TestReproRedoSelectionAfterShrinkingComposition(t *testing.T) {
	var table piecetable.PieceTable
	table.UpdateByIME("abcdef", 0, 0)
	table.UpdateByIME("abc", 0, 6)
	if _, _, _, ok := table.Undo(); !ok {
		t.Fatal("Undo did nothing")
	}
	selectionStart, selectionEnd, _, ok := table.Redo()
	if !ok {
		t.Fatal("Redo did nothing")
	}
	if selectionEnd > table.Len() {
		t.Fatalf("got selection [%d, %d] for a text of %d bytes, want it inside the text",
			selectionStart, selectionEnd, table.Len())
	}
}
```

Output:

```text
--- FAIL: TestReproRedoSelectionAfterShrinkingComposition (0.00s)
    zz_repro_test.go:21: got selection [0, 6] for a text of 3 bytes, want it inside the text
FAIL
FAIL	github.com/guigui-gui/guigui/basicwidget/internal/piecetable	0.028s
FAIL
```

The file name in the output is `zz_repro_test.go` because that run laid
the test over the package with `go test -overlay` and did not copy it.

## Why it happens

1. The first `UpdateByIME("abcdef", 0, 0)` appends an undo entry whose
   redo selection is `[0, 6]`: the start of the edit and the start plus
   the length of the inserted text (`piecetable.go:604`).
2. The second `UpdateByIME("abc", 0, 6)` is also an IME edit, and its
   start equals the entry's redo selection start, so it is merged into
   the same entry and no new entry is appended (`piecetable.go:589` to
   `piecetable.go:597`).
3. The merge only ever lets the redo selection end grow
   (`piecetable.go:619`):

   ```go
   item.redoSelectionEnd = max(item.redoSelectionEnd, start+len(text))
   ```

   The new end would be `0 + len("abc") = 3`, the old one is 6, and the
   maximum keeps 6. The text is now `abc`.
4. `Undo` steps back to the empty text. `Redo` steps forward again and
   returns the entry's redo selection as it is, `[0, 6]`
   (`piecetable.go:566`).

Taking the maximum is right when a composition grows, one character
after another. It is wrong when a later edit of the same composition
replaces a longer range with a shorter text, since the end of the
earlier, longer text is then no longer a position in the text.

## Why it is a bug

The strongest objection is that this was found by calling the piece
table directly, and that a real input method may never produce two
merged edits of which the second is shorter. Two things answer it.

First, the merge condition does not depend on the texts. It holds for
any IME edit that starts or ends where the entry's redo selection
starts or ends (`piecetable.go:594`). The text store calls
`UpdateByIME` both for a commit at the selection (`textstore.go:210`)
and for a commit that replaces the text around the caret
(`textstore.go:188`), where the replaced range and the new text are
whatever the input method asks for. A conversion whose result is
shorter in bytes than its reading is ordinary: in Japanese the reading
`にほんご` is 12 bytes and its conversion `日本語` is 9.

Second, the piece table is the only place that knows the text an entry
restores, so it is the place that can keep the selection it hands out
inside that text. Its callers trust it: `textStore.Redo` stores the
result as the widget's selection without a check (`textstore.go:635`,
`textstore.go:636`).

What this page does not show is a failure a user can see. No run has
yet driven a `TextInput` through an input method to this state, so the
visible consequence of a selection past the end is not known. It was
found by a fuzz test of the fork that compares the piece table with a
plain string.
