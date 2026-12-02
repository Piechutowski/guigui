package main

import (
	"fmt"
	"image"
	"os"
	"time"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
)

const (
	windowWidth  = 640
	windowHeight = 480
	lifetimeMax  = 60 * time.Second

	value = "cafe latte\ncaf\xe9 latte"
)

type root struct {
	guigui.DefaultWidget

	text basicwidget.Text
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	context.SetPreferredKeyBindingMode(guigui.KeyBindingModeControlDefault)
	adder.AddWidget(&root.text)
	root.text.SetSelectable(true)
	root.text.SetMultiline(true)
	root.text.SetValue(value)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.text, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	start, end := root.text.Selection()
	_, err := fmt.Println(start, end)
	return err
}

func main() {
	time.AfterFunc(lifetimeMax, func() {
		os.Exit(2)
	})
	var root root
	err := guigui.Run(&root, &guigui.RunOptions{
		Title:      "repro guest",
		WindowSize: image.Pt(windowWidth, windowHeight),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
