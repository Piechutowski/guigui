# Form.Measure returns (0,0) when the last item is hidden and the fixed width is below the natural width

- **Shows as:** wrong result, `got (0,0), want (87,36)`
- **Where:** `basicwidget/form.go:218`, in `(*Form).Measure`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display, no input

## What happens

A `basicwidget.Form` whose last item is hidden measures as `(0,0)` when
it is asked for its size at a fixed width that is smaller than its
natural width. Both the width and the height are lost. A parent that
sizes the form from this answer gives it a height of 0. The form then
draws no background and no border, and its visible items are drawn
over whatever the parent placed below the form.

An item is hidden when all of its widgets are invisible, for example
after `context.SetVisible(widget, false)`.

## What should happen

`Measure` should return the fixed width it was given, and the height of
the visible items. In the program below that is `(87,36)`: one pixel
narrower than the natural size `(88,36)`, and the one visible item
still fits on one line.

The same form gives that answer when the hidden item is not the last
one. With the two items of the program swapped, so the hidden item
comes first, the program prints
`fixed width 87: got (87,36), as wanted` and exits with status 0.

## Reproduction

```sh
cd bugs/form_measure_trailing_hidden_item_zero/repro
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

type root struct {
	guigui.DefaultWidget

	form        basicwidget.Form
	shownLabel  basicwidget.Text
	hiddenLabel basicwidget.Text
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.form)
	root.shownLabel.SetValue("Shown")
	root.form.SetItems([]basicwidget.FormItem{
		{PrimaryWidget: &root.shownLabel},
		{PrimaryWidget: &root.hiddenLabel},
	})
	context.SetVisible(&root.hiddenLabel, false)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.form, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	natural := root.form.Measure(context, guigui.Constraints{})
	width := natural.X - 1
	got := root.form.Measure(context, guigui.FixedWidthConstraints(width))
	want := image.Pt(width, natural.Y)
	fmt.Printf("natural size %v\n", natural)
	if got != want {
		fmt.Printf("fixed width %d: got %v, want %v\n", width, got, want)
		os.Exit(1)
	}
	fmt.Printf("fixed width %d: got %v, as wanted\n", width, got)
	os.Exit(0)
	return nil
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	var root root
	if err := guigui.Run(&root, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Output, without the two `libEGL warning` lines of the virtual display:

```text
natural size (88,36)
fixed width 87: got (0,0), want (87,36)
exit status 1
```

The program opens a window only because a usable `*guigui.Context`
exists only inside a running app. It needs no input. It measures on
the first tick, after the first `Build` and `Layout`, and exits. The
exact numbers depend on the font and on the device scale. The `(0,0)`
does not.

## Why it happens

`Form.Measure` first computes the natural size, skipping hidden items
(`basicwidget/form.go:182`). When the fixed width is at least the
natural width it returns `(w, s.Y)` and is right
(`basicwidget/form.go:207`).

When the fixed width is smaller, it calls `appendItemBounds` with the
origin `(0,0)` to get one rectangle per item
(`basicwidget/form.go:214`). For a hidden item `appendItemBounds`
appends an empty rectangle and moves on (`basicwidget/form.go:80`):

```go
if f.isItemOmitted(context, item) {
	itemBounds = append(itemBounds, image.Rectangle{})
	continue
}
```

`Measure` then takes the size from the last and the first rectangle
(`basicwidget/form.go:218`):

```go
return f.cachedItemBoundsForMeasure[len(f.cachedItemBoundsForMeasure)-1].Max.Sub(f.cachedItemBoundsForMeasure[0].Min)
```

When the last item is hidden, the last rectangle is the empty one. Its
`Max` is `(0,0)`, the first `Min` is `(0,0)` too, so the result is
`(0,0)`. A hidden item anywhere else does no harm: a hidden first item
has `Min` `(0,0)`, which is the origin `Measure` passed in anyway.

A vertical `guigui.LinearLayout` asks its widgets for exactly this, a
height at a fixed width (`layout.go:199`), so such a form in a column
that is narrower than the form's natural width gets a height of 0.
`Form.Layout` still places the visible items, because it uses the
form's position and width and not its height
(`basicwidget/form.go:59`). So they are drawn outside the form's
bounds, over the next widget of the column.

## Why it is a bug

Someone could say that a hidden item should be removed from `SetItems`
instead of being hidden. But `Form` supports hidden items on purpose:
`isItemOmitted` (`basicwidget/form.go:66`) exists to skip them, the
natural size skips them, and `Layout` gives them no row. This return
statement forgets them.

The answer also depends on things that should not matter. The same form
measures right at its natural width and wrong one pixel below it. The
same two items measure right in one order and wrong in the other. And
with a fixed width every other path of `Measure` returns that width,
while this one returns 0.
