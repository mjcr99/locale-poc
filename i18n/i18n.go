package i18n

import (
	"fmt"
	"os"
	"strings"

	"github.com/Xuanwo/go-locale"
	"github.com/leonelquinteros/gotext"
)

// Init initializes the translator with multiple locales for fallback support.
// path: path to the directory containing locale directories (e.g., 'es/', 'pt/', 'en/')
// Example: Init("locale")
func Init(path string) {
	languages := GetAvailableLocales(path)
	gotext.Configure(path, languages, "messages")
}

// GetAvailableLocales returns a colon-separated string of detected locales 
// that actually exist within the provided path.
func GetAvailableLocales(path string) string {
    detectedTags, _ := locale.DetectAll()
    
    // 1. Get a set of actually installed languages on disk looking in the arg path
    installed := make(map[string]bool)
    if dirs, err := os.ReadDir(path); err == nil {
        for _, d := range dirs {
            if d.IsDir() {
                installed[d.Name()] = true
            }
        }
    }

    // 2. Build the result chain based on detected system preferences
    var available []string
    seen := make(map[string]bool)

    // Helper function to sanitize data from Xuanwo/go-locale
    // and to check if a received locale is available between known locales
    addIfValid := func(lang string) {
        lang = strings.ReplaceAll(lang, "-", "_")
        if installed[lang] && !seen[lang] {
            available = append(available, lang)
            seen[lang] = true
        }
    }

    for _, tag := range detectedTags {
        tagStr := tag.String()
        addIfValid(tagStr) // Try full (pt_BR)
        
        if parts := strings.Split(tagStr, "-"); len(parts) > 1 {
            addIfValid(parts[0]) // Try simplified (pt)
        }
    }

    result := strings.Join(available, ":")
    fmt.Printf("Detected system locale chain: %s\n", result)
    return result
}

// GetLanguage returns the current (primary) language
func GetLanguage() string {
	return gotext.GetLanguage()
}

// GetLanguages returns all configured languages
func GetLanguages() []string {
	return gotext.GetLanguages()
}

// T translates a simple string
func T(msgid string) string {
	return gotext.Get(msgid)
}

// TF translates a string with formatting
func TF(msgid string, args ...interface{}) string {
	return gotext.Get(msgid, args...)
}

// TN translates with plural forms
func TN(singular, plural string, n int) string {
	return gotext.GetN(singular, plural, n, n)
}

// TNF translates with plural forms and formatting
func TNF(singular, plural string, n int, args ...interface{}) string {
	return gotext.GetN(singular, plural, n, args...)
}

// TC translates with context
func TC(context, msgid string) string {
	return gotext.GetC(msgid, context)
}

// TCF translates with context and formatting
func TCF(context, msgid string, args ...interface{}) string {
	return gotext.GetC(msgid, context, args...)
}
