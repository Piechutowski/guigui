package main

import (
	"fmt"
	"math"
	"os"

	"github.com/guigui-gui/guigui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	opacityHalf   = 0.5
	tickHalfSet   = 20
	tickHalfStart = 40
	tickHalfEnd   = 100
	tickNaNSet    = 120
	tickNaNStart  = 140
	tickNaNEnd    = 200
	idleTickCount = tickNaNEnd - tickNaNStart
)

type rootWidget struct {
	guigui.DefaultWidget

	tickCount       int
	buildCount      int
	buildCountStart int
	buildCountHalf  int
}

func (root *rootWidget) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	root.buildCount++
	return nil
}

func (root *rootWidget) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	switch root.tickCount {
	case tickHalfSet:
		context.SetOpacity(root, opacityHalf)
	case tickHalfStart, tickNaNStart:
		root.buildCountStart = root.buildCount
	case tickHalfEnd:
		root.buildCountHalf = root.buildCount - root.buildCountStart
	case tickNaNSet:
		context.SetOpacity(root, math.NaN())
	case tickNaNEnd:
		root.report(context.Opacity(root))
	}
	return nil
}

func (root *rootWidget) report(opacity float64) {
	buildCountNaN := root.buildCount - root.buildCountStart
	fmt.Printf("after SetOpacity(%v): %d builds in %d idle ticks\n", opacityHalf, root.buildCountHalf, idleTickCount)
	fmt.Printf("after SetOpacity(NaN): %d builds in %d idle ticks, Opacity returns %v\n",
		buildCountNaN, idleTickCount, opacity)
	if buildCountNaN != root.buildCountHalf {
		fmt.Printf("got %d builds in %d idle ticks after SetOpacity(NaN), want %d\n",
			buildCountNaN, idleTickCount, root.buildCountHalf)
		os.Exit(1)
	}
	os.Exit(0)
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&rootWidget{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
