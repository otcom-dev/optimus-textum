package cmd

import (
	"fmt"
	"os"

	"github.com/OTCOM/optimus-textum/reference/golang/store"
)

// RunAdd handles the "add" subcommand. It creates a new task with the given
// title and priority.
func RunAdd(title, priority string) {
	if title == "" {
		fmt.Fprintln(os.Stderr, "error: task title is required")
		os.Exit(1)
	}

	// Validate priority.
	if priority == "" {
		priority = "medium"
	}
	switch priority {
	case "low", "medium", "high":
		// valid
	default:
		fmt.Fprintf(os.Stderr, "error: invalid priority %q (must be low, medium, or high)\n", priority)
		os.Exit(1)
	}

	s, err := store.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := s.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	task, err := s.Add(title, priority)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Added task %d: %s [%s]\n", task.ID, task.Title, task.Priority)
}
