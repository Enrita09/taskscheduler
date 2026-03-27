// To run demos, use: go run . --demo
// This file provides an alternative main entry point for running demonstrations

package main

import (
	"flag"
	"fmt"
	"go-project/scheduler"
	"os"
	"strings"
)

// RunDemoMode executes all Unit 4 and Unit 5 demonstrations
func runDemos() {
	fmt.Println("\n" + strings.Repeat("█", 80))
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println("█" + fmt.Sprintf("%-78s", "  GO PROGRAMMING: UNIT 4 & 5 CONCEPTS DEMONSTRATION  ") + "█")
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println(strings.Repeat("█", 80) + "\n")

	scheduler.RunAllDemos()

	fmt.Println("\n" + strings.Repeat("█", 80))
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println("█" + fmt.Sprintf("%-78s", "  DEMONSTRATIONS COMPLETED - Review console output above  ") + "█")
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println(strings.Repeat("█", 80) + "\n")
}

// checkDemoFlag checks if --demo flag was passed
func checkDemoFlag() bool {
	for _, arg := range os.Args[1:] {
		if arg == "--demo" || arg == "-demo" {
			return true
		}
	}
	return false
}

func init() {
	// This init function runs before main
	// We check for demo flag here
	flag.Parse()

	if checkDemoFlag() {
		fmt.Println("\n🚀 Running in DEMO MODE...")
		runDemos()
		os.Exit(0)
	}
}
