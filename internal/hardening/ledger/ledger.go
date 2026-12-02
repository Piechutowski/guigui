package ledger

import (
	_ "embed"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	Header = "| Name | State | Shows as | Class | Reach | Signature | Form | Needs | Upstream issue | Note |"
	Rule   = "|---|---|---|---|---|---|---|---|---|---|"

	BugCountMax = 4096

	FormProgram    = "program"
	FormTestPrefix = "test "
	NeedsNothing   = "-"
	NeedsDisplay   = "display"

	ClassBug        = "bug"
	ClassRobustness = "robustness"

	pageHeaderMark = "<!-- bugs -->"
	titlePrefix    = "# "
)

const (
	cellName = iota
	cellState
	cellShowsAs
	cellClass
	cellReach
	cellSignature
	cellForm
	cellNeeds
	cellIssue
	cellNote

	cellCount
)

var classNames = [...]string{ClassBug, ClassRobustness}

var reachNames = [...]string{"every app", "some apps", "contrived"}

var showsAsOrder = [...]string{"panic", "hang", "wrong result", "cost"}

type State uint8

const (
	StateReproduced State = iota
	StateFiled
	StateAccepted
	StateSolved
	StateRejected

	stateCount
)

var stateNames = [stateCount]string{"reproduced", "filed", "accepted", "solved", "rejected"}

type Bug struct {
	Name             string
	State            State
	ShowsAs          string
	Class            string
	Reach            string
	Signature        string
	PackageDirectory string
	NeedsDisplay     bool
	Issue            string
	Note             string
}

func (bug Bug) IsTest() bool {
	return bug.PackageDirectory != ""
}

func stateParse(text string) (State, bool) {
	index := slices.Index(stateNames[:], text)
	if index >= 0 {
		return State(index), true
	} else {
		return 0, false
	}
}

func (state State) String() string {
	assert.That(state < stateCount, "state must be a known state") // not checked
	return stateNames[state]
}

func (state State) Unsolved() bool {
	assert.That(state < stateCount, "state must be a known state") // not checked
	switch state {
	case StateReproduced, StateFiled, StateAccepted:
		return true
	case StateSolved, StateRejected:
		return false
	}
	assert.Fail("unknown state %d", state) // not checked
	return false
}

// not checked
func nameValid(name string) bool {
	if name == "" {
		return false
	}
	for index, letter := range name {
		lower := letter >= 'a' && letter <= 'z'
		digit := letter >= '0' && letter <= '9'
		if index == 0 && !lower {
			return false
		}
		if !lower && !digit && letter != '_' {
			return false
		}
	}
	return true
}

// not checked
func formParse(text string) (string, bool) {
	if text == FormProgram {
		return "", true
	}
	directory, found := strings.CutPrefix(text, FormTestPrefix)
	if !found || directory == "" {
		return "", false
	}
	if !filepath.IsLocal(directory) || filepath.Clean(directory) != directory {
		return "", false
	}
	return directory, true
}

// not checked
func bugCheck(bug Bug, needs string) error {
	if !nameValid(bug.Name) {
		return fmt.Errorf("name %q is not lowercase snake case", bug.Name)
	}
	if !slices.Contains(classNames[:], bug.Class) {
		return fmt.Errorf("bug %s has class %q, want one of %q", bug.Name, bug.Class, classNames)
	}
	if !slices.Contains(reachNames[:], bug.Reach) {
		return fmt.Errorf("bug %s has reach %q, want one of %q", bug.Name, bug.Reach, reachNames)
	}
	if needs != NeedsNothing && needs != NeedsDisplay {
		return fmt.Errorf("bug %s needs %q, want %q or %q", bug.Name, needs, NeedsNothing, NeedsDisplay)
	}
	if bug.State.Unsolved() && (bug.Signature == "" || bug.Signature == "-") {
		return fmt.Errorf("bug %s is unsolved and has no signature", bug.Name)
	}
	return nil
}

// not checked
func rowParse(row string) (Bug, error) {
	if !strings.HasPrefix(row, "| ") || !strings.HasSuffix(row, " |") {
		return Bug{}, fmt.Errorf("row is not a table row: %q", row)
	}
	cells := strings.Split(row[2:len(row)-2], " | ")
	if len(cells) != cellCount {
		return Bug{}, fmt.Errorf("row has %d cells, want %d: %q", len(cells), cellCount, row)
	}
	state, ok := stateParse(cells[cellState])
	if !ok {
		return Bug{}, fmt.Errorf("unknown state %q in row %q", cells[cellState], row)
	}
	packageDirectory, ok := formParse(cells[cellForm])
	if !ok {
		return Bug{}, fmt.Errorf("form %q in row %q is neither %q nor %q and a package directory",
			cells[cellForm], row, FormProgram, FormTestPrefix)
	}
	parsed := Bug{
		Name:             cells[cellName],
		State:            state,
		ShowsAs:          cells[cellShowsAs],
		Class:            cells[cellClass],
		Reach:            cells[cellReach],
		Signature:        cells[cellSignature],
		PackageDirectory: packageDirectory,
		NeedsDisplay:     cells[cellNeeds] == NeedsDisplay,
		Issue:            cells[cellIssue],
		Note:             cells[cellNote],
	}
	if err := bugCheck(parsed, cells[cellNeeds]); err != nil {
		return Bug{}, err
	}
	return parsed, nil
}

