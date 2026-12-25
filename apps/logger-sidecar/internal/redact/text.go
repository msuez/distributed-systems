package redact

import "regexp"

const (
	names   = `[\w-]*(?:password|token|secret|api[_-]?key|e-?mail)`
	headers = `(?:proxy-)?authorization|(?:set-)?cookie`
	// Between a name and its value, in JSON (escaped or not), YAML, queries and printed objects.
	separator = `\\*["']?\s*(?:[:=]|%3d)\s*`
)

// patterns are applied in order to every string.
var patterns = []struct {
	find *regexp.Regexp
	with string
}{
	// A header can hold spaces and several values, so it goes up to the end of the line or string.
	{regexp.MustCompile(`(?i)\b((?:` + headers + `)` + separator + `)\\*["']?[^"'\r\n}]+`), `${1}` + Mask},
	{regexp.MustCompile(`(?i)\b(` + names + separator + `)(?:\\*"(?:[^"\\]|\\.)*"?|'[^']*'?|[^\s"'&,;}]+)`), `${1}` + Mask},
	{regexp.MustCompile(`(://)[^/\s:@"]*:[^/\s@"]+@`), `${1}` + Mask + `@`},
	{regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`), Mask},
	// As long as a rescue token or longer, wherever it is. Ids are shorter.
	{regexp.MustCompile(`[A-Za-z0-9_-]{43,}`), Mask},
	{regexp.MustCompile(`(?i)\b(bearer )[A-Za-z0-9._~+/=-]+`), `${1}` + Mask},
	{regexp.MustCompile(`[\p{L}\p{N}._%+-]+(?:@|%40)[\p{L}\p{N}-]+(?:\.[\p{L}\p{N}-]+)*\.\p{L}{2,}`), Mask},
}

// String redacts what looks like a secret or an email address inside text.
func String(text string) string {
	if redacted, ok := document(text); ok {
		return redacted
	}
	for _, pattern := range patterns {
		text = pattern.find.ReplaceAllString(text, pattern.with)
	}
	return text
}
