// Package task provides a simple representation of a task with a name and completion status.
package task

import (
	"errors"
	"strings"
)

// ErrInvalidTaskName is returned when a task name is empty or consists only of whitespace.
var ErrInvalidTaskName = errors.New("task name cannot be empty or whitespace")

// Task represents a task with a name and a completion status.
type Task struct {
	Name      string
	Completed bool
}

// New creates a new Task with the given name. It trims whitespace from the name and returns an error if the name is empty.
// returns ErrInvalidTaskName if the name is empty or consists only of whitespace.
func New(name string) (Task, error) {

	name = strings.TrimSpace(name)
	if name == "" {
		return Task{}, ErrInvalidTaskName
	}

	return Task{Name: name, Completed: false}, nil
}

// Complete marks the task as completed.
// If the task is already completed, it does nothing.
func (t *Task) Complete() {
	t.Completed = true
}
