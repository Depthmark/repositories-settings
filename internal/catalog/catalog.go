// Package catalog holds every sentence repo-settings shows a person, in
// English and French, and picks the language each reader gets (ADR 0003).
// A value the reader typed or GitHub returned, such as a key, a path, a login
// or a command, is an argument to an entry and never part of its text, so a
// translation cannot change it.
package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Language is a language repo-settings writes in, named by its primary
// language subtag.
type Language string

// The languages the catalog carries.
const (
	English Language = "en"
	French  Language = "fr"
)

// supported lists every language the catalog carries, in the order a
// response that holds several of them uses.
var supported = []Language{English, French}

// maxLanguageRanges bounds how many Accept-Language entries Negotiate reads,
// so a long header costs a fixed amount of work. Clients send a handful.
const maxLanguageRanges = 32

// ErrUnsupportedLanguage reports a language the catalog does not carry.
var ErrUnsupportedLanguage = errors.New("unsupported language")

// ParseLanguage reads a language an operator configured, such as
// DEFAULT_LANGUAGE. Only an exact supported subtag is accepted, so a typo
// refuses to start rather than silently writing English.
func ParseLanguage(s string) (Language, error) {
	lang := Language(s)
	if !slices.Contains(supported, lang) {
		return "", fmt.Errorf("%w: must be %q or %q (got %q)", ErrUnsupportedLanguage, English, French, s)
	}
	return lang, nil
}

// orEnglish returns lang when the catalog carries it, and English otherwise,
// so the zero Language reads English.
func orEnglish(lang Language) Language {
	if slices.Contains(supported, lang) {
		return lang
	}
	return English
}

// Text returns the entry for key in lang, formatted with args as
// fmt.Sprintf does. A language the catalog does not carry, including the
// zero Language, reads English.
func (lang Language) Text(key Key, args ...any) string {
	entry := entries[key]
	format, ok := entry[orEnglish(lang)]
	if !ok {
		format = entry[English]
	}
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

// Texts returns the entry for key in each of langs, formatted with args.
// It encodes as the JSON object an /api error carries in its help field,
// such as {"en": "...", "fr": "..."}.
func Texts(key Key, langs []Language, args ...any) map[Language]string {
	out := make(map[Language]string, len(langs))
	for _, lang := range langs {
		out[lang] = lang.Text(key, args...)
	}
	return out
}

// Negotiate returns the languages an Accept-Language header value picks: the
// supported language with the highest weight, or every supported language
// that shares that weight, so "en, fr" asks for both. A region does not
// matter ("fr-CA" is French), "*" names no language, and an entry with a
// malformed weight is skipped. When no supported language is acceptable the
// answer is fallback, the operator's default, or English when fallback is
// not a supported language.
func Negotiate(header string, fallback Language) []Language {
	weights := make(map[Language]float64, len(supported))
	read := 0
	for part := range strings.SplitSeq(header, ",") {
		if read == maxLanguageRanges {
			break
		}
		read++
		lang, weight, ok := parseRange(part)
		if ok && weight > weights[lang] {
			weights[lang] = weight
		}
	}

	var best float64
	for _, weight := range weights {
		best = max(best, weight)
	}
	if best == 0 {
		return []Language{orEnglish(fallback)}
	}
	langs := make([]Language, 0, len(supported))
	for _, lang := range supported {
		if weights[lang] == best {
			langs = append(langs, lang)
		}
	}
	return langs
}

// parseRange reads one Accept-Language entry, such as "fr-CA;q=0.8". It
// reports false for "*", for a language the catalog does not carry and for
// a weight outside 0 to 1, which RFC 9110 does not allow.
func parseRange(part string) (Language, float64, bool) {
	tag, params, _ := strings.Cut(part, ";")
	primary, _, _ := strings.Cut(strings.TrimSpace(tag), "-")
	lang := Language(strings.ToLower(primary))
	if !slices.Contains(supported, lang) {
		return "", 0, false
	}

	weight := 1.0
	for param := range strings.SplitSeq(params, ";") {
		name, value, found := strings.Cut(param, "=")
		if !found || !strings.EqualFold(strings.TrimSpace(name), "q") {
			continue
		}
		q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		// Written as a range check so NaN fails it too.
		if err != nil || !(q >= 0 && q <= 1) {
			return "", 0, false
		}
		weight = q
	}
	return lang, weight, true
}

// ContentLanguage formats langs as a Content-Language header value, such as
// "en, fr".
func ContentLanguage(langs []Language) string {
	names := make([]string, len(langs))
	for i, lang := range langs {
		names[i] = string(lang)
	}
	return strings.Join(names, ", ")
}

// TableHeader renders the two Markdown lines that open a table whose
// columns are named by keys, each line prefixed by indent. The separator
// matches each name's width, as the hand-written tables did.
func (lang Language) TableHeader(indent string, columns ...Key) string {
	var names, rules strings.Builder
	names.WriteString(indent + "|")
	rules.WriteString(indent + "|")
	for _, column := range columns {
		name := lang.Text(column)
		names.WriteString(" " + name + " |")
		rules.WriteString(strings.Repeat("-", utf8.RuneCountInString(name)+2) + "|")
	}
	return names.String() + "\n" + rules.String() + "\n"
}
