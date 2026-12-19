package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/AGlandier/go-todo-cli/internal/storage"
	"github.com/AGlandier/go-todo-cli/internal/task"
)

func TestAddTask_nonExistantFile(t *testing.T) {

	path := filepath.Join(t.TempDir(), "tasks.json")

	taskToAdd := task.Task{Name: "Trash", Completed: false}

	if err := addTask(path, taskToAdd); err != nil {
		t.Fatalf("addTask() returned an unexpected error: %v", err)
	}

	got, err := storage.Load(path)

	if err != nil {
		t.Fatalf("storage.Load(%q) returned an unexpected error: %v", path, err)
	}

	want := []task.Task{taskToAdd}

	if len(got) != len(want) {
		t.Fatalf("task.Load(%q) = %v, want %v", path, got, want)
	}

	if !slices.Equal(got, want) {
		t.Errorf("Load(%q) = %v, want %v", path, got, want)
	}
}
