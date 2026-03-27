package main

import (
	"fmt"
	"go-project/handlers"
	"go-project/scheduler"
	"strings"
)

// DemoConcurrencyAndErrors demonstrates both improved error handling and concurrency
func DemoConcurrencyAndErrors() {
	fmt.Println("\n" + strings.Repeat("█", 80))
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println("█" + fmt.Sprintf("%-78s", "  ERROR HANDLING & MULTI-USER CONCURRENCY DEMO  ") + "█")
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println(strings.Repeat("█", 80) + "\n")

	// Demo 1: Error Handling
	fmt.Println("\n📌 PART 1: ADVANCED ERROR HANDLING")
	fmt.Println(strings.Repeat("─", 1) + " Error types, Retry logic, Exponential backoff, Error persistence\n")
	scheduler.DemoErrorHandling()

	// Demo 2: Multi-user concurrency
	fmt.Println("\n📌 PART 2: MULTI-USER/MULTI-BROWSER CONCURRENCY")
	fmt.Println(strings.Repeat("─", 1) + " Concurrent HTTP requests from multiple browser instances\n")
	handlers.DemoConcurrentBrowsers()

	fmt.Println("\n" + strings.Repeat("█", 80))
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println("█" + fmt.Sprintf("%-78s", "  DEMONSTRATION COMPLETED  ") + "█")
	fmt.Println("█" + strings.Repeat(" ", 78) + "█")
	fmt.Println(strings.Repeat("█", 80) + "\n")
}
