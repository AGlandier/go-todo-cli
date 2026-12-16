package task_test

import (
	"errors"
	"testing"

	"github.com/AGlandier/go-todo-cli/internal/task"
)

func TestNew_nominal(t *testing.T) {

	name := "Launch the dishwasher"

	dishes, err := task.New(name)

	if err != nil {
		t.Fatalf("Construction of task failed with error: %v", err)
	}

	if dishes.Name != name {
		t.Errorf("Task name is %q , wanted %s", dishes.Name, name)
	}

	if dishes.Completed {
		t.Errorf("Task name is completed , shouldn't")
	}
}

func TestNew_trimsName(t *testing.T) {

	name := "   Launch the dishwasher   "

	dishes, err := task.New(name)

	if err != nil {
		t.Fatalf("Construction of task failed with error: %v", err)
	}

	if dishes.Name != "Launch the dishwasher" {
		t.Errorf("Task name is %q , wanted %q", dishes.Name, "Launch the dishwasher")
	}
}

func TestNew_invalidName(t *testing.T) {

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "space", input: "   "},
		{name: "tab", input: "\t"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := task.New(tt.input)

			if !errors.Is(err, task.ErrInvalidTaskName) {
				t.Errorf("Test %s: Expected ErrInvalidTaskName but got %v", tt.name, err)
			}
		})
	}
}

func TestComplete(t *testing.T) {
	testTask, err := task.New("Test task")

	if err != nil {
		t.Fatalf("Construction of task failed with error: %v", err)
	}

	testTask.Complete()

	if !testTask.Completed {
		t.Errorf("Expected task to be completed")
	}
}

func TestAlreadyCompletedTask(t *testing.T) {
	testTask, err := task.New("Test task")

	if err != nil {
		t.Fatalf("Construction of task failed with error: %v", err)
	}

	testTask.Complete()
	testTask.Complete() // Marking it complete again

	if !testTask.Completed {
		t.Errorf("Expected task to be completed")
	}
}
