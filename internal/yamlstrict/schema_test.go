package yamlstrict

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// trickyURLs are strings at the edges of url.Parse: what it refuses, what
// it takes that RFC 3986 does not, and the common shapes of a webhook URL.
var trickyURLs = []string{
	"", "https://example.com", "http://localhost:3000/hook", "https://h/",
	"https://user:pass@hooks.example.com:8443/a/b?c=d&e=f#g",
	"https://hooks.slack.com/services/T000/B000/XXXX", "https://exämple.com/ü",
	"https://h/a%20b", "https://h/a%zz", "https://h/?q=%zz", "https://h/#%zz",
	"https://h/a b", "https://exa mple.com", "https://h:abc/", "https://h:80:90/",
	"https://h:/", "https://[::1]/", "https://[::1", "https://a[b]/", "https://a%41b/",
	"https://a@b@c/", "https://u%zz@h/", "https://h\x00/", "https://h/\x7f", "https://h/\t",
	"http://", "http:///x", "http:////x", "https:h", "HTTPS://h/", "ftp://h/x",
	"mailto:a@b.c", "urn:isbn:0451450523", "example.com/hook", "1http://h/",
	":foo", "//h/x", "http:?x", "http:#x", "http:/x", "http:/", "http:",
	"https://h?x", "https://h#x", "https://h/a#b#c", "https://h{}/", "https://h|/",
	"https://h\\/", "https://h^/", "https://h`/", "https://h<>/", "https://h\"/",
}

// The schema's URL pattern never accepts what the engine refuses, so the
// editor can be stricter than the pull request, but never looser.
func TestURLPattern_NeverLooser(t *testing.T) {
	for _, rule := range []string{"any", "http"} {
		re := regexp.MustCompile(urlPattern(rule))
		for _, s := range trickyURLs {
			if s != "" && re.MatchString(s) && !isURL(s, rule) {
				t.Errorf("url=%s: the pattern accepts %q, which the engine refuses", rule, s)
			}
		}
	}
}

func FuzzURLPattern(f *testing.F) {
	for _, s := range trickyURLs {
		f.Add(s)
	}
	patterns := map[string]*regexp.Regexp{
		"any":  regexp.MustCompile(urlPattern("any")),
		"http": regexp.MustCompile(urlPattern("http")),
	}
	f.Fuzz(func(t *testing.T, s string) {
		for rule, re := range patterns {
			if s != "" && re.MatchString(s) && !isURL(s, rule) {
				t.Errorf("url=%s: the pattern accepts %q, which the engine refuses", rule, s)
			}
		}
	})
}

// A pattern that refused everything would be never looser too: the
// URLs people write must pass it.
func TestURLPattern_AcceptsCommonURLs(t *testing.T) {
	common := []string{
		"https://example.com", "http://localhost:3000/hook", "https://exämple.com/ü",
		"https://user:pass@hooks.example.com:8443/a/b?c=d&e=f#g",
		"https://hooks.slack.com/services/T000/B000/XXXX", "https://h/?q=a,b;c",
	}
	for _, rule := range []string{"any", "http"} {
		re := regexp.MustCompile(urlPattern(rule))
		for _, s := range common {
			if !re.MatchString(s) {
				t.Errorf("url=%s: the pattern refuses %q", rule, s)
			}
		}
	}
	if re := regexp.MustCompile(urlPattern("any")); !re.MatchString("mailto:a@b.c") {
		t.Error("url: the pattern refuses mailto:a@b.c")
	}
}

