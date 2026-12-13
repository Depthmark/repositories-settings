package yamlstrict

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type doc struct {
	Version int    `yaml:"_version"`
	Name    string `yaml:"name"`
	Nested  struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"nested"`
}

// problemsOf decodes in into a fresh T and returns what Decode refused.
func problemsOf[T any](t *testing.T, in string) []Problem {
	t.Helper()
	var v T
	err := Decode([]byte(in), &v)
	if err != nil && Problems(err) == nil {
		t.Fatalf("Decode returned %v, want problems or nil", err)
	}
	return Problems(err)
}

// short renders problems as "line:path:code" for compact comparison.
func short(problems []Problem) []string {
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i] = strings.Join([]string{strconv.Itoa(p.Line), p.Path, string(p.Code)}, ":")
	}
	return out
}

func TestDecode_AcceptsKnownFields(t *testing.T) {
	var d doc
	if err := Decode([]byte("_version: 1\nname: x\nnested:\n  enabled: true\n"), &d); err != nil {
		t.Fatal(err)
	}
	if d.Version != 1 || d.Name != "x" || !d.Nested.Enabled {
		t.Fatalf("decoded wrong: %+v", d)
	}
}

// The whole reason this package exists: a typo must not parse into
// silence. One problem per typo, each with its line.
func TestDecode_RefusesEachUnknownField(t *testing.T) {
	got := short(problemsOf[doc](t, "_version: 1\nnam: x\nnested:\n  enabld: true\nc: 3\n"))
	want := []string{"2:nam:unknown_field", "4:nested.enabld:unknown_field", "5:c:unknown_field"}
	if !slices.Equal(got, want) {
		t.Fatalf("problems = %v, want %v", got, want)
	}
}

func TestDecode_RefusesMultipleDocuments(t *testing.T) {
	// A null first document does not make the file empty: the second
	// one is still refused.
	for _, in := range []string{"_version: 1\n---\n_version: 1\n", "~\n---\n_version: 1\n"} {
		got := short(problemsOf[doc](t, in))
		if !slices.Equal(got, []string{"2::documents"}) { // the --- line
			t.Errorf("Decode(%q): problems = %v", in, got)
		}
	}
}

// Emptiness is a distinct outcome, not an error: callers decide what it
// means, and for settings files it means "unmanaged". A document that
// holds only a null says no more than an empty one.
func TestDecode_EmptyDocumentIsItsOwnSignal(t *testing.T) {
	tests := []struct{ name, in string }{
		{"no input", ""},
		{"blank", "   \n"},
		{"a comment", "# just a comment\n"},
		{"a lone document start", "---\n"},
		{"a tilde", "~\n"},
		{"null", "null\n"},
		{"Null", "Null\n"},
		{"a document start and a tilde", "--- ~\n"},
		{"a document start and null", "--- null\n"},
		{"an anchored null", "&a ~\n"},
		{"a document end", "---\n...\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d doc
			if err := Decode([]byte(tt.in), &d); !errors.Is(err, ErrEmpty) {
				t.Errorf("Decode(%q) = %v, want ErrEmpty", tt.in, err)
			}
		})
	}
}

// An empty mapping, or a null quoted as a string, is a document: its
// rules still apply.
func TestDecode_EmptyMappingIsNotEmpty(t *testing.T) {
	type required struct {
		Version int `yaml:"_version" check:"required"`
	}
	tests := []struct{ name, in, want string }{
		{"an empty mapping", "{}\n", "1:_version:required"},
		{"a quoted tilde", "\"~\"\n", "1::type"},
		{"a tagged string", "!!str null\n", "1::type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := short(problemsOf[required](t, tt.in)); !slices.Equal(got, []string{tt.want}) {
				t.Errorf("problems = %v, want [%s]", got, tt.want)
			}
		})
	}
}

// yaml.v3 does not refuse a duplicate key in a parsed node, so the walk
// does, naming where the key was first set.
func TestDecode_RefusesDuplicateKeys(t *testing.T) {
	got := problemsOf[doc](t, "_version: 1\nname: a\nname: b\n")
	if len(got) != 1 || got[0].Code != CodeDuplicateKey || got[0].Line != 3 || got[0].Path != "name" || !slices.Equal(got[0].Args, []string{"2"}) {
		t.Fatalf("problems = %+v", got)
	}
}

// Syntax errors keep yaml.v3's message and line, when it gives one.
func TestDecode_ReportsSyntaxWithItsLine(t *testing.T) {
	got := problemsOf[doc](t, "_version: 1\nname: [a, b\n")
	if len(got) != 1 || got[0].Code != CodeSyntax || got[0].Line == 0 || !strings.Contains(got[0].Args[0], "did not find expected") {
		t.Fatalf("problems = %+v", got)
	}
}

type flags struct {
	Enabled *bool          `yaml:"enabled"`
	Plain   bool           `yaml:"plain"`
	List    []bool         `yaml:"list"`
	Free    any            `yaml:"free"`
	Params  map[string]any `yaml:"params"`
}

// yaml.v3 decodes yes, on and their opposites into a Go bool, quoted
// or not, and refuses "true" and 1 by line only. Each is refused here,
// with the field named and the value as written.
func TestDecode_RefusesNonBooleans(t *testing.T) {
	for _, value := range []string{"yes", "on", "Y", "off", `"yes"`, `"true"`, "1", "maybe", "[true]", "{a: 1}", "!!bool yes"} {
		for _, field := range []string{"enabled", "plain"} {
			t.Run(field+"="+value, func(t *testing.T) {
				got := problemsOf[flags](t, field+": "+value+"\n")
				if len(got) != 1 || got[0].Code != CodeBoolean || got[0].Line != 1 || got[0].Path != field {
					t.Fatalf("problems = %+v, want one boolean problem at line 1, %s", got, field)
				}
			})
		}
	}
}

// The YAML 1.2 core schema: what yaml.v3 tags !!bool loads. A null
// leaves the field unset, as for every other field.
func TestDecode_AcceptsYAMLBooleans(t *testing.T) {
	cases := map[string]*bool{
		"true": ptr(true), "True": ptr(true), "TRUE": ptr(true),
		"false": ptr(false), "False": ptr(false), "FALSE": ptr(false),
		"null": nil, "": nil,
	}
	for value, want := range cases {
		var f flags
		if err := Decode([]byte("enabled: "+value+"\n"), &f); err != nil {
			t.Fatalf("enabled: %s: %v", value, err)
		}
		if (f.Enabled == nil) != (want == nil) || (want != nil && *f.Enabled != *want) {
			t.Errorf("enabled: %s loaded as %v, want %v", value, f.Enabled, want)
		}
	}
}

// Free-form values have no Go bool to bend them: yes stays the string
// the operator wrote.
func TestDecode_FreeFormValuesKeepYes(t *testing.T) {
	var f flags
	if err := Decode([]byte("free: yes\nparams:\n  push: yes\n"), &f); err != nil {
		t.Fatal(err)
	}
	if f.Free != "yes" || f.Params["push"] != "yes" {
		t.Fatalf("free = %#v, params = %#v, want the string \"yes\"", f.Free, f.Params)
	}
}

// Every problem in the file at once, in line order: wrong booleans and
// unknown fields alike, one each.
func TestDecode_ReportsEveryProblemInLineOrder(t *testing.T) {
	got := short(problemsOf[doc](t, "_version: 1\nnested:\n  enabled: yes\nnam: x\n"))
	if !slices.Equal(got, []string{"3:nested.enabled:boolean", "4:nam:unknown_field"}) {
		t.Fatalf("problems = %v", got)
	}
	got = short(problemsOf[flags](t, "enabled: yes\nplain: maybe\nlist: [true, on, 1]\n"))
	want := []string{"1:enabled:boolean", "2:plain:boolean", "3:list[1]:boolean", "3:list[2]:boolean"}
	if !slices.Equal(got, want) {
		t.Fatalf("problems = %v, want %v", got, want)
	}
}

// An anchor written in a free-form field is still checked where an
// alias puts it in a bool field, once however often it is used, and a
// merge key's fields are checked as fields of the mapping that holds it.
func TestDecode_FollowsAliasesAndMergeKeys(t *testing.T) {
	got := short(problemsOf[flags](t, "free: &a yes\nlist: [*a, *a, *a]\n"))
	if !slices.Equal(got, []string{"1:list[0]:boolean"}) {
		t.Fatalf("alias: problems = %v", got)
	}
	got = short(problemsOf[doc](t, "_version: 1\nnested:\n  <<: {enabled: on}\n"))
	if !slices.Equal(got, []string{"3:nested.enabled:boolean"}) {
		t.Fatalf("merge key: problems = %v", got)
	}
	got = short(problemsOf[doc](t, "_version: 1\nnested:\n  <<: {enabld: true}\n"))
	if !slices.Equal(got, []string{"3:nested.enabld:unknown_field"}) {
		t.Fatalf("merged unknown field: problems = %v", got)
	}
	var d doc
	if err := Decode([]byte("base: &b {enabled: true}\n"), &d); err == nil {
		t.Fatal("an unknown key holding an anchor must still be refused")
	}
	if err := Decode([]byte("_version: 1\nnested:\n  <<: {enabled: false}\n  enabled: true\n"), &d); err != nil || !d.Nested.Enabled {
		t.Fatalf("a key written in the mapping wins over a merged one: %v, %+v", err, d)
	}
}

// An anchor inside itself must not make the walk loop.
func TestDecode_SelfReferencingAnchorEnds(t *testing.T) {
	var f flags
	if err := Decode([]byte("list: &a [*a]\n"), &f); err == nil {
		t.Fatal("expected an error")
	}
	var d doc
	_ = Decode([]byte("nested: &a\n  <<: *a\n"), &d)
}

// rulesDoc carries one field per check keyword.
type rulesDoc struct {
	Name     string         `yaml:"name" check:"required,maxlen=5"`
	Kind     string         `yaml:"kind" check:"enum=a|b"`
	Count    *int           `yaml:"count" check:"min=0,max=6"`
	Level    int            `yaml:"level" check:"enum=1|2"`
	Code     string         `yaml:"code" check:"pattern=^[A-Z]+$"`
	Site     string         `yaml:"site" check:"url"`
	Hook     string         `yaml:"hook" check:"url=http"`
	Template string         `yaml:"template" check:"contains=<num>"`
	Tags     []string       `yaml:"tags" check:"minitems=1,maxitems=2,dive,maxlen=3"`
	Items    []item         `yaml:"items" check:"unique=id"`
	Legacy   []item         `yaml:"legacy" check:"unsupported=legacy,unique=-"`
	Props    map[string]any `yaml:"props" check:"minitems=1,dive,types=string|boolean|[string]"`
}

type item struct {
	ID string `yaml:"id" check:"required"`
}

// Each keyword refuses what it should, as one problem with its code,
// line, path and arguments; and a file that meets every rule loads.
func TestDecode_EachRuleRefusesWithItsCode(t *testing.T) {
	const valid = "name: ok\nkind: a\ncount: 6\nlevel: 2\ncode: AB\nsite: ftp://h\nhook: https://h\ntemplate: x<num>\n" +
		"tags: [abc]\nitems: [{id: x}, {id: y}]\nlegacy: []\nprops: {a: s, b: true, c: [x]}\n"
	var v rulesDoc
	if err := Decode([]byte(valid), &v); err != nil {
		t.Fatalf("the valid document must load: %v", err)
	}

	tests := []struct {
		name, in string
		want     Problem
	}{
		{"required absent", "kind: a\n", Problem{CodeRequired, 1, "name", nil}},
		{"required empty", "name: ''\n", Problem{CodeRequired, 1, "name", nil}},
		{"required null", "name: ~\n", Problem{CodeRequired, 1, "name", nil}},
		{"length", "name: toolong\n", Problem{CodeLength, 1, "name", []string{"7", "5"}}},
		{"string enum", "name: x\nkind: c\n", Problem{CodeEnum, 2, "kind", []string{"c", "a", "b"}}},
		{"integer enum", "name: x\nlevel: 3\n", Problem{CodeEnum, 2, "level", []string{"3", "1", "2"}}},
		{"range", "name: x\ncount: 7\n", Problem{CodeRange, 2, "count", []string{"7", "0", "6"}}},
		{"integer type", "name: x\ncount: \"5\"\n", Problem{CodeType, 2, "count", []string{"string", "integer"}}},
		{"string type", "name: [x]\n", Problem{CodeType, 1, "name", []string{"list", "string"}}},
		{"pattern", "name: x\ncode: ab\n", Problem{CodePattern, 2, "code", []string{"ab", "^[A-Z]+$"}}},
		{"url", "name: x\nsite: example.com\n", Problem{CodeURL, 2, "site", []string{"example.com"}}},
		{"http url", "name: x\nhook: ftp://h\n", Problem{CodeURL, 2, "hook", []string{"ftp://h", "http"}}},
		{"contains", "name: x\ntemplate: x\n", Problem{CodeContains, 2, "template", []string{"x", "<num>"}}},
		{"min items", "name: x\ntags: []\n", Problem{CodeMinItems, 2, "tags", []string{"0", "1"}}},
		{"max items", "name: x\ntags: [a, b, c]\n", Problem{CodeMaxItems, 2, "tags", []string{"3", "2"}}},
		{"dive", "name: x\ntags: [abcd]\n", Problem{CodeLength, 2, "tags[0]", []string{"4", "3"}}},
		{"null entry", "name: x\ntags: [~]\n", Problem{CodeType, 2, "tags[0]", []string{"null", "string"}}},
		{"unique", "name: x\nitems:\n  - id: a\n  - id: a\n", Problem{CodeUnique, 4, "items[1].id", []string{"a", "3", "items", "id"}}},
		{"nested required", "name: x\nitems: [{}]\n", Problem{CodeRequired, 2, "items[0].id", nil}},
		{"unsupported", "name: x\nlegacy: [{id: a}]\n", Problem{CodeUnsupported, 2, "legacy", []string{"legacy"}}},
		{"map min items", "name: x\nprops: {}\n", Problem{CodeMinItems, 2, "props", []string{"0", "1"}}},
		{"free type", "name: x\nprops: {a: 1}\n", Problem{CodeType, 2, "props.a", []string{"integer", "string", "boolean", "[string]"}}},
		{"free null", "name: x\nprops: {a: ~}\n", Problem{CodeType, 2, "props.a", []string{"null", "string", "boolean", "[string]"}}},
		{"free list item", "name: x\nprops: {a: [x, 1]}\n", Problem{CodeType, 2, "props.a[1]", []string{"integer", "string"}}},
		{"unknown field", "name: x\nnam: y\n", Problem{CodeUnknownField, 2, "nam", nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := problemsOf[rulesDoc](t, tt.in)
			if len(got) != 1 || !reflect.DeepEqual(got[0], tt.want) {
				t.Fatalf("problems = %+v, want [%+v]", got, tt.want)
			}
		})
	}
}

// Every code this package reports is listed by Codes, so callers can
// prove they have help for each.
func TestCodes_ListsEveryRule(t *testing.T) {
	if len(Codes()) != 17 {
		t.Fatalf("Codes() has %d codes, want 17", len(Codes()))
	}
}

// Lint is what keeps a malformed tag from reaching a deployment: each
// probe below must be reported, and a sound type must not.
func TestLint_RefusesMalformedTags(t *testing.T) {
	if errs := Lint(reflect.TypeFor[rulesDoc]()); len(errs) != 0 {
		t.Fatalf("Lint(rulesDoc) = %v, want none", errs)
	}
	probes := map[string]any{
		"unknown keyword": struct {
			A string `check:"requird"`
		}{},
		"malformed value": struct {
			A int `check:"max=six"`
		}{},
		"wrong kind": struct {
			A bool `check:"maxlen=3"`
		}{},
		"bad pattern": struct {
			A string `check:"pattern=["`
		}{},
		"enum not integer": struct {
			A int `check:"enum=a|b"`
		}{},
		"unique missing key": struct {
			A []item `check:"unique=name"`
		}{},
		"list of structs": struct{ A []item }{},
		"required after dive": struct {
			A []string `check:"dive,required"`
		}{},
		"bad type name": struct {
			A any `check:"types=str"`
		}{},
	}
	for name, probe := range probes {
		if errs := Lint(reflect.TypeOf(probe)); len(errs) == 0 {
			t.Errorf("%s: Lint found nothing", name)
		}
	}
}

// A tag the walk cannot read is a bug, returned as an error, never
// reported as a problem in the operator's file.
func TestDecode_MalformedTagIsAnError(t *testing.T) {
	var v struct {
		A string `yaml:"a" check:"requird"`
	}
	err := Decode([]byte("a: x\n"), &v)
	if err == nil || Problems(err) != nil {
		t.Fatalf("Decode = %v, want a plain error", err)
	}
}

func ptr[T any](v T) *T { return &v }

// Line finds a decoded value again by its path, through lists, merges
// and aliases, and answers 0 for a path the document does not hold.
func TestLine_FindsAValueByItsPath(t *testing.T) {
	data := []byte("a:\n  - x: 1\n  - x: 2\n    y: &v 3\nb:\n  <<: {z: 4}\nc: *v\n")
	tests := map[string]int{
		"a": 2, "a[0].x": 2, "a[1].x": 3, "a[1].y": 4, "b.z": 6, "c": 4,
		"a[2]": 0, "a[1].w": 0, "d": 0, "a.x": 0, "b[0]": 0, "a[x]": 0,
	}
	for path, want := range tests {
		if got := Line(data, path); got != want {
			t.Errorf("Line(%q) = %d, want %d", path, got, want)
		}
	}
}
