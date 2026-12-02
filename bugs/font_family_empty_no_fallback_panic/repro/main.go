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
