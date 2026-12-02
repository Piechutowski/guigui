# Text.ReplaceValueAtSelection inserts at the wrong offset in a single-line text when the inserted text has a multi-byte line break

- **Shows as:** wrong result, `got "012345678a b9", want "0123456789a b"`
- **Where:** `basicwidget/internal/textwidget/text.go:639`, in `(*Text).replaceTextAt`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input

## What happens

A single-line `basicwidget.Text` holds `0123456789` and the caret is at
the end, at byte 10. Inserting `a\r\nb` at the caret gives
`012345678a b9`. The text went in one byte before the caret. The caret
ends at byte 12, right after the inserted text but before the `9`, not
at the end of the value.

The shift is one byte for each CRLF and each U+0085 in the inserted
text, and two bytes for each U+2028 and each U+2029. It happens when
the caret offset in the value is at or past the offset where the line
break ends in the inserted text. A caret offset one byte short of
where a U+2028 or U+2029 ends shifts by one byte. When the shifted
offset lands inside a multi-byte character, the value is no longer
valid UTF-8.

## What should happen

The value should be `0123456789a b`, with the caret at byte 13. A
single-line text turns each line break of the inserted text into one
space. That changes the inserted text only. The place in the value
where it is inserted should stay where the selection was.

## Reproduction

```sh
cd bugs/text_single_line_replace_line_break_shifts_range/repro
go run .
```

```go
package main

import (
	"fmt"
	"os"

	"github.com/guigui-gui/guigui/basicwidget"
)

func main() {
	var text basicwidget.Text
	text.ForceSetValue("0123456789")
	text.SetSelection(10, 10)
	text.ReplaceValueAtSelection("a\r\nb")
	got := text.Value()
	want := "0123456789a b"
	if got != want {
		fmt.Printf("got %q, want %q\n", got, want)
		os.Exit(1)
	}
}
```

Output:

```text
got "012345678a b9", want "0123456789a b"
exit status 1
```

The result was the same on each of three runs.

I ran the same three calls with other inputs. This is what `Value`
returned. The first three rows are controls that behave correctly.

| Value | Caret | Inserted | Result |
|---|---|---|---|
| `0123456789` | 10 | `a\nb` | `0123456789a b`, correct |
| `0123456789` | 10 | `a b` | `0123456789a b`, correct |
| `0123456789`, after `SetMultiline(true)` | 10 | `a\r\nb` | `0123456789a\r\nb`, correct |
| `0123456789` | 3 | `a\r\nb` | `01a b23456789`, one byte early |
| `0123456789` | 10 | `a`, U+0085, `b` | `012345678a b9`, one byte early |
| `0123456789` | 10 | `a`, U+2028, `b` | `01234567a b89`, two bytes early |
| `0123456789` | 3 | `a`, U+2028, `b` | `01a b23456789`, one byte early |
| `0123456789` | 10 | `a\r\nb\r\nc` | `01234567a b c89`, two bytes early |
| `aaaé` | 5 | `x\r\ny` | `aaa\xc3x y\xa9`, not valid UTF-8 |

`basicwidget.TextInput`, which is single-line by default, gave
`012345678a b9` for the input of the reproduction too.

## Why it happens

`replaceNewLinesWithSpace(text, start, end)`
(`basicwidget/internal/textwidget/linebreak.go:21`) replaces each line
break in `text` with one space. It also takes two byte offsets and
moves them, so that they point at the same characters after the
replacement. For that to make sense, the offsets must be offsets into
`text` itself. Its own test says so: for `"Hello,\r\nWorld!"` with
offsets 8 and 14 it expects `"Hello, World!"` with offsets 7 and 13
(`linebreak_test.go:55`).

`replaceTextAt(text, start, end, styleRuns)`
(`basicwidget/internal/textwidget/text.go:636`) receives something
else. There `text` is the text to insert, and `start` and `end` are the
range of the existing value to replace. For a single-line text it calls
(line 639 of the same file):

```go
text, start, end = replaceNewLinesWithSpace(text, start, end)
```

So offsets into the value are treated as offsets into the inserted
text. In the reproduction the inserted text is `a\r\nb`. The CRLF is at
offset 1 and is two bytes long. The loop reaches it with `origLen` 1
and `diff` 1 (`linebreak.go:30` to `linebreak.go:32`). The caret is at
10, which is past the line break, so `start -= diff` and `end -= diff`
run (`linebreak.go:35` and `linebreak.go:43`). Both become 9.

An offset that falls inside the bytes of the line break takes the
other branch and becomes `origLen + 1` (`linebreak.go:38` and
`linebreak.go:45`). For a three-byte line break that can move the
offset one byte back.

`replaceTextAt` then passes the shifted range to the store
(`basicwidget/internal/textwidget/text.go:651`), and `textStore.ReplaceText`
(`basicwidget/internal/textwidget/textstore.go:552`) inserts `a b` at
byte 9 and puts the caret at 9 plus 3. Nothing snaps the shifted offset
back to a character boundary, which is how the last row of the table
splits `é` in two.

The public `Text.ReplaceValueAtSelection` (`basicwidget/text.go:374`)
reaches this through `replaceTextAtSelection` in the internal package
(`basicwidget/internal/textwidget/text.go:627`). From reading the
code, a paste takes the same path: `paste` calls `replaceTextAt` or
`replaceTextAtSelection` with the clipboard text (lines 1043 and 1046
of the same file). I did not run a paste through a real clipboard.

`setText` (line 676 of the same file) calls the same function with
offsets 0 and 0 and drops the results, so it is not affected.

## Why it is a bug

The strongest objection is that text with line breaks does not belong
in a single-line text, so the caller is at fault. The library does not
take that view. It accepts such text on purpose and turns each line
break into a space, and for `\n` it does so at the right place. Only
line breaks longer than one byte move the insertion point, and by an
amount that depends on the inserted text and not on the value. No
reading of the API explains why `a\nb` goes in at the caret and
`a\r\nb` goes in one byte before it. CRLF is a common line ending in
text copied from other programs, so pasting two lines into a
single-line input is an ordinary thing for a user to do. The result is
text in the wrong place, a caret in the wrong place, and in the worst
case a value that is not valid UTF-8.
