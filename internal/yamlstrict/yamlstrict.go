// Package yamlstrict decodes a configuration document only when it meets
// every rule its Go type declares, and reports each rule it breaks.
//
// The default yaml.Unmarshal silently drops fields it does not
// recognise. For configuration-as-code that is the worst possible
// default: `has_issue: true` (singular, a typo) parses cleanly, sets
// nothing, and reports nothing, so the operator sees a green check on a
// change that does nothing. Decode refuses it and names the field.
//
// Decode walks the parsed document beside the destination type before
// anything is decoded, so it sees what was written before yaml.v3 bends
// it: yaml.v3 would load `lock_branch: yes` as true. The walk reports
// every problem in the document at once, each with its line, its field
// path and a stable Code. What a field must meet beyond its Go type is
// declared once, as a `check` struct tag (ADR 0006); rules.go holds the
// grammar, and the engine, the PR comment and the published JSON Schema
// all read it.
//
// Modelled on the package of the same name in github-sts.
package yamlstrict

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ErrEmpty reports a document with no content: no input, only comments,
// or only a null, written `---`, `~` or `null`. Callers decide what an
// empty file means; for settings files it means "unmanaged", and the
// caller must NOT apply the zero-valued envelope — doing so would turn
// an empty collaborators.yml into "remove every collaborator".
var ErrEmpty = errors.New("empty YAML document")

// Code names the rule a value breaks. Codes are stable: /api/validate
// returns them, the PR comment shows them, and the catalog keys the help
// for each one by its code. The comment on each code lists the Args a
// Problem with that code carries, in order.
type Code string

// The rules a document can break.
const (
	// CodeSyntax: the document is not YAML. Args: yaml.v3's message.
	CodeSyntax Code = "syntax"
	// CodeDocuments: a second document follows the first. No Args.
	CodeDocuments Code = "documents"
	// CodeUnknownField: a key the type has no field for. No Args.
	CodeUnknownField Code = "unknown_field"
	// CodeDuplicateKey: a key written twice in one mapping. Args: the
	// line of the first.
	CodeDuplicateKey Code = "duplicate_key"
	// CodeType: a value of the wrong kind. Args: the kind written, then
	// every kind the field takes.
	CodeType Code = "type"
	// CodeBoolean: a boolean field set to anything but true or false.
	// Args: the value written.
	CodeBoolean Code = "boolean"
	// CodeRequired: a required field absent, null or empty. No Args.
	CodeRequired Code = "required"
	// CodeEnum: a value outside its list. Args: the value, then every
	// value allowed.
	CodeEnum Code = "enum"
	// CodeRange: an integer outside its bounds. Args: the value, the
	// minimum and the maximum, each empty when unbounded.
	CodeRange Code = "range"
	// CodeLength: a string longer than its maximum. Args: its length in
	// characters, then the maximum.
	CodeLength Code = "length"
	// CodePattern: a string that does not match its pattern. Args: the
	// value, then the pattern.
	CodePattern Code = "pattern"
	// CodeMinItems: a list or mapping with too few entries. Args: how
	// many it has, then the minimum.
	CodeMinItems Code = "min_items"
	// CodeMaxItems: a list or mapping with too many entries. Args: how
	// many it has, then the maximum.
	CodeMaxItems Code = "max_items"
	// CodeUnique: two entries of a list share their key. Args: the key's
	// value, the line of the first entry, the list's path and the key.
	CodeUnique Code = "unique"
	// CodeURL: a string that is not a URL. Args: the value, then "http"
	// when only http and https are allowed.
	CodeURL Code = "url"
	// CodeContains: a string that lacks a required part. Args: the value,
	// then the part.
	CodeContains Code = "contains"
	// CodeUnsupported: a field the service reads but does not apply yet.
	// Args: the hint its tag names.
	CodeUnsupported Code = "unsupported"
)

// Codes lists every Code this package reports, so a caller can prove it
// has help for each.
func Codes() []Code {
	return []Code{
		CodeSyntax, CodeDocuments, CodeUnknownField, CodeDuplicateKey, CodeType,
		CodeBoolean, CodeRequired, CodeEnum, CodeRange, CodeLength, CodePattern,
		CodeMinItems, CodeMaxItems, CodeUnique, CodeURL, CodeContains, CodeUnsupported,
	}
}

