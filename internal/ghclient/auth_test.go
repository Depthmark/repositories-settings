package ghclient

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/depthmark/go-ghkit"
)

// testPEM is one App key for the whole package: a 2048-bit key per test
// would dominate the run.
var testPEM = sync.OnceValue(func() []byte {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
})

// fakeGitHub answers the installation lookup for acme and the token call
// for its installation as GitHub does, and records what each call asked.
type fakeGitHub struct {
	srv          *httptest.Server
	lookups      atomic.Int32
	ghostLookups atomic.Int32
	mints        atomic.Int32

	mu          sync.Mutex
	tokenStatus int // 0 answers 201 with a token
	asked       []map[string]string
}

func newFakeGitHub(t *testing.T, held map[string]string) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orgs/acme/installation", func(w http.ResponseWriter, _ *http.Request) {
		f.lookups.Add(1)
		// Slow enough that concurrent callers overlap on one lookup.
		time.Sleep(20 * time.Millisecond)
		writeTestJSON(w, http.StatusOK, map[string]any{
			"id":                   4242,
			"account":              map[string]string{"login": "acme"},
			"permissions":          held,
			"repository_selection": "all",
		})
	})
	mux.HandleFunc("GET /orgs/{org}/installation", func(w http.ResponseWriter, _ *http.Request) {
		f.ghostLookups.Add(1)
		writeTestJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	})
	mux.HandleFunc("POST /app/installations/4242/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		f.mints.Add(1)
		var req struct {
			Permissions map[string]string `json:"permissions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.mu.Lock()
		f.asked = append(f.asked, req.Permissions)
		status := f.tokenStatus
		f.mu.Unlock()
		if status != 0 {
			writeTestJSON(w, status, map[string]string{"message": "refused"})
			return
		}
		writeTestJSON(w, http.StatusCreated, map[string]any{
			"token":                "ghs_test",
			"expires_at":           time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			"permissions":          req.Permissions,
			"repository_selection": "all",
		})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeGitHub) setTokenStatus(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tokenStatus = status
}

func writeTestJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func newTestAuth(t *testing.T, f *fakeGitHub) *AppAuth {
	t.Helper()
	signer, err := ghkit.NewPEMSigner(testPEM())
	if err != nil {
		t.Fatalf("NewPEMSigner: %v", err)
	}
	app, err := ghkit.New(ghkit.AppID(1), signer, ghkit.WithBaseURL(f.srv.URL), ghkit.WithHTTPClient(f.srv.Client()))
	if err != nil {
		t.Fatalf("ghkit.New: %v", err)
	}
	return NewAppAuth(app)
}

var acmeHolds = map[string]string{"administration": "write", "contents": "read", "metadata": "read"}

// The token asks for exactly what the installation holds: go-ghkit refuses
// a token that names no permission, and the service needs today's reach.
func TestToken_AsksForWhatTheInstallationHolds(t *testing.T) {
	f := newFakeGitHub(t, acmeHolds)
	a := newTestAuth(t, f)

	tok, err := a.Token(context.Background(), "acme")
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if tok != "ghs_test" {
		t.Fatalf("token = %q, want ghs_test", tok)
	}
	if len(f.asked) != 1 || !maps.Equal(f.asked[0], acmeHolds) {
		t.Fatalf("asked for %v, want %v", f.asked, acmeHolds)
	}
}

// Concurrent callers share one installation lookup and one token, and a
// later call within both caches reaches GitHub not at all.
func TestToken_ConcurrentCallersShareOneLookupAndOneToken(t *testing.T) {
	f := newFakeGitHub(t, acmeHolds)
	a := newTestAuth(t, f)

	const fanout = 16
	var wg sync.WaitGroup
	for range fanout {
		wg.Go(func() {
			if _, err := a.Token(context.Background(), "acme"); err != nil {
				t.Errorf("Token: %v", err)
			}
		})
	}
	wg.Wait()
	if _, err := a.Token(context.Background(), "acme"); err != nil {
		t.Fatal(err)
	}
	if got := f.lookups.Load(); got != 1 {
		t.Fatalf("installation lookups = %d, want 1", got)
	}
	if got := f.mints.Load(); got != 1 {
		t.Fatalf("token requests = %d, want 1", got)
	}
}

func TestInstallation_LookedUpAgainAfterTTL(t *testing.T) {
	f := newFakeGitHub(t, acmeHolds)
	a := newTestAuth(t, f)
	now := time.Unix(1_700_000_000, 0)
	a.now = func() time.Time { return now }

	if _, err := a.Installation(context.Background(), "acme"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(installationTTL - time.Second)
	if _, err := a.Installation(context.Background(), "acme"); err != nil {
		t.Fatal(err)
	}
	if got := f.lookups.Load(); got != 1 {
		t.Fatalf("lookups within the TTL = %d, want 1", got)
	}
	now = now.Add(2 * time.Second)
	if _, err := a.Installation(context.Background(), "acme"); err != nil {
		t.Fatal(err)
	}
	if got := f.lookups.Load(); got != 2 {
		t.Fatalf("lookups after the TTL = %d, want 2", got)
	}
}

// A refused token returns no token. A 404 or 422 means the installation
// changed, so the next call looks it up again; any other refusal keeps it.
func TestToken_Refused(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		wantLookups int32
	}{
		{name: "installation gone", status: http.StatusNotFound, wantLookups: 2},
		{name: "permissions changed", status: http.StatusUnprocessableEntity, wantLookups: 2},
		{name: "forbidden keeps the installation", status: http.StatusForbidden, wantLookups: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeGitHub(t, acmeHolds)
			a := newTestAuth(t, f)
			f.setTokenStatus(tt.status)

			tok, err := a.Token(context.Background(), "acme")
			var apiErr *ghkit.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tt.status {
				t.Fatalf("err = %v, want a *ghkit.APIError with status %d", err, tt.status)
			}
			if tok != "" {
				t.Fatalf("token = %q, want none", tok)
			}

			f.setTokenStatus(0)
			if _, err := a.Token(context.Background(), "acme"); err != nil {
				t.Fatalf("Token after recovery: %v", err)
			}
			if got := f.lookups.Load(); got != tt.wantLookups {
				t.Fatalf("lookups = %d, want %d", got, tt.wantLookups)
			}
		})
	}
}

// An org without the App is an error each time, never a cached answer.
func TestInstallation_NotInstalledIsNotCached(t *testing.T) {
	f := newFakeGitHub(t, acmeHolds)
	a := newTestAuth(t, f)

	for range 2 {
		_, err := a.Token(context.Background(), "ghost")
		var apiErr *ghkit.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
			t.Fatalf("err = %v, want a *ghkit.APIError with status 404", err)
		}
	}
	if got := f.ghostLookups.Load(); got != 2 {
		t.Fatalf("lookups = %d, want 2", got)
	}
	if got := f.mints.Load(); got != 0 {
		t.Fatalf("token requests = %d, want 0", got)
	}
}