// not checked
func Parse(text string) ([]Bug, error) {
	lines := strings.Split(text, "\n")
	headerIndex := slices.Index(lines, Header)
	if headerIndex < 0 {
		return nil, errors.New("ledger has no table header")
	}
	if headerIndex+1 >= len(lines) || lines[headerIndex+1] != Rule {
		return nil, errors.New("ledger header is not followed by its rule")
	}
	var bugs []Bug
	names := map[string]struct{}{}
	for _, row := range lines[headerIndex+2:] {
		if row == "" {
			break
		}
		if len(bugs) >= BugCountMax {
			return nil, fmt.Errorf("ledger holds more than %d bugs", BugCountMax)
		}
		parsed, err := rowParse(row)
		if err != nil {
			return nil, err
		}
		if _, seen := names[parsed.Name]; seen {
			return nil, fmt.Errorf("bug %s is in the ledger twice", parsed.Name)
		}
		names[parsed.Name] = struct{}{}
		bugs = append(bugs, parsed)
	}
	return bugs, nil
}

// not checked
func Title(readme string) (string, error) {
	firstLine, _, _ := strings.Cut(readme, "\n")
	title, found := strings.CutPrefix(firstLine, titlePrefix)
	title = strings.TrimSpace(title)
	if !found || title == "" {
		return "", fmt.Errorf("the page does not start with a title line: %q", firstLine)
	}
	return title, nil
}

func showsAsRank(showsAs string) int {
	index := slices.Index(showsAsOrder[:], showsAs)
	if index >= 0 {
		return index
	} else {
		return len(showsAsOrder)
	}
}

func bugsOrdered(bugs []Bug, class string) []Bug {
	var chosen []Bug
	for _, bug := range bugs {
		if bug.State.Unsolved() && bug.Class == class {
			chosen = append(chosen, bug)
		}
	}
	slices.SortStableFunc(chosen, func(first Bug, second Bug) int {
		if byShowsAs := showsAsRank(first.ShowsAs) - showsAsRank(second.ShowsAs); byShowsAs != 0 {
			return byShowsAs
		}
		if byReach := slices.Index(reachNames[:], first.Reach) - slices.Index(reachNames[:], second.Reach); byReach != 0 {
			return byReach
		}
		return strings.Compare(first.Name, second.Name)
	})
	return chosen
}

func bugLine(bug Bug, title string) string {
	facts := []string{bug.Reach, bug.State.String()}
	if bug.NeedsDisplay {
		facts = append(facts, "needs a display")
	}
	if bug.IsTest() {
		facts = append(facts, "a test in `"+bug.PackageDirectory+"`")
	}
	if bug.Issue != "-" && bug.Issue != "" {
		facts = append(facts, bug.Issue)
	}
	return fmt.Sprintf("- **%s**: [%s](%s/README.md) (%s)",
		bug.ShowsAs, title, bug.Name, strings.Join(facts, ", "))
}

type pageSection struct {
	class        string
	heading      string
	introduction string
}

func sectionWrite(builder *strings.Builder, bugs []Bug, titles map[string]string, section pageSection) {
	chosen := bugsOrdered(bugs, section.class)
	fmt.Fprintf(builder, "\n## %s\n\n%s %d of them.\n\n", section.heading, section.introduction, len(chosen))
	for _, bug := range chosen {
		fmt.Fprintf(builder, "%s\n", bugLine(bug, titles[bug.Name]))
	}
}

//go:embed header.md
var pageHeader string

// not checked
func Page(bugs []Bug, titles map[string]string) (string, error) {
	if !strings.Contains(pageHeader, pageHeaderMark) {
		return "", errors.New("the page header lacks its mark")
	}
	for _, bug := range bugs {
		if bug.State.Unsolved() && titles[bug.Name] == "" {
			return "", fmt.Errorf("unsolved bug %s has no title", bug.Name)
		}
	}
	var builder strings.Builder
	builder.WriteString(pageHeader)
	sectionWrite(&builder, bugs, titles, pageSection{
		class:        ClassBug,
		heading:      "Bugs",
		introduction: "A reasonable app can meet each of these.",
	})
	sectionWrite(&builder, bugs, titles, pageSection{
		class:   ClassRobustness,
		heading: "Robustness",
		introduction: "Only misuse or an unusual argument triggers each of these, but the library " +
			"should then fail clearly or tolerate it, and today does neither.",
	})
	return builder.String(), nil
}