// Problem is one rule one value breaks.
type Problem struct {
	Code Code
	// Line is where the value is, from 1; 0 when the document gives none.
	Line int
	// Path names the field, such as teams[0].permission; empty for a
	// problem with the whole document.
	Path string
	// Args are what the message names, as the Code documents. Values
	// are the operator's own, kept as written.
	Args []string
}

// String renders p for a log line. People read the catalog's rendering
// instead, in their language.
func (p Problem) String() string {
	var b strings.Builder
	if p.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", p.Line)
	}
	if p.Path != "" {
		b.WriteString(p.Path + ": ")
	}
	b.WriteString(string(p.Code))
	if len(p.Args) > 0 {
		fmt.Fprintf(&b, " %q", p.Args)
	}
	return b.String()
}

// Error lists every problem Decode found in one document, in line order.
type Error struct {
	Problems []Problem
}

func (e *Error) Error() string {
	parts := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		parts[i] = p.String()
	}
	return strings.Join(parts, "; ")
}

// Problems returns the problems err carries, or nil when err is not a
// *Error.
func Problems(err error) []Problem {
	var e *Error
	if errors.As(err, &e) {
		return e.Problems
	}
	return nil
}

// Decode decodes exactly one YAML document into destination, and only
// when the document meets every rule of destination's type: no field the
// type lacks, no key twice, every value of its field's kind, booleans
// written true or false, and every `check` tag met. It returns an *Error
// listing every problem, ErrEmpty when the document holds nothing or
// only a null, and
// any other error only for a `check` tag it cannot read, which Lint
// catches in tests.
func Decode(data []byte, destination any) error {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return ErrEmpty
		}
		return &Error{Problems: decodeProblems(err)}
	}

	var extra yaml.Node
	err := dec.Decode(&extra)
	if err == nil {
		return &Error{Problems: []Problem{{Code: CodeDocuments, Line: extra.Line}}}
	}
	if !errors.Is(err, io.EOF) {
		return &Error{Problems: decodeProblems(err)}
	}
	if isNullDocument(&doc) {
		return ErrEmpty
	}

	problems, err := check(&doc, reflect.TypeOf(destination))
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		return &Error{Problems: problems}
	}

	// The walk accepted the document, so this decode does not fail on a
	// rule; KnownFields stays on so a gap in the walk still refuses.
	strict := yaml.NewDecoder(bytes.NewReader(data))
	strict.KnownFields(true)
	if err := strict.Decode(destination); err != nil {
		return &Error{Problems: decodeProblems(err)}
	}
	return nil
}

// isNullDocument reports a document whose root is a null. The walk
// reads a null as an unset field and finds nothing wrong, and the decode
// leaves destination zero, so without this check `~` would load as a
// settings file that manages its resource with nothing in it: an apply
// would delete every entry, and an org policy would be lifted.
func isNullDocument(doc *yaml.Node) bool {
	if len(doc.Content) == 0 {
		return true
	}
	root := resolve(doc.Content[0])
	return root != nil && isNull(root)
}

// decodeProblems turns a yaml.v3 error into syntax problems, one per
// message, keeping the line yaml.v3 names, if any.
func decodeProblems(err error) []Problem {
	messages := []string{err.Error()}
	var te *yaml.TypeError
	if errors.As(err, &te) {
		messages = te.Errors
	}
	out := make([]Problem, 0, len(messages))
	for _, msg := range messages {
		line, rest := splitLine(strings.TrimPrefix(strings.TrimSpace(msg), "yaml: "))
		out = append(out, Problem{Code: CodeSyntax, Line: line, Args: []string{rest}})
	}
	return out
}

// splitLine reads "line N: rest" into N and rest; without that prefix the
// line is 0 and rest is msg.
func splitLine(msg string) (int, string) {
	if after, ok := strings.CutPrefix(msg, "line "); ok {
		if n, rest, ok := strings.Cut(after, ": "); ok {
			if line, err := strconv.Atoi(n); err == nil {
				return line, rest
			}
		}
	}
	return 0, msg
}

// sortByLine orders problems top to bottom, keeping the walk's order on a
// line, and puts problems with no line last.
func sortByLine(problems []Problem) {
	slices.SortStableFunc(problems, func(a, b Problem) int {
		return cmp.Compare(lineKey(a.Line), lineKey(b.Line))
	})
}
