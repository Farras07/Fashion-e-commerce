package sanitizer

import (
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

// SanitizeInput sanitizes input content to prevent XSS attacks and removes all spaces
func SanitizeInput(input string) string {
	p := bluemonday.StrictPolicy()
	sanitized := p.Sanitize(input)
	return strings.ToLower(sanitized)
}
