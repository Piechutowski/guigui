package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/guigui-gui/guigui/internal/hardening/ledger"
)

func titlesRead(bugsDirectory string, bugs []ledger.Bug) (map[string]string, error) {
	titles := map[string]string{}
	for _, bug := range bugs {
		if !bug.State.Unsolved() {
			continue
		}
		readme, err := os.ReadFile(filepath.Join(bugsDirectory, bug.Name, "README.md"))
		if err != nil {
			return nil, err
		}
		title, err := ledger.Title(string(readme))
		if err != nil {
			return nil, fmt.Errorf("bug %s: %w", bug.Name, err)
		}
		titles[bug.Name] = title
	}
	return titles, nil
}

func run(bugsDirectory string) error {
	text, err := os.ReadFile(filepath.Join(bugsDirectory, "ledger.md"))
	if err != nil {
		return err
	}
	bugs, err := ledger.Parse(string(text))
	if err != nil {
		return err
	}
	titles, err := titlesRead(bugsDirectory, bugs)
	if err != nil {
		return err
	}
	page, err := ledger.Page(bugs, titles)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(bugsDirectory, "README.md"), []byte(page), 0o644)
}

func main() {
	bugsDirectory := flag.String("bugs-directory", "bugs", "directory that holds ledger.md and README.md")
	flag.Parse()
	if err := run(*bugsDirectory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
