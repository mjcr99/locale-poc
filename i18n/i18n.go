package i18n

import (
	"github.com/Xuanwo/go-locale"
	"github.com/vorlif/spreak"
	"golang.org/x/text/language"
)

var (
	bundle     *spreak.Bundle
	localizers []*spreak.Localizer
	languages  []string
)

// Init initializes the translator with the given locale directory.
// It automatically detects the user's locale from the system using go-locale.
// path: path to the directory containing locale directories (e.g., 'locale/')
// Example: Init("locale")
func Init(path string) {
	// Detect all available locales from the system using go-locale
	langTags, err := locale.DetectAll()
	if err != nil || len(langTags) == 0 {
		// If no language, fallback to English
		langTags = []language.Tag{language.English}
	}

	// Store language strings just for GetLanguage/GetLanguages
	languages = make([]string, len(langTags))
	for i, tag := range langTags {
		languages[i] = tag.String()
	}

	// Create the bundle with the detected languages
	if len(langTags) > 0 {
		// Convert []language.Tag to []any
		langAny := make([]any, len(langTags))
		for i, tag := range langTags {
			langAny[i] = tag
		}
		bundle, err = spreak.NewBundle(
			spreak.WithSourceLanguage(language.English),
			spreak.WithDomainPath(spreak.NoDomain, path),
			spreak.WithLanguage(langAny...),
		)
	} else {
		bundle, err = spreak.NewBundle(
			spreak.WithSourceLanguage(language.English),
			spreak.WithDomainPath(spreak.NoDomain, path),
		)
	}
	if err != nil {
		// If there's an error loading translations, create an empty bundle
		bundle, _ = spreak.NewBundle()
	}

	// Create a localizer for each language in the fallback chain
	// This allows us to implement proper fallback behavior
	localizers = make([]*spreak.Localizer, 0, len(languages))
	if len(languages) > 0 {
		for _, lang := range languages {
			loc := spreak.NewLocalizer(bundle, lang)
			localizers = append(localizers, loc)
		}
	} else {
		localizers = append(localizers, spreak.NewLocalizer(bundle, language.English))
	}
}

// GetLanguage returns the current (primary) language
func GetLanguage() string {
	if len(languages) > 0 {
		return languages[0]
	}
	return ""
}

// GetLanguages returns all configured languages
func GetLanguages() []string {
	return languages
}

// T translates a simple string
// It tries each language in the fallback chain until a translation is found
func T(msgid string) string {
	for _, loc := range localizers {
		result := loc.Get(msgid)
		// If translation is different from msgid, we found a translation
		if result != msgid {
			return result
		}
	}
	// No translation found in any language, return original
	return msgid
}

// TF translates a string with formatting
// It tries each language in the fallback chain until a translation is found
func TF(msgid string, args ...interface{}) string {
	for _, loc := range localizers {
		result := loc.Get(msgid)
		// If translation is different from msgid, we found a translation
		if result != msgid {
			return loc.Getf(msgid, args...)
		}
	}
	// No translation found, format with original msgid
	return localizers[0].Getf(msgid, args...)
}

// TN translates with plural forms
// It tries each language in the fallback chain until a translation is found
func TN(singular, plural string, n int) string {
	for _, loc := range localizers {
		result := loc.NGet(singular, plural, n)
		// Check if we got a translation (not the original singular/plural)
		if result != singular && result != plural {
			return loc.NGetf(singular, plural, n, n)
		}
	}
	// No translation found, use first localizer with formatting
	return localizers[0].NGetf(singular, plural, n, n)
}

// TNF translates with plural forms and formatting
// It tries each language in the fallback chain until a translation is found
func TNF(singular, plural string, n int, args ...interface{}) string {
	for _, loc := range localizers {
		result := loc.NGet(singular, plural, n)
		// Check if we got a translation (not the original singular/plural)
		if result != singular && result != plural {
			return loc.NGetf(singular, plural, n, args...)
		}
	}
	// No translation found, use first localizer with formatting
	return localizers[0].NGetf(singular, plural, n, args...)
}

// TC translates with context
// It tries each language in the fallback chain until a translation is found
func TC(context, msgid string) string {
	for _, loc := range localizers {
		result := loc.PGet(context, msgid)
		// If translation is different from msgid, we found a translation
		if result != msgid {
			return result
		}
	}
	// No translation found in any language, return original
	return msgid
}

// TCF translates with context and formatting
// It tries each language in the fallback chain until a translation is found
func TCF(context, msgid string, args ...interface{}) string {
	for _, loc := range localizers {
		result := loc.PGet(context, msgid)
		// If translation is different from msgid, we found a translation
		if result != msgid {
			return loc.PGetf(context, msgid, args...)
		}
	}
	// No translation found, format with original msgid
	return localizers[0].PGetf(context, msgid, args...)
}
