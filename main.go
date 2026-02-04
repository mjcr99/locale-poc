package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Internationalization Edge Case Test ===\n")

	// 1. Basic translation (T)
	// Edge Case: Handling special characters or very long strings.
	fmt.Println("1. Static:")
	fmt.Println(T("Connected to Red Hat Subscription Management"))

	// 2. Formatting with Variables (TF)
	// Edge Case: Reordering arguments.
	// (e.g., In some languages 'provider' comes before 'hostname')
	fmt.Println("\n2. Interpolation:")
	hostname, provider := "node-01", "AWS"
	fmt.Println(TF("Connecting %v to %v", hostname, provider))

	// 3. Simple Plurals (TN)
	// Edge Case: The "Zero" case.
	// In many languages, 0 is plural, but in others, it needs a unique word.
	fmt.Println("\n3. Pluralization (Simple):")
	for _, count := range []int{1, 5} {
		fmt.Println(TN("Found %d error", "Found %d errors", count))
	}

	// 4. Plurals with formatting (TNF)
	// Edge Case: Passing the count twice
	// (once for logic, once for the string) vs using named anchors.
	fmt.Println("\n4. Pluralization (Complex):")
	count, directory := 3, "/var/log"
	fmt.Println(TNF(
		"Deleted %d file from %s",
		"Deleted %d files from %s",
		count,
		count,
		directory,
	))

	// 5. Context-based translation (TC)
	// Edge Case: Disambiguation.
	// The word "Post" can be a Verb (to post) or a Noun (a blog post).
	fmt.Println("\n5. Contextual:")
	fmt.Println(TC("menu", "File"))
	fmt.Println(TC("document", "File"))

	// 6. Context with Formatting (TCF)
	// Edge Case: UI labels that include dynamic status.
	fmt.Println("\n6. Contextual + Formatting:")
	fmt.Println(TCF("status", "Connected: %v", hostname))
}
