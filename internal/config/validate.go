package config

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
)

// The rules a settings file must meet are `check` tags on its envelope
// and the types under it (ADR 0006), read by yamlstrict.Decode. This
// file turns what Decode refuses into issues people read, in English or
// French.

// Codes this package reports beyond yamlstrict's, documented as
// yamlstrict documents its own.
const (
	// CodeUnknownFile: a file the loader does not read. No Args.
	CodeUnknownFile yamlstrict.Code = "unknown_file"
	// CodePathSegment: a suborg name that is not one folder name. Args:
	// the name as written.
	CodePathSegment yamlstrict.Code = "path_segment"
)

// maxQuotedRunes bounds a value quoted back to the reader, so a 10 KB
// string in a settings file cannot fill the PR comment.
const maxQuotedRunes = 80

// unsupportedAdvice gives each unsupported= hint its own advice; a hint
// missing here reads the generic IssueUnsupported.
var unsupportedAdvice = map[string]catalog.Key{
	"environment_variables": catalog.IssueUnsupportedEnvironmentVariables,
	"environment_secrets":   catalog.IssueUnsupportedEnvironmentSecrets,
	"branch_policies":       catalog.IssueUnsupportedBranchPolicies,
	"webhook_secret_ref":    catalog.IssueUnsupportedWebhookSecretRef,
	"deploy_key_ref":        catalog.IssueUnsupportedDeployKeyRef,
}

// ValidationError lists every problem in one settings file. The PR
// comment, /api/validate and the logs all report it.
type ValidationError struct {
	File     string
	Problems []yamlstrict.Problem
}

// Error renders the issues in English, for logs.
func (e *ValidationError) Error() string {
	issues := strings.Join(e.Issues(catalog.English), "; ")
	if e.File != "" {
		return e.File + ": " + issues
	}
	return issues
}

// Issues renders each problem as one line in lang: where it is, what
// is wrong, and what to do.
func (e *ValidationError) Issues(lang catalog.Language) []string {
	out := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		out[i] = Issue(p, lang)
	}
	return out
}

// Issue renders p in lang with its line and field path, such as
// "line 4: `teams[0].permission`: must be one of ...".
func Issue(p yamlstrict.Problem, lang catalog.Language) string {
	msg := Message(p, lang)
	switch {
	case p.Line > 0 && p.Path != "":
		return lang.Text(catalog.IssueAtLineAndPath, p.Line, Quote(p.Path), msg)
	case p.Line > 0:
		return lang.Text(catalog.IssueAtLine, p.Line, msg)
	case p.Path != "":
		return lang.Text(catalog.IssueAtPath, Quote(p.Path), msg)
	}
	return msg
}

