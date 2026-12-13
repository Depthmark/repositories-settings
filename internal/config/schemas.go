package config

//go:generate go run gen_schemas.go

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
)

// The published schemas live at SchemaBaseURL, served by the docs site
// from docs/static/schemas/v1/. A breaking rule change needs /schemas/v2/
// beside `_version: 2` (ADR 0006).
const (
	SchemaBaseURL    = "https://depthmark.github.io/repositories-settings/schemas/v1/"
	referenceBaseURL = "https://depthmark.github.io/repositories-settings/reference/settings/"
	jsonSchemaDraft  = "https://json-schema.org/draft/2020-12/schema"
)

// goSpace is the character class of unicode.IsSpace, the runes
// strings.TrimSpace removes, written as literal characters so Go's
// regexp and ECMA-262 read it the same way.
const goSpace = "\t\n\v\f\r \u0085   -     　"

// Schemas returns the JSON Schema of every settings file the loader
// reads, generated from the `check` tags of its envelope, keyed by the
// name it is published under, such as teams.json. `go generate` writes
// them to docs/static/schemas/v1/.
func Schemas() (map[string][]byte, error) {
	all := maps.Clone(envelopes)
	maps.Copy(all, adminEnvelopes)
	out := make(map[string][]byte, len(all))
	var errs []error
	for file, typ := range all {
		s, err := yamlstrict.Schema(typ)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", file, err))
			continue
		}
		stem := strings.TrimSuffix(file, ".yml")
		if _, admin := adminEnvelopes[file]; !admin {
			// A repository file holding only a null manages nothing, as
			// an empty one does; the admin files refuse both.
			s["type"] = []any{"object", "null"}
		}
		if file == "suborgs.yml" {
			if err := suborgNameRules(s); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", file, err))
				continue
			}
		}
		s["$schema"] = jsonSchemaDraft
		s["$id"] = SchemaBaseURL + stem + ".json"
		s["title"] = file
		s["description"] = fmt.Sprintf("%s of repositories-settings, file format version 1. Every field: %s%s/", file, referenceBaseURL, stem)
		b, err := marshalSchema(s)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", file, err))
			continue
		}
		out[stem+".json"] = b
	}
	return out, errors.Join(errs...)
}

// suborgNameRules adds to the schema of suborgs.yml the checks
// loadSuborgs runs in code on each trimmed name: not blank, no `/`, and
// not `.` or `..`. Uniqueness of the trimmed names stays engine-only, as
// every unique= rule does.
func suborgNameRules(s map[string]any) error {
	name, ok := dig(s, "properties", "suborgs", "items", "properties", "name")
	if !ok {
		return errors.New("no suborgs[].name in the schema")
	}
	// A pattern applies only to a string; a number or a boolean written
	// as a name keeps its text, which is never blank, `/` or dots.
	name["pattern"] = "^[^/]*[^/" + goSpace + "][^/]*$"
	name["not"] = map[string]any{"type": "string", "pattern": "^[" + goSpace + `]*\.\.?[` + goSpace + "]*$"}
	return nil
}

// dig walks s down keys, each an object, and returns the last.
func dig(s map[string]any, keys ...string) (map[string]any, bool) {
	for _, k := range keys {
		next, ok := s[k].(map[string]any)
		if !ok {
			return nil, false
		}
		s = next
	}
	return s, true
}

// marshalSchema writes s with sorted keys and two-space indents, and
// keeps <, > and & as written, so the file reads as the pattern it holds.
func marshalSchema(s map[string]any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
