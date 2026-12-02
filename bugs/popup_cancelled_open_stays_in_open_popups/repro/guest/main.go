package main

import (
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type marker struct {
	guigui.DefaultWidget
}

func (marker *marker) Measure(context *guigui.Context, constraints guigui.Constraints) image.Point {
	return image.Pt(120, 40)
}

func (marker *marker) Draw(context *guigui.Context, widgetBounds *guigui.WidgetBounds, dst *ebiten.Image) {
	dst.Fill(color.RGBA{R: 255, G: 0, B: 255, A: 255})
}

type root struct {
	guigui.DefaultWidget

	tooltipArea basicwidget.TooltipArea
	marker      marker
	popup       basicwidget.Popup
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.tooltipArea)
	adder.AddWidget(&root.popup)

	root.tooltipArea.SetContent(&root.marker)
	root.popup.SetModal(false)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	bounds := widgetBounds.Bounds()
	middle := (bounds.Min.Y + bounds.Max.Y) / 2
	layouter.LayoutWidget(&root.popup, image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, middle))
	layouter.LayoutWidget(&root.tooltipArea, image.Rect(bounds.Min.X, middle, bounds.Max.X, bounds.Max.Y))
}

func (root *root) HandleButtonInput(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds,
) guigui.HandleInputResult {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyO):
		root.popup.SetOpen(true)
	case inpututil.IsKeyJustPressed(ebiten.KeyC):
		root.popup.SetOpen(false)
	case inpututil.IsKeyJustPressed(ebiten.KeyB):
		root.popup.SetOpen(true)
		root.popup.SetOpen(false)
	default:
		return guigui.HandleInputResult{}
	}
	return guigui.HandleInputByWidget(root)
}

func main() {
	var root root
	if err := guigui.Run(&root, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
