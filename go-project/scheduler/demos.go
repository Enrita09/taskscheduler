package scheduler

import (
	"fmt"
	"strings"
)

// RunAllDemos - Execute all Unit 4 and Unit 5 concept demonstrations
func RunAllDemos() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("                    UNIT 4 & 5 CONCEPTS DEMONSTRATION")
	fmt.Println(strings.Repeat("=", 80))

	fmt.Println("\n" + strings.Repeat("─", 80))
	fmt.Println("SECTION 1: UNIT 4 - POINTERS AND APPLICATION")
	fmt.Println(strings.Repeat("─", 80))

	RunPointerDemos()

	fmt.Println("\n" + strings.Repeat("─", 80))
	fmt.Println("SECTION 2: JSON MARSHALING AND UNMARSHALING (Unit 4)")
	fmt.Println(strings.Repeat("─", 80))

	RunJSONDemos()

	fmt.Println("\n" + strings.Repeat("─", 80))
	fmt.Println("SECTION 3: UNIT 5 - CONCURRENCY CONCEPTS")
	fmt.Println(strings.Repeat("─", 80))

	RunConcurrencyDemos()

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("✅ ALL DEMONSTRATIONS COMPLETED SUCCESSFULLY!")
	fmt.Println(strings.Repeat("=", 80) + "\n")
}
