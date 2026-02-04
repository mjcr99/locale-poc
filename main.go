package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Internationalization Edge Case Test ===\n")

	// 1. Static text
	fmt.Println("1. Static:")
	fmt.Println("Connected to Red Hat Subscription Management")

	// 2. Formatting with variables
	fmt.Println("\n2. Interpolation:")
	hostname, provider := "node-01", "AWS"
	fmt.Printf("Connecting %v to %v\n", hostname, provider)

	// 3. Simple plurals
	fmt.Println("\n3. Pluralization (Simple):")
	for _, count := range []int{1, 5} {
		if count == 1 {
			fmt.Printf("Found %d error\n", count)
		} else {
			fmt.Printf("Found %d errors\n", count)
		}
	}

	// 4. Plurals with formatting
	fmt.Println("\n4. Pluralization (Complex):")
	count, directory := 3, "/var/log"
	if count == 1 {
		fmt.Printf("Deleted %d file from %s\n", count, directory)
	} else {
		fmt.Printf("Deleted %d files from %s\n", count, directory)
	}

	// 5. Context-based examples (hardcoded meanings)
	fmt.Println("\n5. Contextual:")
	fmt.Println("File (menu)")
	fmt.Println("File (document)")

	// 6. Context with formatting
	fmt.Println("\n6. Contextual + Formatting:")
	fmt.Printf("Connected: %v\n", hostname)
}
