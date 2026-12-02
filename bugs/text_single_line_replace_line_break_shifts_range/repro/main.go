package main

import (
	"fmt"
	"os"

	"github.com/guigui-gui/guigui/basicwidget"
)

func main() {
	var text basicwidget.Text
	text.ForceSetValue("0123456789")
	text.SetSelection(10, 10)
	text.ReplaceValueAtSelection("a\r\nb")
	got := text.Value()
	want := "0123456789a b"
	if got != want {
		fmt.Printf("got %q, want %q\n", got, want)
		os.Exit(1)
	}
}
