package yamlstrict

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A `check` struct tag lists, comma-separated, what a field's value must
// meet beyond its Go type:
//
//	required          the key is present, not null and, for a string, not empty
//	enum=a|b          a string or integer is one of these values
//	min=N, max=N      an integer is at least N, at most N
//	maxlen=N          a string has at most N characters
//	pattern=RE        a string matches RE; pattern comes last, since RE runs
//	                  to the end of the tag and may hold commas
//	minitems=N        a list or mapping has at least N entries
//	maxitems=N        a list or mapping has at most N entries
//	unique=KEY        no two entries of a list of structs share KEY's value;
//	                  unique=- declares that the list has no key
//	url, url=http     a non-empty string is an absolute URL; url=http takes
//	                  only http and https
//	contains=S        a string contains S
//	unsupported=HINT  the service does not apply this field yet, so any
//	                  non-empty value is refused; HINT picks the advice
//	types=a|b         a free-form (any) value is one of: string, boolean,
//	                  integer, null, [string]
//	dive              the rules after it apply to each entry of the list
//	                  or mapping, not to the list or mapping itself
//
// For example, topics in repo.yml:
//
//	`check:"maxitems=20,dive,maxlen=50,pattern=^[a-z0-9][a-z0-9-]*$"`
const tagName = "check"

// typeNames are the kinds a types= rule may list.
var typeNames = []string{"string", "boolean", "integer", "null", "[string]"}

// rules is one field's parsed `check` tag.
type rules struct {
	required    bool
	enum        []string
	min, max    *int64
	maxLen      *int
	pattern     *regexp.Regexp
	minItems    *int
	maxItems    *int
	unique      string // a field's yaml name, "-" for none, "" when undeclared
	url         string // "any", "http", or "" for no URL rule
	contains    string
	unsupported string
	types       []string
	elem        *rules // the rules after dive
}

// parseRules reads tag for a field of type t. An empty tag has no rules.
func parseRules(tag string, t reflect.Type) (*rules, error) {
	if tag == "" {
		return nil, nil
	}
	top := &rules{}
	cur, curType := top, deref(t)
	for rest := tag; rest != ""; {
		var item string
		if strings.HasPrefix(rest, "pattern=") {
			item, rest = rest, ""
		} else {
			item, rest, _ = strings.Cut(rest, ",")
		}
		name, value, hasValue := strings.Cut(item, "=")
		if name == "dive" {
			if hasValue {
				return nil, errors.New("dive takes no value")
			}
			switch curType.Kind() {
			case reflect.Slice, reflect.Array, reflect.Map:
			default:
				return nil, fmt.Errorf("dive on %s, which has no entries", curType)
			}
			cur.elem = &rules{}
			cur, curType = cur.elem, deref(curType.Elem())
			continue
		}
		if err := cur.set(name, value, hasValue, curType, cur == top); err != nil {
			return nil, fmt.Errorf("%s: %w", item, err)
		}
	}
	return top, nil
}

