package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestNegotiate(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		fallback Language
		want     []Language
	}{
		{name: "no header gives the fallback", header: "", fallback: French, want: []Language{French}},
		{name: "no header and no fallback give English", header: "", want: []Language{English}},
		{name: "unsupported fallback gives English", header: "", fallback: "de", want: []Language{English}},
		{name: "wildcard names no language", header: "*", fallback: French, want: []Language{French}},
		{name: "unsupported language gives the fallback", header: "de", fallback: French, want: []Language{French}},
		{name: "English over a French fallback", header: "en", fallback: French, want: []Language{English}},
		{name: "French", header: "fr", fallback: English, want: []Language{French}},
		{name: "region is ignored", header: "fr-CA", fallback: English, want: []Language{French}},
		{name: "case is ignored", header: "FR-ca", fallback: English, want: []Language{French}},
		{name: "equal weights ask for both", header: "en, fr", fallback: English, want: []Language{English, French}},
		{name: "order of a tie does not matter", header: "fr, en", fallback: English, want: []Language{English, French}},
		{name: "higher weight wins", header: "fr, en;q=0.9", fallback: English, want: []Language{French}},
		{name: "browser style header", header: "fr-CA,fr;q=0.9,en-US;q=0.8,en;q=0.7", fallback: English, want: []Language{French}},
		{name: "wildcard does not join a tie", header: "fr, *", fallback: English, want: []Language{French}},
		{name: "zero weight refuses a language", header: "en;q=0, fr;q=0.1", fallback: English, want: []Language{French}},
		{name: "only refused languages give the fallback", header: "fr;q=0", fallback: English, want: []Language{English}},
		{name: "malformed weight skips the entry", header: "fr;q=high, en;q=0.2", fallback: French, want: []Language{English}},
		{name: "weight above 1 skips the entry", header: "fr;q=2, en;q=0.2", fallback: French, want: []Language{English}},
		{name: "NaN weight skips the entry", header: "fr;q=NaN, en;q=0.2", fallback: French, want: []Language{English}},
		{name: "spaces around parts", header: "  fr ; q = 0.4 ,  en ; q = 0.3 ", fallback: English, want: []Language{French}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Negotiate(tt.header, tt.fallback); !slices.Equal(got, tt.want) {
				t.Fatalf("Negotiate(%q, %q) = %v, want %v", tt.header, tt.fallback, got, tt.want)
			}
		})
	}
}

func TestNegotiate_ReadsABoundedNumberOfEntries(t *testing.T) {
	// French past the bound must not count, even with the highest weight.
	header := strings.Repeat("de, ", maxLanguageRanges-1) + "en;q=0.5, fr"
	if got := Negotiate(header, French); !slices.Equal(got, []Language{English}) {
		t.Fatalf("Negotiate = %v, want [en]", got)
	}
}

