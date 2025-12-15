package main

import (
	"fmt"
	"os"

	"github.com/josestg/unix/internal/cat"
)

func main() {
	stdio := &cat.Stdio{
		Input:  os.Stdin,
		Output: os.Stdout,
		Error:  os.Stderr,
	}
	err := cat.Start(stdio, os.Args[1:])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "main error (%q) exit program with 1\n", err.Error())
		os.Exit(1) // general error. 127 command not found.
	}
}
