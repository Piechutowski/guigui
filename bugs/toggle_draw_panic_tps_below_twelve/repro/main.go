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
