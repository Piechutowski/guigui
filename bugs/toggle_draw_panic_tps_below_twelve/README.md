# Toggle.Draw panics when the TPS is below 12 or is SyncWithFPS

- **Shows as:** panic, `ebiten: width at NewImage must be positive but -48`
- **Where:** `basicwidget/toggle.go:93`, in `(*Toggle).Draw`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display, no input

## What happens

An app that shows a `basicwidget.Toggle` panics on its first frame when
the app has called `ebiten.SetTPS(ebiten.SyncWithFPS)`, or `SetTPS`
with any value from 0 to 11. Nobody has to touch the toggle. The panic
comes from the first call of `Toggle.Draw`.

The panic was seen on linux/amd64. The step that turns the bad number
into a crash is a conversion whose result Go leaves to the platform, so
on another architecture the same defect may show differently, for
example as a thumb drawn in the wrong place. That was not run.

## What should happen

The toggle should be drawn at rest, the same as at the default 60 TPS.
With fewer than 12 ticks per second there is no room for the thumb
animation, so the toggle can just jump to its new position.

## Reproduction

```sh
cd bugs/toggle_draw_panic_tps_below_twelve/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

On a machine with a real display, `go run .` is enough.

```go
package main

import (
	"fmt"
	"image"
	"os"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

const tickCountMax = 10

var toggleBounds = image.Rect(40, 40, 96, 72)

type root struct {
	guigui.DefaultWidget

	toggle basicwidget.Toggle

	tickCount int
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.toggle)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.toggle, toggleBounds)
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	if root.tickCount == tickCountMax {
		fmt.Printf("the toggle was drawn for %d ticks without a panic\n", tickCountMax)
		os.Exit(0)
	}
	return nil
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	var root root
	if err := guigui.Run(&root, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Output, with the module cache paths, the code offsets and all argument
values but one removed, and the frames of Ebitengine's own loop below
`(*app).Draw` left out. The goroutine number changes from run to run.
The argument that is kept, `0xfffffffffffffff0`, is the radius `-16`:

```text
panic: ebiten: width at NewImage must be positive but -48

goroutine 36 [running]:
github.com/hajimehoshi/ebiten/v2.validateImageSize(...)
	image.go:1618
github.com/hajimehoshi/ebiten/v2.imageRectWithValidation(...)
	image.go:1626
github.com/hajimehoshi/ebiten/v2.NewImage(...)
	image.go:1577
github.com/guigui-gui/guigui/basicwidget/internal/draw.ensureWhiteRoundedRect(0xfffffffffffffff0)
	basicwidget/internal/draw/roundedrect.go:81
github.com/guigui-gui/guigui/basicwidget/internal/draw.DrawRoundedRectWithSharpCorners(...)
	basicwidget/internal/draw/roundedrect.go:203
github.com/guigui-gui/guigui/basicwidget/internal/draw.DrawRoundedRect(...)
	basicwidget/internal/draw/roundedrect.go:190
github.com/guigui-gui/guigui/basicwidget.(*Toggle).Draw(...)
	basicwidget/toggle.go:145
github.com/guigui-gui/guigui.(*app).doDrawWidget(...)
	app.go:992
github.com/guigui-gui/guigui.(*app).doDrawWidget(...)
	app.go:1000
github.com/guigui-gui/guigui.(*app).drawWidget(...)
	app.go:948
github.com/guigui-gui/guigui.(*app).Draw(...)
	app.go:525
exit status 2
```

The number `-48` is three times the thumb radius, negated. The toggle
here is 32 pixels high, so the radius is 16. With another height the
number changes, and the rest of the message stays: a toggle 30 pixels
high gave `-45`.

The same program without the `ebiten.SetTPS` line prints
`the toggle was drawn for 10 ticks without a panic` and exits with
status 0. A variant that took the TPS from outside gave: 60 passes, 12
passes, 11 panics, 1 panics, 0 panics, `SyncWithFPS` panics.

## Why it happens

`toggleMaxCount` is the length of the thumb animation in ticks
(`basicwidget/toggle.go:56`):

```go
func toggleMaxCount() int {
	return ebiten.TPS() / 12
}
```

It is an integer division. For a TPS from 0 to 11 it gives 0.
`ebiten.SyncWithFPS` is -1, `ebiten.TPS()` returns it as it is, and
`-1 / 12` is also 0.

`Toggle.Draw` divides by that length (`basicwidget/toggle.go:93`):

```go
rate := 1 - float64(t.count)/float64(toggleMaxCount())
```

A toggle at rest has `t.count == 0`, so this is `0.0 / 0.0`, which is
NaN, and `rate` is NaN. Floating point division by zero does not
panic, so the bad value travels on.

The thumb position is computed from it and converted to an integer
(`basicwidget/toggle.go:138` and `:140`):

```go
cx = int((1-rate)*cxOn + rate*cxOff)
```

The Go specification leaves the result of converting NaN to an integer
to the implementation. On amd64 it is `-9223372036854775808`, the
smallest `int`.

The thumb rectangle is built around that position
(`basicwidget/toggle.go:144`):

```go
thumbBounds := image.Rect(cx-r, cy-r, cx+r, cy+r)
```

`cx-r` wraps around to a huge positive number, and `image.Rect` swaps
the two ends. For the toggle above the rectangle is
`(-9223372036854775792,40)-(9223372036854775792,72)`. It is not empty,
and its `Dx()` wraps to `-32`.

`DrawRoundedRect` takes that rectangle (`basicwidget/toggle.go:145`).
In `DrawRoundedRectWithSharpCorners`
(`basicwidget/internal/draw/roundedrect.go:193`):

- the early return at line 194 does not happen, because the rectangle
  overlaps the destination;
- `adjustRadius` (`basicwidget/internal/draw/draw.go:195`) returns
  `min(radius, bounds.Dx()/2, bounds.Dy()/2)`, which is `-16`;
- the check at line 198 only stops a radius of exactly 0;
- line 203 calls `ensureWhiteRoundedRect(-16)`, which calls
  `ebiten.NewImage(-48, -48)`
  (`basicwidget/internal/draw/roundedrect.go:81`), and that panics.

Before it gets that far, the same NaN is also passed to
`draw.MixColors` for the track colour (`basicwidget/toggle.go:111` and
`:113`).

## Why it is a bug

The strongest objection is that Guigui is meant to run at Ebitengine's
default 60 TPS, and that an app which changes the TPS is on its own.

Nothing says so. No document of Guigui names a lowest TPS.
`ebiten.SetTPS` is public, `SyncWithFPS` is a documented value of it,
and Guigui's package documentation says that `Widget.Tick` is invoked
"60 times per second by default, or whatever TPS the user has
configured" (`doc.go:18` and `:19`). Guigui's own code expects the
case elsewhere: `ebitenginewidget/ebitengine.go:546` reads
`ebiten.TPS()` and the next lines guard "against a non-positive rate
(e.g. SyncWithFPS)". `Expander` has the same division and avoids it:
`animationRate` returns before dividing when no animation is running
(`basicwidget/expander.go:81`). `Toggle.Draw` has no such guard.

A low TPS is a natural choice for a GUI app that wants to save power,
and the result is not a slightly wrong animation. The app ends on its
first frame, with a message about an image size that points nowhere
near the TPS.
