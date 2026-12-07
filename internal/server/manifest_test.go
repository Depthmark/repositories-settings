package server

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/google/go-github/v76/github"
)

// The App manifest a consumer registers from, relative to this package.
const manifestPath = "../../deploy/github-app/manifest.json"

// The documentation pages that explain each of the manifest's permissions,
// one per language of the site, relative to this package.
var permissionPages = []string{
	"../../docs/content/en/reference/github-app.md",
	"../../docs/content/fr/reference/github-app.md",
}

// appManifest is the subset of GitHub's App manifest the file uses. It is
// decoded strictly, so a misspelt field fails instead of being dropped by
// GitHub at registration.
type appManifest struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	Description    string `json:"description"`
	Public         bool   `json:"public"`
	RedirectURL    string `json:"redirect_url"`
	HookAttributes struct {
		URL    string `json:"url"`
		Active bool   `json:"active"`
	} `json:"hook_attributes"`
	DefaultEvents      []string          `json:"default_events"`
	DefaultPermissions map[string]string `json:"default_permissions"`
}

func readManifest(t *testing.T) appManifest {
	t.Helper()
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m appManifest
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("decoding %s: %v", manifestPath, err)
	}
	return m
}

func TestManifest_HasEveryFieldRegistrationNeeds(t *testing.T) {
	m := readManifest(t)
	for field, value := range map[string]string{
		"name": m.Name, "url": m.URL, "redirect_url": m.RedirectURL, "hook_attributes.url": m.HookAttributes.URL,
	} {
		if value == "" {
			t.Errorf("%s is empty", field)
		}
	}
	if !strings.HasSuffix(m.HookAttributes.URL, "/webhook") || !m.HookAttributes.Active {
		t.Errorf("hook_attributes = %+v, want an active hook on /webhook", m.HookAttributes)
	}
	if m.Public {
		t.Error("public = true: each organization registers its own private App")
	}
	if len(m.DefaultEvents) == 0 || len(m.DefaultPermissions) == 0 {
		t.Fatalf("the manifest subscribes to %d events and asks for %d permissions", len(m.DefaultEvents), len(m.DefaultPermissions))
	}
}

// Every permission is one GitHub knows, at a level GitHub accepts: a
// misspelt name registers an App that silently lacks it.
func TestManifest_PermissionsAreGitHubPermissions(t *testing.T) {
	known := map[string]bool{}
	fields := reflect.TypeFor[github.InstallationPermissions]()
	for i := range fields.NumField() {
		name, _, _ := strings.Cut(fields.Field(i).Tag.Get("json"), ",")
		known[name] = true
	}
	for name, level := range readManifest(t).DefaultPermissions {
		if !known[name] {
			t.Errorf("permission %q is not one go-github knows", name)
		}
		if level != "read" && level != "write" && level != "admin" {
			t.Errorf("permission %s: level %q, want read, write or admin", name, level)
		}
	}
}

// documentedPermission matches a row of the "Why each permission is
// required" table, such as "| `contents: read` | repo | ...".
var documentedPermission = regexp.MustCompile("(?m)^\\| `([a-z_]+): ([a-z]+)` +\\|")

// Each language's GitHub App page explains each permission the manifest
// asks for, at the same level, and no other.
func TestManifest_PermissionsMatchTheDocs(t *testing.T) {
	asked := readManifest(t).DefaultPermissions
	for _, page := range permissionPages {
		raw, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		documented := map[string]string{}
		for _, row := range documentedPermission.FindAllStringSubmatch(string(raw), -1) {
			documented[row[1]] = row[2]
		}
		if !maps.Equal(asked, documented) {
			t.Errorf("the manifest asks for %v\n%s explains %v", asked, page, documented)
		}
	}
}

// Every event the manifest subscribes to reaches a handler, so the App
// is not sent deliveries the service only acknowledges. An event outside
// the manifest shows what an unhandled one answers.
func TestManifest_EverySubscribedEventReachesAHandler(t *testing.T) {
	s := New(":0", Deps{Logger: logger.Discard(), WebhookVerifier: testVerifier(t)})
	// No action and no default branch: each handler answers without
	// calling GitHub.
	payload := `{"repository":{"owner":{"login":"o"},"name":"r"}}`
	handled := func(event string) bool {
		rr := postWebhook(s, event, payload)
		return rr.Code == 200 && !strings.Contains(rr.Body.String(), "unhandled event")
	}
	if handled("watch") {
		t.Fatal("an event outside the manifest reads as handled, so this test proves nothing")
	}
	events := readManifest(t).DefaultEvents
	if len(slices.Compact(slices.Sorted(slices.Values(events)))) != len(events) {
		t.Errorf("default_events lists an event twice: %v", events)
	}
	for _, event := range events {
		if !handled(event) {
			t.Errorf("the manifest subscribes to %q, which no handler takes", event)
		}
	}
}
