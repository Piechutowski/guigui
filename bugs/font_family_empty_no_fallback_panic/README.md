# A Text with an empty FontFamily and DisableFallback panics in resolveFace when it is drawn

- **Shows as:** panic, `text: no faces are given at NewMultiFace`
- **Where:** `basicwidget/internal/font/font.go:381`, in `resolveFace`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display

## What happens

`basicwidget.NewFontFamily` accepts an empty list of entries together
with `DisableFallback: true` and returns a family without complaint.
The app then panics later, on the first frame that draws a `Text` that
uses this family. The message comes from Ebitengine and names neither
the family nor the option.

## What should happen

A family that has no font to render with should be refused where it is
made, by `NewFontFamily`, with a message that names the mistake. Or it
should be tolerated, and the text drawn with no glyphs. It should not
be accepted and then end the app from inside `Draw`.

## Reproduction

```sh
cd bugs/font_family_empty_no_fallback_panic/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

```go
package main

import (
	"fmt"
	"os"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

const tickCountMax = 30

type root struct {
	guigui.DefaultWidget

	text      basicwidget.Text
	family    *basicwidget.FontFamily
	tickCount int
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.text)
	var style basicwidget.TextStyle
	style.SetFontFamily(root.family)
	root.text.SetBaseStyle(&style)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.text, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	if root.tickCount == tickCountMax {
		fmt.Printf("%d ticks passed without a panic\n", tickCountMax)
		os.Exit(0)
	}
	return nil
}

func main() {
	app := &root{
		family: basicwidget.NewFontFamily(nil, &basicwidget.FontFamilyOptions{DisableFallback: true}),
	}
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(app, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
```

Output, the same in three runs apart from addresses and the goroutine
number:

```text
panic: text: no faces are given at NewMultiFace

goroutine 35 [running]:
github.com/guigui-gui/guigui/basicwidget/internal/font.resolveFace(0x11f3070, 0x7b65f068a80, {0x4028000000000000, {0x0, 0x0, {0x0, 0x0}}, 0x0, {0x7b65fc912d8, 0x8}, ...})
	/root/go/pkg/mod/github.com/guigui-gui/guigui@v0.2.0-alpha.0.20261117075018-00a8a2c3be0a/basicwidget/internal/font/font.go:381 +0xeb9
github.com/guigui-gui/guigui/basicwidget/internal/font.NewFace(...)
	/root/go/pkg/mod/github.com/guigui-gui/guigui@v0.2.0-alpha.0.20261117075018-00a8a2c3be0a/basicwidget/internal/font/font.go:170
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*Text).face(0x0?, 0x101?, 0x0?)
	/root/go/pkg/mod/github.com/guigui-gui/guigui@v0.2.0-alpha.0.20261117075018-00a8a2c3be0a/basicwidget/internal/textwidget/text.go:894 +0x1e5
github.com/guigui-gui/guigui/basicwidget/internal/textwidget.(*Text).Draw(0x7b65fd78378, 0x11f3070, 0x7b65fd78508, 0x7b65ed6ba40)
	/root/go/pkg/mod/github.com/guigui-gui/guigui@v0.2.0-alpha.0.20261117075018-00a8a2c3be0a/basicwidget/internal/textwidget/textdraw.go:255 +0x152
github.com/guigui-gui/guigui.(*app).doDrawWidget(0x11f3060, 0x7b65ed6ba40, {0x10e9720, 0x7b65fd78378}, 0x0)
	/root/go/pkg/mod/github.com/guigui-gui/guigui@v0.2.0-alpha.0.20261117075018-00a8a2c3be0a/app.go:992 +0x3ff
```

The trace goes on through `(*app).Draw` and Ebitengine's loop and ends
with `exit status 2`. Lines that start with `libEGL warning` are left
out.

The panic comes before 30 ticks have passed, so the program prints
nothing of its own. If no panic comes within 30 ticks, the program
prints `30 ticks passed without a panic` and exits with status 0.

The `Text` has no value, to keep the program short. The value does not
matter: with `root.text.SetValue("a")` added to `Build`, the panic and
the trace are the same.

Two changes to the line that makes the family were run as controls.
Each one prints `30 ticks passed without a panic` and exits with
status 0:

- `basicwidget.NewFontFamily(nil, nil)`, an empty family that keeps
  the fallback.
- One entry, `basicwidget.DefaultFaceSourceEntry()`, with
  `DisableFallback: true`.

So an empty family alone is fine, and the option alone is fine. Only
the empty family with the option fails.

## Why it happens

`NewFontFamily` (`basicwidget/font.go:51`) passes the entries and the
option to `font.NewFamily` (`basicwidget/internal/font/font.go:246`).
Neither checks that there is at least one entry. The family stores zero
entries and `useFallback` false (`font.go:251` to `font.go:255`). From
here on, `font.go` means the internal file,
`basicwidget/internal/font/font.go`.

`basicwidget.Text` draws through an inner widget, `textwidget.Text`
(`basicwidget/text.go:107`). When it is drawn, its `Draw` asks for the
face (`basicwidget/internal/textwidget/textdraw.go:255`). `(*Text).face`
calls `font.NewFace` (`basicwidget/internal/textwidget/text.go:894`),
which calls `resolveFace` (`font.go:170`).

In `resolveFace` the family's entries are appended to
`tmpFaceSourceEntries` (`font.go:318`), which adds nothing. The fallback
stack, which always ends with the bundled default face, is appended
only `if fnt.useFallback` (`font.go:341`), so it is skipped. The loop
at `font.go:349` builds no face, and `text.NewMultiFace(fs...)`
(`font.go:379`) is called with no arguments. Ebitengine returns the
error `text: no faces are given at NewMultiFace`
(`text/v2/multi.go:56`), and `resolveFace` turns every error into a
panic (`font.go:380` to `font.go:382`).

## Why it is a bug

The strongest objection: a family with no entries and no fallback has
no font at all, so the caller asked for something that cannot be done,
and a panic is a fair answer.

The answer: the panic is in the wrong place and says the wrong thing.
`NewFontFamily` documents no rule that the entries must not be empty,
and it has everything it needs to check, since a family never changes
after it is made. Instead the value is accepted, and the app ends
later inside `Draw`, with a trace that does not pass through the line
that made the family and a message about `NewMultiFace`, which the
caller never called. An app that builds its entries at run time, from
font files that may fail to load or from a filtered list, gets an
empty list only on some machines, and then crashes on the first frame
with no hint of the cause.
