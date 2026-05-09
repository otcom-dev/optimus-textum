package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/OTCOM/optimus-textum/reference/golang/store"
)

// RunList handles the "list" subcommand. It prints tasks to stdout (or to a
// file if -o is specified) in either human-readable or JSON format.
func RunList(jsonFlag bool, outFile string) {
	s, err := store.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := s.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	tasks := s.List(false)

	// Determine output destination.
	var out *os.File
	if outFile != "" {
		f, err := os.Create(outFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: cannot open %s: %v\n", outFile, err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	} else {
		out = os.Stdout
	}

	if jsonFlag {
		writeJSON(out, tasks)
	} else {
		writeTable(out, tasks)
	}
}

// writeJSON outputs tasks as a JSON array.
func writeJSON(out *os.File, tasks []store.Task) {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintln(out, string(data))
}

// writeTable outputs tasks as a human-readable table.
func writeTable(out *os.File, tasks []store.Task) {
	if len(tasks) == 0 {
		fmt.Fprintln(out, "No tasks found. Use 'ot-example add <title>' to create one.")
		return
	}
	fmt.Fprintf(out, "%-4s  %-6s  %-8s  %s\n", "ID", "Status", "Priority", "Title")
	fmt.Fprintf(out, "%-4s  %-6s  %-8s  %s\n", "----", "------", "--------", "-----")
	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Fprintf(out, "%-4d  %-6s  %-8s  %s\n", t.ID, status, t.Priority, t.Title)
	}
}
