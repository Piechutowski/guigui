package bugs_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Piechutowski/volt/assert"
	"github.com/guigui-gui/guigui/internal/hardening/ledger"
)

const (
	ledgerPath = "ledger.md"

	reproBuildTimeout   = 15 * time.Minute
	reproRunTimeout     = 3 * time.Minute
	reproOutputBytesMax = 1 << 20
	reproTestSuffix     = "_repro_test.go"
	reproTestPattern    = "^TestRepro"
	noTestsMarker       = "no tests to run"
)

type outcome uint8

const (
	outcomeReproduced outcome = iota
	outcomeGone
	outcomeUnrelated
)

// not checked
func directoriesCheck(bugs []ledger.Bug, directories []string) []string {
	var problems []string
	listed := map[string]ledger.State{}
	for _, entry := range bugs {
		listed[entry.Name] = entry.State
		present := slices.Contains(directories, entry.Name)
		if entry.State.Unsolved() && !present {
			problems = append(problems, "unsolved bug "+entry.Name+" has no directory")
		}
		if !entry.State.Unsolved() && present {
			problems = append(problems, entry.State.String()+" bug "+entry.Name+" still has a directory")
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

func ledgerRead(t *testing.T) []ledger.Bug {
	t.Helper()
	text, err := os.ReadFile(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	bugs, err := ledger.Parse(string(text))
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

func overlayEncode(forkRoot string, entry ledger.Bug, testFiles []string) ([]byte, error) {
	assert.That(entry.IsTest(), "entry must be a test reproduction")        // not checked
	assert.That(len(testFiles) > 0, "a test reproduction must have a file") // not checked

	replace := map[string]string{}
	for _, testFile := range testFiles {
		target := filepath.Join(forkRoot, entry.PackageDirectory, "zz_"+filepath.Base(testFile))
		replace[target] = testFile
	}
	return json.Marshal(map[string]map[string]string{"Replace": replace})
}

func testRun(t *testing.T, forkRoot string, entry ledger.Bug, reproDirectory string) (int, string) {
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
			"./" + filepath.ToSlash(entry.PackageDirectory) + "/",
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
	bugs := []ledger.Bug{
		{Name: "open_with_directory", State: ledger.StateReproduced},
		{Name: "open_without_directory", State: ledger.StateFiled},
		{Name: "solved_with_directory", State: ledger.StateSolved},
		{Name: "rejected_without_directory", State: ledger.StateRejected},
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
		if !entry.State.Unsolved() {
			continue
		}
		t.Run(entry.Name, func(t *testing.T) {
			readme, err := os.ReadFile(filepath.Join(entry.Name, "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			sources := sourcesRead(t, filepath.Join(entry.Name, "repro"))
			_, hasMain := sources[filepath.Join(entry.Name, "repro", "main.go")]
			if !entry.IsTest() && !hasMain {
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
		if !entry.State.Unsolved() {
			continue
		}
		t.Run(entry.Name, func(t *testing.T) {
			if entry.NeedsDisplay && os.Getenv("DISPLAY") == "" {
				t.Fatal("this reproduction opens a window: run the tests under a display")
			}
			reproDirectory, err := filepath.Abs(filepath.Join(entry.Name, "repro"))
			if err != nil {
				t.Fatal(err)
			}
			var exitCode int
			var output string
			if entry.IsTest() {
				exitCode, output = testRun(t, forkRoot, entry, reproDirectory)
			} else {
				exitCode, output = programRun(t, forkRoot, reproDirectory)
			}
			switch outcomeJudge(exitCode, output, entry.Signature) {
			case outcomeReproduced:
			case outcomeGone:
				t.Fatalf("the bug no longer reproduces: move it to solved and add its regression test\n%s", output)
			case outcomeUnrelated:
				t.Fatalf("exit status %d without the signature %q:\n%s", exitCode, entry.Signature, output)
			}
		})
	}
}
