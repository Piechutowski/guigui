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
