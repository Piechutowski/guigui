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
