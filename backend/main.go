package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	command := exec.Command("go", "run", "./cmd/server")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin
	command.Env = os.Environ()

	if err := command.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start AXIIS backend: %v\n", err)
		os.Exit(1)
	}
}
