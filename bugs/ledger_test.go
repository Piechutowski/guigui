package bugs_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Piechutowski/volt/assert"
)

const (
	ledgerPath   = "ledger.md"
	ledgerHeader = "| Name | State | Shows as | Class | Reach | Signature | Form | Needs | Upstream issue | Note |"
	ledgerRule   = "|---|---|---|---|---|---|---|---|---|---|"

	ledgerBugCountMax   = 4096
	reproBuildTimeout   = 15 * time.Minute
	reproRunTimeout     = 3 * time.Minute
	reproOutputBytesMax = 1 << 20
	formProgram         = "program"
	formTestPrefix      = "test "
	needsNothing        = "-"
	needsDisplay        = "display"
	reproTestSuffix     = "_repro_test.go"
	reproTestPattern    = "^TestRepro"
	noTestsMarker       = "no tests to run"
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

	ledgerCellCount
)

var classNames = [...]string{"bug", "robustness"}

var reachNames = [...]string{"every app", "some apps", "contrived"}

type bugState uint8

const (
	bugStateReproduced bugState = iota
	bugStateFiled
	bugStateAccepted
	bugStateSolved
	bugStateRejected

	bugStateCount
)

var bugStateNames = [bugStateCount]string{"reproduced", "filed", "accepted", "solved", "rejected"}

type bug struct {
	name             string
	state            bugState
	showsAs          string
	class            string
	reach            string
	signature        string
	packageDirectory string
	needsDisplay     bool
	issue            string
	note             string
}

func (entry bug) isTest() bool {
	return entry.packageDirectory != ""
}

type outcome uint8

const (
	outcomeReproduced outcome = iota
	outcomeGone
	outcomeUnrelated
)

func bugStateParse(text string) (bugState, bool) {
	index := slices.Index(bugStateNames[:], text)
	if index >= 0 {
		return bugState(index), true
	} else {
		return 0, false
	}
}

func (state bugState) unsolved() bool {
	assert.That(state < bugStateCount, "state must be a known state") // not checked
	switch state {
	case bugStateReproduced, bugStateFiled, bugStateAccepted:
		return true
	case bugStateSolved, bugStateRejected:
		return false
	}
	assert.Fail("unknown state %d", state) // not checked
	return false
}

// not checked
func bugNameValid(name string) bool {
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
	if text == formProgram {
		return "", true
	}
	directory, found := strings.CutPrefix(text, formTestPrefix)
	if !found || directory == "" {
		return "", false
	}
	if !filepath.IsLocal(directory) || filepath.Clean(directory) != directory {
		return "", false
	}
	return directory, true
}

// not checked
func ledgerRowParse(row string) (bug, error) {
	if !strings.HasPrefix(row, "| ") || !strings.HasSuffix(row, " |") {
		return bug{}, fmt.Errorf("row is not a table row: %q", row)
	}
	cells := strings.Split(row[2:len(row)-2], " | ")
	if len(cells) != ledgerCellCount {
		return bug{}, fmt.Errorf("row has %d cells, want %d: %q", len(cells), ledgerCellCount, row)
	}
	state, ok := bugStateParse(cells[cellState])
	if !ok {
		return bug{}, fmt.Errorf("unknown state %q in row %q", cells[cellState], row)
	}
	packageDirectory, ok := formParse(cells[cellForm])
	if !ok {
		return bug{}, fmt.Errorf("form %q in row %q is neither %q nor %q and a package directory",
			cells[cellForm], row, formProgram, formTestPrefix)
	}
	parsed := bug{
		name:             cells[cellName],
		state:            state,
		showsAs:          cells[cellShowsAs],
		class:            cells[cellClass],
		reach:            cells[cellReach],
		signature:        cells[cellSignature],
		packageDirectory: packageDirectory,
		needsDisplay:     cells[cellNeeds] == needsDisplay,
		issue:            cells[cellIssue],
		note:             cells[cellNote],
	}
	if !bugNameValid(parsed.name) {
		return bug{}, fmt.Errorf("name %q is not lowercase snake case", parsed.name)
	}
	if !slices.Contains(classNames[:], parsed.class) {
		return bug{}, fmt.Errorf("bug %s has class %q, want one of %q", parsed.name, parsed.class, classNames)
	}
	if !slices.Contains(reachNames[:], parsed.reach) {
		return bug{}, fmt.Errorf("bug %s has reach %q, want one of %q", parsed.name, parsed.reach, reachNames)
	}
	if cells[cellNeeds] != needsNothing && cells[cellNeeds] != needsDisplay {
		return bug{}, fmt.Errorf("bug %s needs %q, want %q or %q",
			parsed.name, cells[cellNeeds], needsNothing, needsDisplay)
	}
	if parsed.state.unsolved() && (parsed.signature == "" || parsed.signature == "-") {
		return bug{}, fmt.Errorf("bug %s is unsolved and has no signature", parsed.name)
	}
	return parsed, nil
}

