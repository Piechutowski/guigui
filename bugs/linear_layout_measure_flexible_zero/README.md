# LinearLayout.Measure divides by zero for an item with FlexibleSize(0)

- **Shows as:** panic, `runtime error: integer divide by zero`
- **Where:** `layout.go:226`, in `(*LinearLayout).appendSizesInPixels`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input

## What happens

`LinearLayout.Measure` panics when the layout has an item whose size is
`FlexibleSize(0)` and the layout is measured without a fixed size along
its direction.

## What should happen

`Measure` should return a size. The same layout does not panic when it
is laid out, or measured with a fixed size along its direction that
leaves room after the padding: there the zero weight is tolerated and
the item gets no share of the space.
So a weight of zero is either valid everywhere, or `FlexibleSize`
should reject it where it is made, with a message that names the
mistake.

## Reproduction

```sh
cd bugs/linear_layout_measure_flexible_zero/repro
go run .
```

```go
package main

import (
	"fmt"

	"github.com/guigui-gui/guigui"
)

func main() {
	layout := guigui.LinearLayout{
		Items: []guigui.LinearLayoutItem{
			{Size: guigui.FlexibleSize(0)},
		},
	}
	fmt.Println(layout.Measure(nil, guigui.Constraints{}))
}
```

Output, with the argument values, the code offsets and the directories
of the file names left out:

```text
panic: runtime error: integer divide by zero

goroutine 1 [running, locked to thread]:
github.com/guigui-gui/guigui.(*LinearLayout).appendSizesInPixels(...)
	layout.go:226
github.com/guigui-gui/guigui.LinearLayout.Measure(...)
	layout.go:308
main.main()
	main.go:15
exit status 2
```

The context is `nil` only to keep the program short: the item has no
widget, so nothing reads the context before the division. The same
panic happens inside a running app, when a widget's `Measure` calls
`LinearLayout.Measure` with unconstrained `Constraints`.

## Why it happens

`Measure` passes the size that the constraints fix along the direction,
less the padding and never below zero, or zero when they fix none
(`layout.go:308`). `appendSizesInPixels` has two paths for flexible
items. When that size is positive, or when the layout is laid out, it
sums the weights into `denom` and only divides if `denom > 0`
(`layout.go:246`). When `Measure` passes zero (`layout.go:208`), it
rounds each item's default size up to a multiple of its weight, and
divides by the weight without checking it (`layout.go:226`):

```go
unitSizeForFlexibleSize = max(unitSizeForFlexibleSize, (sizesInPixels[origLen+i]+item.Size.value-1)/item.Size.value)
```

`FlexibleSize` (`layout.go:50`) stores any `int`, so the weight can be
zero, and a negative weight reaches the same line.

## Why it is a bug

`FlexibleSize` accepts zero, and nothing in its documentation rules it
out. Two paths of the same function disagree about whether zero is
allowed. A weight computed at run time, such as a ratio that can reach
zero, turns into a crash only in the layouts that are measured without
a fixed size, which is far from where the zero was made.
