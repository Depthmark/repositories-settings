package config

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
)

// A misspelled field is the single most common config-as-code mistake.
// It must fail loudly and name the field, not parse into silence.
func TestLoadFromMap_RejectsUnknownField(t *testing.T) {
	_, err := LoadFromMap(map[string][]byte{
		"repo.yml": []byte("_version: 1\nrepository:\n  has_issue: true\n"),
	})
	got := short(problemsIn(t, err, "repo.yml"))
	if !slices.Equal(got, []string{"3 repository.has_issue unknown_field"}) {
		t.Fatalf("problems = %v, want the misspelled field named with its line", got)
	}
}

// Every unknown field gets its own issue: a file with three typos is
// three fixable problems, not one blob.
func TestLoadFromMap_ReportsEachUnknownFieldSeparately(t *testing.T) {
	_, err := LoadFromMap(map[string][]byte{
		"repo.yml": []byte("_version: 1\nrepository:\n  has_issue: true\n  has_wikis: true\n  privat: true\n"),
	})
	if got := problemsIn(t, err, "repo.yml"); len(got) != 3 {
		t.Fatalf("expected one problem per unknown field, got %d: %v", len(got), got)
	}
}

func TestLoadFromMap_RejectsMultipleDocuments(t *testing.T) {
	_, err := LoadFromMap(map[string][]byte{
		"repo.yml": []byte("_version: 1\nrepository:\n  has_issues: true\n---\n_version: 1\n"),
	})
	if got := short(problemsIn(t, err, "repo.yml")); !slices.Equal(got, []string{"4  documents"}) {
		t.Fatalf("expected a multi-document rejection at the --- line, got: %v", got)
	}
}

// An empty file means "unmanaged", not "malformed".
func TestLoadFromMap_EmptyFileIsUnmanaged(t *testing.T) {
	s, err := LoadFromMap(map[string][]byte{"repo.yml": []byte("")})
	if err != nil {
		t.Fatalf("empty file should not error: %v", err)
	}
	if s.Repo != nil || s.Topics != nil {
		t.Fatalf("empty file should leave the section unmanaged, got %+v", s)
	}
}

func TestLoadFromMap_UnknownFileNames(t *testing.T) {
	_, err := LoadFromMap(map[string][]byte{"reposettings.yml": []byte("_version: 1\n")})
	if got := problemsIn(t, err, "reposettings.yml"); len(got) != 1 || got[0].Code != CodeUnknownFile {
		t.Fatalf("expected unknown-file rejection, got: %v", err)
	}
}

// Fields the service accepts but does not apply must be called out, not
// silently ignored — silence is what made them look implemented.
func TestValidate_UnsupportedFieldsAreReported(t *testing.T) {
	cases := map[string]struct{ file, yaml, want string }{
		"webhook secret_ref": {
			"webhooks.yml",
			"_version: 1\nwebhooks:\n  - url: https://h/x\n    events: [push]\n    secret_ref: my-secret\n",
			"secret_ref",
		},
		"environment variables": {
			"environments.yml",
			"_version: 1\nenvironments:\n  - name: prod\n    variables:\n      - name: A\n        value: b\n",
			"variables",
		},
		"environment secrets": {
			"environments.yml",
			"_version: 1\nenvironments:\n  - name: prod\n    secrets:\n      - name: TOKEN\n",
			"secrets",
		},
		"named deployment branch policies": {
			"environments.yml",
			"_version: 1\nenvironments:\n  - name: prod\n    deployment_branch_policy:\n      custom_branch_policies: true\n      branch_policies:\n        - name: release/*\n",
			"branch_policies",
		},
		"deploy key reference": {
			"deploy-keys.yml",
			"_version: 1\ndeploy_keys:\n  - title: ci\n    key_ref: vault://x\n",
			"key_ref",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := LoadFromMap(map[string][]byte{tc.file: []byte(tc.yaml)})
			if err == nil {
				t.Fatal("expected the unsupported field to be reported")
			}
			if !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "not supported yet") {
				t.Fatalf("expected a 'not supported yet' issue naming %q, got: %v", tc.want, err)
			}
			if !slices.ContainsFunc(problemsIn(t, err, tc.file), func(p yamlstrict.Problem) bool {
				return p.Code == yamlstrict.CodeUnsupported && strings.HasSuffix(p.Path, tc.want)
			}) {
				t.Fatalf("expected an unsupported problem at %s, got: %v", tc.want, err)
			}
		})
	}
}

// problemsIn returns the problems err reports for file, failing the
// test when err holds no ValidationError for it.
func problemsIn(t *testing.T, err error, file string) []yamlstrict.Problem {
	t.Helper()
	for _, leaf := range leaves(err) {
		if ve, ok := leaf.(*ValidationError); ok && ve.File == file {
			return ve.Problems
		}
	}
	t.Fatalf("no ValidationError for %s in %v", file, err)
	return nil
}

func leaves(err error) []error {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return j.Unwrap()
	}
	if err == nil {
		return nil
	}
	return []error{err}
}

// short renders problems as "line path code" for compact comparison.
func short(problems []yamlstrict.Problem) []string {
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i] = fmt.Sprintf("%d %s %s", p.Line, p.Path, p.Code)
	}
	return out
}

// The three protection fields GitHub resets when a PUT omits them load
// as booleans, and a value that is not one is refused with its line and
// field.
func TestLoadFromMap_BranchLockAndCreationFields(t *testing.T) {
	s, err := LoadFromMap(map[string][]byte{
		"branches.yml": []byte("_version: 1\nbranches:\n  - pattern: main\n    lock_branch: true\n    block_creations: false\n    allow_fork_syncing: true\n"),
	})
	if err != nil {
		t.Fatalf("booleans must load: %v", err)
	}
	b := s.Branches.Branches[0]
	if !*b.LockBranch || *b.BlockCreations || !*b.AllowForkSyncing {
		t.Errorf("got lock_branch=%v block_creations=%v allow_fork_syncing=%v",
			*b.LockBranch, *b.BlockCreations, *b.AllowForkSyncing)
	}

	_, err = LoadFromMap(map[string][]byte{
		"branches.yml": []byte("_version: 1\nbranches:\n  - pattern: main\n    lock_branch: \"maybe\"\n"),
	})
	if err == nil || !strings.Contains(err.Error(), "line 4: `branches[0].lock_branch`") {
		t.Fatalf("a non-boolean must be refused with its line and field, got: %v", err)
	}
}