// not checked
func ledgerParse(text string) ([]bug, error) {
	lines := strings.Split(text, "\n")
	headerIndex := slices.Index(lines, ledgerHeader)
	if headerIndex < 0 {
		return nil, errors.New("ledger has no table header")
	}
	if headerIndex+1 >= len(lines) || lines[headerIndex+1] != ledgerRule {
		return nil, errors.New("ledger header is not followed by its rule")
	}
	var bugs []bug
	names := map[string]struct{}{}
	for _, row := range lines[headerIndex+2:] {
		if row == "" {
			break
		}
		if len(bugs) >= ledgerBugCountMax {
			return nil, fmt.Errorf("ledger holds more than %d bugs", ledgerBugCountMax)
		}
		parsed, err := ledgerRowParse(row)
		if err != nil {
			return nil, err
		}
		if _, seen := names[parsed.name]; seen {
			return nil, fmt.Errorf("bug %s is in the ledger twice", parsed.name)
		}
		names[parsed.name] = struct{}{}
		bugs = append(bugs, parsed)
	}
	return bugs, nil
}

// not checked
func directoriesCheck(bugs []bug, directories []string) []string {
	var problems []string
	listed := map[string]bugState{}
	for _, entry := range bugs {
		listed[entry.name] = entry.state
		present := slices.Contains(directories, entry.name)
		if entry.state.unsolved() && !present {
			problems = append(problems, "unsolved bug "+entry.name+" has no directory")
		}
		if !entry.state.unsolved() && present {
			problems = append(problems, bugStateNames[entry.state]+" bug "+entry.name+" still has a directory")
		}
	}
	for _, directory := range directories {
		if _, ok := listed[directory]; !ok {
			problems = append(problems, "directory "+directory+" is not in the ledger")
		}
	}
	return problems
}

// not checked
func outcomeJudge(exitCode int, output string, signature string) outcome {
	assert.That(signature != "", "signature must not be empty") // not checked
	if exitCode == 0 {
		return outcomeGone
	}
	if strings.Contains(output, signature) {
		return outcomeReproduced
	} else {
		return outcomeUnrelated
	}
}

// not checked
func readmeHolds(readme string, source string) bool {
	trimmed := strings.TrimSpace(source)
	return trimmed != "" && strings.Contains(readme, trimmed)
}

