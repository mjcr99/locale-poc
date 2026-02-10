package i18n

import (
	"fmt"
	"strings"

	"github.com/Xuanwo/go-locale"
	"github.com/leonelquinteros/gotext"
)

// Init initializes the translator with multiple locales for fallback support.
// path: path to the directory containing locale directories (e.g., 'es/', 'pt/', 'en/')
// Example: Init("locale")
func Init(path string) {
    languages := GetAvailableLocales()
	gotext.Configure(path, languages, "messages")
}

// GetAvailableLocales returns a colon-separated string of detected locales 
func GetAvailableLocales() string {
    tags, _ := locale.DetectAll()
    var languages []string

    for _, tag := range tags {
        langStr := tag.String()
        languages = append(languages, langStr)
    }
    
    result := strings.Join(languages, ":")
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
