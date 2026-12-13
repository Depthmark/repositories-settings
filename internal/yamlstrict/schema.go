package yamlstrict

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
)

// Schema returns the JSON Schema, draft 2020-12, of the documents Decode
// accepts into a value of type t, as a tree encoding/json writes. Each
// rule a `check` tag declares becomes the keyword that says the same
// thing (ADR 0006), so an editor gives the verdict Decode gives. Where a
// rule has no exact JSON Schema form, the schema is stricter than Decode,
// never looser, with one exception:
//
//   - unique=KEY has no keyword: only Decode refuses two entries that
//     share a key's value.
//   - A string field ruled by enum, maxlen, pattern, url or contains
//     takes only a YAML string. Decode keeps the text of a number or a
//     boolean written there and checks that text, so `topics: [2024]`
//     loads, while the schema asks for "2024".
//   - A url= rule accepts only URLs url.Parse accepts, and refuses some it
//     takes, such as a space in a path.
//
// The caller adds $schema, $id and title to the root.
func Schema(t reflect.Type) (map[string]any, error) {
	b := &schemaBuilder{visiting: map[reflect.Type]bool{}}
	return b.value(t, nil, false)
}

type schemaBuilder struct {
	// visiting holds the structs being built, so a type that contains
	// itself is an error instead of an endless schema.
	visiting map[reflect.Type]bool
}

// value is the schema of a value of type t that rules r apply to.
// nullable says whether a null may stand in its place: Decode reads a
// null as an unset field, unless the field is required.
func (b *schemaBuilder) value(t reflect.Type, r *rules, nullable bool) (map[string]any, error) {
	t = deref(t)
	if r != nil && r.unsupported != "" {
		return emptyOnly(t), nil
	}
	// A type that decodes itself decides what its node means, and the
	// walk checks nothing in it.
	if reflect.PointerTo(t).Implements(unmarshalerType) {
		return map[string]any{}, nil
	}

	var s map[string]any
	var err error
	switch t.Kind() {
	case reflect.Bool:
		s = map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		s, err = integerSchema(r)
	case reflect.String:
		s = stringSchema(r)
	case reflect.Slice, reflect.Array:
		s, err = b.list(t, r)
	case reflect.Map:
		s, err = b.mapping(t, r)
	case reflect.Struct:
		s, err = b.structure(t)
	case reflect.Interface:
		// A free-form value's types= rule decides whether null is one
		// of its kinds, so nullable does not apply.
		return freeSchema(r)
	default:
		return nil, fmt.Errorf("%s: a %s has no JSON Schema form", t, t.Kind())
	}
	if err != nil {
		return nil, err
	}
	if nullable {
		allowNull(s)
	}
	return s, nil
}

func integerSchema(r *rules) (map[string]any, error) {
	s := map[string]any{"type": "integer"}
	if r == nil {
		return s, nil
	}
	if r.enum != nil {
		values := make([]any, len(r.enum))
		for i, v := range r.enum {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return nil, err
			}
			values[i] = n
		}
		s["enum"] = values
	}
	if r.min != nil {
		s["minimum"] = *r.min
	}
	if r.max != nil {
		s["maximum"] = *r.max
	}
	return s, nil
}

// stringSchema is a string field's schema. Decode keeps the text of any
// scalar written in a string field, so one without a rule on its text
// also takes a number or a boolean.
func stringSchema(r *rules) map[string]any {
	ruled := r != nil && (r.enum != nil || r.maxLen != nil || r.pattern != nil || r.url != "" || r.contains != "")
	if !ruled {
		s := map[string]any{"type": []any{"string", "number", "boolean"}}
		if r != nil && r.required {
			s["minLength"] = 1
		}
		return s
	}
	s := map[string]any{"type": "string"}
	if r.required {
		s["minLength"] = 1
	}
	if r.enum != nil {
		values := make([]any, len(r.enum))
		for i, v := range r.enum {
			values[i] = v
		}
		s["enum"] = values
	}
	if r.maxLen != nil {
		s["maxLength"] = *r.maxLen
	}
	var patterns []string
	if r.pattern != nil {
		patterns = append(patterns, r.pattern.String())
	}
	if r.url != "" {
		patterns = append(patterns, urlPattern(r.url))
	}
	if r.contains != "" {
		patterns = append(patterns, regexp.QuoteMeta(r.contains))
	}
	switch len(patterns) {
	case 0:
	case 1:
		s["pattern"] = patterns[0]
	default:
		all := make([]any, len(patterns))
		for i, p := range patterns {
			all[i] = map[string]any{"pattern": p}
		}
		s["allOf"] = all
	}
	return s
}

func (b *schemaBuilder) list(t reflect.Type, r *rules) (map[string]any, error) {
	// An entry is not a field: Decode refuses a null one.
	items, err := b.value(t.Elem(), elemRules(r), false)
	if err != nil {
		return nil, err
	}
	s := map[string]any{"type": "array", "items": items}
	if r != nil {
		if r.minItems != nil {
			s["minItems"] = *r.minItems
		}
		if r.maxItems != nil {
			s["maxItems"] = *r.maxItems
		}
	}
	return s, nil
}

