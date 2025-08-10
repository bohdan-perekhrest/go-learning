package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	// Simple wrapper that calls the calculator CLI
	cmd := exec.Command("go", append([]string{"run", "./cmd/calculator"}, os.Args[1:]...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running calculator: %v\n", err)
		os.Exit(1)
	}
}