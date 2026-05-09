package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/OTCOM/optimus-textum/reference/golang/store"
)

// RunTUI launches a simple interactive terminal user interface.
// It presents a menu loop that lets the user list, add, and complete tasks.
func RunTUI() {
	s, err := store.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := s.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("ot-example - Interactive Task Manager")
	fmt.Println("======================================")
	fmt.Println()

	for {
		fmt.Println("Commands:")
		fmt.Println("  [l] List tasks")
		fmt.Println("  [a] Add a task")
		fmt.Println("  [d] Mark a task done")
		fmt.Println("  [q] Quit")
		fmt.Println()
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println()
			return
		}
		input = strings.TrimSpace(input)

		switch strings.ToLower(input) {
		case "l", "list":
			tuiList(s)
		case "a", "add":
			tuiAdd(s, reader)
		case "d", "done":
			tuiDone(s, reader)
		case "q", "quit", "exit":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Printf("Unknown command: %q\n\n", input)
		}
	}
}

// tuiList displays all tasks in the TUI.
func tuiList(s *store.TaskStore) {
	tasks := s.List(false)
	fmt.Println()
	if len(tasks) == 0 {
		fmt.Println("  No tasks yet.")
	} else {
		for _, t := range tasks {
			status := "[ ]"
			if t.Done {
				status = "[x]"
			}
			fmt.Printf("  %s #%d [%s] %s\n", status, t.ID, t.Priority, t.Title)
		}
	}
	fmt.Println()
}

// tuiAdd prompts for a title and priority, then adds a task.
func tuiAdd(s *store.TaskStore, reader *bufio.Reader) {
	fmt.Print("Title: ")
	title, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	title = strings.TrimSpace(title)
	if title == "" {
		fmt.Println("  Cancelled (empty title).")
		return
	}

	fmt.Print("Priority (low/medium/high) [medium]: ")
	priority, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	priority = strings.TrimSpace(strings.ToLower(priority))
	if priority == "" {
		priority = "medium"
	}
	switch priority {
	case "low", "medium", "high":
		// valid
	default:
		fmt.Printf("  Invalid priority %q, using medium.\n", priority)
		priority = "medium"
	}

	task, err := s.Add(title, priority)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Error: %v\n", err)
		return
	}
	fmt.Printf("  Added task #%d: %s [%s]\n\n", task.ID, task.Title, task.Priority)
}

// tuiDone prompts for a task ID and marks it as done.
func tuiDone(s *store.TaskStore, reader *bufio.Reader) {
	fmt.Print("Task ID: ")
	idStr, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	idStr = strings.TrimSpace(idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("  Invalid ID: %q\n\n", idStr)
		return
	}

	task, err := s.MarkDone(id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Error: %v\n\n", err)
		return
	}
	fmt.Printf("  Marked task #%d as done: %s\n\n", task.ID, task.Title)
}