// set reads one keyword into r, for a value of type t. top is false
// after dive, where required means nothing.
func (r *rules) set(name, value string, hasValue bool, t reflect.Type, top bool) error {
	kind := t.Kind()
	isInt := kind >= reflect.Int && kind <= reflect.Int64
	isString := kind == reflect.String
	isList := kind == reflect.Slice || kind == reflect.Array
	isEntries := isList || kind == reflect.Map

	need := func(ok bool, what string) error {
		if !ok {
			return fmt.Errorf("applies to %s, not to %s", what, t)
		}
		if !hasValue && name != "required" && name != "url" {
			return errors.New("needs a value")
		}
		return nil
	}

	switch name {
	case "required":
		if hasValue {
			return errors.New("takes no value")
		}
		if !top {
			return errors.New("means nothing after dive")
		}
		r.required = true
	case "enum":
		if err := need(isString || isInt, "a string or an integer"); err != nil {
			return err
		}
		r.enum = strings.Split(value, "|")
		for _, v := range r.enum {
			if v == "" {
				return errors.New("lists an empty value")
			}
			if _, err := strconv.ParseInt(v, 10, 64); isInt && err != nil {
				return fmt.Errorf("lists %q for an integer", v)
			}
		}
	case "min", "max":
		if err := need(isInt, "an integer"); err != nil {
			return err
		}
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		if name == "min" {
			r.min = &n
		} else {
			r.max = &n
		}
	case "maxlen":
		if err := need(isString, "a string"); err != nil {
			return err
		}
		n, err := count(value)
		r.maxLen = &n
		return err
	case "pattern":
		if err := need(isString, "a string"); err != nil {
			return err
		}
		re, err := regexp.Compile(value)
		r.pattern = re
		return err
	case "minitems", "maxitems":
		if err := need(isEntries, "a list or a mapping"); err != nil {
			return err
		}
		n, err := count(value)
		if name == "minitems" {
			r.minItems = &n
		} else {
			r.maxItems = &n
		}
		return err
	case "unique":
		if err := need(isList && deref(t.Elem()).Kind() == reflect.Struct, "a list of structs"); err != nil {
			return err
		}
		if value != "-" {
			if ft, ok := fieldType(deref(t.Elem()), value); !ok || deref(ft).Kind() != reflect.String {
				return fmt.Errorf("names no string field of %s", t.Elem())
			}
		}
		r.unique = value
	case "url":
		if err := need(isString, "a string"); err != nil {
			return err
		}
		switch value {
		case "":
			r.url = "any"
		case "http":
			r.url = "http"
		default:
			return fmt.Errorf("takes no value or http, not %q", value)
		}
	case "contains":
		if err := need(isString, "a string"); err != nil {
			return err
		}
		r.contains = value
	case "unsupported":
		if err := need(true, ""); err != nil {
			return err
		}
		r.unsupported = value
	case "types":
		if err := need(kind == reflect.Interface, "a free-form value"); err != nil {
			return err
		}
		r.types = strings.Split(value, "|")
		for _, v := range r.types {
			if !slices.Contains(typeNames, v) {
				return fmt.Errorf("lists %q, not one of %v", v, typeNames)
			}
		}
	default:
		return errors.New("is not a check keyword")
	}
	return nil
}

// count reads a non-negative integer.
func count(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err == nil && n < 0 {
		err = fmt.Errorf("%d is negative", n)
	}
	return n, err
}

// Lint reports every `check` tag under t that Decode could not read: an
// unknown keyword, a malformed value, or a rule on a kind it does not
// apply to. It also reports a list of structs that declares neither
// unique=KEY nor unique=-, so whoever adds one decides whether two
// entries may share a key.
func Lint(t reflect.Type) []error {
	var errs []error
	seen := map[reflect.Type]bool{}
	var walk func(t reflect.Type, path string)
	walk = func(t reflect.Type, path string) {
		t = deref(t)
		if seen[t] {
			return
		}
		seen[t] = true
		switch t.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map:
			walk(t.Elem(), path+"[]")
		case reflect.Struct:
			for i := range t.NumField() {
				f := t.Field(i)
				name, ok := yamlName(f)
				if !ok {
					continue
				}
				fieldPath := join(path, name)
				r, err := parseRules(f.Tag.Get(tagName), f.Type)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: check tag %q: %w", fieldPath, f.Tag.Get(tagName), err))
				}
				ft := deref(f.Type)
				if (ft.Kind() == reflect.Slice || ft.Kind() == reflect.Array) &&
					deref(ft.Elem()).Kind() == reflect.Struct && (r == nil || r.unique == "") {
					errs = append(errs, fmt.Errorf("%s: a list of structs needs unique=KEY or unique=-", fieldPath))
				}
				walk(f.Type, fieldPath)
			}
		}
	}
	walk(t, "")
	return errs
}

func deref(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// yamlName returns the key yaml.v3 reads field f from, and false for a
// field it skips.
func yamlName(f reflect.StructField) (string, bool) {
	if !f.IsExported() {
		return "", false
	}
	name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
	if name == "-" {
		return "", false
	}
	if name == "" {
		name = strings.ToLower(f.Name)
	}
	return name, true
}

// fieldType returns the type of the field of struct t that yaml.v3
// decodes key into.
func fieldType(t reflect.Type, key string) (reflect.Type, bool) {
	for i := range t.NumField() {
		if name, ok := yamlName(t.Field(i)); ok && name == key {
			return t.Field(i).Type, true
		}
	}
	return nil, false
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
