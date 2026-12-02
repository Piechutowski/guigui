# LinearLayout.Measure measures each default-size item twice, so the calls to a leaf's Measure double with every same-direction nesting level

- **Shows as:** cost, `got 65536 calls, want at most 32`
- **Where:** `layout.go:347`, in `LinearLayout.Measure`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input

## What happens

`LinearLayout.Measure` asks every default-size item for its size twice,
once for the size along the direction and once for the size across it.
When the item is itself a `LinearLayout` in the same direction, each of
those two calls again asks its own item twice. A nest of `d` layouts
around one widget calls that widget's `Measure` `2^d` times for a
single `Measure` of the outermost layout: 2, 4, 8, and 65536 calls at
16 levels. The size returned is the same at every depth.

## What should happen

The number of calls should grow with the number of layouts, not double
with each one. In this nest the widget is only ever asked two different
questions, `Constraints{}` and `FixedWidthConstraints(10)`, so the same
two answers are computed again and again. The program allows two calls
per level, which is generous.

## Reproduction

```sh
cd bugs/linear_layout_measure_nested_exponential/repro
go run .
```

```go
package main

import (
	"fmt"
	"image"
	"os"

	"github.com/guigui-gui/guigui"
)

const depthMax = 16

type leaf struct {
	guigui.DefaultWidget

	measureCount int
}

func (leaf *leaf) Measure(context *guigui.Context, constraints guigui.Constraints) image.Point {
	leaf.measureCount++
	return image.Pt(10, 10)
}

func layoutNested(depth int, widget guigui.Widget) guigui.LinearLayout {
	layout := guigui.LinearLayout{
		Items: []guigui.LinearLayoutItem{{Widget: widget}},
	}
	for level := 1; level < depth; level++ {
		layout = guigui.LinearLayout{
			Items: []guigui.LinearLayoutItem{{Layout: layout}},
		}
	}
	return layout
}

func layoutMeasure(depth int) (image.Point, int) {
	var widget leaf
	size := layoutNested(depth, &widget).Measure(nil, guigui.Constraints{})
	return size, widget.measureCount
}

func main() {
	for depth := 1; depth <= depthMax; depth++ {
		size, count := layoutMeasure(depth)
		fmt.Printf("depth %d: size %v, %d calls\n", depth, size, count)
	}
	_, got := layoutMeasure(depthMax)
	want := 2 * depthMax
	if got > want {
		fmt.Printf("got %d calls, want at most %d\n", got, want)
		os.Exit(1)
	}
}
```

Output:

```text
depth 1: size (10,10), 2 calls
depth 2: size (10,10), 4 calls
depth 3: size (10,10), 8 calls
depth 4: size (10,10), 16 calls
depth 5: size (10,10), 32 calls
depth 6: size (10,10), 64 calls
depth 7: size (10,10), 128 calls
depth 8: size (10,10), 256 calls
depth 9: size (10,10), 512 calls
depth 10: size (10,10), 1024 calls
depth 11: size (10,10), 2048 calls
depth 12: size (10,10), 4096 calls
depth 13: size (10,10), 8192 calls
depth 14: size (10,10), 16384 calls
depth 15: size (10,10), 32768 calls
depth 16: size (10,10), 65536 calls
got 65536 calls, want at most 32
exit status 1
```

The context is `nil` only to keep the program short: the layouts pass
it on without reading it, and the widget ignores it. Every layout uses
the zero `Direction`, which is horizontal. The program runs in well
under a second.

## Why it happens

`LinearLayout.Measure` (`layout.go:277`) works in two steps, and each
step measures the item.

1. It calls `appendSizesInPixels` (`layout.go:308`) to get each item's
   size along the direction. For an item with the default `Size`, that
   calls `linearLayoutItemDefaultAlongSize` (`layout.go:220`), which
   calls `item.Layout.Measure(context, Constraints{})` at
   `layout.go:175`, or `item.Widget.Measure` at `layout.go:191`. This
   is the first call.
2. Unless the across dimension is fixed by the constraints
   (`layout.go:312` to `layout.go:325`), the loop that follows measures
   the item again for its across size, with the along size from step 1:
   `item.Layout.Measure(context, FixedWidthConstraints(s))` at
   `layout.go:347`, or `item.Widget.Measure` at `layout.go:332`. This
   is the second call.

Both calls reach the inner layout with its across dimension, the
height, not fixed: the first has no constraint and the second fixes
only the width, which is the inner layout's along dimension. So the
inner layout takes both steps both times, and passes two calls on for
each call it receives. Nothing remembers an answer, so the count at the
innermost widget is 2 multiplied by itself once per level.

The doubling stops where the across dimension is fixed. Measuring the
same nests with `FixedHeightConstraints(100)` calls the widget once at
every depth. An item with a `FixedSize` does not double either: step 1
does not measure it (`layout.go:222`), so it is measured once.

## Why it is a bug

The strongest objection is that two measurements per item are the
design: the across size can depend on the along size, as with wrapped
text, and real layouts are only a few levels deep.

Two measurements per item are fine. The defect is that they compound,
so the cost is exponential in the depth while the questions asked stay
the same two. The comment at `layout.go:310` shows that skipping
measurements whose result is not needed is already a goal of this
function.

The depth is not only the depth of `Layout` items. A composite widget
whose `Measure` returns its own layout's `Measure`, the pattern
recommended in `skills/using-guigui/SKILL.md` under "Share one layout
between `Layout` and `Measure`", is one more level, and such widgets
nest inside each other in any app. I ran three variants of the program
that are not part of the reproduction:

- Each level a widget that measures itself through a one-item
  `LinearLayout`: the same counts, 4096 calls at depth 12.
- Directions alternating between horizontal and vertical: the counts
  follow the Fibonacci numbers, 2, 3, 5, 8, and 377 at depth 12. That
  is slower growth, and still exponential.
- The nest as a default-size item of a vertical layout that is laid
  out with `LayoutWidgets` in fixed bounds, as a running app does:
  4108 calls at depth 12.

A leaf `Measure` is not free. For a text widget it means measuring
text. Ten levels of same-direction nesting, counting widgets and
layouts together, turn one measurement into 1024.