func ledgerRead(t *testing.T) []bug {
	t.Helper()
	text, err := os.ReadFile(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	bugs, err := ledgerParse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	return bugs
}

func directoriesRead(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var directories []string
	for _, entry := range entries {
		if entry.IsDir() {
			directories = append(directories, entry.Name())
		}
	}
	return directories
}

func sourcesRead(t *testing.T, directory string) map[string]string {
	t.Helper()
	sources := map[string]string{}
	err := filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sources[path] = string(text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return sources
}

type cappedBuffer struct {
	data []byte
}

func (buffer *cappedBuffer) Write(data []byte) (int, error) {
	room := reproOutputBytesMax - len(buffer.data)
	if room > 0 {
		buffer.data = append(buffer.data, data[:min(room, len(data))]...)
	}
	return len(data), nil
}

type commandOptions struct {
	directory string
	workFile  string
	timeout   time.Duration
	program   []string
}

func commandRun(options commandOptions) (int, string) {
	assert.That(len(options.program) > 0, "program must name what to run") // not checked
	assert.That(options.timeout > 0, "timeout must be positive")           // not checked

	deadline, cancel := context.WithTimeout(context.Background(), options.timeout)
	defer cancel()

	command := exec.CommandContext(deadline, options.program[0], options.program[1:]...)
	command.Dir = options.directory
	command.Env = append(os.Environ(), "GOWORK="+options.workFile)
	var output cappedBuffer
	command.Stdout = &output
	command.Stderr = &output
	err := command.Run()
	if err == nil {
		return 0, string(output.data)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(output.data)
	}
	return -1, string(output.data) + "\n" + err.Error()
}

func overlayEncode(forkRoot string, entry bug, testFiles []string) ([]byte, error) {
	assert.That(entry.isTest(), "entry must be a test reproduction")        // not checked
	assert.That(len(testFiles) > 0, "a test reproduction must have a file") // not checked

	replace := map[string]string{}
	for _, testFile := range testFiles {
		target := filepath.Join(forkRoot, entry.packageDirectory, "zz_"+filepath.Base(testFile))
		replace[target] = testFile
	}
	return json.Marshal(map[string]map[string]string{"Replace": replace})
}

func testRun(t *testing.T, forkRoot string, entry bug, reproDirectory string) (int, string) {
	t.Helper()
	testFiles, err := filepath.Glob(filepath.Join(reproDirectory, "*"+reproTestSuffix))
	if err != nil {
		t.Fatal(err)
	}
	if len(testFiles) == 0 {
		t.Fatalf("the reproduction has no file ending in %s", reproTestSuffix)
	}
	overlay, err := overlayEncode(forkRoot, entry, testFiles)
	if err != nil {
		t.Fatal(err)
	}
	overlayPath := filepath.Join(t.TempDir(), "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	exitCode, output := commandRun(commandOptions{
		directory: forkRoot,
		workFile:  "off",
		timeout:   reproBuildTimeout,
		program: []string{
			"go", "test", "-overlay", overlayPath, "-run", reproTestPattern, "-count=1",
			"./" + filepath.ToSlash(entry.packageDirectory) + "/",
		},
	})
	if strings.Contains(output, noTestsMarker) {
		t.Fatalf("no test named %s ran:\n%s", reproTestPattern, output)
	}
	return exitCode, output
}

func programRun(t *testing.T, forkRoot string, reproDirectory string) (int, string) {
	t.Helper()
	binary, workFile := reproBuild(t, forkRoot, reproDirectory)
	return commandRun(commandOptions{
		directory: reproDirectory,
		workFile:  workFile,
		timeout:   reproRunTimeout,
		program:   []string{binary},
	})
}

func reproBuild(t *testing.T, forkRoot string, reproDirectory string) (string, string) {
	t.Helper()
	temporary := t.TempDir()
	workFile := filepath.Join(temporary, "go.work")
	binary := filepath.Join(temporary, "repro")

	code, output := commandRun(commandOptions{
		directory: temporary,
		workFile:  workFile,
		timeout:   reproBuildTimeout,
		program:   []string{"go", "work", "init", forkRoot, reproDirectory},
	})
	if code != 0 {
		t.Fatalf("go work init failed:\n%s", output)
	}
	code, output = commandRun(commandOptions{
		directory: reproDirectory,
		workFile:  workFile,
		timeout:   reproBuildTimeout,
		program:   []string{"go", "build", "-o", binary, "."},
	})
	if code != 0 {
		t.Fatalf("the reproduction does not build against this tree:\n%s", output)
	}
	return binary, workFile
}

func rowValid() [ledgerCellCount]string {
	var cells [ledgerCellCount]string
	cells[cellName] = "a"
	cells[cellState] = "reproduced"
	cells[cellShowsAs] = "panic"
	cells[cellClass] = "bug"
	cells[cellReach] = "some apps"
	cells[cellSignature] = "x"
	cells[cellForm] = formProgram
	cells[cellNeeds] = needsNothing
	cells[cellIssue] = "-"
	cells[cellNote] = "-"
	return cells
}

func rowBuild(cells [ledgerCellCount]string) string {
	return "| " + strings.Join(cells[:], " | ") + " |\n"
}

// not checked
func TestLedgerParseAcceptsAWellFormedLedger(t *testing.T) {
	first := rowValid()
	first[cellName], first[cellSignature] = "first_bug", "divide by zero"
	second := rowValid()
	second[cellName], second[cellState], second[cellSignature] = "second_bug", "solved", "-"
	second[cellForm], second[cellNeeds] = "test basicwidget/internal/chunk", "display"
	second[cellIssue], second[cellNote] = "https://example.org/1", "fixed"
	text := "# Ledger\n\n" + ledgerHeader + "\n" + ledgerRule + "\n" +
		rowBuild(first) + rowBuild(second) + "\ntrailing text\n"
	bugs, err := ledgerParse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(bugs) != 2 {
		t.Fatalf("got %d bugs, want 2", len(bugs))
	}
	if bugs[0].name != "first_bug" || bugs[0].state != bugStateReproduced || bugs[0].needsDisplay || bugs[0].isTest() {
		t.Fatalf("first bug parsed as %+v", bugs[0])
	}
	if bugs[1].state != bugStateSolved || !bugs[1].needsDisplay || bugs[1].note != "fixed" {
		t.Fatalf("second bug parsed as %+v", bugs[1])
	}
	if bugs[1].packageDirectory != "basicwidget/internal/chunk" {
		t.Fatalf("second bug has package directory %q", bugs[1].packageDirectory)
	}
}

// not checked
func TestLedgerParseRejectsMalformedLedgers(t *testing.T) {
	head := ledgerHeader + "\n" + ledgerRule + "\n"
	row := rowBuild(rowValid())
	if bugs, err := ledgerParse(head + row); err != nil || len(bugs) != 1 {
		t.Fatalf("the row the cases are built from must parse: %d bugs, %v", len(bugs), err)
	}
	changed := func(cell int, value string) string {
		cells := rowValid()
		cells[cell] = value
		return head + rowBuild(cells)
	}
	cases := map[string]string{
		"no header":                  row,
		"header without rule":        ledgerHeader + "\n" + row,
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
			if bugs, err := ledgerParse(text); err == nil {
				t.Fatalf("parsed %d bugs, want an error", len(bugs))
			}
		})
	}
}

