package main

import (
	"fmt"
	"image"
	"os"

	"github.com/guigui-gui/guigui"
)

const depthMax = 16

type leaf struct {
	guigui.DefaultWidget

	measureCount int
}

func (leaf *leaf) Measure(context *guigui.Context, constraints guigui.Constraints) image.Point {
	leaf.measureCount++
	return image.Pt(10, 10)
}

func layoutNested(depth int, widget guigui.Widget) guigui.LinearLayout {
	layout := guigui.LinearLayout{
		Items: []guigui.LinearLayoutItem{{Widget: widget}},
	}
	for level := 1; level < depth; level++ {
		layout = guigui.LinearLayout{
			Items: []guigui.LinearLayoutItem{{Layout: layout}},
		}
	}
	return layout
}

func layoutMeasure(depth int) (image.Point, int) {
	var widget leaf
	size := layoutNested(depth, &widget).Measure(nil, guigui.Constraints{})
	return size, widget.measureCount
}

func main() {
	for depth := 1; depth <= depthMax; depth++ {
		size, count := layoutMeasure(depth)
		fmt.Printf("depth %d: size %v, %d calls\n", depth, size, count)
	}
	_, got := layoutMeasure(depthMax)
	want := 2 * depthMax
	if got > want {
		fmt.Printf("got %d calls, want at most %d\n", got, want)
		os.Exit(1)
	}
}