func TestParseLanguage(t *testing.T) {
	tests := []struct {
		in      string
		want    Language
		wantErr bool
	}{
		{in: "en", want: English},
		{in: "fr", want: French},
		{in: "de", wantErr: true},
		{in: "fr-CA", wantErr: true},
		{in: "FR", wantErr: true},
		{in: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseLanguage(tt.in)
			if tt.wantErr {
				if !errors.Is(err, ErrUnsupportedLanguage) {
					t.Fatalf("ParseLanguage(%q) error = %v, want ErrUnsupportedLanguage", tt.in, err)
				}
				// configuration/4: the allowed values and the value received.
				for _, part := range []string{`"en"`, `"fr"`, `(got "` + tt.in + `")`} {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("error %q does not contain %s", err, part)
					}
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("ParseLanguage(%q) = %q, %v, want %q", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestText(t *testing.T) {
	tests := []struct {
		name string
		lang Language
		want string
	}{
		{name: "English", lang: English, want: "**repo-settings** commands:"},
		{name: "French", lang: French, want: "Commandes de **repo-settings** :"},
		{name: "zero language reads English", lang: "", want: "**repo-settings** commands:"},
		{name: "unsupported language reads English", lang: "de", want: "**repo-settings** commands:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.lang.Text(HelpTitle, "repo-settings"); got != tt.want {
				t.Fatalf("Text = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestText_KeepsAPercentInAnArgument(t *testing.T) {
	got := English.Text(LoadingPullRequestFailed, "100% of quota used")
	if want := "loading the pull request failed: `100% of quota used`"; got != want {
		t.Fatalf("Text = %q, want %q", got, want)
	}
}

// placeholder matches a fmt verb, with its flags, width, precision and
// explicit argument index.
var placeholder = regexp.MustCompile(`%(\[\d+\])?[-+# 0]*\d*(\.\d+)?[a-zA-Z%]`)

// codeSpan matches inline Markdown code, where keys, values and commands
// live.
var codeSpan = regexp.MustCompile("`[^`]*`")

// TestEntries_EveryKeyHasEveryLanguage fails when a key has no text in a
// language the catalog carries, or when a translation would drop, reorder or
// alter an argument or a code span: both carry values the reader typed.
func TestEntries_EveryKeyHasEveryLanguage(t *testing.T) {
	for _, problem := range entryProblems(entries) {
		t.Error(problem)
	}
}

// entryProblems lists every way es breaks the rules above.
func entryProblems(es map[Key]map[Language]string) []string {
	var problems []string
	for key := Key(0); key < keyCount; key++ {
		english := es[key][English]
		if english == "" {
			problems = append(problems, fmt.Sprintf("key %d has no en text", key))
			continue
		}
		for _, lang := range supported {
			text := es[key][lang]
			if text == "" {
				problems = append(problems, fmt.Sprintf("key %d (%q) has no %s text", key, english, lang))
				continue
			}
			if got, want := placeholder.FindAllString(text, -1), placeholder.FindAllString(english, -1); !slices.Equal(got, want) {
				problems = append(problems, fmt.Sprintf("key %d %s placeholders = %q, want %q as in en", key, lang, got, want))
			}
			if got, want := codeSpan.FindAllString(text, -1), codeSpan.FindAllString(english, -1); !slices.Equal(got, want) {
				problems = append(problems, fmt.Sprintf("key %d %s code spans = %q, want %q as in en", key, lang, got, want))
			}
		}
	}
	if len(es) != int(keyCount) {
		problems = append(problems, fmt.Sprintf("entries holds %d keys, want %d: an entry has no Key constant", len(es), keyCount))
	}
	return problems
}

type glossary struct {
	NeverTranslate []string          `json:"never_translate"`
	Terms          map[string]string `json:"terms"`
}

// TestEntries_FollowTheGlossary keeps names out of translation and gives
// each concept one French rendering, so two messages never call the same
// thing by different names.
func TestEntries_FollowTheGlossary(t *testing.T) {
	g := readGlossary(t)
	for _, problem := range glossaryProblems(entries, g) {
		t.Error(problem)
	}
}

func readGlossary(t *testing.T) glossary {
	t.Helper()
	raw, err := os.ReadFile("glossary.json")
	if err != nil {
		t.Fatal(err)
	}
	var g glossary
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatalf("decoding glossary.json: %v", err)
	}
	if len(g.NeverTranslate) == 0 || len(g.Terms) == 0 {
		t.Fatal("glossary.json has no never_translate names or no terms")
	}
	return g
}

// glossaryProblems lists every French entry in es that renames a
// never_translate name or misses a term's agreed rendering.
func glossaryProblems(es map[Key]map[Language]string, g glossary) []string {
	var problems []string
	for key := Key(0); key < keyCount; key++ {
		english, french := es[key][English], es[key][French]
		for _, name := range g.NeverTranslate {
			if got, want := strings.Count(french, name), strings.Count(english, name); got != want {
				problems = append(problems, fmt.Sprintf("key %d: fr names %q %d time(s), en %d: %q", key, name, got, want, french))
			}
		}
		for term, rendering := range g.Terms {
			if strings.Contains(strings.ToLower(english), term) && !strings.Contains(strings.ToLower(french), rendering) {
				problems = append(problems, fmt.Sprintf("key %d: en says %q, so fr must say %q: %q", key, term, rendering, french))
			}
		}
	}
	return problems
}

// TestEntries_FailOnAGlossaryBreach proves the glossary check catches a
// renamed name and a second rendering of a term, on a copy of the catalog.
func TestEntries_FailOnAGlossaryBreach(t *testing.T) {
	g := readGlossary(t)
	tests := []struct {
		name   string
		key    Key
		french string
	}{
		{name: "renamed name", key: SkippedDetail, french: "Le fichier YML reste en place ; l'opérateur et le dépôt aussi."},
		{name: "other rendering of a term", key: LoadingPullRequestFailed, french: "le chargement de la pull request a échoué : `%s`"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe := maps.Clone(entries)
			probe[tt.key] = map[Language]string{English: entries[tt.key][English], French: tt.french}
			if problems := glossaryProblems(probe, g); len(problems) == 0 {
				t.Fatalf("a French entry %q passed the glossary check", tt.french)
			}
		})
	}
}

// TestEntries_FailOnAMissingTranslation proves the check above catches the
// mistakes it exists for, on a copy of the catalog.
func TestEntries_FailOnAMissingTranslation(t *testing.T) {
	tests := []struct {
		name   string
		french string
	}{
		{name: "missing", french: ""},
		{name: "dropped argument", french: "le chargement de la demande de tirage a échoué"},
		{name: "translated code span", french: "le chargement de la demande de tirage a échoué : `%s` `appliquer`"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe := maps.Clone(entries)
			probe[LoadingPullRequestFailed] = map[Language]string{English: entries[LoadingPullRequestFailed][English], French: tt.french}
			if problems := entryProblems(probe); len(problems) == 0 {
				t.Fatalf("a French entry %q passed the check", tt.french)
			}
		})
	}
}
