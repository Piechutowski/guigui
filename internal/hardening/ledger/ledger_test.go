package ledger

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/guigui-gui/guigui/internal/hardening/knownbugs"
)

const bugsDirectory = "../../../bugs"

func rowValid() [cellCount]string {
	var cells [cellCount]string
	cells[cellName] = "a"
	cells[cellState] = "reproduced"
	cells[cellShowsAs] = "panic"
	cells[cellClass] = ClassBug
	cells[cellReach] = "some apps"
	cells[cellSignature] = "x"
	cells[cellForm] = FormProgram
	cells[cellNeeds] = NeedsNothing
	cells[cellIssue] = "-"
	cells[cellNote] = "-"
	return cells
}

func rowBuild(cells [cellCount]string) string {
	return "| " + strings.Join(cells[:], " | ") + " |\n"
}

func ledgerRead(t *testing.T) []Bug {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(bugsDirectory, "ledger.md"))
	if err != nil {
		t.Fatal(err)
	}
	bugs, err := Parse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	return bugs
}

// not checked
func TestParseAcceptsAWellFormedLedger(t *testing.T) {
	first := rowValid()
	first[cellName], first[cellSignature] = "first_bug", "divide by zero"
	second := rowValid()
	second[cellName], second[cellState], second[cellSignature] = "second_bug", "solved", "-"
	second[cellForm], second[cellNeeds] = "test basicwidget/internal/chunk", "display"
	second[cellIssue], second[cellNote] = "https://example.org/1", "fixed"
	text := "# Ledger\n\n" + Header + "\n" + Rule + "\n" +
		rowBuild(first) + rowBuild(second) + "\ntrailing text\n"
	bugs, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(bugs) != 2 {
		t.Fatalf("got %d bugs, want 2", len(bugs))
	}
	if bugs[0].Name != "first_bug" || bugs[0].State != StateReproduced || bugs[0].NeedsDisplay || bugs[0].IsTest() {
		t.Fatalf("first bug parsed as %+v", bugs[0])
	}
	if bugs[1].State != StateSolved || !bugs[1].NeedsDisplay || bugs[1].Note != "fixed" {
		t.Fatalf("second bug parsed as %+v", bugs[1])
	}
	if bugs[1].PackageDirectory != "basicwidget/internal/chunk" {
		t.Fatalf("second bug has package directory %q", bugs[1].PackageDirectory)
	}
}

// not checked
func TestParseRejectsMalformedLedgers(t *testing.T) {
	head := Header + "\n" + Rule + "\n"
	row := rowBuild(rowValid())
	if bugs, err := Parse(head + row); err != nil || len(bugs) != 1 {
		t.Fatalf("the row the cases are built from must parse: %d bugs, %v", len(bugs), err)
	}
	changed := func(cell int, value string) string {
		cells := rowValid()
		cells[cell] = value
		return head + rowBuild(cells)
	}
	cases := map[string]string{
		"no header":                  row,
		"header without rule":        Header + "\n" + row,
		"too few cells":              head + strings.TrimSuffix(row, " - |\n") + "\n",
		"too many cells":             head + strings.TrimSuffix(row, "\n") + " - |\n",
		"unknown state":              changed(cellState, "open"),
		"name with a capital":        changed(cellName, "Abc"),
		"name starting with a digit": changed(cellName, "1abc"),
		"empty name":                 changed(cellName, ""),
		"unknown class":              changed(cellClass, "feature"),
		"unknown reach":              changed(cellReach, "nobody"),
		"unknown form":               changed(cellForm, "script"),
		"test form without package":  changed(cellForm, "test"),
		"test form leaving the tree": changed(cellForm, "test ../other"),
		"test form with a root path": changed(cellForm, "test /etc"),
		"unknown need":               changed(cellNeeds, "gpu"),
		"unsolved without signature": changed(cellSignature, "-"),
		"duplicate name":             head + row + row,
		"row that is not a row":      head + strings.TrimPrefix(row, "| "),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			if bugs, err := Parse(text); err == nil {
				t.Fatalf("parsed %d bugs, want an error", len(bugs))
			}
		})
	}
}

