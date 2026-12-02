package main

import (
	"fmt"

	"github.com/guigui-gui/guigui/basicwidget"
)

func main() {
	var list basicwidget.List[string]
	list.SetItems([]basicwidget.ListItem[string]{
		{Text: "First", Value: "first"},
		{Text: "Second", Value: "second"},
	})
	index := list.SelectedItemIndex()
	_, found := list.ItemByIndex(index)
	fmt.Println("ItemCount:", list.ItemCount())
	fmt.Println("SelectedItemIndex:", index)
	fmt.Println("ItemByIndex found:", found)
	fmt.Println("IsItemAvailable:", list.IsItemAvailable(index))
	fmt.Println("ID:", list.ID(index))
}
