package piecetable_test

import (
	"testing"

	"github.com/guigui-gui/guigui/basicwidget/internal/piecetable"
)

func TestReproRedoSelectionAfterShrinkingComposition(t *testing.T) {
	var table piecetable.PieceTable
	table.UpdateByIME("abcdef", 0, 0)
	table.UpdateByIME("abc", 0, 6)
	if _, _, _, ok := table.Undo(); !ok {
		t.Fatal("Undo did nothing")
	}
	selectionStart, selectionEnd, _, ok := table.Redo()
	if !ok {
		t.Fatal("Redo did nothing")
	}
	if selectionEnd > table.Len() {
		t.Fatalf("got selection [%d, %d] for a text of %d bytes, want it inside the text",
			selectionStart, selectionEnd, table.Len())
	}
}
