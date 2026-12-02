# Slider.Draw strokes one tick per step value, so a wide range with a small step freezes the app

- **Shows as:** hang, and memory that grows until the process is killed
- **Where:** `basicwidget/slider.go:414`, in `(*Slider).Draw`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display, no input

## What happens

A `basicwidget.Slider` with a minimum, a maximum and a step draws a
tick mark for every value from the minimum to the maximum, one step
apart. The number of ticks is `(max-min)/step + 1`. It does not depend
on how many pixels the slider has.

With the range 0 to 1,000,000,000 and `SetStep(1)`, the first frame
that draws the slider does not finish. The window stops updating, no
tick runs any more, and the process takes about 400 MiB more memory
every second. A variant with a range of only 1,000,000 was left to run,
and the kernel killed it for lack of memory. That is the last row of
the table below.

Smaller ranges do finish, but slowly. The table is from a variant of
the program below that prints the time from the tick that calls
`SetStep(1)` to the next tick, and `runtime.MemStats.Sys` at that next
tick. One run each, Linux, Xvfb, 16 GiB of memory, slider 300 pixels
wide. Before `SetStep(1)` a tick took 17 ms and `Sys` was about 26 MiB.

| Range | Time of the frame | `Sys` after the frame |
|---|---|---|
| 0 to 100 | 14 ms | 30 MiB |
| 0 to 1,000 | 94 ms | 50 MiB |
| 0 to 10,000 | 594 ms | 218 MiB |
| 0 to 30,000 | 2.35 s | 660 MiB |
| 0 to 100,000 | 9.85 s | 2274 MiB |
| 0 to 1,000,000 | did not finish, the kernel killed the process for lack of memory | |

## What should happen

The cost of drawing a slider should be bounded by its size on screen.
A slider that is 300 pixels wide has room for a few hundred tick
positions. More ticks than pixels only merge into one solid band. A
slider with a large range and a small step should draw in about the
same time as one with a small range.

## Reproduction

```sh
cd bugs/slider_draw_tick_per_step_hang/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

```go
package main

import (
	"fmt"
	"image"
	"os"
	"time"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	valueMax     = 1_000_000_000
	tickStepSet  = 30
	tickCountMax = 40
	frameTimeMax = time.Second
)

var sliderBounds = image.Rect(40, 40, 340, 80)

type root struct {
	guigui.DefaultWidget

	slider    basicwidget.Slider
	tickCount int
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.slider)
	root.slider.SetMinimumValue(0)
	root.slider.SetMaximumValue(valueMax)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.slider, sliderBounds)
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	switch root.tickCount {
	case tickStepSet:
		fmt.Printf("%d ticks passed with the range 0 to %d and no step\n", tickStepSet, valueMax)
		root.slider.SetStep(1)
		time.AfterFunc(frameTimeMax, hangReport)
	case tickCountMax:
		fmt.Printf("%d more ticks passed after Slider.SetStep(1)\n", tickCountMax-tickStepSet)
		os.Exit(0)
	}
	return nil
}

