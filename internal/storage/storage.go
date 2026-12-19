package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AGlandier/go-todo-cli/internal/task"
)

var ErrParsingTask = errors.New("unable to parse tasks, file corrupted or malformed")

func Load(path string) ([]task.Task, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading tasks file: %w", err)
	}

	var tasks []task.Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, fmt.Errorf("%w : %w", ErrParsingTask, err)
	}

	return tasks, nil
}

func Save(path string, tasks []task.Task) error {

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating tasklist directory: %w", err)
	}

	data, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("marshaling tasks: %w", err)
	}

	f, err := os.CreateTemp(dir, "tasks-*.json")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(f.Name())

	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("writing temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}
