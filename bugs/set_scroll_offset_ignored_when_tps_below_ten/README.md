# Panel.SetScrollOffset does nothing when the TPS is below 10 or is SyncWithFPS

- **Shows as:** wrong result, the scroll request is dropped without any error
- **Where:** `basicwidget/panel.go:247`, in `(*panel).SetScrollOffset`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display, no input

## What happens

An app sets `ebiten.SetTPS(ebiten.SyncWithFPS)`, or any TPS from 1 to 9.
Once a `basicwidget.Panel` has been drawn, `Panel.SetScrollOffset` no
longer scrolls. The call returns, the offset stays where it was, and
`OnScroll` never fires. The request is lost for good, not delayed.

The same happens to every caller of the same animation:

- `Panel.SetScrollOffsetByDelta` and `Panel.EnsureRectangleVisible`,
  which end in `SetScrollOffset`;
- `List.JumpToItemByIndex`, which goes through
  `(*virtualScrollPanel).setTopItem`
  (`basicwidget/virtualscrollpanel.go:244`), the twin of the same code.

## What should happen

The panel should end at the offset that was asked for. When the
animation has a length of zero ticks, the offset should be applied at
once, as `ForceSetScrollOffset` does, and as `SetScrollOffset` itself
does before the first draw.

## Reproduction

```sh
cd bugs/set_scroll_offset_ignored_when_tps_below_ten/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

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

const (
	contentWidth  = 100
	contentHeight = 4000
	offsetTarget  = -100
	tickScroll    = 30
	tickCheck     = 90
)

type content struct {
	guigui.DefaultWidget
}

func (content *content) Measure(context *guigui.Context, constraints guigui.Constraints) image.Point {
	return image.Pt(contentWidth, contentHeight)
}

type root struct {
	guigui.DefaultWidget

	panel     basicwidget.Panel
	content   content
	tickCount int
	offsetY   float64
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.panel)
	root.panel.SetContent(&root.content)
	root.panel.OnScroll(root.offsetRecord)
	return nil
}

func (root *root) offsetRecord(context *guigui.Context, offsetX, offsetY float64) {
	root.offsetY = offsetY
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.panel, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	switch root.tickCount {
	case tickScroll:
		root.panel.SetScrollOffset(0, offsetTarget)
	case tickCheck:
		offsetReport(root.offsetY)
	}
	return nil
}

func offsetReport(offsetY float64) {
	if offsetY != offsetTarget {
		fmt.Printf("got offset Y %v, want %v\n", offsetY, offsetTarget)
		os.Exit(1)
	}
	fmt.Printf("offset Y is %v\n", offsetY)
	os.Exit(0)
}

func main() {
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&root{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
```

Output, the same on four runs (two `libEGL warning` lines from the
virtual display are left out):

```text
got offset Y 0, want -100
exit status 1
```

The program shows a panel whose content is 4000 pixels tall. On tick 30
it asks for the offset (0, -100). On tick 90 it compares the last offset
that `OnScroll` reported with -100.

Controls that were run on the same machine:

- With the line `ebiten.SetTPS(ebiten.SyncWithFPS)` removed, so the TPS
  is the default 60, the same program prints `offset Y is -100` and
  exits with status 0.
- With `ebiten.SetTPS(5)` and with `ebiten.SetTPS(9)` it fails the same
  way. With `ebiten.SetTPS(10)` it passes.
- With `ebiten.SetTPS(1)`, and `tickScroll` and `tickCheck` lowered to 3
  and 6 to keep the run short, it fails the same way.
- With `ebiten.SetTPS(0)` Ebitengine runs no ticks at all, so the program
  never reaches tick 30. That value is not part of the claim.
- With `SyncWithFPS` and `tickScroll` set to 1, so that the call comes
  before the first draw, it passes. With `tickScroll` set to 2 it fails.
- With `SyncWithFPS` and `ForceSetScrollOffset` in place of
  `SetScrollOffset` it passes, so the panel and `OnScroll` work in that
  mode and only the animated path is broken.
- With `SyncWithFPS`, a call to `Panel.EnsureRectangleVisible` for a
  rectangle 100 pixels below the viewport leaves the offset at 0, and
  `List.JumpToItemByIndex(100)` on a list of 200 items leaves
  `List.ScrollPosition()` at its zero value. Both scroll as expected at
  60 TPS.

## Why it happens

The length of the scroll animation is a tenth of a second, counted in
ticks (`basicwidget/scroll.go:43`):

```go
func scrollAnimMaxCount() int {
	return ebiten.TPS() / 10
}
```

`ebiten.TPS()` returns -1 for `SyncWithFPS`, and Go's integer division
truncates toward zero, so the result is 0 for -1 and for every TPS from
0 to 9. At a TPS of 0 no tick runs, so the values that matter are -1 and
1 to 9.

`(*panel).SetScrollOffset` starts an animation by storing the target and
this count (`basicwidget/panel.go:238` to `247`):

```go
// Animation supersedes any pending instant change.
p.nextOffsetSet = false
p.isNextOffsetDelta = false
p.nextOffsetX = 0
p.nextOffsetY = 0
p.animStartX = p.offsetX
p.animStartY = p.offsetY
p.animTargetX = x
p.animTargetY = y
p.animCount = scrollAnimMaxCount()
```

The panel treats a positive `animCount` as "an animation is in flight"
(`basicwidget/panel.go:158` to `160`). With a count of 0 there is none.
The panel's next `Tick` calls `(*panel).advanceScrollAnimation`
(`basicwidget/panel.go:519`), which returns at once
(`basicwidget/panel.go:485`):

```go
if p.animCount <= 0 {
	return false
}
```

The only lines that copy `animTargetX` and `animTargetY` into the
offset are below that check (`basicwidget/panel.go:490` and `491`), so
the target is never applied. `SetScrollOffset` has also just cleared
the pending instant change, so nothing else is left to move the panel.
An instant change queued earlier in the same tick with
`ForceSetScrollOffset` is discarded with it.

Before the first draw the call takes another path
(`basicwidget/panel.go:222`) and goes to `forceSetScrollOffset`, which
is why the request works at startup and stops working afterwards.

`(*virtualScrollPanel).setTopItem` has the same shape: it clears the
pending change, stores the target and sets
`p.vAnimCount = scrollAnimMaxCount()`
(`basicwidget/virtualscrollpanel.go:244`), and
`(*virtualScrollPanel).advanceScrollAnimation` returns early on a count
of 0 (`basicwidget/virtualscrollpanel.go:715`).

## Why it is a bug

The strongest objection is that Guigui expects the default 60 TPS, and
that a TPS below 10 is not a sensible setting for a GUI.

Guigui's own documentation says a widget's `Tick` runs "60 times per
second by default, or whatever TPS the user has configured"
(`doc.go:18` to `19`), and the durations are written as fractions of
`ebiten.TPS()` so that they follow that setting. `SyncWithFPS` is a
documented Ebitengine mode, a natural choice for an app that wants to
update once per frame, and it is the value that hits this. Nothing warns
that it is unsupported.

A zero-length animation has an obvious meaning: arrive at once. The code
already does that for the instant setters and before the first draw.
Here the call instead succeeds and does nothing, with no panic, no log
and no event, so `EnsureRectangleVisible`, list jumps and anything else
built on the animated setters stop scrolling, and the app has no way to
find out why.