func hangReport() {
	fmt.Printf("hang: the frame after Slider.SetStep(1) did not finish within %v\n", frameTimeMax)
	os.Exit(1)
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&root{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
```

Output, the same in three runs, without the `libEGL warning` lines:

```text
30 ticks passed with the range 0 to 1000000000 and no step
hang: the frame after Slider.SetStep(1) did not finish within 1s
exit status 1
```

The program first runs 30 ticks with the same range and no step. That
shows the window and the app loop work, and that the range alone costs
nothing. Then it calls `SetStep(1)` and waits one second for 10 more
ticks. They do not come. Ebitengine runs at most 5 ticks before it
draws a frame (`maxCatchUpTicks`, `internal/clock/clock.go:31`), so the
10 ticks cannot all run ahead of the frame that draws the slider with
its step. With `valueMax` changed to 100 the program prints
`10 more ticks passed after Slider.SetStep(1)` and exits with status 0.

The program stops itself after one second because it uses more memory
every second it runs. In three runs of a variant that stops at the same
time, the peak resident memory of the process (`VmHWM`) was about 500
to 600 MiB. With a stop after 2 seconds it was about 880 to 1,010 MiB,
and in one run `runtime.MemStats.Sys` was about 1.3 GiB 3 seconds after
the step was set.

A goroutine dump taken by a variant of the program, one second into
the stuck frame, shows where the game loop is. It is abridged here:
the arguments and the module directories are cut.

```text
github.com/hajimehoshi/ebiten/v2/vector.StrokeLine(...)
	vector/util.go:101 +0x2e7
github.com/guigui-gui/guigui/basicwidget.(*Slider).Draw(...)
	basicwidget/slider.go:423 +0xe2c
github.com/guigui-gui/guigui.(*app).doDrawWidget(...)
	app.go:992 +0x3ff
```

## Why it happens

`SetStep(1)` stores the step. `hasSnaps` (`basicwidget/slider.go:168`)
is true for any step above zero, so `Draw` enters the block that draws
the gauge marks (`basicwidget/slider.go:393`). The loop there
(`basicwidget/slider.go:414`) walks the values, not the pixels:

```go
for pos.Set(min); pos.Cmp(max) <= 0; pos.Add(&pos, step) {
```

It runs `(max-min)/step + 1` times, which is 1,000,000,001 here. The
bar width in pixels, `barW` (`basicwidget/slider.go:398`), is only used
to place each tick, never to limit their number.

Each pass creates one `big.Int` and three `big.Rat`
(`basicwidget/slider.go:415` to `420`) and calls `vector.StrokeLine`
twice with anti-aliasing on (`basicwidget/slider.go:423` and `427`).
Ebitengine, here at `v2.11.0-alpha.0.20261105142445-ab7a373dc140`,
does not draw a path at once. It keeps a copy of the path in a batch
for the destination image (`vector/fill.go:173`) until the batch is
flushed, and nothing flushes it inside the loop. So the batch grows by
two paths per pass.

A variant with one counter added to that loop, in a copy of
`slider.go`, gave exact numbers. With the ranges 100, 1,000 and 10,000
each call of `Draw` made 101, 1,001 and 10,001 passes. In the stuck
frame of the billion range the loop made between 820,000 and 870,000
passes in its first 2 seconds, in three runs. That is less than a
thousandth of the 1,000,000,001 passes it has to make, and `Sys` grew
by about 1 KiB per pass.

When the loop does end, the cost is not over. `Draw` goes on to draw
the thumb (`basicwidget/slider.go:448`). That is an ordinary draw to
the same image, so Ebitengine first flushes the batch
(`fillPathCallback`, `vector/fill.go:196`) and renders every path in
it. After `Draw` returns, Ebitengine sends the resulting commands to
the graphics driver (`internal/ui/context.go:124`). Goroutine dumps
taken during the slow frame of the ranges 20,000 and 10,000 show the
game loop in the first and in the second of these places. The loop
itself runs about 400,000 passes per second, so these two steps take
most of the time and memory in the table above. Over the whole frame,
the rows of that table from 1,000 up come to about 60 to 100
microseconds and 20 to 25 KiB of `Sys` per pass.

`Draw` is called from `(*app).doDrawWidget` (`app.go:992`) on the game
loop. While it runs, no tick and no frame can happen. From reading the
code, the same work is repeated on every redraw of the slider, for
example when the pointer enters or leaves the thumb, since
`prevThumbHovered` is part of the state key
(`basicwidget/slider.go:161`).

## Why it is a bug

The strongest objection is that ticks are meant for a few snap
positions, as in the gallery example with a range of 200 and a step of
10, and that a step of 1 over a billion values is misuse.

The answer is that nothing says so. `SetStep` has no documented limit
and accepts any step. The slider has `Int64`, `Uint64` and `BigInt`
setters for its range, so very large ranges are meant to work, and the
range of a billion does work until a step is set. A step of 1 is the
natural value when the range and the step come from data, such as a
settings form built from a schema, or when a slider and a `NumberInput`
share one parameter and get the same step. The failure is not a clear
error. It is a frozen window and then a process killed for lack of
memory, far from the call that caused it. The cost also starts long
before the freeze: a range of 10,000 already takes more than half a
second per redraw, to draw ticks that cannot be told apart on a bar a
few hundred pixels wide.
