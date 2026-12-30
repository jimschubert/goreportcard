package download

import (
	"strings"
)

// Clean trims any URL parts, like the scheme or username, that might be present
// in a user-submitted URL
func Clean(path string) string {
	return trimUsername(trimScheme(path))
}

// trimScheme removes a scheme (e.g. https://) from the URL for more
// convenient pasting from browsers.
func trimScheme(repo string) string {
	schemeSep := "://"
	_, after, ok := strings.Cut(repo, schemeSep)
	if ok {
		return after
	}

	return repo
}

// trimUsername removes the username for a URL, if it is present
func trimUsername(repo string) string {
	usernameSep := "@"
	_, after, ok := strings.Cut(repo, usernameSep)
	if ok {
		return after
	}

	return repo
}
