package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/OTCOM/optimus-textum/reference/golang/store"
)

// RunDone handles the "done" subcommand. It marks the task with the given ID
// as complete.
func RunDone(idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid task ID %q (must be a number)\n", idStr)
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

	task, err := s.MarkDone(id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Marked task %d as done: %s\n", task.ID, task.Title)
}
