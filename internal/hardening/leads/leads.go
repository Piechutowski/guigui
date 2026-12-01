package leads

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

const (
	CountMax       = 4096
	pageHeaderMark = "<!-- leads -->"
)

type State uint8

const (
	StateOpen State = iota
	StateReproduced
	StateNote
	StateBlocked
	StateStruck

	stateCount
)

var stateNames = [stateCount]string{"open", "reproduced", "note", "blocked", "struck"}

var confidenceNames = [...]string{"high", "medium", "low"}

type Lead struct {
	ID         string `json:"id"`
	Area       string `json:"area"`
	Confidence string `json:"confidence"`
	Title      string `json:"title"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Kind       string `json:"kind"`
	Scenario   string `json:"scenario"`
	State      string `json:"state"`
	Bug        string `json:"bug"`
	Reason     string `json:"reason"`
}

func stateParse(text string) (State, bool) {
	index := slices.Index(stateNames[:], text)
	if index >= 0 {
		return State(index), true
	} else {
		return 0, false
	}
}

// not checked
func leadCheck(lead Lead) error {
	state, ok := stateParse(lead.State)
	if !ok {
		return fmt.Errorf("lead %q has unknown state %q", lead.ID, lead.State)
	}
	if lead.ID == "" || lead.Title == "" || lead.File == "" || lead.Area == "" {
		return fmt.Errorf("lead %q lacks an id, a title, a file or an area", lead.ID)
	}
	if lead.Line <= 0 {
		return fmt.Errorf("lead %s has line %d", lead.ID, lead.Line)
	}
	if !slices.Contains(confidenceNames[:], lead.Confidence) {
		return fmt.Errorf("lead %s has unknown confidence %q", lead.ID, lead.Confidence)
	}
	if (state == StateReproduced) != (lead.Bug != "") {
		return fmt.Errorf("lead %s: a bug is named exactly when the state is reproduced", lead.ID)
	}
	needsReason := state == StateNote || state == StateBlocked || state == StateStruck
	if needsReason != (lead.Reason != "") {
		return fmt.Errorf("lead %s: a reason is given exactly for a note, a blocked or a struck lead", lead.ID)
	}
	return nil
}

// not checked
func Parse(data []byte) ([]Lead, error) {
	var leads []Lead
	if err := json.Unmarshal(data, &leads); err != nil {
		return nil, err
	}
	if len(leads) > CountMax {
		return nil, fmt.Errorf("%d leads, more than %d", len(leads), CountMax)
	}
	seen := map[string]struct{}{}
	for _, lead := range leads {
		if err := leadCheck(lead); err != nil {
			return nil, err
		}
		if _, duplicate := seen[lead.ID]; duplicate {
			return nil, fmt.Errorf("lead %s is listed twice", lead.ID)
		}
		seen[lead.ID] = struct{}{}
	}
	return leads, nil
}

func Encode(leads []Lead) ([]byte, error) {
	data, err := json.MarshalIndent(leads, "", " ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func stateOf(lead Lead) State {
	state, ok := stateParse(lead.State)
	assert.That(ok, "lead must have passed leadCheck") // not checked
	return state
}

func areasOf(leads []Lead) []string {
	var areas []string
	for _, lead := range leads {
		if !slices.Contains(areas, lead.Area) {
			areas = append(areas, lead.Area)
		}
	}
	slices.Sort(areas)
	return areas
}

func leadLine(lead Lead) string {
	return fmt.Sprintf("- **%s** `%s:%d` (%s, %s). %s", lead.Title, lead.File, lead.Line, lead.ID, lead.Kind,
		lead.Scenario)
}

func openSection(builder *strings.Builder, leads []Lead) {
	for _, confidence := range confidenceNames {
		var chosen []Lead
		for _, lead := range leads {
			if stateOf(lead) == StateOpen && lead.Confidence == confidence {
				chosen = append(chosen, lead)
			}
		}
		fmt.Fprintf(builder, "\n## Open, %s confidence\n\n%d leads.\n", confidence, len(chosen))
		for _, area := range areasOf(chosen) {
			fmt.Fprintf(builder, "\n**%s**\n\n", area)
			for _, lead := range chosen {
				if lead.Area == area {
					fmt.Fprintf(builder, "%s\n", leadLine(lead))
				}
			}
		}
	}
}

type section struct {
	state        State
	heading      string
	introduction string
}

func closedSection(builder *strings.Builder, leads []Lead, section section) {
	var chosen []Lead
	for _, entry := range leads {
		if stateOf(entry) == section.state {
			chosen = append(chosen, entry)
		}
	}
	fmt.Fprintf(builder, "\n## %s\n\n%s %d leads.\n\n", section.heading, section.introduction, len(chosen))
	for _, entry := range chosen {
		switch section.state {
		case StateReproduced:
			fmt.Fprintf(builder, "- **%s** `%s:%d` (%s). Bug: [`%s`](%s/README.md)\n", entry.Title, entry.File,
				entry.Line, entry.ID, entry.Bug, entry.Bug)
		case StateNote, StateBlocked, StateStruck:
			fmt.Fprintf(builder, "- **%s** `%s:%d` (%s). %s\n", entry.Title, entry.File, entry.Line, entry.ID,
				entry.Reason)
		case StateOpen:
			assert.Fail("an open lead is not closed") // not checked
		}
	}
}

func countsSection(builder *strings.Builder, leads []Lead) {
	var counts [stateCount]int
	for _, lead := range leads {
		counts[stateOf(lead)]++
	}
	fmt.Fprintf(builder, "\n## Count\n\n| State | Leads |\n|---|---|\n")
	for state, name := range stateNames {
		fmt.Fprintf(builder, "| %s | %d |\n", name, counts[state])
	}
	fmt.Fprintf(builder, "| all | %d |\n", len(leads))
}

//go:embed header.md
var pageHeader string

// not checked
func Page(leads []Lead) (string, error) {
	if !strings.Contains(pageHeader, pageHeaderMark) {
		return "", errors.New("the page header lacks its mark")
	}
	for _, lead := range leads {
		if err := leadCheck(lead); err != nil {
			return "", err
		}
	}
	var builder strings.Builder
	builder.WriteString(pageHeader)
	countsSection(&builder, leads)
	closedSection(&builder, leads, section{
		state:        StateReproduced,
		heading:      "Reproduced",
		introduction: "Each of these has a reproduction that fails on plain upstream, in the directory named.",
	})
	openSection(&builder, leads)
	closedSection(&builder, leads, section{
		state:        StateNote,
		heading:      "Notes",
		introduction: "True, but not a defect of the library at run time: a weak or missing test, a comment, an example.",
	})
	closedSection(&builder, leads, section{
		state:        StateBlocked,
		heading:      "Blocked",
		introduction: "Believed real, but no reproduction could be built yet.",
	})
	closedSection(&builder, leads, section{
		state:        StateStruck,
		heading:      "Struck",
		introduction: "Tried and found not to be a bug. The reason follows each one.",
	})
	return builder.String(), nil
}
