package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer

	if err := run(nil, &buf); err != nil {
		t.Fatalf("run() a renvoyé une erreur inattendue : %v", err)
	}
	if !strings.Contains(buf.String(), "todo-cli") {
		t.Errorf("sortie inattendue : %q", buf.String())
	}
}
