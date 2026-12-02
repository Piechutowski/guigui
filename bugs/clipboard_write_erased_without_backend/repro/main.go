package main

import (
	"fmt"
	"os"
	"time"

	"github.com/guigui-gui/guigui/clipboard"
)

const (
	textWritten = "copied"
	pollWait    = 2500 * time.Millisecond
)

func main() {
	if err := os.Unsetenv("DISPLAY"); err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(2)
	}
	if err := clipboard.Write(clipboard.Contents{Text: []byte(textWritten)}); err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(2)
	}
	textCheck("right after Write")
	time.Sleep(pollWait)
	textCheck("2.5 seconds after Write")
}

func textCheck(moment string) {
	contents, err := clipboard.Read()
	if err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(2)
	}
	if string(contents.Text) == textWritten {
		fmt.Printf("%s: got %q\n", moment, contents.Text)
	} else {
		fmt.Printf("%s: got %q, want %q\n", moment, contents.Text, textWritten)
		os.Exit(1)
	}
}