// not checked
func TestTitleIsTheFirstLineOfThePage(t *testing.T) {
	title, err := Title("# Toggle.Draw panics\n\n- **Shows as:** panic\n")
	if err != nil || title != "Toggle.Draw panics" {
		t.Fatalf("got title %q and error %v", title, err)
	}
	for _, page := range []string{"", "Toggle.Draw panics\n", "## Toggle.Draw panics\n", "# \n", "\n# Late title\n"} {
		if title, err := Title(page); err == nil {
			t.Errorf("page %q gave title %q, want an error", page, title)
		}
	}
}

// not checked
func TestPageOrdersBugsByClassThenByWhatShows(t *testing.T) {
	bugs := []Bug{
		{Name: "slow", State: StateReproduced, ShowsAs: "cost", Class: ClassBug, Reach: "some apps"},
		{Name: "crash_rare", State: StateFiled, ShowsAs: "panic", Class: ClassBug, Reach: "contrived", Issue: "-"},
		{Name: "crash_common", State: StateReproduced, ShowsAs: "panic", Class: ClassBug, Reach: "every app"},
		{Name: "misuse", State: StateReproduced, ShowsAs: "panic", Class: ClassRobustness, Reach: "contrived",
			NeedsDisplay: true, PackageDirectory: "basicwidget/internal/chunk"},
		{Name: "vanished", State: StateSolved, ShowsAs: "panic", Class: ClassBug, Reach: "every app"},
	}
	titles := map[string]string{
		"slow": "Slow title", "crash_rare": "Rare title", "crash_common": "Common title", "misuse": "Misuse title",
	}
	page, err := Page(bugs, titles)
	if err != nil {
		t.Fatal(err)
	}
	order := []string{
		"## Bugs", "3 of them.",
		"- **panic**: [Common title](crash_common/README.md) (every app, reproduced)\n",
		"- **panic**: [Rare title](crash_rare/README.md) (contrived, filed)\n",
		"- **cost**: [Slow title](slow/README.md) (some apps, reproduced)\n",
		"## Robustness", "1 of them.",
		"- **panic**: [Misuse title](misuse/README.md) " +
			"(contrived, reproduced, needs a display, a test in `basicwidget/internal/chunk`)\n",
	}
	position := 0
	for _, want := range order {
		index := strings.Index(page[position:], want)
		if index < 0 {
			t.Fatalf("page lacks %q after position %d:\n%s", want, position, page)
		}
		position += index + len(want)
	}
	if strings.Contains(page, "vanished") {
		t.Fatal("the page lists a solved bug")
	}
	if _, err := Page(bugs, map[string]string{}); err == nil {
		t.Fatal("want an error for an unsolved bug without a title")
	}
}

// not checked
func TestBugsPageIsCurrent(t *testing.T) {
	bugs := ledgerRead(t)
	titles := map[string]string{}
	for _, bug := range bugs {
		if !bug.State.Unsolved() {
			continue
		}
		readme, err := os.ReadFile(filepath.Join(bugsDirectory, bug.Name, "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		title, err := Title(string(readme))
		if err != nil {
			t.Fatalf("bug %s: %v", bug.Name, err)
		}
		titles[bug.Name] = title
	}
	want, err := Page(bugs, titles)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(bugsDirectory, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("bugs/README.md is not what the ledger gives: run go run ./internal/hardening/bugspage")
	}
}

// not checked
func TestEveryKnownBugIsAnUnsolvedBugOfTheLedger(t *testing.T) {
	var unsolved []string
	for _, bug := range ledgerRead(t) {
		if bug.State.Unsolved() {
			unsolved = append(unsolved, bug.Name)
		}
	}
	for _, name := range knownbugs.All {
		if !slices.Contains(unsolved, name) {
			t.Errorf("known bug %s is not an unsolved bug of the ledger: "+
				"delete its constant and restore the checks that stepped around it", name)
		}
	}
}
