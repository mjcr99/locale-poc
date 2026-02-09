package main

import (
	"fmt"
	"spreak-localization-tests/i18n"
)

func main() {
	// Initialize the i18n system with automatic locale detection
	// This will detect system locales and create a fallback chain
	i18n.Init("locale")

	fmt.Println("=== Internationalization Edge Case Test ===")
	fmt.Printf("Active languages: %v\n", i18n.GetLanguages())
	fmt.Printf("Primary language: %s\n\n", i18n.GetLanguage())

	// 1. Basic translation (T)
	// Edge Case: Handling special characters or very long strings.
	fmt.Println("1. Static:")
	fmt.Println(i18n.T("Connected to Red Hat Subscription Management"))

	// 2. Formatting with Variables (TF)
	// Edge Case: Reordering arguments.
	// (e.g., In some languages 'provider' comes before 'hostname')
	fmt.Println("\n2. Interpolation:")
	hostname, provider := "node-01", "AWS"
	fmt.Println(i18n.TF("Connecting %v to %v", hostname, provider))

	// 3. Simple Plurals (TN)
	// Edge Case: The "Zero" case.
	// In many languages, 0 is plural, but in others, it needs a unique word.
	fmt.Println("\n3. Pluralization (Simple):")
	for _, count := range []int{1, 5} {
		fmt.Println(i18n.TN("Found %d error", "Found %d errors", count))
	}

	// 4. Plurals with formatting (TNF)
	// Edge Case: Passing the count twice
	// (once for logic, once for the string) vs using named anchors.
	fmt.Println("\n4. Pluralization (Complex):")
	count, directory := 3, "/var/log"
	fmt.Println(i18n.TNF(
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
	fmt.Println(i18n.TC("menu", "File"))
	fmt.Println(i18n.TC("document", "File"))

	// 6. Context with Formatting (TCF)
	// Edge Case: UI labels that include dynamic status.
	fmt.Println("\n6. Contextual + Formatting:")
	fmt.Println(i18n.TCF("status", "Connected: %v", hostname))
}
