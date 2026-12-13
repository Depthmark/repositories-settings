package config

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// schemaDir is where go generate writes the schemas, from this package.
var schemaDir = filepath.Join("..", "..", "docs", "static", "schemas", "v1")

// The committed schemas are exactly what the tags generate: a tag changed
// without `go generate ./internal/config/...` fails here.
func TestSchemas_MatchTheCommittedFiles(t *testing.T) {
	want, err := Schemas()
	if err != nil {
		t.Fatal(err)
	}
	committed, err := filepath.Glob(filepath.Join(schemaDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range committed {
		if _, ok := want[filepath.Base(path)]; !ok {
			t.Errorf("%s: no settings file has this schema; run go generate ./internal/config/...", path)
		}
	}
	for name, b := range want {
		got, err := os.ReadFile(filepath.Join(schemaDir, name))
		if err != nil {
			t.Errorf("%s: %v; run go generate ./internal/config/...", name, err)
			continue
		}
		if !bytes.Equal(got, b) {
			t.Errorf("%s differs from what the tags generate; run go generate ./internal/config/...", name)
		}
	}
}

// Every file the loader reads has a schema, at the URL its $id names.
func TestSchemas_OneForEveryFile(t *testing.T) {
	schemas, err := Schemas()
	if err != nil {
		t.Fatal(err)
	}
	files := append(slices.Clone(FileNames), "policy.yml", "suborgs.yml")
	for _, file := range files {
		name := strings.TrimSuffix(file, ".yml") + ".json"
		b, ok := schemas[name]
		if !ok {
			t.Errorf("%s has no schema", file)
			continue
		}
		if id := `"$id": "` + SchemaBaseURL + name + `"`; !bytes.Contains(b, []byte(id)) {
			t.Errorf("%s: $id is not %s", name, SchemaBaseURL+name)
		}
	}
	if len(schemas) != len(files) {
		t.Errorf("%d schemas for %d files", len(schemas), len(files))
	}
}

// goSpace holds exactly the runes strings.TrimSpace removes, so the
// suborg name patterns trim as loadSuborgs does.
func TestGoSpace_IsUnicodeIsSpace(t *testing.T) {
	class := regexp.MustCompile("^[" + goSpace + "]$")
	// unicode.IsSpace holds no rune above U+3000.
	for r := rune(0); r <= 0x3100; r++ {
		if got, want := class.MatchString(string(r)), unicode.IsSpace(r); got != want {
			t.Errorf("U+%04X: in goSpace = %v, unicode.IsSpace = %v", r, got, want)
		}
	}
}
