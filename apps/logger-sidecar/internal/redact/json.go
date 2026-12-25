package redact

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// document redacts text that is a whole JSON object or array, by its keys and values. It reports
// false for any other text.
func document(text string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
		return "", false
	}
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	var parsed any
	if decoder.Decode(&parsed) != nil {
		return "", false
	}
	if _, err := decoder.Token(); err != io.EOF {
		return "", false
	}
	cleaned, changed := walk(parsed)
	if !changed {
		return text, true
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if encoder.Encode(cleaned) != nil {
		return "", false
	}
	return strings.TrimSuffix(out.String(), "\n"), true
}

func walk(node any) (any, bool) {
	changed := false
	switch held := node.(type) {
	case string:
		cleaned := String(held)
		return cleaned, cleaned != held
	case []any:
		for i, item := range held {
			cleaned, did := walk(item)
			held[i], changed = cleaned, changed || did
		}
	case map[string]any:
		out := make(map[string]any, len(held))
		for key, item := range held {
			if sensitive(key) {
				out[key], changed = Mask, true
				continue
			}
			cleaned, did := walk(item)
			name := String(key)
			out[name], changed = cleaned, changed || did || name != key
		}
		return out, changed
	}
	return node, changed
}
