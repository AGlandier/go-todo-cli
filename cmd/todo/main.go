package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "erreur:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fmt.Fprintln(out, "todo-cli : rien à faire pour l'instant")
	return nil
}
