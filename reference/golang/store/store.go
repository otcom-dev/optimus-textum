// Package store provides file-based task persistence for ot-example.
//
// Tasks are stored as JSON in ~/.ot-example/tasks.json.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Task represents a single task in the task manager.
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Priority  string    `json:"priority"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// TaskStore manages reading and writing tasks to a JSON file.
type TaskStore struct {
	Path  string
	Tasks []Task
}

// dataDir returns the storage directory, respecting OT_EXAMPLE_HOME if set.
func dataDir() string {
	if dir := os.Getenv("OT_EXAMPLE_HOME"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot determine home directory: %v\n", err)
		os.Exit(1)
	}
	return filepath.Join(home, ".ot-example")
}

// New creates a new TaskStore and ensures the storage directory exists.
func New() (*TaskStore, error) {
	dir := dataDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create data directory %s: %w", dir, err)
	}
	return &TaskStore{
		Path:  filepath.Join(dir, "tasks.json"),
		Tasks: []Task{},
	}, nil
}

// Load reads tasks from the JSON file. If the file does not exist, the task
// list is initialized to empty.
func (s *TaskStore) Load() error {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			s.Tasks = []Task{}
			return nil
		}
		return fmt.Errorf("cannot read %s: %w", s.Path, err)
	}
	if len(data) == 0 {
		s.Tasks = []Task{}
		return nil
	}
	if err := json.Unmarshal(data, &s.Tasks); err != nil {
		return fmt.Errorf("cannot parse %s: %w", s.Path, err)
	}
	return nil
}

// Save writes the current task list to the JSON file.
func (s *TaskStore) Save() error {
	data, err := json.MarshalIndent(s.Tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal tasks: %w", err)
	}
	if err := os.WriteFile(s.Path, data, 0644); err != nil {
		return fmt.Errorf("cannot write %s: %w", s.Path, err)
	}
	return nil
}

// nextID returns the next available task ID.
func (s *TaskStore) nextID() int {
	max := 0
	for _, t := range s.Tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

// Add creates a new task with the given title and priority, saves it, and
// returns the new task.
func (s *TaskStore) Add(title, priority string) (Task, error) {
	if priority == "" {
		priority = "medium"
	}
	task := Task{
		ID:        s.nextID(),
		Title:     title,
		Priority:  priority,
		Done:      false,
		CreatedAt: time.Now(),
	}
	s.Tasks = append(s.Tasks, task)
	if err := s.Save(); err != nil {
		return Task{}, err
	}
	return task, nil
}

// MarkDone marks the task with the given ID as done. Returns an error if the
// task is not found.
func (s *TaskStore) MarkDone(id int) (Task, error) {
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			s.Tasks[i].Done = true
			if err := s.Save(); err != nil {
				return Task{}, err
			}
			return s.Tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

// List returns all tasks. If onlyPending is true, only incomplete tasks are
// returned.
func (s *TaskStore) List(onlyPending bool) []Task {
	if !onlyPending {
		return s.Tasks
	}
	var result []Task
	for _, t := range s.Tasks {
		if !t.Done {
			result = append(result, t)
		}
	}
	return result
}