// not checked
func TestOutcomeJudgeTellsTheThreeOutcomesApart(t *testing.T) {
	cases := []struct {
		name     string
		exitCode int
		output   string
		want     outcome
	}{
		{"failure with the signature reproduces", 2, "panic: integer divide by zero", outcomeReproduced},
		{"success means the bug is gone", 0, "not reproduced", outcomeGone},
		{"success with the signature is still gone", 0, "integer divide by zero", outcomeGone},
		{"failure without the signature is unrelated", 1, "cannot open display", outcomeUnrelated},
		{"a killed run is unrelated", -1, "", outcomeUnrelated},
	}
	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			if got := outcomeJudge(entry.exitCode, entry.output, "integer divide by zero"); got != entry.want {
				t.Fatalf("got outcome %d, want %d", got, entry.want)
			}
		})
	}
}

// not checked
func TestDirectoriesCheckFindsEveryDisagreement(t *testing.T) {
	bugs := []bug{
		{name: "open_with_directory", state: bugStateReproduced},
		{name: "open_without_directory", state: bugStateFiled},
		{name: "solved_with_directory", state: bugStateSolved},
		{name: "rejected_without_directory", state: bugStateRejected},
	}
	directories := []string{"open_with_directory", "solved_with_directory", "stray"}
	want := []string{
		"unsolved bug open_without_directory has no directory",
		"solved bug solved_with_directory still has a directory",
		"directory stray is not in the ledger",
	}
	if got := directoriesCheck(bugs, directories); !slices.Equal(got, want) {
		t.Fatalf("got problems %q, want %q", got, want)
	}
	if got := directoriesCheck(bugs[:1], directories[:1]); len(got) != 0 {
		t.Fatalf("got problems %q, want none", got)
	}
}

// not checked
func TestReadmeHoldsOnlyAProgramItContains(t *testing.T) {
	readme := "# Bug\n\n```go\npackage main\n\nfunc main() {}\n```\n"
	if !readmeHolds(readme, "package main\n\nfunc main() {}\n") {
		t.Fatal("readme must hold the program it contains")
	}
	if readmeHolds(readme, "package main\n\nfunc main() { panic(1) }\n") {
		t.Fatal("readme must not hold a program that differs")
	}
	if readmeHolds(readme, "\n") {
		t.Fatal("readme must not hold an empty program")
	}
}

// not checked
func TestLedgerAgreesWithTheDirectories(t *testing.T) {
	for _, problem := range directoriesCheck(ledgerRead(t), directoriesRead(t)) {
		t.Error(problem)
	}
}

// not checked
func TestEveryBugPageHoldsItsProgram(t *testing.T) {
	for _, entry := range ledgerRead(t) {
		if !entry.state.unsolved() {
			continue
		}
		t.Run(entry.name, func(t *testing.T) {
			readme, err := os.ReadFile(filepath.Join(entry.name, "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			sources := sourcesRead(t, filepath.Join(entry.name, "repro"))
			_, hasMain := sources[filepath.Join(entry.name, "repro", "main.go")]
			if !entry.isTest() && !hasMain {
				t.Fatal("the reproduction has no main.go")
			}
			if len(sources) == 0 {
				t.Fatal("the reproduction has no Go file")
			}
			for path, source := range sources {
				if !readmeHolds(string(readme), source) {
					t.Errorf("README.md does not hold %s as it is on disk", path)
				}
			}
		})
	}
}

// not checked
func TestUnsolvedBugsStillReproduce(t *testing.T) {
	forkRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range ledgerRead(t) {
		if !entry.state.unsolved() {
			continue
		}
		t.Run(entry.name, func(t *testing.T) {
			if entry.needsDisplay && os.Getenv("DISPLAY") == "" {
				t.Fatal("this reproduction opens a window: run the tests under a display")
			}
			reproDirectory, err := filepath.Abs(filepath.Join(entry.name, "repro"))
			if err != nil {
				t.Fatal(err)
			}
			var exitCode int
			var output string
			if entry.isTest() {
				exitCode, output = testRun(t, forkRoot, entry, reproDirectory)
			} else {
				exitCode, output = programRun(t, forkRoot, reproDirectory)
			}
			switch outcomeJudge(exitCode, output, entry.signature) {
			case outcomeReproduced:
			case outcomeGone:
				t.Fatalf("the bug no longer reproduces: move it to solved and add its regression test\n%s", output)
			case outcomeUnrelated:
				t.Fatalf("exit status %d without the signature %q:\n%s", exitCode, entry.signature, output)
			}
		})
	}
}
