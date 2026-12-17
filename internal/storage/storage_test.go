package storage_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AGlandier/go-todo-cli/internal/storage"
	"github.com/AGlandier/go-todo-cli/internal/task"
)

func TestLoad(t *testing.T) {

	path := filepath.Join(t.TempDir(), "tasks.json")
	content := `[{"Name":"Dishwasher","Completed":false}, {"Name":"Trash","Completed":true}]`

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	got, err := storage.Load(path)

	if err != nil {
		t.Fatalf("Load(%q) returned unexpected error: %v", path, err)
	}

	want := []task.Task{
		{Name: "Dishwasher", Completed: false},
		{Name: "Trash", Completed: true},
	}

	if !slices.Equal(got, want) {
		t.Errorf("Load(%q) = %v, want %v", path, got, want)
	}
}

func TestLoad_fileNotFound(t *testing.T) {

	path := filepath.Join(t.TempDir(), "nonexistent.json")

	_, err := storage.Load(path)

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load(%q) error = %v, want fs.ErrNotExist", path, err)
	}
}

func TestLoad_invalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.json")
	content := `invalid json`

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	_, err := storage.Load(path)

	if !errors.Is(err, storage.ErrParsingTask) {
		t.Errorf("Load(%q) error = %v, want storage.ErrParsingTask", path, err)
	}
}

func TestSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	tasks := []task.Task{
		{Name: "Dishwasher", Completed: false},
		{Name: "Trash", Completed: true},
	}

	if err := storage.Save(path, tasks); err != nil {
		t.Fatalf("Save(%q) returned unexpected error: %v", path, err)
	}

	got, err := storage.Load(path)
	if err != nil {
		t.Fatalf("Load(%q) returned unexpected error: %v", path, err)
	}

	if !slices.Equal(got, tasks) {
		t.Errorf("Load(%q) = %v, want %v", path, got, tasks)
	}
}

func TestSave_mkdirAllError(t *testing.T) {
	// Use a path that is likely to be invalid or restricted to trigger an error.
	path := filepath.Join(string([]byte{0}), "tasks.json")

	err := storage.Save(path, []task.Task{{Name: "Dishwasher", Completed: false}})

	if err == nil {
		t.Fatalf("Save(%q) expected error but got nil", path)
	}
}

func TestSave_writeError(t *testing.T) {
	// Create a read-only directory to trigger a write error.
	dir := filepath.Join(t.TempDir(), "readonly")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatalf("creating readonly directory: %v", err)
	}
	path := filepath.Join(dir, "tasks.json")

	err := storage.Save(path, []task.Task{{Name: "Dishwasher", Completed: false}})

	if err == nil {
		t.Fatalf("Save(%q) expected error but got nil", path)
	}
}

func TestSave_renameError(t *testing.T) {
	// Create a directory and a file with the same name to trigger a rename error.
	dir := filepath.Join(t.TempDir(), "tasksdir")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("creating directory: %v", err)
	}
	path := filepath.Join(dir, "tasks.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatalf("creating file: %v", err)
	}

	err := storage.Save(path, []task.Task{{Name: "Dishwasher", Completed: false}})

	if err == nil {
		t.Fatalf("Save(%q) expected error but got nil", path)
	}
}

func TestSave_createsDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "tasks.json")

	if err := storage.Save(path, []task.Task{{Name: "Dishwasher", Completed: false}}); err != nil {
		t.Fatalf("Save(%q) returned unexpected error: %v", path, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("file not created: %v", err)
	}
}
