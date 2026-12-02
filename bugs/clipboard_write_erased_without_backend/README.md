# clipboard.Read forgets what clipboard.Write stored when no clipboard backend is available

- **Shows as:** wrong result, `Read` returns empty contents within about one second of a successful `Write`
- **Where:** `clipboard/clipboard.go:97`, in `readToCache`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input. Run it on Linux or a BSD.

## What happens

`clipboard.Write` returns nil and `clipboard.Read` returns the written
contents, but only until the next poll of the package's background
goroutine, which runs once a second. After that poll `Read` returns
empty contents, although nothing else wrote to the clipboard.

This happens whenever the platform's `readContents` has no clipboard to
read from:

- on Android, on iOS and on every other system without a backend
  (`clipboard/clipboard_others.go:9`), always;
- on Linux and the BSDs when the X11 clipboard cannot be initialized
  (`clipboard/clipboard_x11.go:449`), for example when no X server can
  be reached.

In a Guigui app the visible effect is in the text widgets: text that
was cut or copied can be pasted for at most about one second, and then
paste inserts nothing and `CanPaste` reports false.

Only the Linux case was run. The Android and iOS case was read, not
run: its `readContents` returns the same value as the Linux fallback,
so the same line of `readToCache` erases the cache.

## What should happen

Without a backend, `Read` should keep returning what `Write` stored
last. The package already behaves this way when the clipboard is
emulated (`GUIGUI_DEBUG=emulateclipboard`): the cache is the clipboard
and nothing polls. If the clipboard is meant to be unsupported on
these platforms instead, then `Read` should never return the written
contents, and the result should not depend on how long ago `Write` was
called.

## Reproduction

```sh
cd bugs/clipboard_write_erased_without_backend/repro
go run .
```

```go
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/guigui-gui/guigui/clipboard"
)

const (
	textWritten = "copied"
	pollWait    = 2500 * time.Millisecond
)

func main() {
	if err := os.Unsetenv("DISPLAY"); err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(2)
	}
	if err := clipboard.Write(clipboard.Contents{Text: []byte(textWritten)}); err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(2)
	}
	textCheck("right after Write")
	time.Sleep(pollWait)
	textCheck("2.5 seconds after Write")
}

func textCheck(moment string) {
	contents, err := clipboard.Read()
	if err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(2)
	}
	if string(contents.Text) == textWritten {
		fmt.Printf("%s: got %q\n", moment, contents.Text)
	} else {
		fmt.Printf("%s: got %q, want %q\n", moment, contents.Text, textWritten)
		os.Exit(1)
	}
}
```

Output:

```text
right after Write: got "copied"
2026/12/01 23:48:58 ERROR clipboard: failed to initialize X11 clipboard error="clipboard: XOpenDisplay failed"
2.5 seconds after Write: got "", want "copied"
exit status 1
```

The program removes `DISPLAY` from its own environment before the
first clipboard call, so that the X11 backend finds no server whether
or not the machine has one. The backend opens the display lazily, on
the first write or the first poll, so this is early enough. The `ERROR`
line is the library's own log of that.

Two controls, run with the same checks:

- with `GUIGUI_DEBUG=emulateclipboard go run .` the program prints
  `got "copied"` twice and exits with status 0, because that mode
  starts no poll;
- the same program without the `os.Unsetenv` line, run under `xvfb-run`
  so that an X server is present, keeps returning `"copied"`, because
  the X11 backend then owns the selection and reads its own contents
  back.

## Why it happens

1. `Write` (`clipboard/clipboard.go:114`) hands the contents to the
   background goroutine and stores them in `cachedClipboardContents`
   (`clipboard/clipboard.go:121`). `Read` returns that cache
   (`clipboard/clipboard.go:105`).
2. The goroutine started in `init` calls `writeContents`
   (`clipboard/clipboard.go:65`). Without a backend it does nothing and
   returns nil (`clipboard/clipboard_others.go:13`,
   `clipboard/clipboard_x11.go:457`).
3. Every second the same goroutine calls `readToCache`
   (`clipboard/clipboard.go:63`). It calls `readContents`, and when the
   error is nil it stores the result in the cache
   (`clipboard/clipboard.go:97`).
4. Without a backend `readContents` returns `Contents{}, nil`
   (`clipboard/clipboard_others.go:9`, `clipboard/clipboard_x11.go:449`).
   The nil error says "the clipboard was read and it is empty", so
   `readToCache` replaces what `Write` stored with empty contents.

`readToCache` keeps the cache only when `readContents` returns an
error. The two fallbacks mean "there is nothing to read from" but
report it as a successful read of an empty clipboard.

The text widgets go through this cache:
`basicwidget/internal/textwidget/richclipboard.go:49` writes on cut and
copy, and `basicwidget/internal/textwidget/text.go:973` and `:1035`
read for `CanPaste` and paste.

## Why it is a bug

The strongest objection: these platforms have no clipboard backend, so
an empty clipboard is the honest answer, and the comment on
`ensureX11` says the caller "silently no-ops" on purpose.

The answer: the package does not behave as "unsupported" either.
`Write` returns nil, and `Read` then returns the written contents, so
copy and paste inside the app works. It stops working at the next
poll, between zero and one second later, depending only on when in the
poll's period the write happened. A result that is right for a
fraction of a second and then silently wrong is neither of the two
consistent behaviours. The fallback in `readContents` is also not a
no-op: a no-op would leave the cache alone, and this one erases it.
The emulated clipboard shows that the package already treats the cache
as the clipboard when there is no system clipboard to talk to.
