package piecetable_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/guigui-gui/guigui/basicwidget/internal/piecetable"
	"github.com/guigui-gui/guigui/internal/hardening/knownbugs"
)

const (
	fuzzOperationCountMax = 256
	fuzzContentBytesMax   = 4096
	fuzzFragmentCountMax  = 3
)

var fuzzFragments = [...]string{
	"", "a", "b", "word", "é", "日本", "\U0001F600",
	"\n", "\r\n", "\r", "\v", "\f", "\u0085", " ", " ", "x\ny",
}

type fuzzOperation uint8

const (
	fuzzOperationReplace fuzzOperation = iota
	fuzzOperationUpdateByIME
	fuzzOperationReset
	fuzzOperationReadFrom
	fuzzOperationUndo
	fuzzOperationRedo
	fuzzOperationUndoThenRedo
	fuzzOperationAppendHistoryEntry
	fuzzOperationFindLineBounds
	fuzzOperationWriteRange

	fuzzOperationCount
)

type fuzzProgram struct {
	data  []byte
	index int
}

func (program *fuzzProgram) next() (byte, bool) {
	if program.index < len(program.data) {
		value := program.data[program.index]
		program.index++
		return value, true
	} else {
		return 0, false
	}
}

func (program *fuzzProgram) text() string {
	count, _ := program.next()
	var builder strings.Builder
	for fragment := 0; fragment < 1+int(count)%fuzzFragmentCountMax; fragment++ {
		choice, _ := program.next()
		builder.WriteString(fuzzFragments[int(choice)%len(fuzzFragments)])
	}
	return builder.String()
}

func (program *fuzzProgram) span(content string) (int, int) {
	boundaries := runeBoundaries(content)
	first, _ := program.next()
	second, _ := program.next()
	start := boundaries[int(first)%len(boundaries)]
	end := boundaries[int(second)%len(boundaries)]
	return min(start, end), max(start, end)
}

func textAvoidingKnownBugs(text string) string {
	if text == "" && knownbugs.PieceTableFindLineBoundsEmptyPiece != "" {
		return "a"
	} else {
		return text
	}
}

func runeBoundaries(content string) []int {
	boundaries := make([]int, 0, len(content)+1)
	for offset := range content {
		boundaries = append(boundaries, offset)
	}
	return append(boundaries, len(content))
}

func lineBreakEndingAt(content string, end int) bool {
	switch {
	case end >= 1 && strings.ContainsRune("\n\v\f\r", rune(content[end-1])):
		return true
	case end >= 2 && content[end-2:end] == "\u0085":
		return true
	case end >= 3 && (content[end-3:end] == " " || content[end-3:end] == " "):
		return true
	}
	return false
}

func lineBreakStartingAt(content string, start int) bool {
	rest := content[start:]
	switch {
	case rest == "":
		return false
	case strings.ContainsRune("\n\v\f\r", rune(rest[0])):
		return true
	}
	return strings.HasPrefix(rest, "\u0085") || strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, " ")
}

// not checked
func lineBoundsReference(content string, selectionStart int, selectionEnd int) (int, int) {
	selectionStart = min(max(selectionStart, 0), len(content))
	selectionEnd = min(max(selectionEnd, selectionStart), len(content))
	lineStart := 0
	for end := selectionStart; end >= 1; end-- {
		if lineBreakEndingAt(content, end) {
			lineStart = end
			break
		}
	}
	lineEnd := len(content)
	for start := selectionEnd; start < len(content); start++ {
		if lineBreakStartingAt(content, start) {
			lineEnd = start
			break
		}
	}
	return lineStart, lineEnd
}

func tableContent(t *testing.T, table *piecetable.PieceTable, start int, end int) string {
	t.Helper()
	var builder strings.Builder
	written, err := table.WriteRangeTo(&builder, start, end)
	if err != nil {
		t.Fatalf("WriteRangeTo(%d, %d) failed: %v", start, end, err)
	}
	if int(written) != builder.Len() {
		t.Fatalf("WriteRangeTo(%d, %d) reported %d bytes and wrote %d", start, end, written, builder.Len())
	}
	return builder.String()
}

// not checked
func tableAgreesWithModel(t *testing.T, table *piecetable.PieceTable, model string, step int) {
	t.Helper()
	if table.Len() != len(model) {
		t.Fatalf("step %d: Len() is %d, the model holds %d bytes", step, table.Len(), len(model))
	}
	if table.HasText() != (len(model) > 0) {
		t.Fatalf("step %d: HasText() is %t for %d bytes", step, table.HasText(), len(model))
	}
	if content := tableContent(t, table, 0, table.Len()); content != model {
		t.Fatalf("step %d: content is %q, the model holds %q", step, content, model)
	}
	if !utf8.ValidString(model) {
		t.Fatalf("step %d: the model is not valid UTF-8: %q", step, model)
	}
}

func selectionInRange(t *testing.T, table *piecetable.PieceTable, selectionStart int, selectionEnd int, step int) {
	t.Helper()
	if selectionStart < 0 || selectionEnd < 0 {
		t.Fatalf("step %d: selection [%d, %d] is negative", step, selectionStart, selectionEnd)
	}
	if knownbugs.PieceTableRedoSelectionPastEnd != "" {
		return
	}
	if selectionStart > table.Len() || selectionEnd > table.Len() {
		t.Fatalf("step %d: selection [%d, %d] is outside the text of %d bytes",
			step, selectionStart, selectionEnd, table.Len())
	}
}

