package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	// Simple wrapper that calls the calculator CLI
	cmd := exec.Command("go", append([]string{"run", "./cmd/simple-financial-tracker"}, os.Args[1:]...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running simple-financial-tracker: %v\n", err)
		os.Exit(1)
	}
}
