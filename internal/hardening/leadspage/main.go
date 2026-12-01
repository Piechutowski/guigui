package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/guigui-gui/guigui/internal/hardening/leads"
)

func run(bugsDirectory string) error {
	data, err := os.ReadFile(filepath.Join(bugsDirectory, "leads.json"))
	if err != nil {
		return err
	}
	parsed, err := leads.Parse(data)
	if err != nil {
		return err
	}
	page, err := leads.Page(parsed)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(bugsDirectory, "leads.md"), []byte(page), 0o644)
}

func main() {
	bugsDirectory := flag.String("bugs-directory", "bugs", "directory that holds leads.json and leads.md")
	flag.Parse()
	if err := run(*bugsDirectory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
