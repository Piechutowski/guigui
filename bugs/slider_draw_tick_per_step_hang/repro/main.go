package main

import (
	"fmt"
	"image"
	"os"
	"time"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	valueMax     = 1_000_000_000
	tickStepSet  = 30
	tickCountMax = 40
	frameTimeMax = time.Second
)

var sliderBounds = image.Rect(40, 40, 340, 80)

type root struct {
	guigui.DefaultWidget

	slider    basicwidget.Slider
	tickCount int
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.slider)
	root.slider.SetMinimumValue(0)
	root.slider.SetMaximumValue(valueMax)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.slider, sliderBounds)
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	switch root.tickCount {
	case tickStepSet:
		fmt.Printf("%d ticks passed with the range 0 to %d and no step\n", tickStepSet, valueMax)
		root.slider.SetStep(1)
		time.AfterFunc(frameTimeMax, hangReport)
	case tickCountMax:
		fmt.Printf("%d more ticks passed after Slider.SetStep(1)\n", tickCountMax-tickStepSet)
		os.Exit(0)
	}
	return nil
}

func hangReport() {
	fmt.Printf("hang: the frame after Slider.SetStep(1) did not finish within %v\n", frameTimeMax)
	os.Exit(1)
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&root{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