type schemaDoc struct {
	Version   int               `yaml:"_version" check:"required,enum=1"`
	Name      string            `yaml:"name" check:"required"`
	Level     *string           `yaml:"level,omitempty" check:"enum=low|high"`
	Wait      *int              `yaml:"wait,omitempty" check:"min=0,max=60"`
	On        *bool             `yaml:"on,omitempty"`
	Tags      []string          `yaml:"tags,omitempty" check:"maxitems=3,dive,maxlen=5"`
	Hook      string            `yaml:"hook,omitempty" check:"url=http"`
	Ref       string            `yaml:"ref,omitempty" check:"unsupported=ref"`
	Props     map[string]any    `yaml:"props,omitempty" check:"minitems=1,dive,types=string|[string]"`
	Free      any               `yaml:"free,omitempty"`
	Labels    map[string]string `yaml:"labels,omitempty"`
	Hidden    string            `yaml:"-"`
	Teams     []schemaTeam      `yaml:"teams,omitempty" check:"unique=slug"`
	unexposed string            //nolint:unused // proves unexported fields are skipped
}

type schemaTeam struct {
	Slug string `yaml:"slug" check:"required"`
}

// Each rule becomes the keyword that says the same thing.
func TestSchema_EachRuleHasItsKeyword(t *testing.T) {
	s, err := Schema(reflect.TypeFor[schemaDoc]())
	if err != nil {
		t.Fatal(err)
	}
	props := s["properties"].(map[string]any)
	tests := map[string]string{
		"_version": `{"enum":[1],"type":"integer"}`,
		"name":     `{"minLength":1,"type":["string","number","boolean"]}`,
		"level":    `{"enum":["low","high",null],"type":["string","null"]}`,
		"wait":     `{"maximum":60,"minimum":0,"type":["integer","null"]}`,
		"on":       `{"type":["boolean","null"]}`,
		"tags":     `{"items":{"maxLength":5,"type":"string"},"maxItems":3,"type":["array","null"]}`,
		"ref":      `{"enum":[null,""]}`,
		"props":    `{"additionalProperties":{"anyOf":[{"type":"string"},{"items":{"type":"string"},"type":"array"}]},"minProperties":1,"type":["object","null"]}`,
		"free":     `{}`,
		"labels":   `{"additionalProperties":{"type":["string","number","boolean","null"]},"type":["object","null"]}`,
		"teams":    `{"items":{"additionalProperties":false,"properties":{"slug":{"minLength":1,"type":["string","number","boolean"]}},"required":["slug"],"type":"object"},"type":["array","null"]}`,
	}
	for field, want := range tests {
		got, err := json.Marshal(props[field])
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s = %s, want %s", field, got, want)
		}
	}
	if hook := props["hook"].(map[string]any); hook["pattern"] != urlPattern("http") {
		t.Errorf("hook pattern = %v, want the url=http pattern", hook["pattern"])
	}
	for _, skipped := range []string{"Hidden", "hidden", "unexposed"} {
		if _, ok := props[skipped]; ok {
			t.Errorf("%s is in the schema; yaml.v3 does not read it", skipped)
		}
	}
	if got, want := len(props), len(tests)+1; got != want {
		t.Errorf("%d properties, want %d", got, want)
	}
	if s["additionalProperties"] != false || !reflect.DeepEqual(s["required"], []any{"_version", "name"}) {
		t.Errorf("root = %v, want no other key and _version and name required", s)
	}
}

// A type the schema cannot say exactly is an error, not a looser schema.
func TestSchema_RefusesWhatItCannotSay(t *testing.T) {
	type integerTypes struct {
		V any `yaml:"v" check:"types=integer"`
	}
	type intKeys struct {
		M map[int]string `yaml:"m"`
	}
	type looped struct {
		Next []looped `yaml:"next" check:"unique=-"`
	}
	tests := []struct {
		name string
		typ  reflect.Type
		want string
	}{
		{"types=integer", reflect.TypeFor[integerTypes](), "types=integer"},
		{"a map with integer keys", reflect.TypeFor[intKeys](), "map key"},
		{"a type that contains itself", reflect.TypeFor[looped](), "contains itself"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Schema(tt.typ); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Schema = %v, want an error naming %q", err, tt.want)
			}
		})
	}
}