func (b *schemaBuilder) mapping(t reflect.Type, r *rules) (map[string]any, error) {
	if t.Key().Kind() != reflect.String {
		return nil, fmt.Errorf("%s: a map key must be a string", t)
	}
	// A null value leaves its entry unset, as a null field does.
	values, err := b.value(t.Elem(), elemRules(r), true)
	if err != nil {
		return nil, err
	}
	s := map[string]any{"type": "object", "additionalProperties": values}
	if r != nil {
		if r.minItems != nil {
			s["minProperties"] = *r.minItems
		}
		if r.maxItems != nil {
			s["maxProperties"] = *r.maxItems
		}
	}
	return s, nil
}

func (b *schemaBuilder) structure(t reflect.Type) (map[string]any, error) {
	if b.visiting[t] {
		return nil, fmt.Errorf("%s contains itself", t)
	}
	b.visiting[t] = true
	defer delete(b.visiting, t)

	properties := map[string]any{}
	var required []any
	for i := range t.NumField() {
		f := t.Field(i)
		name, ok := yamlName(f)
		if !ok {
			continue
		}
		r, err := parseRules(f.Tag.Get(tagName), f.Type)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: check tag: %w", t, f.Name, err)
		}
		isRequired := r != nil && r.required
		fs, err := b.value(f.Type, r, !isRequired)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", t, f.Name, err)
		}
		properties[name] = fs
		if isRequired {
			required = append(required, name)
		}
	}
	s := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s, nil
}

// freeSchema is a free-form value's schema: the kinds its types= rule
// lists, or any value without one.
func freeSchema(r *rules) (map[string]any, error) {
	if r == nil || r.types == nil {
		if r != nil && r.required {
			return map[string]any{"not": map[string]any{"type": "null"}}, nil
		}
		return map[string]any{}, nil
	}
	kinds := make([]any, 0, len(r.types))
	for _, kind := range r.types {
		switch kind {
		case "string", "boolean", "null":
			// One gap is left: yaml.v3 reads an unquoted date such as
			// 2024-01-01 as a timestamp, which Decode refuses as a
			// string, while YAML 1.2 tools read a string.
			kinds = append(kinds, map[string]any{"type": kind})
		case "[string]":
			kinds = append(kinds, map[string]any{"type": "array", "items": map[string]any{"type": "string"}})
		default:
			// Decode reads integer from the YAML tag, so 1.0 is a number
			// to it and an integer to JSON Schema, which would make the
			// schema looser. Decide that gap before using it here.
			return nil, fmt.Errorf("types=%s has no exact JSON Schema form", kind)
		}
	}
	return map[string]any{"anyOf": kinds}, nil
}

// emptyOnly is the schema of a field the service does not apply yet:
// Decode takes it only empty or null, as its Go kind decodes.
func emptyOnly(t reflect.Type) map[string]any {
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"enum": []any{nil, ""}}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": []any{"array", "null"}, "maxItems": 0}
	case reflect.Map, reflect.Struct:
		return map[string]any{"type": []any{"object", "null"}, "maxProperties": 0}
	}
	return map[string]any{"type": "null"}
}

// allowNull lets a null stand in for s.
func allowNull(s map[string]any) {
	switch kind := s["type"].(type) {
	case string:
		s["type"] = []any{kind, "null"}
	case []any:
		s["type"] = append(kind, "null")
	}
	if values, ok := s["enum"].([]any); ok {
		s["enum"] = append(values, nil)
	}
}

func elemRules(r *rules) *rules {
	if r == nil {
		return nil
	}
	return r.elem
}

// The parts of a URL pattern, written in the syntax Go's regexp and the
// ECMA-262 regexes of JSON Schema read the same way.
const (
	pctEncoded = `%[0-9A-Fa-f]{2}`
	nonASCII   = `[^\x00-\x7F]`
	// subDelims are RFC 3986's unreserved and sub-delims characters,
	// inside a character class.
	subDelims = `A-Za-z0-9\-._~!$&'()*+,;=`
	// hostChar leaves out percent-encoding, which url.Parse takes in a
	// host only for non-ASCII bytes.
	hostChar      = `(?:[` + subDelims + `]|` + nonASCII + `)`
	userinfoChar  = `(?:[` + subDelims + `:]|` + pctEncoded + `)`
	pathChar      = `(?:[` + subDelims + `:@/?#\[\]]|` + pctEncoded + `|` + nonASCII + `)`
	pathCharNoTop = `(?:[` + subDelims + `:@?#\[\]]|` + pctEncoded + `|` + nonASCII + `)`
	authority     = `(?:` + userinfoChar + `*@)?` + hostChar + `*(?::[0-9]*)?`
	afterHost     = `(?:[/?#]` + pathChar + `*)?`
	scheme        = `[A-Za-z][A-Za-z0-9+.\-]*`
)

// urlPattern is the pattern of a url= rule: any scheme, or http and
// https only. It accepts the empty string, which the rule lets through,
// and only strings url.Parse accepts, which TestURLPattern_NeverLooser
// proves. After a scheme, a rest that starts with // must be an
// authority, as url.Parse reads it; any other rest is a path or an
// opaque part.
func urlPattern(rule string) string {
	if rule == "http" {
		return `^(?:|https?://` + authority + afterHost + `)$`
	}
	return `^(?:|` + scheme + `:(?://` + authority + afterHost +
		`|(?:` + pathCharNoTop + pathChar + `*|/(?:` + pathCharNoTop + pathChar + `*)?)?))$`
}
