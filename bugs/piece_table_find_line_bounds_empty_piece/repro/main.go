package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	tickLoad  = 5
	tickJudge = 30
)

type root struct {
	guigui.DefaultWidget

	textInput basicwidget.TextInput
	tickCount int
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.textInput)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.textInput, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	root.tickCount++
	if root.tickCount == tickLoad {
		if _, err := root.textInput.ReadValueFrom(strings.NewReader("")); err != nil {
			return err
		}
		root.textInput.ReplaceValueAtSelection("a")
		context.SetFocused(&root.textInput, true)
	}
	if root.tickCount == tickJudge {
		os.Exit(verdictReport(context, &root.textInput))
	}
	return nil
}

func verdictReport(context *guigui.Context, textInput *basicwidget.TextInput) int {
	if !context.IsFocusedOrHasFocusedDescendant(textInput) {
		fmt.Println("harness: the text input did not take the focus")
		return 2
	}
	if value := textInput.Value(); value != "a" {
		fmt.Printf("harness: the text input holds %q, want %q\n", value, "a")
		return 2
	}
	fmt.Printf("no panic: the focused text input holds %q after %d ticks\n", textInput.Value(), tickJudge)
	return 0
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	if err := guigui.Run(&root{}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
