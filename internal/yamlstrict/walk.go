package yamlstrict

import (
	"fmt"
	"math"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// walker checks a parsed document beside the Go type it will decode
// into, and collects every problem.
type walker struct {
	// seen bounds the walk: an anchored node is checked once per Go
	// type, however many aliases point at it, so alias chains and
	// self-referencing anchors cannot make it loop or blow up.
	seen     map[visit]bool
	problems []Problem
	// err is the first `check` tag the walk could not read: a bug in
	// the type, not a problem in the document.
	err error
}

type visit struct {
	node *yaml.Node
	typ  reflect.Type
}

var unmarshalerType = reflect.TypeFor[yaml.Unmarshaler]()

// httpURL is the shape url=http takes, on top of url.Parse.
var httpURL = regexp.MustCompile(`^https?://`)

// check walks doc against t, a pointer to the destination, and returns
// its problems in line order.
func check(doc *yaml.Node, t reflect.Type) ([]Problem, error) {
	w := &walker{seen: map[visit]bool{}}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 {
		w.value(doc.Content[0], t, "", nil)
	}
	if w.err != nil {
		return nil, w.err
	}
	sortByLine(w.problems)
	return w.problems, nil
}

func (w *walker) add(code Code, line int, path string, args ...string) {
	w.problems = append(w.problems, Problem{Code: code, Line: line, Path: path, Args: args})
}

// value checks node n, written at path, against type t and the rules of
// the field that holds it.
func (w *walker) value(n *yaml.Node, t reflect.Type, path string, r *rules) {
	t = deref(t)
	n = resolve(n)
	if n == nil {
		return
	}
	if isNull(n) {
		// A null leaves a field unset, as an absent key does, unless a
		// types= rule lists the kinds a free-form value may take.
		switch {
		case r == nil:
		case r.required:
			w.add(CodeRequired, n.Line, path)
		case r.types != nil && !slices.Contains(r.types, "null"):
			w.add(CodeType, n.Line, path, append([]string{"null"}, r.types...)...)
		}
		return
	}
	if r != nil && r.unsupported != "" {
		if !isEmpty(n) {
			w.add(CodeUnsupported, n.Line, path, r.unsupported)
		}
		return
	}
	if w.seen[visit{n, t}] {
		return
	}
	w.seen[visit{n, t}] = true
	// A type that decodes itself decides what its node means.
	if reflect.PointerTo(t).Implements(unmarshalerType) {
		return
	}

	switch t.Kind() {
	case reflect.Bool:
		if !isBool(n) {
			w.add(CodeBoolean, n.Line, path, written(n))
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w.integer(n, path, r)
	case reflect.String:
		w.str(n, path, r)
	case reflect.Slice, reflect.Array:
		w.list(n, t, path, r)
	case reflect.Map:
		w.mapping(n, t, path, r)
	case reflect.Struct:
		w.structure(n, t, path)
	case reflect.Interface:
		w.free(n, path, r)
	}
}

func (w *walker) integer(n *yaml.Node, path string, r *rules) {
	// Decoding the node is how yaml.v3 itself decides, so 1e3 passes and
	// "5" does not, exactly as the decode that follows would.
	var v int64
	if n.Kind != yaml.ScalarNode || n.Decode(&v) != nil {
		w.add(CodeType, n.Line, path, kindName(n), "integer")
		return
	}
	if r == nil {
		return
	}
	s := strconv.FormatInt(v, 10)
	switch {
	case r.enum != nil && !slices.Contains(r.enum, s):
		w.add(CodeEnum, n.Line, path, append([]string{s}, r.enum...)...)
	case r.min != nil && v < *r.min, r.max != nil && v > *r.max:
		w.add(CodeRange, n.Line, path, s, bound(r.min), bound(r.max))
	}
}

// str checks a string field. Each value reports the first rule it
// breaks: once it is outside its enum, its length says nothing more.
func (w *walker) str(n *yaml.Node, path string, r *rules) {
	var s string
	if n.Kind != yaml.ScalarNode || n.Decode(&s) != nil {
		w.add(CodeType, n.Line, path, kindName(n), "string")
		return
	}
	if r == nil {
		return
	}
	switch {
	case r.required && s == "":
		w.add(CodeRequired, n.Line, path)
	case r.enum != nil && !slices.Contains(r.enum, s):
		w.add(CodeEnum, n.Line, path, append([]string{s}, r.enum...)...)
	case r.maxLen != nil && utf8.RuneCountInString(s) > *r.maxLen:
		w.add(CodeLength, n.Line, path, strconv.Itoa(utf8.RuneCountInString(s)), strconv.Itoa(*r.maxLen))
	case r.pattern != nil && !r.pattern.MatchString(s):
		w.add(CodePattern, n.Line, path, s, r.pattern.String())
	case r.url != "" && s != "" && !isURL(s, r.url):
		args := []string{s}
		if r.url == "http" {
			args = append(args, "http")
		}
		w.add(CodeURL, n.Line, path, args...)
	case r.contains != "" && !strings.Contains(s, r.contains):
		w.add(CodeContains, n.Line, path, s, r.contains)
	}
}

func (w *walker) list(n *yaml.Node, t reflect.Type, path string, r *rules) {
	if n.Kind != yaml.SequenceNode {
		w.add(CodeType, n.Line, path, kindName(n), "list")
		return
	}
	var elem *rules
	if r != nil {
		w.count(n.Line, path, len(n.Content), r)
		if r.unique != "" && r.unique != "-" {
			w.unique(n, path, r.unique)
		}
		elem = r.elem
	}
	for i, item := range n.Content {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		if item := resolve(item); item != nil && isNull(item) {
			// An entry is not a field: a null one is a mistake, not an
			// unset value.
			w.add(CodeType, item.Line, itemPath, "null", typeName(t.Elem()))
			continue
		}
		w.value(item, t.Elem(), itemPath, elem)
	}
}

// unique reports each entry whose key repeats an earlier entry's.
func (w *walker) unique(n *yaml.Node, path, key string) {
	first := map[string]int{}
	for i, item := range n.Content {
		item = resolve(item)
		if item == nil || item.Kind != yaml.MappingNode {
			continue
		}
		var v *yaml.Node
		for _, e := range entries(item, nil) {
			if e.key.Value == key {
				v = resolve(e.value)
			}
		}
		// A missing or empty key is reported where its rule is.
		if v == nil || v.Kind != yaml.ScalarNode || v.Value == "" {
			continue
		}
		if line, ok := first[v.Value]; ok {
			w.add(CodeUnique, v.Line, fmt.Sprintf("%s[%d].%s", path, i, key), v.Value, strconv.Itoa(line), path, key)
			continue
		}
		first[v.Value] = v.Line
	}
}

func (w *walker) mapping(n *yaml.Node, t reflect.Type, path string, r *rules) {
	if n.Kind != yaml.MappingNode {
		w.add(CodeType, n.Line, path, kindName(n), "mapping")
		return
	}
	es := entries(n, w.duplicate(path))
	var elem *rules
	if r != nil {
		w.count(n.Line, path, len(es), r)
		elem = r.elem
	}
	for _, e := range es {
		w.value(e.value, t.Elem(), join(path, e.key.Value), elem)
	}
}

func (w *walker) structure(n *yaml.Node, t reflect.Type, path string) {
	if n.Kind != yaml.MappingNode {
		w.add(CodeType, n.Line, path, kindName(n), "mapping")
		return
	}
	given := map[string]*yaml.Node{}
	for _, e := range entries(n, w.duplicate(path)) {
		if _, ok := fieldType(t, e.key.Value); !ok {
			w.add(CodeUnknownField, e.key.Line, join(path, e.key.Value))
			continue
		}
		given[e.key.Value] = e.value
	}
	for i := range t.NumField() {
		f := t.Field(i)
		name, ok := yamlName(f)
		if !ok {
			continue
		}
		r, err := parseRules(f.Tag.Get(tagName), f.Type)
		if err != nil {
			if w.err == nil {
				w.err = fmt.Errorf("%s.%s: check tag: %w", t, f.Name, err)
			}
			continue
		}
		fieldPath := join(path, name)
		if v, ok := given[name]; ok {
			w.value(v, f.Type, fieldPath, r)
		} else if r != nil && r.required {
			w.add(CodeRequired, n.Line, fieldPath)
		}
	}
}

// free checks a free-form value against its types= rule, if any.
// Without one, the value stays as written: GitHub, not the Go type,
// decides what a ruleset parameter means.
func (w *walker) free(n *yaml.Node, path string, r *rules) {
	if r == nil || r.types == nil {
		return
	}
	got := kindName(n)
	if n.Kind == yaml.SequenceNode && slices.Contains(r.types, "[string]") {
		for i, item := range n.Content {
			if item = resolve(item); item != nil && kindName(item) != "string" {
				w.add(CodeType, item.Line, fmt.Sprintf("%s[%d]", path, i), kindName(item), "string")
			}
		}
		return
	}
	if !slices.Contains(r.types, got) {
		w.add(CodeType, n.Line, path, append([]string{got}, r.types...)...)
	}
}

// count checks minitems and maxitems.
func (w *walker) count(line int, path string, have int, r *rules) {
	switch {
	case r.minItems != nil && have < *r.minItems:
		w.add(CodeMinItems, line, path, strconv.Itoa(have), strconv.Itoa(*r.minItems))
	case r.maxItems != nil && have > *r.maxItems:
		w.add(CodeMaxItems, line, path, strconv.Itoa(have), strconv.Itoa(*r.maxItems))
	}
}

// duplicate returns the callback entries uses to report a key written
// twice in the mapping at path.
func (w *walker) duplicate(path string) func(key *yaml.Node, firstLine int) {
	return func(key *yaml.Node, firstLine int) {
		w.add(CodeDuplicateKey, key.Line, join(path, key.Value), strconv.Itoa(firstLine))
	}
}

type entry struct{ key, value *yaml.Node }

// entries lists a mapping's keys and values as yaml.v3 decodes them: the
// keys written in it, then the keys a `<<` merges in that it does not
// write itself. A key written twice goes to dup, when dup is set.
func entries(n *yaml.Node, dup func(key *yaml.Node, firstLine int)) []entry {
	var own, merged []entry
	first := map[string]int{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		if key.Kind == yaml.ScalarNode && key.ShortTag() == "!!merge" {
			merged = append(merged, mergeEntries(value, map[*yaml.Node]bool{n: true})...)
			continue
		}
		if line, ok := first[key.Value]; ok {
			if dup != nil {
				dup(key, line)
			}
			continue
		}
		first[key.Value] = key.Line
		own = append(own, entry{key, value})
	}
	for _, e := range merged {
		if _, ok := first[e.key.Value]; !ok {
			first[e.key.Value] = e.key.Line
			own = append(own, e)
		}
	}
	return own
}

// mergeEntries lists what a `<<` value merges in: one mapping, or a
// sequence of mappings where the earlier wins. visited stops a merge
// that reaches itself.
func mergeEntries(value *yaml.Node, visited map[*yaml.Node]bool) []entry {
	value = resolve(value)
	if value == nil || visited[value] {
		return nil
	}
	visited[value] = true
	switch value.Kind {
	case yaml.MappingNode:
		var out []entry
		for i := 0; i+1 < len(value.Content); i += 2 {
			key := value.Content[i]
			if key.Kind == yaml.ScalarNode && key.ShortTag() == "!!merge" {
				out = append(out, mergeEntries(value.Content[i+1], visited)...)
				continue
			}
			out = append(out, entry{key, value.Content[i+1]})
		}
		return out
	case yaml.SequenceNode:
		var out []entry
		for _, m := range value.Content {
			out = append(out, mergeEntries(m, visited)...)
		}
		return out
	}
	return nil
}

func resolve(n *yaml.Node) *yaml.Node {
	if n != nil && n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}

// isEmpty reports a value that says nothing: an empty string, list or
// mapping. An unsupported field may be written that way.
func isEmpty(n *yaml.Node) bool {
	switch n.Kind {
	case yaml.ScalarNode:
		return n.Value == ""
	case yaml.SequenceNode, yaml.MappingNode:
		return len(n.Content) == 0
	}
	return false
}

// isBool reports whether n is a YAML boolean: a scalar that yaml.v3,
// with no Go bool to bend it, decodes into a bool. That is the YAML 1.2
// core schema: true, True, TRUE and their false forms.
//
// yaml.v3 keeps a YAML 1.1 rule for a Go bool target only: y, yes, on,
// n, no and off, bare or quoted, decode into it. So `lock_branch: "yes"`
// would load as true, while the same word in a free-form field stays the
// string "yes".
func isBool(n *yaml.Node) bool {
	if n.Kind != yaml.ScalarNode {
		return false
	}
	var v any
	if err := n.Decode(&v); err != nil {
		return false
	}
	_, ok := v.(bool)
	return ok
}

// kindName names what n holds, in the words a types= rule uses.
func kindName(n *yaml.Node) string {
	switch n.Kind {
	case yaml.SequenceNode:
		return "list"
	case yaml.MappingNode:
		return "mapping"
	}
	switch tag := n.ShortTag(); tag {
	case "!!str":
		return "string"
	case "!!int":
		return "integer"
	case "!!bool":
		return "boolean"
	case "!!null":
		return "null"
	case "!!float":
		return "number"
	default:
		return strings.TrimPrefix(tag, "!!")
	}
}

// typeName names the kind a Go type takes, in the same words.
func typeName(t reflect.Type) string {
	switch deref(t).Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	case reflect.String:
		return "string"
	case reflect.Slice, reflect.Array:
		return "list"
	case reflect.Map, reflect.Struct:
		return "mapping"
	}
	return "any"
}

// written is the value as the operator wrote it, or its kind when it is
// not a scalar.
func written(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	return kindName(n)
}

func bound(b *int64) string {
	if b == nil {
		return ""
	}
	return strconv.FormatInt(*b, 10)
}

func isURL(s, rule string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if rule == "http" {
		return httpURL.MatchString(s)
	}
	return u.Scheme != ""
}

// lineKey sorts a problem with no line after every line.
func lineKey(line int) int {
	if line == 0 {
		return math.MaxInt
	}
	return line
}

// Line returns the line of the value at path in data, a field path as
// Problem.Path writes it, such as suborgs[2].name. It returns 0 when
// data does not hold that path. A caller that checks a decoded value
// with code, where the walk's lines are gone, places its problem with it.
func Line(data []byte, path string) int {
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) != 1 {
		return 0
	}
	n := doc.Content[0]
	for path != "" {
		n = resolve(n)
		if n == nil {
			return 0
		}
		var seg string
		if strings.HasPrefix(path, "[") {
			end := strings.IndexByte(path, ']')
			i, err := strconv.Atoi(path[1:max(end, 1)])
			if end < 0 || err != nil || n.Kind != yaml.SequenceNode || i < 0 || i >= len(n.Content) {
				return 0
			}
			n, path = n.Content[i], strings.TrimPrefix(path[end+1:], ".")
			continue
		}
		cut := strings.IndexAny(path, ".[")
		if cut < 0 {
			seg, path = path, ""
		} else {
			seg, path = path[:cut], strings.TrimPrefix(path[cut:], ".")
		}
		if n.Kind != yaml.MappingNode {
			return 0
		}
		var next *yaml.Node
		for _, e := range entries(n, nil) {
			if e.key.Value == seg {
				next = e.value
			}
		}
		if next == nil {
			return 0
		}
		n = next
	}
	if n = resolve(n); n == nil {
		return 0
	}
	return n.Line
}
