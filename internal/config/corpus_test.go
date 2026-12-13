package config

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
)

// The corpus holds the files the engine and the published schemas must
// agree on (ADR 0006). This test gives the engine's verdict on each;
// .github/scripts/check-schemas.py gives check-jsonschema's, and CI runs both.
//
//	valid/                both accept
//	invalid/<code>/       both refuse, the engine with exactly that code
//	engine-only/<code>/   only the engine refuses, for the reason line 1 gives
//	schema-only/          only the schema refuses: the editor is stricter
//
// A fixture's settings file is its name up to the first dot, so
// repo.topic.yml is a repo.yml.
const corpusDir = "testdata/settings"

// engineOnly gives the reason each rule kind with no invalid fixture is
// checked by the engine alone. The editor page lists the same.
var engineOnly = map[yamlstrict.Code]string{
	yamlstrict.CodeUnique: "JSON Schema 2020-12 has no keyword for list entries that must not share a key's value",
	CodeUnknownFile:       "a schema checks the file it is given, so a name the loader does not read has none",
}

// corpusFile is the settings file a fixture stands for.
func corpusFile(path string) string {
	stem, _, _ := strings.Cut(filepath.Base(path), ".")
	return stem + ".yml"
}

// engineVerdict loads one settings file as the service does, through the
// admin repository for policy.yml and suborgs.yml, and returns its
// problems, or nil when it loads.
func engineVerdict(t *testing.T, file string, data []byte) []yamlstrict.Problem {
	t.Helper()
	var err error
	if _, admin := adminEnvelopes[file]; admin {
		f := &mapFetcher{files: map[string]string{"acme/.github/" + SettingsDirPrefix + file: string(data)}}
		_, err = LoadAdmin(context.Background(), f, Repo{Owner: "acme", Name: ".github"}, "")
		file = SettingsDirPrefix + file
	} else {
		_, err = LoadFromMap(map[string][]byte{file: data})
	}
	if err == nil {
		return nil
	}
	var ve *ValidationError
	if errors.As(err, &ve) && ve.File == file {
		return ve.Problems
	}
	return problemsIn(t, err, file)
}

func corpus(t *testing.T, pattern string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(corpusDir, pattern))
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The engine accepts every valid fixture, and every file has one.
func TestCorpus_EngineAcceptsValid(t *testing.T) {
	covered := map[string]bool{}
	for _, path := range append(corpus(t, "valid/*.yml"), corpus(t, "schema-only/*.yml")...) {
		file := corpusFile(path)
		if got := engineVerdict(t, file, readFixture(t, path)); got != nil {
			t.Errorf("%s: the engine refuses it: %v", path, short(got))
		}
		if strings.HasPrefix(path, filepath.Join(corpusDir, "valid")) {
			covered[file] = true
		}
	}
	for _, file := range append(slices.Clone(FileNames), "policy.yml", "suborgs.yml") {
		if !covered[file] {
			t.Errorf("%s has no valid fixture", file)
		}
	}
}

// The engine refuses each invalid fixture with exactly one problem, of
// the code its directory names, so the schema refuses it for that rule.
func TestCorpus_EngineRefusesInvalid(t *testing.T) {
	for _, path := range append(corpus(t, "invalid/*/*.yml"), corpus(t, "engine-only/*/*.yml")...) {
		code := yamlstrict.Code(filepath.Base(filepath.Dir(path)))
		got := engineVerdict(t, corpusFile(path), readFixture(t, path))
		if len(got) != 1 || got[0].Code != code {
			t.Errorf("%s: problems = %v, want exactly one %s", path, short(got), code)
		}
	}
}

// An engine-only fixture says on its first line why the schema accepts
// it, and a schema-only one why the engine does.
func TestCorpus_OneSidedFixturesGiveTheirReason(t *testing.T) {
	for prefix, paths := range map[string][]string{
		"# engine-only: ": corpus(t, "engine-only/*/*.yml"),
		"# schema-only: ": corpus(t, "schema-only/*.yml"),
	} {
		for _, path := range paths {
			line, _ := bufio.NewReader(bytes.NewReader(readFixture(t, path))).ReadString('\n')
			if !strings.HasPrefix(line, prefix) || len(strings.TrimSpace(line)) <= len(prefix) {
				t.Errorf("%s: line 1 must be %q and the reason", path, prefix)
			}
		}
	}
}

// Every rule kind of the engine has an invalid fixture, or a reason it is
// engine-only: a new code without either fails here.
func TestCorpus_CoversEveryRuleKind(t *testing.T) {
	for _, code := range allCodes() {
		if len(corpus(t, filepath.Join("invalid", string(code), "*.yml"))) > 0 {
			if reason, ok := engineOnly[code]; ok {
				t.Errorf("%s has invalid fixtures, so it is not engine-only: %s", code, reason)
			}
			continue
		}
		if engineOnly[code] == "" {
			t.Errorf("%s has no fixture under invalid/%s/ and no engine-only reason", code, code)
		}
	}
	for _, path := range corpus(t, "*/*") {
		if dir := filepath.Base(path); filepath.Base(filepath.Dir(path)) != "valid" && filepath.Base(filepath.Dir(path)) != "schema-only" &&
			!slices.Contains(allCodes(), yamlstrict.Code(dir)) {
			t.Errorf("%s: %s is not a code", path, dir)
		}
	}
}
