package main

import (
	"fmt"

	"github.com/guigui-gui/guigui"
)

func main() {
	layout := guigui.LinearLayout{
		Items: []guigui.LinearLayoutItem{
			{Size: guigui.FlexibleSize(0)},
		},
	}
	fmt.Println(layout.Measure(nil, guigui.Constraints{}))
}
