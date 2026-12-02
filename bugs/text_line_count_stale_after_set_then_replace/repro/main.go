package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/guigui-gui/guigui/basicwidget"
)

func main() {
	var text basicwidget.Text
	text.SetMultiline(true)
	fmt.Printf("empty: LineCount %d\n", text.LineCount())
	text.ForceSetValue("one\ntwo\nthree")
	text.ReplaceValueAtSelection("!")
	got := text.LineCount()
	value := text.Value()
	want := strings.Count(value, "\n") + 1
	fmt.Printf("after ReplaceValueAtSelection: value %q, LineCount %d\n", value, got)
	if got != want {
		fmt.Printf("got %d lines, want %d\n", got, want)
		os.Exit(1)
	}
}