// not checked
func undoThenRedoReturns(t *testing.T, table *piecetable.PieceTable, model string, step int) {
	t.Helper()
	if !table.CanUndo() {
		return
	}
	if _, _, _, ok := table.Undo(); !ok {
		t.Fatalf("step %d: CanUndo() was true and Undo() did nothing", step)
	}
	if !table.CanRedo() {
		t.Fatalf("step %d: CanRedo() is false right after an Undo()", step)
	}
	if _, _, _, ok := table.Redo(); !ok {
		t.Fatalf("step %d: CanRedo() was true and Redo() did nothing", step)
	}
	if content := tableContent(t, table, 0, table.Len()); content != model {
		t.Fatalf("step %d: Undo() then Redo() gave %q, want %q", step, content, model)
	}
}

func operationApply(t *testing.T, table *piecetable.PieceTable, program *fuzzProgram, model string, step int) string {
	t.Helper()
	kind, _ := program.next()
	switch fuzzOperation(int(kind) % int(fuzzOperationCount)) {
	case fuzzOperationReplace, fuzzOperationUpdateByIME:
		text := program.text()
		start, end := program.span(model)
		if len(model)-(end-start)+len(text) > fuzzContentBytesMax {
			return model
		}
		if fuzzOperation(int(kind)%int(fuzzOperationCount)) == fuzzOperationReplace {
			table.Replace(text, start, end)
		} else {
			table.UpdateByIME(text, start, end)
		}
		return model[:start] + text + model[end:]
	case fuzzOperationReset:
		text := textAvoidingKnownBugs(program.text())
		table.Reset(text)
		return text
	case fuzzOperationReadFrom:
		text := textAvoidingKnownBugs(program.text())
		read, err := table.ReadFrom(strings.NewReader(text))
		if err != nil || int(read) != len(text) {
			t.Fatalf("step %d: ReadFrom read %d of %d bytes: %v", step, read, len(text), err)
		}
		return text
	case fuzzOperationUndo:
		if selectionStart, selectionEnd, _, ok := table.Undo(); ok {
			selectionInRange(t, table, selectionStart, selectionEnd, step)
		}
		return tableContent(t, table, 0, table.Len())
	case fuzzOperationRedo:
		if selectionStart, selectionEnd, _, ok := table.Redo(); ok {
			selectionInRange(t, table, selectionStart, selectionEnd, step)
		}
		return tableContent(t, table, 0, table.Len())
	case fuzzOperationUndoThenRedo:
		undoThenRedoReturns(t, table, model, step)
	case fuzzOperationAppendHistoryEntry:
		start, end := program.span(model)
		table.AppendHistoryEntry(start, end)
	case fuzzOperationFindLineBounds:
		start, end := program.span(model)
		wantStart, wantEnd := lineBoundsReference(model, start, end)
		if gotStart, gotEnd := table.FindLineBounds(start, end); gotStart != wantStart || gotEnd != wantEnd {
			t.Fatalf("step %d: FindLineBounds(%d, %d) on %q is (%d, %d), want (%d, %d)",
				step, start, end, model, gotStart, gotEnd, wantStart, wantEnd)
		}
	case fuzzOperationWriteRange:
		start, end := program.span(model)
		if content := tableContent(t, table, start, end); content != model[start:end] {
			t.Fatalf("step %d: range [%d, %d) is %q, want %q", step, start, end, content, model[start:end])
		}
	}
	return model
}

// not checked
func FuzzPieceTableAgreesWithAPlainString(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 3, 0, 0, 8, 0, 1})
	f.Add([]byte{2, 1, 15, 3, 0, 1, 7, 0, 8, 1, 2, 4, 5, 6})
	f.Add([]byte{0, 2, 8, 13, 0, 0, 0, 0, 9, 0, 1, 8, 1, 1, 8, 2, 2, 9, 0, 3})
	f.Fuzz(func(t *testing.T, data []byte) {
		var table piecetable.PieceTable
		program := fuzzProgram{data: data}
		model := ""
		for step := 0; step < fuzzOperationCountMax && program.index < len(program.data); step++ {
			model = operationApply(t, &table, &program, model, step)
			tableAgreesWithModel(t, &table, model, step)
		}
	})
}

// not checked
func TestLineBoundsReferenceOnKnownLines(t *testing.T) {
	cases := []struct {
		content        string
		selectionStart int
		selectionEnd   int
		wantStart      int
		wantEnd        int
	}{
		{"", 0, 0, 0, 0},
		{"abc", 1, 1, 0, 3},
		{"ab\ncd\nef", 4, 4, 3, 5},
		{"ab\ncd\nef", 3, 5, 3, 5},
		{"ab\ncd\nef", 1, 7, 0, 8},
		{"ab\r\ncd", 3, 3, 3, 3},
		{"ab\r\ncd", 4, 4, 4, 6},
		{"a b\u0085c", 4, 4, 4, 5},
		{"a b\u0085c", 7, 7, 7, 8},
		{"abc", -5, 99, 0, 3},
	}
	for _, entry := range cases {
		gotStart, gotEnd := lineBoundsReference(entry.content, entry.selectionStart, entry.selectionEnd)
		if gotStart != entry.wantStart || gotEnd != entry.wantEnd {
			t.Errorf("lineBoundsReference(%q, %d, %d) is (%d, %d), want (%d, %d)", entry.content,
				entry.selectionStart, entry.selectionEnd, gotStart, gotEnd, entry.wantStart, entry.wantEnd)
		}
	}
}
