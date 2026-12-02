# List.ID panics for an index that ItemByIndex and its other siblings accept

- **Shows as:** panic, `runtime error: index out of range [-1]`
- **Where:** `basicwidget/list.go:417`, in `(*List[T]).ID`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input

## What happens

`List.ID(index)` panics with a plain slice index error when `index` is
outside `[0, ItemCount())`. The simplest way to get there is a list with
no selection: `SelectedItemIndex` returns `-1`, and
`list.ID(list.SelectedItemIndex())` ends the program.

Two more accessors do the same:

- `List.SetItemString(str, index)`, at `basicwidget/list.go:577`;
- `Table.ID(index)`, at `basicwidget/table.go:263`.

## What should happen

The other methods of `List` and `Table` that take an item index accept
any `int` and report an index with no item in their result:
`ItemByIndex` returns `false`, `ItemBounds` returns an empty rectangle,
`IsItemAvailable` and `IsItemInViewport` return `false`, and
`SelectItemByIndex` clears the selection. `ID` and `SetItemString`
should either behave the same way, for example return `nil` and do
nothing, or state in their documentation that the index must be valid
and stop with a message that names the mistake.

## Reproduction

```sh
cd bugs/list_id_index_out_of_range/repro
go run .
```

```go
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
```

Output, with the file paths shortened:

```text
ItemCount: 2
SelectedItemIndex: -1
ItemByIndex found: false
IsItemAvailable: false
panic: runtime error: index out of range [-1]

goroutine 1 [running, locked to thread]:
github.com/guigui-gui/guigui/basicwidget.(*List[...]).ID(...)
	basicwidget/list.go:417
main.main()
	main.go:21 +0x417
exit status 2
```

A list and a table of two items each were also tried with the other
calls, one call per run. Each run ended with the panic shown:

| Call, on two items | Panic |
|---|---|
| `list.ID(2)` | `index out of range [2] with length 2`, at `list.go:417` |
| `list.SetItemString("x", -1)` | `index out of range [-1]`, at `widgetslice.go:21` from `list.go:577` |
| `list.SetItemString("x", 2)` | `index out of range [2] with length 2`, at `widgetslice.go:21` from `list.go:577` |
| `table.ID(table.SelectedItemIndex())`, nothing selected | `index out of range [-1]`, at `widgetslice.go:21` from `table.go:263` |
| `table.ID(2)` | `index out of range [2] with length 2`, at `widgetslice.go:21` from `table.go:263` |

With the valid indexes 0 and 1 the three methods return normally.

## Why it happens

`List.ID` indexes its slice with the caller's value and no check
(`basicwidget/list.go:416`):

```go
func (l *List[T]) ID(index int) any {
	return l.abstractListItems[index].Value
}
```

`List.SetItemString` (`basicwidget/list.go:576`) and `Table.ID`
(`basicwidget/table.go:262`) pass the index to `WidgetSlice.At`, which
indexes its own slice the same way (`widgetslice.go:20`).

Next to them, `List.ItemByIndex` checks the same index before it uses
it (`basicwidget/list.go:366`):

```go
func (l *List[T]) ItemByIndex(index int) (ListItem[T], bool) {
	if index < 0 || index >= l.listItemWidgets.Len() {
		return ListItem[T]{}, false
	}
	return l.listItemWidgets.At(index).item, true
}
```

So do `listContent.ItemBounds` (`basicwidget/list.go:1085`),
`listContent.isItemInViewport` (`basicwidget/list.go:1118`),
`abstractList.ItemByIndex` (`basicwidget/abstractlist.go:120`), which
serves `IsItemAvailable`, and `abstractList.SelectItemByIndex`
(`basicwidget/abstractlist.go:128`).

The index `-1` is not an exotic value. `abstractList.SelectedItemIndex`
returns it whenever nothing is selected
(`basicwidget/abstractlist.go:350`), and the library's own
`List.SelectedItem` passes that result straight to `ItemByIndex`
(`basicwidget/list.go:362`), relying on the check.

## Why it is a bug

The strongest objection: an index outside the list is the caller's
mistake, and Go code commonly panics on it, as a slice does and as
`WidgetSlice.At` does. That is a fair position, and upstream may choose
it.

The answer is that `List` and `Table` have already chosen the other
position. Every other method that takes an item index treats a missing
item as a normal answer, and `SelectedItemIndex` hands out `-1` as a
normal result. A caller who learned from `ItemByIndex`, `ItemBounds`
and `SelectItemByIndex` that an index needs no guard gets a crash from
`ID`, and only when nothing is selected or when the items shrank after
the index was taken, which a quick test of the app may never show.
Neither `ID` nor `SetItemString` has a documentation comment, so no
precondition is stated, and the panic message names an internal slice
index, not the method's rule. If the panic is intended, a sentence of
documentation and a message that says so would settle it.