// Message renders what p means and what to do, in lang, without where
// it is: /api/validate returns the line and path beside it.
func Message(p yamlstrict.Problem, lang catalog.Language) string {
	a := func(i int) string {
		if i < len(p.Args) {
			return p.Args[i]
		}
		return ""
	}
	switch p.Code {
	case yamlstrict.CodeSyntax:
		return lang.Text(catalog.IssueSyntax, Quote(a(0)))
	case yamlstrict.CodeDocuments:
		return lang.Text(catalog.IssueDocuments)
	case yamlstrict.CodeUnknownField:
		return lang.Text(catalog.IssueUnknownField)
	case yamlstrict.CodeDuplicateKey:
		return lang.Text(catalog.IssueDuplicateKey, a(0))
	case yamlstrict.CodeType:
		if len(p.Args) > 2 {
			return lang.Text(catalog.IssueTypeOneOf, Quote(a(0)), quoteAll(p.Args[1:]))
		}
		return lang.Text(catalog.IssueType, Quote(a(0)), Quote(a(1)))
	case yamlstrict.CodeBoolean:
		return lang.Text(catalog.IssueBoolean, Quote(a(0)))
	case yamlstrict.CodeRequired:
		return lang.Text(catalog.IssueRequired)
	case yamlstrict.CodeEnum:
		var allowed []string
		if len(p.Args) > 1 {
			allowed = p.Args[1:]
		}
		return lang.Text(catalog.IssueEnum, quoteAll(allowed), Quote(a(0)))
	case yamlstrict.CodeRange:
		switch value, lo, hi := Quote(a(0)), a(1), a(2); {
		case lo != "" && hi != "":
			return lang.Text(catalog.IssueRangeBetween, lo, hi, value)
		case lo != "":
			return lang.Text(catalog.IssueRangeMin, lo, value)
		default:
			return lang.Text(catalog.IssueRangeMax, hi, value)
		}
	case yamlstrict.CodeLength:
		return lang.Text(catalog.IssueLength, a(1), a(0))
	case yamlstrict.CodePattern:
		return lang.Text(catalog.IssuePattern, Quote(a(1)), Quote(a(0)))
	case yamlstrict.CodeMinItems:
		return lang.Text(catalog.IssueMinItems, a(1), a(0))
	case yamlstrict.CodeMaxItems:
		return lang.Text(catalog.IssueMaxItems, a(1), a(0))
	case yamlstrict.CodeUnique:
		return lang.Text(catalog.IssueUnique, Quote(a(0)), a(1), Quote(a(2)), Quote(a(3)))
	case yamlstrict.CodeURL:
		if a(1) == "http" {
			return lang.Text(catalog.IssueURLHTTP, Quote(a(0)))
		}
		return lang.Text(catalog.IssueURL, Quote(a(0)))
	case yamlstrict.CodeContains:
		return lang.Text(catalog.IssueContains, Quote(a(1)), Quote(a(0)))
	case yamlstrict.CodeUnsupported:
		if key, ok := unsupportedAdvice[a(0)]; ok {
			return lang.Text(key)
		}
		return lang.Text(catalog.IssueUnsupported)
	case CodeUnknownFile:
		return lang.Text(catalog.IssueUnknownFile)
	case CodePathSegment:
		return lang.Text(catalog.IssuePathSegment, Quote(a(0)))
	}
	// A code without help is a bug TestMessage_EveryCodeHasHelp catches;
	// the code itself still tells the reader which rule broke.
	return Quote(string(p.Code))
}

// Quote renders a value the reader wrote as a Markdown code span, so the
// PR comment shows it as written: no mention, link or emphasis reaches
// GitHub. A line break reads as a space, and a long value is cut.
func Quote(s string) string {
	return Fence(truncateRunes(flattenSpace(s)))
}

// Fence renders a value as a Markdown code span that the value cannot
// break out of, without cutting it: render sites that must show a value
// whole (a diff's before and after, a resource name) use Fence, and the
// validation messages that Quote shortens keep their own length cap.
func Fence(s string) string {
	return fence(flattenSpace(s))
}

func flattenSpace(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		return r
	}, s)
}

func truncateRunes(s string) string {
	if utf8.RuneCountInString(s) > maxQuotedRunes {
		return string([]rune(s)[:maxQuotedRunes]) + "…"
	}
	return s
}

func fence(s string) string {
	if s == "" {
		return "`\"\"`"
	}
	// A fence one backtick longer than any run inside the value keeps the
	// value whole; a space pads a value that starts or ends with one.
	fence := strings.Repeat("`", longestRun(s, '`')+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		return fence + " " + s + " " + fence
	}
	return fence + s + fence
}

func quoteAll(values []string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = Quote(v)
	}
	return strings.Join(out, ", ")
}

func longestRun(s string, r rune) int {
	longest, run := 0, 0
	for _, c := range s {
		if c == r {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

// fileError turns what yamlstrict.Decode returned for file into the
// ValidationError people read. Only a `check` tag the walk could not
// read, a bug, comes back as a plain error.
func fileError(file string, err error) error {
	if problems := yamlstrict.Problems(err); problems != nil {
		return &ValidationError{File: file, Problems: problems}
	}
	return fmt.Errorf("%s: %w", file, err)
}

// problemAt is a Problem found after decoding, where the walk's line is
// gone: line is looked up by path, or 0.
func problemAt(code yamlstrict.Code, line int, path string, args ...string) yamlstrict.Problem {
	return yamlstrict.Problem{Code: code, Line: line, Path: path, Args: args}
}

// itoa keeps call sites that build Args short.
func itoa(n int) string { return strconv.Itoa(n) }
