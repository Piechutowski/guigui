package leads

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const bugsDirectory = "../../../bugs"

func leadValid() Lead {
	return Lead{
		ID:         "layout-01",
		Area:       "layout",
		Confidence: "high",
		Title:      "A title",
		File:       "layout.go",
		Line:       226,
		Kind:       "division by zero",
		Scenario:   "A scenario.",
		State:      "open",
	}
}

// not checked
func TestLeadCheckAcceptsEachStateWithWhatItNeeds(t *testing.T) {
	cases := map[string]func(*Lead){
		"open":       func(lead *Lead) {},
		"reproduced": func(lead *Lead) { lead.State, lead.Bug = "reproduced", "some_bug" },
		"note":       func(lead *Lead) { lead.State, lead.Reason = "note", "A weak test." },
		"blocked":    func(lead *Lead) { lead.State, lead.Reason = "blocked", "Needs input." },
		"struck":     func(lead *Lead) { lead.State, lead.Reason = "struck", "Intended." },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			lead := leadValid()
			change(&lead)
			if err := leadCheck(lead); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// not checked
func TestLeadCheckRejectsWhatDoesNotFitItsState(t *testing.T) {
	cases := map[string]func(*Lead){
		"unknown state":             func(lead *Lead) { lead.State = "done" },
		"no id":                     func(lead *Lead) { lead.ID = "" },
		"no title":                  func(lead *Lead) { lead.Title = "" },
		"no file":                   func(lead *Lead) { lead.File = "" },
		"no area":                   func(lead *Lead) { lead.Area = "" },
		"line zero":                 func(lead *Lead) { lead.Line = 0 },
		"unknown confidence":        func(lead *Lead) { lead.Confidence = "certain" },
		"open with a bug":           func(lead *Lead) { lead.Bug = "some_bug" },
		"open with a reason":        func(lead *Lead) { lead.Reason = "Why." },
		"reproduced without a bug":  func(lead *Lead) { lead.State = "reproduced" },
		"struck without a reason":   func(lead *Lead) { lead.State = "struck" },
		"note without a reason":     func(lead *Lead) { lead.State = "note" },
		"blocked without a reason":  func(lead *Lead) { lead.State = "blocked" },
		"struck with a bug":         func(lead *Lead) { lead.State, lead.Reason, lead.Bug = "struck", "Why.", "some_bug" },
		"reproduced with a reason":  func(lead *Lead) { lead.State, lead.Bug, lead.Reason = "reproduced", "b", "Why." },
		"confidence in other case":  func(lead *Lead) { lead.Confidence = "High" },
		"negative line":             func(lead *Lead) { lead.Line = -3 },
		"state with trailing space": func(lead *Lead) { lead.State = "open " },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			lead := leadValid()
			change(&lead)
			if err := leadCheck(lead); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

// not checked
func TestParseRejectsADuplicateID(t *testing.T) {
	data, err := Encode([]Lead{leadValid(), leadValid()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err == nil {
		t.Fatal("want an error for a duplicate id")
	}
}

// not checked
func TestEncodeAndParseRoundTrip(t *testing.T) {
	first := leadValid()
	second := leadValid()
	second.ID, second.State, second.Reason = "layout-02", "struck", "Intended: see the doc comment."
	data, err := Encode([]Lead{first, second})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 2 || parsed[0] != first || parsed[1] != second {
		t.Fatalf("round trip changed the leads: %+v", parsed)
	}
}

// not checked
func TestPagePutsEachLeadUnderItsState(t *testing.T) {
	open := leadValid()
	reproduced := leadValid()
	reproduced.ID, reproduced.State, reproduced.Bug = "layout-02", "reproduced", "some_bug"
	struck := leadValid()
	struck.ID, struck.State, struck.Reason = "layout-03", "struck", "Intended."
	page, err := Page([]Lead{open, reproduced, struck})
	if err != nil {
		t.Fatal(err)
	}
	order := []string{
		"| open | 1 |", "| reproduced | 1 |", "| struck | 1 |", "| all | 3 |",
		"## Reproduced", "(layout-02). Bug: [`some_bug`](some_bug/README.md)",
		"## Open, high confidence", "(layout-01, division by zero)",
		"## Open, medium confidence", "## Struck", "(layout-03). Intended.",
	}
	position := 0
	for _, want := range order {
		index := strings.Index(page[position:], want)
		if index < 0 {
			t.Fatalf("page lacks %q after position %d:\n%s", want, position, page)
		}
		position += index + len(want)
	}
}

// not checked
func TestLeadsPageIsCurrent(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(bugsDirectory, "leads.json"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Page(parsed)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(bugsDirectory, "leads.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("bugs/leads.md is not what leads.json gives: run go run ./internal/hardening/leadspage")
	}
}

// not checked
func TestEveryReproducedLeadHasItsBugDirectory(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(bugsDirectory, "leads.json"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, lead := range parsed {
		if stateOf(lead) != StateReproduced {
			continue
		}
		if _, err := os.Stat(filepath.Join(bugsDirectory, lead.Bug, "README.md")); err != nil {
			t.Errorf("lead %s names bug %s, which has no page: %v", lead.ID, lead.Bug, err)
		}
	}
}
