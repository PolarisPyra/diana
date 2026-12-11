package jsonx

import (
	"regexp"
	"strings"
)

// Ports of the Python "inflection" helpers the servlets use to turn endpoint
// names into handler names and back.

var (
	reUnderscore1 = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
	reUnderscore2 = regexp.MustCompile(`([a-z\d])([A-Z])`)
	reStrictUpper = regexp.MustCompile(`([A-Z])([A-Z])`)
	reCamelize    = regexp.MustCompile(`(?:^|_)(.)`)
)

// Underscore is inflection.underscore.
func Underscore(word string) string {
	word = reUnderscore1.ReplaceAllString(word, "${1}_${2}")
	word = reUnderscore2.ReplaceAllString(word, "${1}_${2}")
	word = strings.ReplaceAll(word, "-", "_")
	return strings.ToLower(word)
}

// StrictUnderscore inserts underscores between every pair of capitals first
// (chuni's strict_underscore).
func StrictUnderscore(name string) string {
	// Python's re.sub does not re-scan overlapping matches; mirror that.
	name = reStrictUpper.ReplaceAllString(name, "${1}_${2}")
	return Underscore(name)
}

// Camelize is inflection.camelize(word) (uppercase first letter): every
// character at the start or after an underscore is uppercased and the
// underscores are dropped.
func Camelize(word string) string {
	return reCamelize.ReplaceAllStringFunc(word, func(m string) string {
		return strings.ToUpper(strings.TrimPrefix(m, "_"))
	})
}

// HandlerToEndpoint turns "handle_get_user_data_api_request" style names
// (without the handle_/_request wrapper) into "GetUserDataApi".
func HandlerToEndpoint(snake string) string { return Camelize(snake) }
