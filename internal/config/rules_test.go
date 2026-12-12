package config

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
)

// adminEnvelopes are what the admin repository's own files decode into.
var adminEnvelopes = map[string]reflect.Type{
	"policy.yml":  reflect.TypeFor[PolicyFile](),
	"suborgs.yml": reflect.TypeFor[SuborgIndexFile](),
}

// Every check tag of every envelope is one the walk can read, and every
// list of structs says whether its entries share a key (ADR 0006). The
// probes in yamlstrict's TestLint_RefusesMalformedTags show this test
// fails on an unknown keyword, a malformed value and an undeclared list.
func TestEnvelopes_CheckTagsAreSound(t *testing.T) {
	all := map[string]reflect.Type{}
	for name, typ := range envelopes {
		all[name] = typ
	}
	for name, typ := range adminEnvelopes {
		all[name] = typ
	}
	for name, typ := range all {
		for _, err := range yamlstrict.Lint(typ) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// unsupportedHint reads the hint of an unsupported= rule from a tag.
var unsupportedHint = regexp.MustCompile(`unsupported=([^,]+)`)

// Each field the service does not apply yet has its own advice, not the
// generic one.
func TestEnvelopes_EveryUnsupportedHintHasAdvice(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(typ reflect.Type) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Map {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		for i := range typ.NumField() {
			f := typ.Field(i)
			if m := unsupportedHint.FindStringSubmatch(f.Tag.Get("check")); m != nil {
				if _, ok := unsupportedAdvice[m[1]]; !ok {
					t.Errorf("%s.%s: unsupported=%s has no entry in unsupportedAdvice", typ, f.Name, m[1])
				}
			}
			walk(f.Type)
		}
	}
	for _, typ := range envelopes {
		walk(typ)
	}
}

// One invalid file per rule kind gives exactly one issue, with its code,
// file, line and field path.
func TestLoadFromMap_EachRuleKindGivesOneIssue(t *testing.T) {
	tests := []struct {
		name, file, yaml string
		want             yamlstrict.Problem
	}{
		{"required", "teams.yml", "_version: 1\nteams:\n  - slug: a\n",
			yamlstrict.Problem{Code: yamlstrict.CodeRequired, Line: 3, Path: "teams[0].permission"}},
		{"enum", "teams.yml", "_version: 1\nteams:\n  - slug: a\n    permission: owner\n",
			yamlstrict.Problem{Code: yamlstrict.CodeEnum, Line: 4, Path: "teams[0].permission"}},
		{"range", "environments.yml", "_version: 1\nenvironments:\n  - name: prod\n    wait_timer: 50000\n",
			yamlstrict.Problem{Code: yamlstrict.CodeRange, Line: 4, Path: "environments[0].wait_timer"}},
		{"pattern", "variables.yml", "_version: 1\nvariables:\n  - name: lower\n    value: x\n",
			yamlstrict.Problem{Code: yamlstrict.CodePattern, Line: 3, Path: "variables[0].name"}},
		{"minimum items", "teams.yml", "_version: 1\nteams: []\n",
			yamlstrict.Problem{Code: yamlstrict.CodeMinItems, Line: 2, Path: "teams"}},
		{"maximum items", "environments.yml", "_version: 1\nenvironments:\n  - name: prod\n    reviewers: [{type: User, id: '1'}, {type: User, id: '2'}, {type: User, id: '3'}, {type: User, id: '4'}, {type: User, id: '5'}, {type: User, id: '6'}, {type: User, id: '7'}]\n",
			yamlstrict.Problem{Code: yamlstrict.CodeMaxItems, Line: 4, Path: "environments[0].reviewers"}},
		{"unique", "collaborators.yml", "_version: 1\ncollaborators:\n  - username: octo\n    permission: push\n  - username: octo\n    permission: pull\n",
			yamlstrict.Problem{Code: yamlstrict.CodeUnique, Line: 5, Path: "collaborators[1].username"}},
		{"wrong type", "environments.yml", "_version: 1\nenvironments:\n  - name: prod\n    wait_timer: \"5\"\n",
			yamlstrict.Problem{Code: yamlstrict.CodeType, Line: 4, Path: "environments[0].wait_timer"}},
		{"unknown field", "teams.yml", "_version: 1\nteams:\n  - slug: a\n    permission: push\n    permision: pull\n",
			yamlstrict.Problem{Code: yamlstrict.CodeUnknownField, Line: 5, Path: "teams[0].permision"}},
		{"not a boolean", "repo.yml", "_version: 1\nrepository:\n  has_wiki: yes\n",
			yamlstrict.Problem{Code: yamlstrict.CodeBoolean, Line: 3, Path: "repository.has_wiki"}},
		{"not supported yet", "webhooks.yml", "_version: 1\nwebhooks:\n  - url: https://h/x\n    secret_ref: s\n",
			yamlstrict.Problem{Code: yamlstrict.CodeUnsupported, Line: 4, Path: "webhooks[0].secret_ref"}},
		{"length", "rulesets.yml", "_version: 1\nrulesets:\n  - name: " + strings.Repeat("r", 101) + "\n    target: branch\n    enforcement: active\n    rules: [{type: deletion}]\n",
			yamlstrict.Problem{Code: yamlstrict.CodeLength, Line: 3, Path: "rulesets[0].name"}},
		{"url", "webhooks.yml", "_version: 1\nwebhooks:\n  - url: example.com/hook\n",
			yamlstrict.Problem{Code: yamlstrict.CodeURL, Line: 3, Path: "webhooks[0].url"}},
		{"duplicate key", "repo.yml", "_version: 1\nrepository:\n  has_wiki: true\n  has_wiki: false\n",
			yamlstrict.Problem{Code: yamlstrict.CodeDuplicateKey, Line: 4, Path: "repository.has_wiki"}},
		{"version", "security.yml", "_version: 2\n",
			yamlstrict.Problem{Code: yamlstrict.CodeEnum, Line: 1, Path: "_version"}},
		// The line is yaml.v3's own; a tab is one it places exactly.
		{"syntax", "teams.yml", "_version: 1\nteams:\n\t- slug: a\n",
			yamlstrict.Problem{Code: yamlstrict.CodeSyntax, Line: 3}},
		{"documents", "security.yml", "_version: 1\n---\n_version: 1\n",
			yamlstrict.Problem{Code: yamlstrict.CodeDocuments, Line: 2}},
		{"unknown file", "team.yml", "_version: 1\n",
			yamlstrict.Problem{Code: CodeUnknownFile}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadFromMap(map[string][]byte{tt.file: []byte(tt.yaml)})
			got := problemsIn(t, err, tt.file)
			if len(got) != 1 || got[0].Code != tt.want.Code || got[0].Line != tt.want.Line || got[0].Path != tt.want.Path {
				t.Fatalf("problems = %v, want one %s at line %d, %q", got, tt.want.Code, tt.want.Line, tt.want.Path)
			}
		})
	}
}

// What GitHub would refuse at apply is refused at load, with its code
// (task 0046, answered 2026-12-11).
func TestLoadFromMap_RefusesWhatGitHubRefuses(t *testing.T) {
	ruleset := "_version: 1\nrulesets:\n  - name: r\n    target: branch\n    enforcement: active\n    rules: [{type: deletion}]\n    bypass_actors:\n"
	tests := []struct {
		name, file, yaml string
		want             []string
	}{
		{"a duplicate key in a list", "teams.yml",
			"_version: 1\nteams:\n  - slug: a\n    permission: push\n  - slug: a\n    permission: pull\n",
			[]string{"5 teams[1].slug unique"}},
		{"a bypass actor without actor_type", "rulesets.yml",
			ruleset + "      - actor_id: 1\n        bypass_mode: always\n",
			[]string{"8 rulesets[0].bypass_actors[0].actor_type required"}},
		{"a bypass actor without bypass_mode", "rulesets.yml",
			ruleset + "      - actor_type: Team\n        actor_id: 1\n",
			[]string{"8 rulesets[0].bypass_actors[0].bypass_mode required"}},
		{"a reviewer that is neither User nor Team", "environments.yml",
			"_version: 1\nenvironments:\n  - name: prod\n    reviewers:\n      - type: Group\n        id: '1'\n",
			[]string{"5 environments[0].reviewers[0].type enum"}},
		{"an autolink template without <num>", "autolinks.yml",
			"_version: 1\nautolinks:\n  - key_prefix: JIRA-\n    url_template: https://jira/browse/\n",
			[]string{"4 autolinks[0].url_template contains"}},
		{"an empty repository_secrets", "secrets.yml",
			"_version: 1\nrepository_secrets: []\n",
			[]string{"2 repository_secrets min_items"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadFromMap(map[string][]byte{tt.file: []byte(tt.yaml)})
			if got := short(problemsIn(t, err, tt.file)); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

// allCodes is every code an issue can carry.
func allCodes() []yamlstrict.Code {
	return append(yamlstrict.Codes(), CodeUnknownFile, CodePathSegment)
}

// Every code has its own help in English and in French: none falls back
// to the bare code, and the French text is not the English one.
func TestMessage_EveryCodeHasHelp(t *testing.T) {
	sample := map[yamlstrict.Code][]string{
		yamlstrict.CodeRange:  {"9", "0", "6"},
		yamlstrict.CodeURL:    {"x"},
		yamlstrict.CodeType:   {"list", "string"},
		yamlstrict.CodeUnique: {"a", "3", "teams", "slug"},
	}
	for _, code := range allCodes() {
		p := yamlstrict.Problem{Code: code, Args: sample[code]}
		en, fr := Message(p, catalog.English), Message(p, catalog.French)
		if en == quote(string(code)) || fr == quote(string(code)) {
			t.Errorf("%s: Message falls back to the bare code: add its catalog entry", code)
		}
		if en == fr {
			t.Errorf("%s: French help is the English one: %q", code, en)
		}
	}
	for hint := range unsupportedAdvice {
		p := yamlstrict.Problem{Code: yamlstrict.CodeUnsupported, Args: []string{hint}}
		if Message(p, catalog.English) == catalog.English.Text(catalog.IssueUnsupported) {
			t.Errorf("unsupported=%s reads the generic advice", hint)
		}
	}
}

// The issue says where, in the reader's language, and quotes what the
// reader wrote as code, whatever it holds.
func TestIssue_SaysWhereAndQuotesTheValue(t *testing.T) {
	p := yamlstrict.Problem{Code: yamlstrict.CodeEnum, Line: 4, Path: "teams[0].permission", Args: []string{"owner", "pull", "push"}}
	if got, want := Issue(p, catalog.English), "line 4: `teams[0].permission`: must be one of `pull`, `push`, not `owner`."; got != want {
		t.Errorf("English = %q, want %q", got, want)
	}
	if got, want := Issue(p, catalog.French), "ligne 4 : `teams[0].permission` : doit valoir l'une de ces valeurs : `pull`, `push`, pas `owner`."; got != want {
		t.Errorf("French = %q, want %q", got, want)
	}

	tests := map[string]string{
		"":                       "`\"\"`",
		"@octocat":               "`@octocat`",
		"a`b":                    "``a`b``",
		"`edge`":                 "`` `edge` ``",
		"two\nlines":             "`two lines`",
		strings.Repeat("x", 100): "`" + strings.Repeat("x", maxQuotedRunes) + "…`",
	}
	for in, want := range tests {
		if got := quote(in); got != want {
			t.Errorf("quote(%q) = %q, want %q", in, got, want)
		}
	}
}

// yamlBlock is the first YAML example of a reference page.
var yamlBlock = regexp.MustCompile("(?s)```yaml\n(.*?)```")

// Every example on the settings reference pages, in English and in
// French, is a file the engine loads.
func TestReferenceExamples_Load(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		pages, err := filepath.Glob(filepath.Join("..", "..", "docs", "content", lang, "reference", "settings", "*.md"))
		if err != nil || len(pages) == 0 {
			t.Fatalf("%s: no reference pages found: %v", lang, err)
		}
		for _, page := range pages {
			if filepath.Base(page) == "_index.md" {
				continue
			}
			raw, err := os.ReadFile(page)
			if err != nil {
				t.Fatal(err)
			}
			m := yamlBlock.FindSubmatch(raw)
			if m == nil {
				t.Errorf("%s: no YAML example", page)
				continue
			}
			file := strings.TrimSuffix(filepath.Base(page), ".md") + ".yml"
			if err := loadExample(file, m[1]); err != nil {
				t.Errorf("%s: the example does not load: %v", page, err)
			}
		}
	}
}

func loadExample(file string, data []byte) error {
	if typ, ok := adminEnvelopes[file]; ok {
		err := yamlstrict.Decode(data, reflect.New(typ).Interface())
		if err != nil {
			return fileError(file, err)
		}
		return nil
	}
	if _, err := LoadFromMap(map[string][]byte{file: data}); err != nil {
		return err
	}
	return nil
}
