package main

import (
	"fmt"
	"lem-in/internal/parser"
	"lem-in/internal/solver"
	"lem-in/utils"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/ <filename>")
		os.Exit(1)
	}

	filename := os.Args[1]

	// Print original input
	lines, err := utils.ReadFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR: cannot read file:", err)
		os.Exit(1)
	}
	for _, line := range lines {
		fmt.Println(line)
	}

	// Parse
	colony, err := parser.ParseFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Find shortest path
	path := solver.FindShortestPath(colony)
	if path == nil {
		fmt.Fprintln(os.Stderr, "ERROR: no path found from start to end")
		os.Exit(1)
	}

	// Print path
	fmt.Println()
	fmt.Print("Shortest path: ")
	for i, room := range path {
		if i > 0 {
			fmt.Print(" -> ")
		}
		fmt.Print(room.Name)
	}
	fmt.Println()
}