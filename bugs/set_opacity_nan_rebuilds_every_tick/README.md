# Context.SetOpacity with NaN makes the app rebuild the widget tree four times per tick, forever

- **Shows as:** cost, `got 240 builds in 60 idle ticks after SetOpacity(NaN), want 0`
- **Where:** `context.go:403`, in `(*Context).SetOpacity`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display, no input

## What happens

After one call to `Context.SetOpacity(widget, math.NaN())` on a widget
that is on screen, the app never becomes idle again. Every tick runs
the build pass four times and asks for the widget's whole region to be
redrawn, although no state changes. `Context.Opacity` then returns
`NaN`. Nothing is printed and nothing panics. It lasts until
`SetOpacity` is called again with a number.

## What should happen

`SetOpacity` says "The value is clamped to the range [0, 1]", and
`Opacity` says "The value is in the range [0, 1]". So after any call to
`SetOpacity` the stored opacity should be a number in that range, and
an app where nothing changes should run no builds, as it does after
`SetOpacity(widget, 0.5)`. A NaN should either be turned into a number
of the range, or be rejected at the call with a message that names the
mistake.

## Reproduction

```sh
cd bugs/set_opacity_nan_rebuilds_every_tick/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

```go
package main

import (
	"fmt"
	"math"
	"os"

	"github.com/guigui-gui/guigui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	opacityHalf   = 0.5
	tickHalfSet   = 20
	tickHalfStart = 40
	tickHalfEnd   = 100
	tickNaNSet    = 120
	tickNaNStart  = 140
	tickNaNEnd    = 200
	idleTickCount = tickNaNEnd - tickNaNStart
)

type rootWidget struct {
	guigui.DefaultWidget

	tickCount       int
	buildCount      int
	buildCountStart int
	buildCountHalf  int
}

func (root *rootWidget) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	root.buildCount++
	return nil
}

func (root *rootWidget) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	switch root.tickCount {
	case tickHalfSet:
		context.SetOpacity(root, opacityHalf)
	case tickHalfStart, tickNaNStart:
		root.buildCountStart = root.buildCount
	case tickHalfEnd:
		root.buildCountHalf = root.buildCount - root.buildCountStart
	case tickNaNSet:
		context.SetOpacity(root, math.NaN())
	case tickNaNEnd:
		root.report(context.Opacity(root))
	}
	return nil
}

func (root *rootWidget) report(opacity float64) {
	buildCountNaN := root.buildCount - root.buildCountStart
	fmt.Printf("after SetOpacity(%v): %d builds in %d idle ticks\n", opacityHalf, root.buildCountHalf, idleTickCount)
	fmt.Printf("after SetOpacity(NaN): %d builds in %d idle ticks, Opacity returns %v\n",
		buildCountNaN, idleTickCount, opacity)
	if buildCountNaN != root.buildCountHalf {
		fmt.Printf("got %d builds in %d idle ticks after SetOpacity(NaN), want %d\n",
			buildCountNaN, idleTickCount, root.buildCountHalf)
		os.Exit(1)
	}
	os.Exit(0)
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&rootWidget{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
```

Output, the same on three runs:

```text
after SetOpacity(0.5): 0 builds in 60 idle ticks
after SetOpacity(NaN): 240 builds in 60 idle ticks, Opacity returns NaN
got 240 builds in 60 idle ticks after SetOpacity(NaN), want 0
exit status 1
```

The program has one widget, the root. It counts calls to the root's
`Build`, which run once per build pass. It first sets the root's
opacity to 0.5, waits 20 ticks for the app to settle, and counts builds
over 60 ticks: none. It then sets the opacity to NaN, waits 20 ticks
again, and counts over 60 ticks: 240, which is four per tick. Lines
that start with `libEGL warning` are noise from the virtual display.

With `GUIGUI_DEBUG=showbuildlogs,showrenderingregions` added to the
command, Guigui's own log names the cause. In one such run, which
lasts 200 ticks with the NaN set at tick 120, the log held the first
two of these lines 321 times each and the third 322 times. The date
and time that start each line are left out here:

```text
INFO request redrawing reason="state key changed for draw" requester=*main.rootWidget region=(0,0)-(640,480)
INFO request redrawing reason="state key changed for build" requester=*main.rootWidget region=(0,0)-(640,480)
INFO rebuilding tree next time: region redraw requested region="{region:{Min:{X:0 Y:0} Max:{X:640 Y:480}}}"
```

## Why it happens

`SetOpacity` clamps with Go's built-in `min` and `max`
(`context.go:403`):

```go
opacity = min(max(opacity, 0), 1)
widget.widgetState().transparency = 1 - opacity
```

The Go specification says of `min` and `max`: "if any argument is a
NaN, the result is a NaN". So a NaN passes the clamp, and
`transparency` becomes NaN (`context.go:404`). `opacity()` returns
`1 - w.transparency` (`widgetstate.go:272`), which is NaN too.

`transparency` is a field of `widgetInternalStateKey`
(`widgetstate.go:199`), the snapshot Guigui uses to notice that a
`Context` setter changed a widget. The app compares two such structs
with `!=`. A struct that holds a NaN is never equal to anything, not
even to a copy of itself, so both comparisons are true on every run:

- After each build, `buildWidgets` compares the new key with the
  captured one (`app.go:709`) and requests a redraw of the widget.
- At each settle, `checkStateKeys` compares the current key with the
  captured one (`app.go:735`) and requests a redraw with the reason
  `requestRedrawReasonStateKeyChangedForBuild`, which also demands a
  rebuild (`app.go:547`, then `app.go:346`).

`checkStateKeys` only runs when `stateKeyCheckPending` is set, but
`buildWidgets` sets it on every build (`app.go:637`), so each build
arms the check that orders the next build. The loop in
`buildAndLayoutWidgets` stops after two passes
(`maxBuildLayoutIterations`, `app.go:580`), and `Update` calls it twice
per tick (`app.go:416` and `app.go:459`), each time after a settle that
found the key "changed" again. That gives the four builds per tick.

The settle passes a widget's request on only when the widget's visible
bounds are not empty (`app.go:317`). So the loop needs the widget to be
on screen. A widget that is added to the tree but given no bounds keeps
the NaN opacity and causes no builds.

Infinite values are not affected: `min` and `max` clamp them to 1 and
0.

## Why it is a bug

The strongest objection is that NaN is not an opacity, so the caller
is at fault. But the documentation of `SetOpacity` promises a clamp
for every `float64`, with no exception, and `Opacity` promises a value
in the range [0, 1]. Both promises are broken. A NaN is also easy to
make by accident in the code that usually feeds this setter, such as
an animation that divides the elapsed time by the duration when both
are zero. The app does not crash and prints nothing. It goes on building
the whole widget tree four times per tick and redrawing the widget's
region, so the only sign is a busy processor in an app that looks
idle, far from the line that made the NaN.
